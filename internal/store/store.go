// Package store keeps settings and server definitions in one JSON file.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Settings struct {
	ServersDir    string    `json:"serversDir"`
	BackupDir     string    `json:"backupDir"`
	ClusterDir    string    `json:"clusterDir"`
	SteamCMDDir   string    `json:"steamcmdDir"`
	ProtonVersion string    `json:"protonVersion"` // Linux: GE-Proton release tag
	ProtonPath    string    `json:"protonPath"`    // Linux: use this proton script instead
	WineD3D       bool      `json:"wineD3D"`       // Linux: draw with OpenGL instead of Vulkan
	CurseForgeKey string    `json:"curseforgeKey"`
	Webhooks      []Webhook `json:"webhooks"`
	DiscordURL    string    `json:"discordUrl,omitempty"` // from before there were several webhooks
	MapPort       int       `json:"mapPort"`              // the player map has its own port, so it can be shared without the manager
	MapPublic     bool      `json:"mapPublic"`            // answer addresses outside private networks too
	AppCheckOff   bool      `json:"appCheckOff"`          // don't ask GitHub for new versions of the manager
	Helpers       []Helper  `json:"helpers,omitempty"`
	PasswordHash  string    `json:"passwordHash,omitempty"`
	SessionSecret string    `json:"sessionSecret,omitempty"`
}

// Mod holds only what the user chose. CurseForge's terms forbid storing what its API
// returns, so names and pictures are looked up when they are shown.
type Mod struct {
	ID      int    `json:"id"`
	Enabled bool   `json:"enabled"`
	Passive bool   `json:"passive"`        // loads data only, for transferring items between servers
	Note    string `json:"note,omitempty"` // the user's own label
}

type Schedule struct {
	ID          string `json:"id"`
	Enabled     bool   `json:"enabled"`
	Action      string `json:"action"` // restart, update, backup, broadcast, command, start, stop
	Days        []int  `json:"days"`   // 0 = Sunday; empty means every day
	Time        string `json:"time"`   // HH:MM local
	EveryHours  int    `json:"everyHours"`
	Text        string `json:"text"`
	WarnMinutes int    `json:"warnMinutes"`
}

// Boost multiplies some rates during a weekly window.
type Boost struct {
	ID        string             `json:"id"`
	Enabled   bool               `json:"enabled"`
	StartDay  int                `json:"startDay"`
	StartTime string             `json:"startTime"`
	EndDay    int                `json:"endDay"`
	EndTime   string             `json:"endTime"`
	Rates     map[string]float64 `json:"rates"`
}

// Spawn adds a creature to areas of one map.
type Spawn struct {
	Map      string   `json:"map"`
	Creature string   `json:"creature"`
	Areas    []string `json:"areas"`
	Rarity   string   `json:"rarity"` // rare, normal, common
}

// Webhook is a web address that is told when something happens.
type Webhook struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	URL     string   `json:"url"`
	Enabled bool     `json:"enabled"`
	Events  []string `json:"events"`
	Servers []string `json:"servers"` // server IDs; empty means every server
}

// Helper is someone who may use parts of the manager with their own password.
type Helper struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Hash    string   `json:"hash,omitempty"`
	Can     []string `json:"can"`
	Servers []string `json:"servers"` // server IDs; empty means every server
}

type Server struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Picture        string     `json:"picture"` // changes with the server's own picture; empty when it has none
	InstallDir     string     `json:"installDir"`
	Branch         string     `json:"branch"` // Steam branch; empty means the normal release
	Map            string     `json:"map"`
	SessionName    string     `json:"sessionName"`
	AdminPassword  string     `json:"adminPassword"`
	JoinPassword   string     `json:"joinPassword"`
	Port           int        `json:"port"`
	RCONPort       int        `json:"rconPort"`
	MaxPlayers     int        `json:"maxPlayers"`
	Platforms      []string   `json:"platforms"`
	BattlEye       bool       `json:"battlEye"`
	ClusterID      string     `json:"clusterId"`
	ChatRelay      bool       `json:"chatRelay"`      // share chat with the rest of the cluster
	NoTransferFrom bool       `json:"noTransferFrom"` // only accept transfers inside the cluster
	Event          string     `json:"event"`
	AltSaveDir     string     `json:"altSaveDir"`
	Flags          []string   `json:"flags"`
	ExtraArgs      string     `json:"extraArgs"`
	Mods           []Mod      `json:"mods"`
	Schedules      []Schedule `json:"schedules"`
	Boosts         []Boost    `json:"boosts"`
	Spawns         []Spawn    `json:"spawns"`
	AutoStart      bool       `json:"autoStart"`
	RestartOnCrash bool       `json:"restartOnCrash"`
	AutoUpdate     string     `json:"autoUpdate"` // off, empty, always
	WarnMinutes    int        `json:"warnMinutes"`
	BackupOnStop   bool       `json:"backupOnStop"`
	BackupKeep     int        `json:"backupKeep"`
	PlayerMap      bool       `json:"playerMap"`
	MapSecret      string     `json:"mapSecret,omitempty"` // proves that a position report comes from this server

	// Kept across manager restarts so a running server can be picked up again.
	PID        int       `json:"pid,omitempty"`
	PIDCreated int64     `json:"pidCreated,omitempty"`
	StartedAt  time.Time `json:"startedAt,omitzero"`
	LaunchHash string    `json:"launchHash,omitempty"`
}

type data struct {
	Settings Settings  `json:"settings"`
	Servers  []*Server `json:"servers"`
}

type Store struct {
	mu   sync.Mutex
	path string
	Dir  string
	d    data
}

func Open(dir string) (*Store, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "manager.json"), Dir: dir}
	b, err := os.ReadFile(s.path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		if err := json.Unmarshal(b, &s.d); err != nil {
			return nil, errors.New(s.path + " is not valid JSON: " + err.Error())
		}
	}
	st := &s.d.Settings
	def := func(p *string, v string) {
		if *p == "" {
			*p = v
		}
	}
	def(&st.ServersDir, filepath.Join(dir, "servers"))
	def(&st.BackupDir, filepath.Join(dir, "backups"))
	def(&st.ClusterDir, filepath.Join(dir, "clusters"))
	def(&st.SteamCMDDir, filepath.Join(dir, "steamcmd"))
	def(&st.ProtonVersion, "GE-Proton10-34")
	if st.MapPort == 0 {
		st.MapPort = 8471
	}
	if st.DiscordURL != "" {
		st.Webhooks = append(st.Webhooks, Webhook{ID: NewID(), Name: "Discord", URL: st.DiscordURL, Enabled: true,
			Events: []string{"start", "stop", "crash", "update"}})
		st.DiscordURL = ""
	}
	def(&st.SessionSecret, NewID()+NewID()+NewID()+NewID())
	return s, s.save()
}

func (s *Store) save() error {
	b, err := json.MarshalIndent(s.d, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	// 0600: the file holds admin passwords and API keys.
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func NewID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Store) Settings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.d.Settings
	out.Webhooks = make([]Webhook, len(s.d.Settings.Webhooks))
	for i, w := range s.d.Settings.Webhooks {
		w.Events, w.Servers = append([]string{}, w.Events...), append([]string{}, w.Servers...)
		out.Webhooks[i] = w
	}
	out.Helpers = make([]Helper, len(s.d.Settings.Helpers))
	for i, h := range s.d.Settings.Helpers {
		h.Can, h.Servers = append([]string{}, h.Can...), append([]string{}, h.Servers...)
		out.Helpers[i] = h
	}
	return out
}

func (s *Store) UpdateSettings(fn func(*Settings)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.d.Settings)
	return s.save()
}

// clone deep-copies through JSON so callers never share slices with the store.
func clone(v *Server) *Server {
	b, _ := json.Marshal(v)
	out := &Server{}
	json.Unmarshal(b, out)
	return out
}

func (s *Store) Servers() []*Server {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Server, len(s.d.Servers))
	for i, v := range s.d.Servers {
		out[i] = clone(v)
	}
	return out
}

func (s *Store) Server(id string) *Server {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.d.Servers {
		if v.ID == id {
			return clone(v)
		}
	}
	return nil
}

func (s *Store) AddServer(v *Server) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.Servers = append(s.d.Servers, clone(v))
	return s.save()
}

// UpdateServer changes one server. If fn returns an error nothing is saved.
func (s *Store) UpdateServer(id string, fn func(*Server) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, v := range s.d.Servers {
		if v.ID == id {
			c := clone(v)
			if err := fn(c); err != nil {
				return err
			}
			s.d.Servers[i] = c
			return s.save()
		}
	}
	return errors.New("no such server")
}

func (s *Store) RemoveServer(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, v := range s.d.Servers {
		if v.ID == id {
			s.d.Servers = append(s.d.Servers[:i:i], s.d.Servers[i+1:]...)
			return s.save()
		}
	}
	return errors.New("no such server")
}
