package manager

import (
	"errors"
	"fmt"
	"slices"

	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

// CopySetup gives other servers parts of this server's setup. Names, passwords and ports
// are never copied.
func (m *Manager) CopySetup(from string, to, parts []string) error {
	src := m.Store.Server(from)
	if src == nil {
		return errors.New("no such server")
	}
	if len(to) == 0 || len(parts) == 0 {
		return errors.New("Choose what to copy and at least one server")
	}
	for _, p := range parts {
		if !slices.Contains([]string{"rules", "mods", "creatures", "schedule", "access"}, p) {
			return fmt.Errorf("%q can't be copied", p)
		}
	}
	for _, id := range to {
		if id == from || m.Store.Server(id) == nil {
			return errors.New("Choose other servers to copy to")
		}
	}
	has := func(p string) bool { return slices.Contains(parts, p) }
	access := map[string][]string{}
	if has("access") {
		var err error
		if access, err = m.AccessLists(from); err != nil {
			return err
		}
	}
	for _, id := range to {
		if has("rules") {
			for file := range ConfigFiles {
				f, err := m.INI(from, file)
				if err != nil {
					return err
				}
				if err := m.SaveINI(id, file, f); err != nil {
					return err
				}
			}
		}
		if has("mods") || has("creatures") || has("schedule") {
			c := m.Store.Server(from) // a fresh copy, so servers never share lists
			err := m.Update(id, func(s *store.Server) error {
				if has("mods") {
					s.Mods = c.Mods
				}
				if has("creatures") {
					s.Spawns = c.Spawns
				}
				if has("schedule") {
					s.Schedules, s.Boosts = c.Schedules, c.Boosts
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		for list, players := range access {
			if err := m.addAccess(id, list, players); err != nil {
				return err
			}
		}
		if i, _, err := m.get(id); err == nil {
			i.say("manager", "Setup copied from "+src.Name)
		}
	}
	return nil
}
