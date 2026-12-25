package manager

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/ini"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

// rarities map to the weight an entry gets beside the area's own creatures, and the
// share of an area's population it may reach. Areas are small and there are many, so
// even low numbers add up across a map.
var rarities = map[string][2]string{
	"rare":   {"0.02", "0.01"},
	"normal": {"0.06", "0.04"},
	"common": {"0.15", "0.1"},
}

// spawnLines writes the creatures chosen for the current map as Game.ini entries.
func spawnLines(s *store.Server) []string {
	type area struct{ entries, limits []string }
	areas := map[string]*area{}
	for _, c := range s.Spawns {
		r, ok := rarities[c.Rarity]
		path := creaturePath(c.Creature)
		if c.Map != s.Map || !ok || path == "" {
			continue
		}
		for _, a := range c.Areas {
			if areas[a] == nil {
				areas[a] = &area{}
			}
			areas[a].entries = append(areas[a].entries, fmt.Sprintf(`(AnEntryName="Added_%s",EntryWeight=%s,NPCsToSpawnStrings=("%s"))`, c.Creature, r[0], path))
			areas[a].limits = append(areas[a].limits, fmt.Sprintf(`(NPCClassString="%s",MaxPercentageOfDesiredNumToAllow=%s)`, path, r[1]))
		}
	}
	names := make([]string, 0, len(areas))
	for n := range areas {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = fmt.Sprintf(`(NPCSpawnEntriesContainerClassString="%s",NPCSpawnEntries=(%s),NPCSpawnLimits=(%s))`,
			n, strings.Join(areas[n].entries, ","), strings.Join(areas[n].limits, ","))
	}
	return out
}

// boostable are the rates the game can change without a restart, and where each lives.
var boostable = map[string]struct{ file, section string }{
	"XPMultiplier":                {"gus", "ServerSettings"},
	"HarvestAmountMultiplier":     {"gus", "ServerSettings"},
	"TamingSpeedMultiplier":       {"gus", "ServerSettings"},
	"BabyMatureSpeedMultiplier":   {"game", gameMode},
	"EggHatchSpeedMultiplier":     {"game", gameMode},
	"BabyImprintAmountMultiplier": {"game", gameMode},
	"CropGrowthSpeedMultiplier":   {"game", gameMode},
}

const gameMode = "/script/shootergame.shootergamemode"

func validateExtras(s *store.Server) error {
	for _, c := range s.Spawns {
		if _, ok := rarities[c.Rarity]; !ok || !wordRE.MatchString(c.Creature) || !wordRE.MatchString(c.Map) || len(c.Areas) == 0 {
			return errors.New("Each added creature needs a rarity and at least one area")
		}
		for _, a := range c.Areas {
			if !wordRE.MatchString(a) {
				return errors.New("Unknown spawn area")
			}
		}
	}
	for i := range s.Boosts {
		b := &s.Boosts[i]
		if b.ID == "" {
			b.ID = store.NewID()
		}
		if !timeRE.MatchString(b.StartTime) || !timeRE.MatchString(b.EndTime) || b.StartDay < 0 || b.StartDay > 6 || b.EndDay < 0 || b.EndDay > 6 {
			return errors.New("Boosted rates need a start and an end")
		}
		if b.StartDay == b.EndDay && b.StartTime == b.EndTime {
			return errors.New("Boosted rates can't start and end at the same moment")
		}
		if len(b.Rates) == 0 {
			return errors.New("Choose at least one rate to boost")
		}
		for k, v := range b.Rates {
			if _, ok := boostable[k]; !ok || v <= 0 || v > 1000 {
				return errors.New("Boosts must be above 0 and at most 1000 times the normal rate")
			}
		}
	}
	return nil
}

func hasBoosts(s *store.Server) bool {
	for _, b := range s.Boosts {
		if b.Enabled {
			return true
		}
	}
	return false
}

// boostActive reports whether t is inside the weekly window, which may wrap past Saturday.
func boostActive(b store.Boost, t time.Time) bool {
	if !b.Enabled {
		return false
	}
	at := func(day int, hhmm string) int {
		h, _ := strconv.Atoi(hhmm[:2])
		m, _ := strconv.Atoi(hhmm[3:])
		return day*1440 + h*60 + m
	}
	start, end := at(b.StartDay, b.StartTime), at(b.EndDay, b.EndTime)
	now := int(t.Weekday())*1440 + t.Hour()*60 + t.Minute()
	if start < end {
		return now >= start && now < end
	}
	return now >= start || now < end
}

// DynamicConfig is the file a running game polls for rate changes. The game keeps the
// last value of a line that disappears, so every rate a boost touches is always listed.
func (m *Manager) DynamicConfig(id string, t time.Time) (string, bool) {
	s := m.Store.Server(id)
	if s == nil || !hasBoosts(s) {
		return "", false
	}
	files := map[string]*ini.File{}
	for k := range ConfigFiles {
		f, err := m.INI(id, k)
		if err != nil {
			return "", false
		}
		files[k] = f
	}
	rates := map[string]float64{}
	for _, b := range s.Boosts {
		if !b.Enabled {
			continue
		}
		for k, v := range b.Rates {
			if _, ok := rates[k]; !ok {
				rates[k] = 1
			}
			if boostActive(b, t) {
				rates[k] = max(rates[k], v)
			}
		}
	}
	keys := make([]string, 0, len(rates))
	for k := range rates {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out strings.Builder
	for _, k := range keys {
		base := 1.0
		if v, ok := files[boostable[k].file].Get(boostable[k].section, k); ok {
			if n, err := strconv.ParseFloat(v, 64); err == nil {
				base = n
			}
		}
		out.WriteString(k + "=" + strconv.FormatFloat(base*rates[k], 'f', -1, 64) + "\n")
	}
	return out.String(), true
}

// applyBoosts tells running servers to reread their rates when a window opens or closes.
func (m *Manager) applyBoosts(now time.Time) {
	for _, s := range m.Store.Servers() {
		i, _, err := m.get(s.ID)
		if err != nil || i.getStatus() != Running {
			continue
		}
		text, ok := m.DynamicConfig(s.ID, now)
		i.mu.Lock()
		first, changed := i.rates == "", i.rates != text
		i.mu.Unlock()
		if !ok || !changed {
			continue
		}
		if _, err := i.exec(s, "ForceUpdateDynamicConfig"); err != nil {
			i.say("manager", "Could not update the boosted rates: "+err.Error())
			continue // tried again next minute
		}
		i.mu.Lock()
		i.rates = text
		i.mu.Unlock()
		on := false
		for _, b := range s.Boosts {
			on = on || boostActive(b, now)
		}
		switch {
		case on:
			i.say("manager", "Boosted rates are on")
			i.exec(s, "ServerChat Boosted rates are on!")
		case !first:
			i.say("manager", "Boosted rates have ended")
			i.exec(s, "ServerChat Boosted rates have ended")
		}
	}
}
