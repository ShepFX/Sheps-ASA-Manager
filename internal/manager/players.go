package manager

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/rcon"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

const (
	sameVisit    = 2 * time.Minute // a shorter gap, such as a reconnect, doesn't start a new visit
	keepVisits   = 20
	historyEvery = time.Minute
)

type Visit struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Played is what the manager remembers about someone who joined.
type Played struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	First   time.Time `json:"first,omitzero"`
	Last    time.Time `json:"last,omitzero"`
	Seconds int64     `json:"seconds"`
	Count   int       `json:"count"`
	Visits  []Visit   `json:"visits"` // the newest ones, oldest first
	Banned  bool      `json:"banned"`
	Pending bool      `json:"pending"` // the ban, or its end, still has to be sent to the game
}

// history is one server's list of players, kept in a file of its own.
type history struct {
	mu    sync.Mutex
	path  string
	list  map[string]*Played
	saved time.Time
}

func (m *Manager) historyPath(id string) string {
	return filepath.Join(m.Store.Dir, "players", id+".json")
}

func openHistory(path string) (*history, error) {
	h := &history{path: path, list: map[string]*Played{}}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return h, nil
	}
	if err != nil {
		return h, err
	}
	var all []*Played
	if err := json.Unmarshal(b, &all); err != nil {
		os.Rename(path, path+".unreadable") // keep it rather than write over it
		return h, errors.New("The player history could not be read, so a new one was started")
	}
	for _, p := range all {
		h.list[strings.ToLower(p.ID)] = p
	}
	return h, nil
}

// save expects the lock to be held.
func (h *history) save() error {
	h.saved = time.Now()
	if err := os.MkdirAll(filepath.Dir(h.path), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(h.sorted())
	if err != nil {
		return err
	}
	if err := os.WriteFile(h.path+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(h.path+".tmp", h.path)
}

func (h *history) sorted() []Played {
	out := make([]Played, 0, len(h.list))
	for _, p := range h.list {
		c := *p
		c.Visits = append([]Visit{}, p.Visits...)
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b Played) int {
		if n := b.Last.Compare(a.Last); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out
}

func (h *history) get(id string) *Played {
	p := h.list[strings.ToLower(id)]
	if p == nil {
		p = &Played{ID: id}
		h.list[strings.ToLower(id)] = p
	}
	return p
}

// seen records who is online now. It returns those who are banned but got in anyway.
func (h *history) seen(online []rcon.Player, now time.Time) ([]Played, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var banned []Played
	arrived := false
	for _, o := range online {
		p := h.get(o.ID)
		p.Name = o.Name
		if n := len(p.Visits); n > 0 && now.Sub(p.Visits[n-1].End) < sameVisit {
			v := &p.Visits[n-1]
			p.Seconds += max(0, int64(now.Sub(v.End).Round(time.Second)/time.Second))
			v.End = now
		} else {
			arrived = true
			if p.Count == 0 {
				p.First = now
			}
			p.Count++
			p.Visits = append(p.Visits, Visit{now, now})
			if len(p.Visits) > keepVisits {
				p.Visits = p.Visits[len(p.Visits)-keepVisits:]
			}
		}
		p.Last = now
		if p.Banned {
			banned = append(banned, *p)
		}
	}
	if len(online) > 0 && (arrived || time.Since(h.saved) > historyEvery) {
		return banned, h.save()
	}
	return banned, nil
}

func (h *history) setBan(id string, on, pending bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !on && !pending && h.list[strings.ToLower(id)] == nil {
		return nil
	}
	p := h.get(id)
	p.Banned, p.Pending = on, pending
	return h.save()
}

func (h *history) name(id string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if p := h.list[strings.ToLower(id)]; p != nil {
		return p.Name
	}
	return ""
}

func (h *history) all() []Played {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.sorted()
}

// Players lists everyone the manager has seen on a server, latest first.
func (m *Manager) Players(id string) ([]Played, error) {
	i, _, err := m.get(id)
	if err != nil {
		return nil, err
	}
	return i.played.all(), nil
}

// Forget removes what is remembered about a player. A ban has to be lifted first.
func (m *Manager) Forget(id, player string) error {
	i, _, err := m.get(id)
	if err != nil {
		return err
	}
	h := i.played
	h.mu.Lock()
	defer h.mu.Unlock()
	p := h.list[strings.ToLower(player)]
	if p == nil {
		return errors.New("no such player")
	}
	if p.Banned || p.Pending {
		return errors.New("Unban this player first, or the ban would be forgotten too")
	}
	delete(h.list, strings.ToLower(player))
	return h.save()
}

// Ban bans or unbans a player who may be offline. While the server is down it waits
// for the next start.
func (m *Manager) Ban(id, player string, on bool) error {
	if !playerIDRE.MatchString(player) {
		return errors.New("A player ID is made of letters and numbers only")
	}
	i, _, err := m.get(id)
	if err != nil {
		return err
	}
	if i.getStatus() == Running {
		return m.Console(id, banCommand(player, on))
	}
	if err := i.played.setBan(player, on, true); err != nil {
		return err
	}
	verb := " will be banned"
	if !on {
		verb = " will be unbanned"
	}
	i.say("manager", i.nameOf(player)+verb+" when the server starts")
	return nil
}

func banCommand(player string, on bool) string {
	if on {
		return "BanPlayer " + player
	}
	return "UnbanPlayer " + player
}

// sendPending passes on bans that were made while the server was down.
func (i *instance) sendPending() {
	for _, p := range i.played.all() {
		if p.Pending {
			if err := i.m.Console(i.id, banCommand(p.ID, p.Banned)); err != nil {
				i.say("manager", "Could not send a ban to the game: "+err.Error())
			}
		}
	}
}

// remember updates the history and removes banned players. The game may not accept a ban
// for someone it doesn't know yet, so it is sent again when they turn up.
func (i *instance) remember(s *store.Server, online []rcon.Player) {
	banned, err := i.played.seen(online, time.Now())
	if err != nil {
		i.say("manager", "Could not save the player history: "+err.Error())
	}
	for _, p := range banned {
		i.say("manager", p.Name+" is banned but was online, so the ban was sent again")
		i.exec(s, banCommand(p.ID, true))
	}
}
