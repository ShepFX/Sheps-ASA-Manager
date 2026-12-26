package manager

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ShepFX/sheps-asa-manager/internal/ini"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

// Lists of player IDs, one per line. The game reads the join lists when it starts, and
// fetches the admins from the manager while it runs.
var accessFiles = map[string]func(*store.Server) string{
	"admins":   func(s *store.Server) string { return filepath.Join(savedDir(s), "AllowedCheaterAccountIDs.txt") },
	"allowed":  func(s *store.Server) string { return filepath.Join(binDir(s), "PlayersExclusiveJoinList.txt") },
	"priority": func(s *store.Server) string { return filepath.Join(binDir(s), "PlayersJoinNoCheckList.txt") },
}

var playerIDRE = regexp.MustCompile(`^[A-Za-z0-9]{1,64}$`)

// AccessLists returns every list by name.
func (m *Manager) AccessLists(id string) (map[string][]string, error) {
	s := m.Store.Server(id)
	if s == nil {
		return nil, errors.New("no such server")
	}
	out := map[string][]string{}
	for name, path := range accessFiles {
		b, err := os.ReadFile(path(s))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		out[name] = []string{}
		for _, l := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				out[name] = append(out[name], l)
			}
		}
	}
	return out, nil
}

// SetAccess adds a player to a list or takes them off. Other lines stay as they are.
func (m *Manager) SetAccess(id, list, player string, on bool) error {
	if accessFiles[list] == nil {
		return errors.New("no such list")
	}
	if on && !playerIDRE.MatchString(player) {
		return errors.New("A player ID is made of letters and numbers only")
	}
	err := m.editAccess(id, list, func(lines []string) []string {
		lines = slices.DeleteFunc(lines, func(l string) bool { return strings.EqualFold(l, player) })
		if on {
			lines = append(lines, player)
		}
		return lines
	})
	if err != nil {
		return err
	}
	if i, _, err := m.get(id); err == nil {
		what := map[string]string{"admins": "the admins", "allowed": "the whitelist", "priority": "the always let in list"}[list]
		verb := "added to "
		if !on {
			verb = "removed from "
		}
		i.emit("admin", "", i.nameOf(player)+" was "+verb+what)
	}
	return nil
}

// addAccess puts players on a list and keeps those already there.
func (m *Manager) addAccess(id, list string, players []string) error {
	return m.editAccess(id, list, func(lines []string) []string {
		for _, p := range players {
			if !slices.ContainsFunc(lines, func(l string) bool { return strings.EqualFold(l, p) }) {
				lines = append(lines, p)
			}
		}
		return lines
	})
}

func (m *Manager) editAccess(id, list string, change func([]string) []string) error {
	m.accessMu.Lock()
	defer m.accessMu.Unlock()
	all, err := m.AccessLists(id)
	if err != nil {
		return err
	}
	lines := change(all[list])
	p := accessFiles[list](m.Store.Server(id))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	text := ""
	if len(lines) > 0 {
		text = strings.Join(lines, "\n") + "\n"
	}
	if err := os.WriteFile(p+".tmp", []byte(text), 0o644); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

// adminPath is where the game fetches a server's admins. It doesn't read them from the file.
const adminPath = "/admins/"

// AdminList is the list of admins in the form the game fetches it.
func (m *Manager) AdminList(id string) (string, error) {
	lists, err := m.AccessLists(id)
	if err != nil {
		return "", err
	}
	out := ""
	for _, p := range lists["admins"] {
		if playerIDRE.MatchString(p) {
			out += p + "\r\n"
		}
	}
	return out, nil
}

// setAdminList points the game at the manager's list. An address of someone's own stays
// for as long as no admins are chosen in the manager.
func (m *Manager) setAdminList(id string, gus *ini.File) error {
	list, err := m.AdminList(id)
	if err != nil {
		return err
	}
	own, _ := gus.Get("ServerSettings", "AdminListURL")
	if own = strings.Trim(own, `" `); list != "" || own == "" || strings.Contains(own, adminPath) {
		gus.Set("ServerSettings", "AdminListURL", `"`+m.BaseURL+adminPath+id+`.txt"`)
	}
	return nil
}
