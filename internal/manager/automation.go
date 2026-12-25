package manager

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/steam"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

// due reports whether a task should run in the minute that starts at t.
func due(c store.Schedule, t time.Time) bool {
	if !c.Enabled || len(c.Days) > 0 && !slices.Contains(c.Days, int(t.Weekday())) {
		return false
	}
	if c.EveryHours > 0 {
		// Counted from local midnight, so the times are the same every day for 1-24 hours.
		if t.Minute() != 0 {
			return false
		}
		if c.EveryHours <= 24 {
			return t.Hour()%c.EveryHours == 0
		}
		_, off := t.Zone()
		return ((t.Unix()+int64(off))/3600)%int64(c.EveryHours) == 0
	}
	return t.Format("15:04") == c.Time
}

func (m *Manager) scheduleLoop() {
	last := time.Now().Truncate(time.Minute)
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-m.ctx.Done():
			return
		case <-t.C:
		}
		now := time.Now().Truncate(time.Minute)
		if !now.After(last) {
			continue
		}
		last = now
		m.applyBoosts(now)
		for _, s := range m.Store.Servers() {
			for _, c := range s.Schedules {
				if due(c, now) {
					m.runSchedule(s.ID, c)
				}
			}
		}
	}
}

func (m *Manager) runSchedule(id string, c store.Schedule) {
	i, _, err := m.get(id)
	if err != nil {
		return
	}
	st := i.getStatus()
	switch c.Action {
	case "restart":
		err = m.Restart(id, c.WarnMinutes, false)
	case "update":
		if st == Running || st == Starting {
			err = m.Restart(id, c.WarnMinutes, true)
		} else {
			err = m.Install(id, false)
		}
	case "stop":
		err = m.Stop(id, c.WarnMinutes)
	case "start":
		err = m.Start(id)
	case "backup":
		if st == Running { // nothing changes while it is stopped
			err = m.Backup(id, "scheduled")
		}
	case "broadcast":
		_, err = m.Command(id, "ServerChat "+c.Text)
	case "wipe":
		if st == Running {
			err = m.Console(id, "DestroyWildDinos")
		}
	case "command":
		err = m.Console(id, c.Text)
	}
	if err != nil {
		i.say("manager", "Scheduled "+c.Action+" skipped: "+err.Error())
	}
}

// updateLoop looks for new game builds and mod releases.
func (m *Manager) updateLoop() {
	wait := time.Minute
	for {
		select {
		case <-m.ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = 20 * time.Minute
		m.CheckUpdates(m.ctx)
	}
}

func (m *Manager) CheckUpdates(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	installed := false
	for _, s := range m.Store.Servers() {
		installed = installed || Installed(s.InstallDir)
	}
	if !installed {
		return nil
	}
	branches, err := steam.CMD{Dir: m.Store.Settings().SteamCMDDir, Log: func(string) {}}.Branches(ctx)
	if err == nil {
		m.hostMu.Lock()
		m.branches = branches
		m.hostMu.Unlock()
		m.hub.send(Event{"host", "", m.Host()})
	}
	if merr := m.checkMods(ctx); err == nil {
		err = merr
	}
	for _, s := range m.Store.Servers() {
		build := ""
		for _, b := range branches {
			if b.Name == branchOf(s) {
				build = b.Build
			}
		}
		m.autoUpdate(s, build)
	}
	return err
}

// checkMods marks mods released after their server started. The game fetches the
// newest version of every mod when it starts, so a restart is all it takes.
func (m *Manager) checkMods(ctx context.Context) error {
	cf := m.CurseForge()
	if cf.Key == "" {
		return nil
	}
	for _, s := range m.Store.Servers() {
		i, _, err := m.get(s.ID)
		if err != nil || i.getStatus() != Running {
			continue
		}
		var ids []int
		for _, mod := range s.Mods {
			if mod.Enabled {
				ids = append(ids, mod.ID)
			}
		}
		if s.PlayerMap {
			ids = append(ids, mapMod)
		}
		found, err := cf.Lookup(ctx, ids)
		if err != nil {
			return err
		}
		dueMods := []int{}
		for _, mod := range found {
			if t, err := time.Parse(time.RFC3339, mod.Updated); err == nil && t.After(s.StartedAt) {
				dueMods = append(dueMods, mod.ID)
			}
		}
		i.mu.Lock()
		i.modsDue = dueMods
		i.mu.Unlock()
		m.Push(s.ID)
	}
	return nil
}

func (m *Manager) autoUpdate(s *store.Server, build string) {
	if s.AutoUpdate == "off" || !Installed(s.InstallDir) {
		return
	}
	i, _, err := m.get(s.ID)
	if err != nil {
		return
	}
	have := steam.InstalledBuild(s.InstallDir)
	game := build != "" && have != "" && (have != build || switchDue(s))
	i.mu.Lock()
	mods, players, st := len(i.modsDue) > 0, len(i.players), i.status
	i.mu.Unlock()
	switch {
	case st == Running && (game || mods) && (s.AutoUpdate == "always" || players == 0):
		err = m.Restart(s.ID, s.WarnMinutes, game)
	case st == Stopped && game:
		err = m.Install(s.ID, false)
	}
	if err != nil {
		i.say("manager", "Automatic update skipped: "+err.Error())
	}
}

func (i *instance) notify(title string, color int, text string) {
	s := i.m.Store.Server(i.id)
	if s == nil {
		return
	}
	go func() {
		if err := i.m.Discord(s.Name+" "+title, text, color); err != nil {
			i.say("manager", "Discord message failed: "+err.Error())
		}
	}()
}

// Discord posts to the webhook, if one is set.
func (m *Manager) Discord(title, text string, color int) error {
	url := m.Store.Settings().DiscordURL
	if url == "" {
		return nil
	}
	b, _ := json.Marshal(map[string]any{
		"allowed_mentions": map[string]any{"parse": []string{}}, // player names must not ping anyone
		"embeds":           []any{map[string]any{"title": title, "description": text, "color": color, "timestamp": time.Now().UTC().Format(time.RFC3339)}},
	})
	c := http.Client{Timeout: 10 * time.Second}
	res, err := c.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		return errors.New("could not reach Discord") // the error text would contain the secret URL
	}
	res.Body.Close()
	if res.StatusCode >= 300 {
		return errors.New("Discord replied " + res.Status)
	}
	return nil
}
