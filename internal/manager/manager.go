// Package manager runs the servers: installing, starting, watching and stopping them.
package manager

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"

	"github.com/ShepFX/sheps-asa-manager/internal/curseforge"
	"github.com/ShepFX/sheps-asa-manager/internal/ini"
	"github.com/ShepFX/sheps-asa-manager/internal/proc"
	"github.com/ShepFX/sheps-asa-manager/internal/proton"
	"github.com/ShepFX/sheps-asa-manager/internal/rcon"
	"github.com/ShepFX/sheps-asa-manager/internal/steam"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

const (
	Stopped  = "stopped"
	Starting = "starting"
	Running  = "running"
	Stopping = "stopping"
	Crashed  = "crashed"
)

type Manager struct {
	Store *store.Store
	// BaseURL is where a game on this machine can reach the manager.
	BaseURL string
	hub     hub
	hooks   chan delivery

	ctx  context.Context
	mu   sync.Mutex
	inst map[string]*instance

	hostMu    sync.Mutex
	host      Host
	branches  []steam.Branch
	mapError  string
	version   string
	appUpdate string

	accessMu sync.Mutex

	positionMu sync.Mutex
	positions  map[string]positions
	pictureMu  sync.Mutex
	pictureBad map[string]time.Time
}

type Host struct {
	OS        string         `json:"os"`
	CPU       float64        `json:"cpu"`
	Cores     int            `json:"cores"`
	MemUsed   uint64         `json:"memUsed"`
	MemTotal  uint64         `json:"memTotal"`
	DiskFree  uint64         `json:"diskFree"`
	DiskTotal uint64         `json:"diskTotal"`
	Branches  []steam.Branch `json:"branches"` // server versions Steam offers
	Address   string         `json:"address"`  // on the local network
	MapURL    string         `json:"mapUrl"`
	MapError  string         `json:"mapError"`
	AppUpdate string         `json:"appUpdate"` // a newer version of the manager itself
	AppURL    string         `json:"appUrl"`
}

// Operation is a long task. Each server runs one at a time.
type Operation struct {
	Name    string  `json:"name"`
	Detail  string  `json:"detail"`
	Percent float64 `json:"percent"` // -1 when unknown
	cancel  context.CancelFunc
}

type Sample struct {
	T       int64   `json:"t"`
	CPU     float64 `json:"cpu"`
	RSS     uint64  `json:"rss"`
	Players int     `json:"players"`
}

type instance struct {
	id     string
	m      *Manager
	log    ring
	played *history

	mu        sync.Mutex
	status    string
	op        *Operation
	lastError string
	players   []rcon.Player
	history   []Sample
	meter     proc.Meter
	tail      tail
	crashes   []time.Time
	modsDue   []int // mods updated on CurseForge since this server started
	misses    int
	adopted   bool      // was already running when the manager started
	joinable  bool      // the game's log said that players can join
	answered  time.Time // when RCON first replied
	rates     string    // the dynamic config the game last read
}

// View is what the browser sees.
type View struct {
	*store.Server
	Status        string        `json:"status"`
	Operation     *Operation    `json:"operation"`
	Error         string        `json:"error"`
	Installed     bool          `json:"installed"`
	Build         string        `json:"build"`
	SwitchDue     bool          `json:"switchDue"` // another version was chosen but isn't installed yet
	Players       []rcon.Player `json:"players"`
	History       []Sample      `json:"history"`
	RestartNeeded bool          `json:"restartNeeded"`
	ModsDue       []int         `json:"modsDue"`
}

func New(ctx context.Context, st *store.Store, baseURL string) *Manager {
	m := &Manager{Store: st, BaseURL: baseURL, ctx: ctx, hooks: make(chan delivery, 200), inst: map[string]*instance{}, positions: map[string]positions{}, pictureBad: map[string]time.Time{}, hub: hub{subs: map[chan Event]bool{}}}
	m.host.OS = runtime.GOOS
	for _, s := range st.Servers() {
		m.add(s)
	}
	m.sampleHost()
	go m.hookLoop()
	go m.hostLoop()
	go m.scheduleLoop()
	go m.updateLoop()
	return m
}

func (m *Manager) Subscribe() (chan Event, func()) { return m.hub.subscribe() }

func (m *Manager) add(s *store.Server) *instance {
	i := &instance{id: s.ID, m: m, status: Stopped, players: []rcon.Player{}, history: []Sample{}}
	i.tail.path = filepath.Join(savedDir(s), "Logs", "ShooterGame.log")
	var err error
	if i.played, err = openHistory(m.historyPath(s.ID)); err != nil {
		i.say("manager", err.Error())
	}
	if s.PID != 0 {
		if ps := proc.Find(s.ID, s.PID, s.PIDCreated); proc.Alive(ps) {
			i.status, i.adopted = Starting, true // becomes running once RCON answers
			i.tail.skip(64 << 10)
			i.say("manager", "Picked up the server that was already running")
		}
	}
	m.mu.Lock()
	m.inst[s.ID] = i
	m.mu.Unlock()
	go i.loop()
	if s.AutoStart && i.status == Stopped && Installed(s.InstallDir) {
		m.Start(s.ID)
	}
	return i
}

func (m *Manager) get(id string) (*instance, *store.Server, error) {
	m.mu.Lock()
	i := m.inst[id]
	m.mu.Unlock()
	s := m.Store.Server(id)
	if i == nil || s == nil {
		return nil, nil, errors.New("no such server")
	}
	return i, s, nil
}

func (m *Manager) View(id string) *View {
	i, s, err := m.get(id)
	if err != nil {
		return nil
	}
	i.mu.Lock()
	v := &View{Server: s, Status: i.status, Error: i.lastError, Players: append([]rcon.Player{}, i.players...),
		History: append([]Sample{}, i.history...), ModsDue: append([]int{}, i.modsDue...)}
	if i.op != nil {
		o := *i.op
		v.Operation = &o
	}
	i.mu.Unlock()
	v.Installed = Installed(s.InstallDir)
	v.Build = steam.InstalledBuild(s.InstallDir)
	v.SwitchDue = switchDue(s)
	if v.Status == Running || v.Status == Starting {
		v.RestartNeeded = s.LaunchHash != "" && s.LaunchHash != m.launchHash(s)
	}
	// Runtime bookkeeping is of no use to the browser.
	s.PID, s.PIDCreated, s.LaunchHash = 0, 0, ""
	return v
}

func branchOf(s *store.Server) string {
	if s.Branch == "" {
		return steam.Stable
	}
	return s.Branch
}

func switchDue(s *store.Server) bool {
	return Installed(s.InstallDir) && steam.InstalledBuild(s.InstallDir) != "" && steam.InstalledBranch(s.InstallDir) != branchOf(s)
}

func (m *Manager) Views() []*View {
	out := []*View{}
	for _, s := range m.Store.Servers() {
		if v := m.View(s.ID); v != nil {
			out = append(out, v)
		}
	}
	return out
}

func (m *Manager) Push(id string) {
	if v := m.View(id); v != nil {
		m.hub.send(Event{"server", id, v})
	}
}

func (m *Manager) Log(id string) []Line {
	if i, _, err := m.get(id); err == nil {
		return i.log.all()
	}
	return []Line{}
}

// Say adds a line to a server's log.
func (m *Manager) Say(id, text string) {
	if i, _, err := m.get(id); err == nil {
		i.say("manager", text)
	}
}

func (i *instance) say(source, text string) {
	i.m.hub.send(Event{"log", i.id, i.log.add(source, text)})
}

func (i *instance) setStatus(s string) {
	i.mu.Lock()
	i.status = s
	if s != Running && s != Stopping {
		i.players = []rcon.Player{}
	}
	i.mu.Unlock()
	i.m.Push(i.id)
}

func (i *instance) getStatus() string {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.status
}

// begin runs fn as the server's one operation, in the background.
func (i *instance) begin(name string, fn func(ctx context.Context) error) error {
	ctx, cancel := context.WithCancel(i.m.ctx)
	i.mu.Lock()
	if i.op != nil {
		busy := i.op.Name
		i.mu.Unlock()
		cancel()
		return fmt.Errorf("The server is busy: %s", strings.ToLower(busy))
	}
	i.op = &Operation{Name: name, Percent: -1, cancel: cancel}
	i.lastError = ""
	i.mu.Unlock()
	i.m.Push(i.id)
	go func() {
		err := fn(ctx)
		cancel()
		i.mu.Lock()
		i.op = nil
		if err != nil && !errors.Is(err, context.Canceled) {
			i.lastError = err.Error()
		}
		i.mu.Unlock()
		switch {
		case errors.Is(err, context.Canceled):
			i.say("manager", name+": cancelled")
		case err != nil:
			i.say("manager", name+" failed: "+err.Error())
		}
		i.m.Push(i.id)
	}()
	return nil
}

func (i *instance) detail(text string, percent float64) {
	i.mu.Lock()
	changed := i.op != nil && (i.op.Detail != text || int(i.op.Percent) != int(percent))
	if changed {
		i.op.Detail, i.op.Percent = text, percent
	}
	i.mu.Unlock()
	if changed {
		i.m.Push(i.id)
	}
}

func (m *Manager) Cancel(id string) error {
	i, _, err := m.get(id)
	if err != nil {
		return err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.op != nil {
		i.op.cancel()
	}
	return nil
}

// Defaults fills in a new server with free ports and sensible values.
func (m *Manager) Defaults() *store.Server {
	id := store.NewID()
	used := map[int]bool{}
	for _, s := range m.Store.Servers() {
		used[s.Port], used[s.Port+1], used[s.RCONPort] = true, true, true
	}
	port, rport := 7777, 27020
	for used[port] || used[port+1] {
		port += 2
	}
	for used[rport] {
		rport++
	}
	return &store.Server{
		ID: id, InstallDir: filepath.Join(m.Store.Settings().ServersDir, id),
		Map: "TheIsland_WP", AdminPassword: store.NewID(), Port: port, RCONPort: rport, MaxPlayers: 20,
		Platforms: []string{"ALL"}, Flags: []string{"servergamelog"}, Mods: []store.Mod{}, Schedules: []store.Schedule{},
		RestartOnCrash: true, AutoUpdate: "off", WarnMinutes: 5, BackupOnStop: true, BackupKeep: 20,
	}
}

func (m *Manager) Create(s *store.Server) error {
	if s.PlayerMap {
		s.MapSecret = store.NewID() + store.NewID()
	}
	if err := Validate(s, m.Store.Servers()); err != nil {
		return err
	}
	if Installed(s.InstallDir) {
		if err := m.ImportConfig(s); err != nil {
			return err
		}
	}
	if err := m.Store.AddServer(s); err != nil {
		return err
	}
	m.add(s)
	m.Push(s.ID)
	return nil
}

func (m *Manager) Update(id string, change func(*store.Server) error) error {
	i, old, err := m.get(id)
	if err != nil {
		return err
	}
	others := m.Store.Servers()
	st := i.getStatus()
	err = m.Store.UpdateServer(id, func(s *store.Server) error {
		picture := s.Picture
		pid, created, started, hash := s.PID, s.PIDCreated, s.StartedAt, s.LaunchHash
		if err := change(s); err != nil {
			return err
		}
		s.ID, s.PID, s.PIDCreated, s.StartedAt, s.LaunchHash = id, pid, created, started, hash
		s.Picture = picture
		if s.InstallDir != old.InstallDir && st != Stopped && st != Crashed {
			return errors.New("Stop the server before changing its install folder")
		}
		if s.PlayerMap && s.MapSecret == "" {
			s.MapSecret = store.NewID() + store.NewID()
		}
		return Validate(s, others)
	})
	if err != nil {
		return err
	}
	if s := m.Store.Server(id); s.InstallDir != old.InstallDir {
		i.mu.Lock()
		i.tail = tail{path: filepath.Join(savedDir(s), "Logs", "ShooterGame.log")}
		i.mu.Unlock()
	}
	m.Push(id)
	return nil
}

// Remove forgets a server. Its files are only deleted when asked, and only from the
// folder the manager created for it.
func (m *Manager) Remove(id string, files bool) error {
	i, s, err := m.get(id)
	if err != nil {
		return err
	}
	i.mu.Lock()
	busy := i.op != nil || i.status != Stopped && i.status != Crashed
	i.mu.Unlock()
	if busy {
		return errors.New("Stop the server before removing it")
	}
	if files {
		if s.InstallDir != filepath.Join(m.Store.Settings().ServersDir, id) {
			return errors.New("This server uses a folder you chose, so delete its files yourself")
		}
		if err := os.RemoveAll(s.InstallDir); err != nil {
			return err
		}
	}
	if err := m.Store.RemoveServer(id); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.inst, id)
	m.mu.Unlock()
	os.Remove(m.historyPath(id))
	os.Remove(m.PicturePath(id))
	m.hub.send(Event{"removed", id, nil})
	return nil
}

func (m *Manager) steam(i *instance) steam.CMD {
	return steam.CMD{Dir: m.Store.Settings().SteamCMDDir, Log: func(l string) { i.say("steam", l) }}
}

func (i *instance) install(ctx context.Context, s *store.Server, validate bool) error {
	if err := i.prerequisites(ctx); err != nil {
		return err
	}
	fresh, before := !Installed(s.InstallDir), steam.InstalledBuild(s.InstallDir)
	if switchDue(s) {
		// Worlds may not open in an older version again, so there must be a way back.
		i.detail("Backing up the world", -1)
		if err := i.backup(s, "before-version-change"); err != nil && !errors.Is(err, errNoSaves) {
			return err
		}
	}
	i.detail("Contacting Steam", -1)
	err := i.m.steam(i).Install(ctx, s.InstallDir, branchOf(s), validate, func(stage string, p float64) {
		if stage != "" {
			stage = strings.ToUpper(stage[:1]) + stage[1:]
		}
		i.detail(stage, p)
	})
	if err != nil {
		return err
	}
	if !Installed(s.InstallDir) {
		return errors.New("Steam finished, but the server program is missing")
	}
	if err := i.patch(ctx, s); err != nil {
		return err
	}
	if fresh {
		i.say("manager", "Server installed")
	} else {
		build := steam.InstalledBuild(s.InstallDir)
		i.say("manager", "Server is up to date, build "+build)
		if build != before {
			i.emit("update", "", "Build "+build)
		}
	}
	return nil
}

func (m *Manager) Install(id string, validate bool) error {
	i, s, err := m.get(id)
	if err != nil {
		return err
	}
	if st := i.getStatus(); st != Stopped && st != Crashed {
		return errors.New("Stop the server before updating it")
	}
	name := "Updating"
	if !Installed(s.InstallDir) {
		name = "Installing"
	}
	return i.begin(name, func(ctx context.Context) error { return i.install(ctx, s, validate) })
}

func (m *Manager) Start(id string) error {
	i, s, err := m.get(id)
	if err != nil {
		return err
	}
	if st := i.getStatus(); st != Stopped && st != Crashed {
		return errors.New("The server is already running")
	}
	if !Installed(s.InstallDir) {
		return errors.New("Install the server first")
	}
	return i.begin("Starting", i.start)
}

func (i *instance) start(ctx context.Context) error {
	m := i.m
	s := m.Store.Server(i.id)
	if s == nil {
		return errors.New("no such server")
	}
	set := m.Store.Settings()
	if err := m.applyConfig(s); err != nil {
		return fmt.Errorf("could not write the game's settings: %w", err)
	}
	if s.ClusterID != "" {
		if err := os.MkdirAll(filepath.Join(set.ClusterDir, s.ClusterID), 0o755); err != nil {
			return err
		}
	}
	exe := exeName
	if _, err := os.Stat(filepath.Join(binDir(s), apiExe)); err == nil {
		exe = apiExe
	}
	args := BuildArgs(s, set.ClusterDir)
	cmd := exec.Command(filepath.Join(binDir(s), exe), args...)
	cmd.Env = append(os.Environ(), proc.Tag+"="+s.ID)
	if runtime.GOOS != "windows" {
		script := set.ProtonPath
		if script == "" {
			var err error
			script, err = proton.Ensure(ctx, filepath.Join(m.Store.Dir, "proton"), set.ProtonVersion,
				func(l string) { i.say("manager", l) },
				func(p int) { i.detail("Downloading Proton", float64(p)) })
			if err != nil {
				return err
			}
		}
		env, err := proton.Env(filepath.Join(m.Store.Dir, "prefixes", s.ID), filepath.Join(m.Store.Dir, "steam"))
		if err != nil {
			return err
		}
		if set.WineD3D {
			args = append(args, "-dx11")
			env = append(env, "PROTON_USE_WINED3D=1")
		}
		line := append([]string{script, "run", filepath.Join(binDir(s), exe)}, args...)
		// Since build 91 the server opens a window, so a machine without a screen needs a virtual one.
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			env = append(env, "SDL_VIDEODRIVER=dummy", "SDL_AUDIODRIVER=dummy")
			if x, err := exec.LookPath("xvfb-run"); err == nil {
				line = append([]string{x, "-a"}, line...)
			} else {
				i.say("manager", "This machine has no display and xvfb is not installed. If the server does not start, install xvfb.")
			}
		}
		cmd = exec.Command(line[0], line[1:]...)
		cmd.Env = append(append(os.Environ(), proc.Tag+"="+s.ID), env...)
		if exe == apiExe {
			cmd.Env = append(cmd.Env, "WINEDLLOVERRIDES=version=n,b")
		}
		if err := i.patch(ctx, s); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	cmd.Dir = binDir(s)
	proc.Detach(cmd)
	out, err := os.Create(filepath.Join(m.Store.Dir, "config", s.ID, "output.log"))
	if errors.Is(err, fs.ErrNotExist) {
		if err = os.MkdirAll(filepath.Join(m.Store.Dir, "config", s.ID), 0o755); err == nil {
			out, err = os.Create(filepath.Join(m.Store.Dir, "config", s.ID, "output.log"))
		}
	}
	if err != nil {
		return err
	}
	defer out.Close()
	cmd.Stdout, cmd.Stderr = out, out
	i.mu.Lock()
	i.tail.skip(0)
	i.modsDue = nil
	i.misses, i.adopted = 0, false
	i.joinable, i.answered = false, time.Time{}
	i.rates = ""
	i.mu.Unlock()
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // reap it; the watch loop notices the exit
	hash := m.launchHash(s)
	err = m.Store.UpdateServer(s.ID, func(s *store.Server) error {
		s.PID, s.PIDCreated, s.StartedAt, s.LaunchHash = cmd.Process.Pid, proc.Created(cmd.Process.Pid), time.Now(), hash
		return nil
	})
	i.say("manager", "Starting "+s.Map+" on port "+strconv.Itoa(s.Port))
	i.setStatus(Starting)
	return err
}

// Command sends one RCON command to a running server.
func (m *Manager) Command(id, cmd string) (string, error) {
	i, s, err := m.get(id)
	if err != nil {
		return "", err
	}
	if st := i.getStatus(); st != Running && st != Stopping {
		return "", errors.New("The server isn't accepting commands yet")
	}
	return i.exec(s, cmd)
}

func (i *instance) exec(s *store.Server, cmd string) (string, error) {
	return rcon.Run("127.0.0.1:"+strconv.Itoa(s.RCONPort), s.AdminPassword, cmd, 5*time.Second)
}

func (m *Manager) Console(id, cmd string) error {
	i, _, err := m.get(id)
	if err != nil {
		return err
	}
	out, err := m.Command(id, cmd)
	if err != nil {
		return err
	}
	i.say("rcon", "> "+cmd)
	i.adminEvent(cmd)
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			i.say("rcon", l)
		}
	}
	return nil
}

// countdown points, in seconds before the stop.
var warnAt = []int{3600, 1800, 900, 600, 300, 180, 120, 60, 30, 10}

func left(sec int) string {
	switch {
	case sec == 60:
		return "1 minute"
	case sec >= 60 && sec%60 == 0:
		return strconv.Itoa(sec/60) + " minutes"
	case sec == 1:
		return "1 second"
	}
	return strconv.Itoa(sec) + " seconds"
}

// warn counts down in chat. It ends early once nobody is online.
func (i *instance) warn(ctx context.Context, s *store.Server, minutes int, what string) error {
	end := time.Now().Add(time.Duration(minutes) * time.Minute)
	last := 1 << 30
	for i.getStatus() == Running {
		i.mu.Lock()
		n := len(i.players)
		i.mu.Unlock()
		sec := int(time.Until(end).Round(time.Second) / time.Second)
		if n == 0 || sec <= 0 {
			return ctx.Err()
		}
		due := last == 1<<30
		for _, w := range warnAt {
			due = due || sec <= w && last > w
		}
		if due {
			i.exec(s, "ServerChat "+what+" in "+left(sec))
			last = sec
		}
		i.detail("Warning players, "+left(sec)+" left", -1)
		select {
		case <-ctx.Done():
			i.exec(s, "ServerChat "+what+" cancelled")
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return ctx.Err()
}

// stop saves the world, asks the game to exit, and only then uses force.
func (i *instance) stop(ctx context.Context, minutes int, what string) error {
	s := i.m.Store.Server(i.id)
	if s == nil {
		return errors.New("no such server")
	}
	if err := i.warn(ctx, s, minutes, what); err != nil {
		return err
	}
	ready := i.getStatus() == Running
	i.setStatus(Stopping)
	forced := false
	if ready {
		i.detail("Saving the world", -1)
		if _, err := i.exec(s, "SaveWorld"); err != nil {
			i.say("manager", "Could not save the world: "+err.Error())
		}
		time.Sleep(3 * time.Second)
		i.detail("Waiting for the game to exit", -1)
		if _, err := i.exec(s, "DoExit"); err != nil {
			i.say("manager", "The game did not accept the exit command: "+err.Error())
		}
		for end := time.Now().Add(2 * time.Minute); i.alive(s) && time.Now().Before(end); {
			time.Sleep(time.Second)
		}
		forced = i.alive(s)
	}
	i.kill(s)
	if forced {
		i.say("manager", "The game did not exit in 2 minutes, so it was closed by force")
	}
	i.stopped(s, Stopped)
	i.say("manager", "Server stopped")
	i.emit("stop", "", "")
	if s.BackupOnStop {
		i.detail("Backing up", -1)
		if err := i.backup(s, "stop"); err != nil && !errors.Is(err, errNoSaves) {
			return fmt.Errorf("the server stopped, but the backup failed: %w", err)
		}
	}
	return nil
}

func (i *instance) alive(s *store.Server) bool {
	return proc.Alive(proc.Find(s.ID, s.PID, s.PIDCreated))
}

func (i *instance) kill(s *store.Server) {
	for n := 0; n < 20; n++ {
		ps := proc.Find(s.ID, s.PID, s.PIDCreated)
		if len(ps) == 0 {
			return
		}
		proc.Kill(ps)
		time.Sleep(250 * time.Millisecond)
	}
}

func (i *instance) stopped(s *store.Server, status string) {
	i.m.Store.UpdateServer(s.ID, func(s *store.Server) error {
		s.PID, s.PIDCreated, s.LaunchHash = 0, 0, ""
		return nil
	})
	i.mu.Lock()
	i.history, i.modsDue = []Sample{}, nil
	i.mu.Unlock()
	i.setStatus(status)
}

func (m *Manager) up(id string) (*instance, *store.Server, error) {
	i, s, err := m.get(id)
	if err == nil {
		if st := i.getStatus(); st != Running && st != Starting {
			err = errors.New("The server isn't running")
		}
	}
	return i, s, err
}

// Stop stops a server after warning players for the given minutes.
func (m *Manager) Stop(id string, minutes int) error {
	i, _, err := m.up(id)
	if err != nil {
		return err
	}
	return i.begin("Stopping", func(ctx context.Context) error { return i.stop(ctx, minutes, "Server shutting down") })
}

func (m *Manager) Restart(id string, minutes int, update bool) error {
	i, _, err := m.up(id)
	if err != nil {
		return err
	}
	name, what := "Restarting", "Server restarting"
	if update {
		name, what = "Updating and restarting", "Server restarting for an update"
	}
	return i.begin(name, func(ctx context.Context) error {
		if err := i.stop(ctx, minutes, what); err != nil {
			// A failed backup is no reason to leave the server down.
			if i.getStatus() != Stopped {
				return err
			}
			i.say("manager", err.Error())
		}
		s := m.Store.Server(i.id)
		if update {
			if err := i.install(ctx, s, false); err != nil {
				if ctx.Err() != nil {
					return err
				}
				i.say("manager", "Update failed, starting the current version: "+err.Error())
			}
		}
		return i.start(ctx)
	})
}

// Kill ends the processes at once, whatever else is happening.
func (m *Manager) Kill(id string) error {
	i, s, err := m.get(id)
	if err != nil {
		return err
	}
	m.Cancel(id)
	i.mu.Lock()
	i.status = Stopping // keeps the watch loop from calling this a crash
	i.mu.Unlock()
	i.kill(s)
	i.stopped(s, Stopped)
	i.say("manager", "Server closed by force")
	i.emit("stop", "", "Closed by force")
	return nil
}

func (i *instance) backup(s *store.Server, reason string) error {
	name, err := i.m.createBackup(s, reason)
	if err != nil {
		if !errors.Is(err, errNoSaves) {
			i.emit("backup-failed", "", err.Error())
		}
		return err
	}
	i.say("manager", "Backup created: "+name)
	i.emit("backup", "", name)
	return nil
}

func (m *Manager) Backup(id, reason string) error {
	i, s, err := m.get(id)
	if err != nil {
		return err
	}
	return i.begin("Backing up", func(context.Context) error {
		if i.getStatus() == Running {
			if _, err := i.exec(s, "SaveWorld"); err != nil {
				return fmt.Errorf("could not save the world first: %w", err)
			}
			time.Sleep(3 * time.Second)
		}
		return i.backup(s, reason)
	})
}

func (m *Manager) Restore(id, file string, withConfig bool) error {
	i, s, err := m.get(id)
	if err != nil {
		return err
	}
	if st := i.getStatus(); st != Stopped && st != Crashed {
		return errors.New("Stop the server before restoring a backup")
	}
	return i.begin("Restoring", func(context.Context) error {
		// Retention must not remove the very backup being restored.
		keep := *s
		keep.BackupKeep = 1 << 20
		if err := i.backup(&keep, "before-restore"); err != nil && !errors.Is(err, errNoSaves) {
			return fmt.Errorf("could not back up the current world first: %w", err)
		}
		if err := m.restoreBackup(s, file, withConfig); err != nil {
			return err
		}
		i.say("manager", "Restored "+file)
		return nil
	})
}

// loop watches one server until it is removed.
func (i *instance) loop() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for n := 0; ; n++ {
		select {
		case <-i.m.ctx.Done():
			return
		case <-t.C:
		}
		s := i.m.Store.Server(i.id)
		if s == nil {
			return
		}
		st := i.getStatus()
		if st == Stopped || st == Crashed {
			continue
		}
		i.mu.Lock()
		lines := i.tail.read()
		i.mu.Unlock()
		for _, l := range lines {
			if strings.Contains(l, "now advertising for join") {
				i.joinable = true
			}
			i.say("game", l)
		}
		if n%3 != 0 {
			continue
		}
		ps := proc.Find(s.ID, s.PID, s.PIDCreated)
		if !proc.Alive(ps) {
			// Look twice: a launcher may hand over to the game between checks.
			if i.misses++; i.misses >= 2 && (st == Running || st == Starting) && i.getStatus() == st {
				i.crashed(s, st)
			}
			continue
		}
		i.misses = 0
		if st == Starting || n%9 == 0 {
			i.poll(s, st)
		}
		if n%3 == 0 && st == Running && (relays(s) || len(i.m.wantsEvent(s.ID, "chat")) > 0) {
			i.readChat(s)
		}
		if n%9 == 0 {
			stats := i.meter.Read(ps)
			i.mu.Lock()
			i.history = append(i.history, Sample{time.Now().Unix(), stats.CPU, stats.RSS, len(i.players)})
			if len(i.history) > 200 {
				i.history = i.history[len(i.history)-200:]
			}
			i.mu.Unlock()
			i.m.Push(i.id)
		}
	}
}

func (i *instance) poll(s *store.Server, st string) {
	out, err := i.exec(s, "ListPlayers")
	if err != nil {
		if errors.Is(err, rcon.ErrAuth) && st == Starting {
			i.mu.Lock()
			i.lastError = "The admin password was changed while the server was running. Stop it by force to use the new one."
			i.mu.Unlock()
		}
		return
	}
	now := rcon.ParsePlayers(out)
	i.mu.Lock()
	before := i.players
	i.players = now
	i.mu.Unlock()
	i.remember(s, now)
	if st == Starting && i.getStatus() == Starting {
		// RCON answers a little before players can join. The log says when they can, but
		// don't wait for it forever in case a game update changes the wording.
		if i.answered.IsZero() {
			i.answered = time.Now()
		}
		if !i.adopted && !i.joinable && time.Since(i.answered) < 2*time.Minute {
			return
		}
		i.setStatus(Running)
		i.sendPending()
		if i.adopted {
			return
		}
		i.say("manager", "Server is ready for players")
		i.emit("start", "", "")
		return
	}
	for _, p := range diff(now, before) {
		i.say("manager", p.Name+" joined")
		i.emit("join", p.Name, "")
	}
	for _, p := range diff(before, now) {
		i.say("manager", p.Name+" left")
		i.emit("leave", p.Name, "")
	}
}

func diff(a, b []rcon.Player) []rcon.Player {
	have := map[string]bool{}
	for _, p := range b {
		have[p.ID] = true
	}
	var out []rcon.Player
	for _, p := range a {
		if !have[p.ID] {
			out = append(out, p)
		}
	}
	return out
}

func (i *instance) crashed(s *store.Server, was string) {
	i.kill(s) // leftover Wine processes
	what := "The server stopped unexpectedly"
	if was == Starting {
		what = "The server exited before it finished starting"
	}
	i.say("manager", what)
	i.stopped(s, Crashed)
	i.mu.Lock()
	i.lastError = what
	recent := i.crashes[:0]
	for _, t := range i.crashes {
		if time.Since(t) < 15*time.Minute {
			recent = append(recent, t)
		}
	}
	i.crashes = append(recent, time.Now())
	count := len(i.crashes)
	i.mu.Unlock()
	i.m.Push(i.id)
	i.emit("crash", "", what)
	if !s.RestartOnCrash {
		return
	}
	if count > 3 {
		i.say("manager", "It has crashed 4 times in 15 minutes, so it won't be restarted automatically")
		return
	}
	i.begin("Restarting after a crash", func(ctx context.Context) error {
		i.detail("Waiting 10 seconds", -1)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}
		return i.start(ctx)
	})
}

func (m *Manager) hostLoop() {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-m.ctx.Done():
			return
		case <-t.C:
			m.sampleHost()
			m.hub.send(Event{"host", "", m.Host()})
		}
	}
}

func (m *Manager) sampleHost() {
	h := Host{OS: runtime.GOOS, Cores: runtime.NumCPU(), Address: lanAddress(), MapURL: m.MapURL()}
	if c, err := cpu.Percent(0, false); err == nil && len(c) > 0 {
		h.CPU = c[0]
	}
	if v, err := mem.VirtualMemory(); err == nil {
		h.MemUsed, h.MemTotal = v.Used, v.Total
	}
	// The servers folder may not exist until the first install.
	if d, err := disk.Usage(m.Store.Dir); err == nil {
		h.DiskFree, h.DiskTotal = d.Free, d.Total
	}
	if d, err := disk.Usage(m.Store.Settings().ServersDir); err == nil {
		h.DiskFree, h.DiskTotal = d.Free, d.Total
	}
	m.hostMu.Lock()
	m.host = h
	m.hostMu.Unlock()
}

func (m *Manager) Host() Host {
	m.hostMu.Lock()
	defer m.hostMu.Unlock()
	h := m.host
	h.Branches, h.MapError = m.branches, m.mapError
	h.AppUpdate, h.AppURL = m.appUpdate, appReleases
	return h
}

// SetMapError records why the player map can't be opened, or clears it.
func (m *Manager) SetMapError(err error) {
	m.hostMu.Lock()
	defer m.hostMu.Unlock()
	m.mapError = ""
	if err != nil {
		m.mapError = err.Error()
	}
}

func (m *Manager) CurseForge() curseforge.Client {
	return curseforge.Client{Key: m.Store.Settings().CurseForgeKey}
}

// INI reads one of the manager's config files.
func (m *Manager) INI(id, file string) (*ini.File, error) {
	if ConfigFiles[file] == "" {
		return nil, errors.New("no such file")
	}
	return ini.Load(m.configPath(id, file))
}

// SaveINI stores a config file. It reaches the game at the next start.
func (m *Manager) SaveINI(id, file string, f *ini.File) error {
	if ConfigFiles[file] == "" {
		return errors.New("no such file")
	}
	if err := f.Save(m.configPath(id, file)); err != nil {
		return err
	}
	m.Push(id)
	return nil
}
