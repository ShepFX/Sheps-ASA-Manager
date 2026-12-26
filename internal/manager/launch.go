package manager

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ShepFX/sheps-asa-manager/internal/ini"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

const (
	binaryRel = "ShooterGame/Binaries/Win64"
	savedRel  = "ShooterGame/Saved"
	exeName   = "ArkAscendedServer.exe"
	apiExe    = "AsaApiLoader.exe"
)

// ConfigFiles are the two INI files the game reads, by the name the API uses.
var ConfigFiles = map[string]string{"gus": "GameUserSettings.ini", "game": "Game.ini"}

func binDir(s *store.Server) string {
	return filepath.Join(s.InstallDir, filepath.FromSlash(binaryRel))
}
func savedDir(s *store.Server) string {
	return filepath.Join(s.InstallDir, filepath.FromSlash(savedRel))
}
func liveConfigDir(s *store.Server) string {
	return filepath.Join(savedDir(s), "Config", "WindowsServer")
}

func Installed(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(binaryRel), exeName))
	return err == nil
}

// SplitArgs splits on spaces, honouring double quotes. Backslashes stay literal
// because Windows paths are common here.
func SplitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	quoted, any := false, false
	for _, r := range s {
		switch {
		case r == '"':
			quoted, any = !quoted, true
		case !quoted && (r == ' ' || r == '\t' || r == '\n' || r == '\r'):
			if any {
				out = append(out, cur.String())
				cur.Reset()
				any = false
			}
		default:
			cur.WriteRune(r)
			any = true
		}
	}
	if any {
		out = append(out, cur.String())
	}
	return out
}

// BuildArgs turns a server definition into the game's command line. Names and
// passwords go in the INI instead, where they need no quoting and other users of
// the machine can't read them from the process list.
func BuildArgs(s *store.Server, clusterRoot string) []string {
	url := fmt.Sprintf("%s?listen?Port=%d?RCONEnabled=True?RCONPort=%d", s.Map, s.Port, s.RCONPort)
	if s.AltSaveDir != "" {
		url += "?AltSaveDirectoryName=" + s.AltSaveDir
	}
	extra := SplitArgs(s.ExtraArgs)
	var flags []string
	for _, a := range extra {
		if strings.HasPrefix(a, "?") {
			url += a
		} else {
			flags = append(flags, a)
		}
	}
	args := []string{url, "-port=" + strconv.Itoa(s.Port), "-WinLiveMaxPlayers=" + strconv.Itoa(s.MaxPlayers)}
	if s.BattlEye {
		args = append(args, "-UseBattlEye")
	} else {
		args = append(args, "-NoBattlEye")
	}
	if len(s.Platforms) > 0 {
		args = append(args, "-ServerPlatform="+strings.Join(s.Platforms, "+"))
	}
	if s.ClusterID != "" {
		args = append(args, "-clusterid="+s.ClusterID, "-ClusterDirOverride="+filepath.Join(clusterRoot, s.ClusterID))
		if s.NoTransferFrom {
			args = append(args, "-NoTransferFromFiltering")
		}
	}
	var active, passive []string
	for _, m := range s.Mods {
		switch {
		case !m.Enabled:
		case m.Passive:
			passive = append(passive, strconv.Itoa(m.ID))
		default:
			active = append(active, strconv.Itoa(m.ID))
		}
	}
	if s.PlayerMap && !slices.Contains(active, strconv.Itoa(mapMod)) {
		active = append(active, strconv.Itoa(mapMod))
	}
	if len(active) > 0 {
		args = append(args, "-mods="+strings.Join(active, ","))
	}
	if len(passive) > 0 {
		args = append(args, "-passivemods="+strings.Join(passive, ","))
	}
	if s.Event != "" {
		args = append(args, "-ActiveEvent="+s.Event)
	}
	if hasBoosts(s) {
		args = append(args, "-UseDynamicConfig")
	}
	for _, f := range s.Flags {
		args = append(args, "-"+f)
	}
	return append(args, flags...)
}

var (
	wordRE     = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	timeRE     = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	platformOK = map[string]bool{"PC": true, "PS5": true, "XSX": true, "WINGDK": true, "ALL": true}
	actionOK   = map[string]bool{"restart": true, "update": true, "backup": true, "broadcast": true, "command": true, "start": true, "stop": true, "wipe": true}
)

// Validate checks a definition on its own and against the other servers.
func Validate(s *store.Server, others []*store.Server) error {
	s.Name = strings.TrimSpace(s.Name)
	s.SessionName = strings.TrimSpace(s.SessionName)
	switch {
	case s.Name == "":
		return errors.New("Give the server a name")
	case s.SessionName == "":
		return errors.New("The name shown in the server browser can't be empty")
	case !wordRE.MatchString(s.Map):
		return errors.New("The map must be a level name such as TheIsland_WP")
	case s.AdminPassword == "":
		return errors.New("The admin password can't be empty, because the manager uses it to control the server")
	case strings.ContainsAny(s.AdminPassword+s.JoinPassword, "?\" \t\r\n"):
		return errors.New("Passwords can't contain spaces, quotes or question marks")
	case strings.ContainsAny(s.SessionName+s.Name, "\r\n"):
		return errors.New("Names must fit on one line")
	case s.Branch != "" && !wordRE.MatchString(s.Branch):
		return errors.New("That is not a valid server version")
	case s.MaxPlayers < 1 || s.MaxPlayers > 255:
		return errors.New("Player slots must be between 1 and 255")
	case s.ClusterID != "" && !wordRE.MatchString(s.ClusterID):
		return errors.New("The cluster ID can only use letters, numbers, - and _")
	case s.AltSaveDir != "" && !wordRE.MatchString(s.AltSaveDir):
		return errors.New("The save folder can only use letters, numbers, - and _")
	case s.Event != "" && !wordRE.MatchString(s.Event):
		return errors.New("The event name can only use letters, numbers, - and _")
	case !filepath.IsAbs(s.InstallDir):
		return errors.New("The install folder must be a full path")
	case s.WarnMinutes < 0 || s.WarnMinutes > 120:
		return errors.New("The warning time must be between 0 and 120 minutes")
	case s.BackupKeep < 1:
		return errors.New("Keep at least one backup")
	case s.AutoUpdate != "off" && s.AutoUpdate != "empty" && s.AutoUpdate != "always":
		return errors.New("Unknown automatic update setting")
	}
	for _, p := range s.Platforms {
		if !platformOK[p] {
			return fmt.Errorf("Unknown platform %q", p)
		}
	}
	for _, f := range s.Flags {
		if !wordRE.MatchString(f) {
			return fmt.Errorf("Unknown launch flag %q", f)
		}
	}
	seen := map[int]bool{}
	for _, m := range s.Mods {
		if m.ID <= 0 {
			return errors.New("Mod IDs are positive numbers")
		}
		if seen[m.ID] {
			return fmt.Errorf("Mod %d is listed twice", m.ID)
		}
		seen[m.ID] = true
	}
	for i := range s.Schedules {
		c := &s.Schedules[i]
		if c.ID == "" {
			c.ID = store.NewID()
		}
		if !actionOK[c.Action] {
			return errors.New("Unknown scheduled task")
		}
		if c.EveryHours < 0 || c.EveryHours > 168 {
			return errors.New("Repeat every 1 to 168 hours")
		}
		if c.EveryHours == 0 && !timeRE.MatchString(c.Time) {
			return errors.New("Scheduled tasks need a time such as 04:00")
		}
		if (c.Action == "broadcast" || c.Action == "command") && strings.TrimSpace(c.Text) == "" {
			return errors.New("Scheduled messages and commands need some text")
		}
		if c.WarnMinutes < 0 || c.WarnMinutes > 120 {
			return errors.New("The warning time must be between 0 and 120 minutes")
		}
	}
	if err := validateExtras(s); err != nil {
		return err
	}
	used := map[int]string{s.Port: "this server's game port"}
	if s.Port < 1024 || s.Port > 65534 || s.RCONPort < 1024 || s.RCONPort > 65535 {
		return errors.New("Ports must be between 1024 and 65535")
	}
	if s.RCONPort == s.Port {
		return errors.New("The game port and RCON port must differ")
	}
	used[s.RCONPort] = "this server's RCON port"
	for _, o := range others {
		if o.ID == s.ID {
			continue
		}
		for _, p := range []int{o.Port, o.RCONPort} {
			if used[p] != "" {
				return fmt.Errorf("Port %d is already used by %s", p, o.Name)
			}
		}
		if samePath(o.InstallDir, s.InstallDir) {
			return fmt.Errorf("%s already uses that install folder", o.Name)
		}
	}
	return nil
}

func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if a == b {
		return true
	}
	x, e1 := os.Stat(a)
	y, e2 := os.Stat(b)
	return e1 == nil && e2 == nil && os.SameFile(x, y)
}

// configPath is the manager's own copy of an INI. The game rewrites its copy when it
// shuts down, so edits made there while it runs would be lost.
func (m *Manager) configPath(id, file string) string {
	return filepath.Join(m.Store.Dir, "config", id, ConfigFiles[file])
}

// render loads the manager's INI files and fills in the values the app controls.
func (m *Manager) render(s *store.Server) (gus, game *ini.File, err error) {
	if gus, err = ini.Load(m.configPath(s.ID, "gus")); err != nil {
		return
	}
	if game, err = ini.Load(m.configPath(s.ID, "game")); err != nil {
		return
	}
	for _, k := range managedKeys(s) {
		gus.Set(k.Section, k.Key, k.Value)
	}
	if hasBoosts(s) {
		gus.Set("ServerSettings", "CustomDynamicConfigUrl", `"`+m.BaseURL+"/dynamic/"+s.ID+`.ini"`)
	}
	if err = m.setAdminList(s.ID, gus); err != nil {
		return
	}
	if s.PlayerMap {
		gus.Set(mapSection, "WebsiteURL", `"http://127.0.0.1:`+strconv.Itoa(m.Store.Settings().MapPort)+`"`)
		gus.Set(mapSection, "ServerID", s.ID)
		gus.Set(mapSection, "ServerSecret", s.MapSecret)
	}
	for _, l := range spawnLines(s) {
		game.Add(gameMode, "ConfigAddNPCSpawnEntriesContainer", l)
	}
	return
}

func managedKeys(s *store.Server) []ini.Entry {
	const ss = "ServerSettings"
	return []ini.Entry{
		{Section: "SessionSettings", Key: "SessionName", Value: s.SessionName},
		{Section: ss, Key: "ServerAdminPassword", Value: s.AdminPassword},
		{Section: ss, Key: "ServerPassword", Value: s.JoinPassword},
		{Section: ss, Key: "RCONEnabled", Value: "True"},
		{Section: ss, Key: "RCONPort", Value: strconv.Itoa(s.RCONPort)},
		{Section: "/Script/Engine.GameSession", Key: "MaxPlayers", Value: strconv.Itoa(s.MaxPlayers)},
	}
}

// launchHash changes whenever a restart would change how the server runs.
func (m *Manager) launchHash(s *store.Server) string {
	gus, game, err := m.render(s)
	if err != nil {
		return ""
	}
	h := sha256.New()
	fmt.Fprintf(h, "%q\n%s\n%s", BuildArgs(s, m.Store.Settings().ClusterDir), gus, game)
	return hex.EncodeToString(h.Sum(nil)[:8])
}

func (m *Manager) applyConfig(s *store.Server) error {
	gus, game, err := m.render(s)
	if err != nil {
		return err
	}
	if err := gus.Save(filepath.Join(liveConfigDir(s), ConfigFiles["gus"])); err != nil {
		return err
	}
	return game.Save(filepath.Join(liveConfigDir(s), ConfigFiles["game"]))
}

// ImportConfig copies the game's INI files over the manager's.
func (m *Manager) ImportConfig(s *store.Server) error {
	for key, name := range ConfigFiles {
		f, err := ini.Load(filepath.Join(liveConfigDir(s), name))
		if err != nil {
			return err
		}
		if err := f.Save(m.configPath(s.ID, key)); err != nil {
			return err
		}
	}
	return nil
}
