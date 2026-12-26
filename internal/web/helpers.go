package web

import (
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/ShepFX/sheps-asa-manager/internal/manager"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

// What a helper can be allowed to do.
const (
	canPower   = "power"   // start, stop and restart
	canPlayers = "players" // message and kick
	canBan     = "ban"     // ban, whitelist and always let in
	canWorld   = "world"   // save, time of day and wild creatures
)

var allRights = []string{canPower, canPlayers, canBan, canWorld}

// user is whoever is asking. The owner has no helper record.
type user struct {
	Owner   bool     `json:"owner"`
	Name    string   `json:"name"`
	Can     []string `json:"can"`
	servers []string
}

func (u *user) may(right string) bool { return u.Owner || slices.Contains(u.Can, right) }

func (u *user) sees(server string) bool {
	return u.Owner || len(u.servers) == 0 || slices.Contains(u.servers, server)
}

// guarded serves a helper only when they have one of the rights and may see the server.
func (a *api) guarded(h func(u *user, r *http.Request, w http.ResponseWriter) (any, error), rights ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := a.auth.who(r)
		if u == nil {
			fail(w, http.StatusUnauthorized, errors.New("Sign in first"))
			return
		}
		if id := r.PathValue("id"); id != "" && !u.sees(id) || len(rights) > 0 && !slices.ContainsFunc(rights, u.may) {
			fail(w, http.StatusForbidden, errors.New("You aren't allowed to do that. Ask the owner."))
			return
		}
		a.open(func(w http.ResponseWriter, r *http.Request) (any, error) { return h(u, r, w) })(w, r)
	}
}

// Commands a helper may send. The patterns are strict because the game accepts several
// commands on one line, joined by a bar.
var helperCommands = []struct {
	right string
	re    *regexp.Regexp
}{
	{canPlayers, regexp.MustCompile(`^(ServerChat|Broadcast) [^|]+$`)},
	{canPlayers, regexp.MustCompile(`^ServerChatTo "[A-Za-z0-9]{1,64}" [^|]+$`)},
	{canPlayers, regexp.MustCompile(`^KickPlayer [A-Za-z0-9]{1,64}$`)},
	{canWorld, regexp.MustCompile(`^(SaveWorld|DestroyWildDinos)$`)},
	{canWorld, regexp.MustCompile(`^SetTimeOfDay \d\d:\d\d$`)},
}

func (u *user) mayRun(cmd string) bool {
	if u.Owner {
		return true
	}
	for _, c := range helperCommands {
		if u.may(c.right) && c.re.MatchString(cmd) {
			return true
		}
	}
	return false
}

// note writes down what a helper did, so the owner can look back.
func (a *api) note(u *user, server, what string) {
	if !u.Owner {
		a.m.Say(server, "Helper "+u.Name+": "+what)
	}
}

// view is a server as this user may see it. Helpers get no passwords, folders or setup.
func (u *user) view(v *manager.View) *manager.View {
	if u.Owner || v == nil {
		return v
	}
	s := v.Server
	c := *v
	c.Server = &store.Server{ID: s.ID, Name: s.Name, Map: s.Map, Picture: s.Picture, SessionName: s.SessionName, Port: s.Port,
		MaxPlayers: s.MaxPlayers, WarnMinutes: s.WarnMinutes, Branch: s.Branch, StartedAt: s.StartedAt}
	c.ModsDue = []int{}
	if c.Error != "" {
		c.Error = "Something went wrong. The owner can see the details."
	}
	if c.Operation != nil {
		o := *c.Operation
		o.Detail = ""
		c.Operation = &o
	}
	return &c
}

// event is what this user may see of an event, or nil.
func (u *user) event(e manager.Event) *manager.Event {
	if u.Owner {
		return &e
	}
	switch e.Type {
	case "host":
		return &e
	case "removed":
		if u.sees(e.Server) {
			return &e
		}
	case "server":
		if v, ok := e.Data.(*manager.View); ok && u.sees(e.Server) {
			e.Data = u.view(v)
			return &e
		}
	}
	return nil
}

func (u *user) views(all []*manager.View) []*manager.View {
	out := []*manager.View{}
	for _, v := range all {
		if u.sees(v.ID) {
			out = append(out, u.view(v))
		}
	}
	return out
}

func (a *api) getHelpers(http.ResponseWriter, *http.Request) (any, error) {
	list := a.m.Store.Settings().Helpers
	for i := range list {
		list[i].Hash = ""
	}
	return list, nil
}

func (a *api) putHelper(w http.ResponseWriter, r *http.Request) (any, error) {
	var b struct {
		store.Helper
		Password string `json:"password"`
	}
	if err := body(w, r, &b); err != nil {
		return nil, err
	}
	n := b.Helper
	n.Name, n.Hash = strings.TrimSpace(n.Name), ""
	if n.Name == "" || utf8.RuneCountInString(n.Name) > 40 || strings.ContainsAny(n.Name, "\r\n") {
		return nil, errors.New("Give the helper a name of up to 40 characters")
	}
	for _, c := range n.Can {
		if !slices.Contains(allRights, c) {
			return nil, errors.New("no such permission")
		}
	}
	if b.Password != "" {
		h, err := hashPassword(b.Password)
		if err != nil {
			return nil, err
		}
		n.Hash = h
	}
	var problem error
	err := a.m.Store.UpdateSettings(func(s *store.Settings) {
		if s.PasswordHash == "" {
			problem = errors.New("Set a password for yourself first, or anyone on this machine is the owner")
			return
		}
		at := -1
		for i, h := range s.Helpers {
			if h.ID == n.ID {
				at = i
			} else if strings.EqualFold(h.Name, n.Name) {
				problem = errors.New("Another helper already has that name")
				return
			}
		}
		if at < 0 {
			if n.ID != "" {
				problem = errors.New("no such helper")
			} else if n.Hash == "" {
				problem = errors.New("Choose a password for the helper")
			} else {
				n.ID = store.NewID()
				s.Helpers = append(s.Helpers, n)
			}
			return
		}
		if n.Hash == "" {
			n.Hash = s.Helpers[at].Hash
		}
		s.Helpers[at] = n
	})
	if problem != nil {
		return nil, problem
	}
	return nil, err
}

func (a *api) deleteHelper(_ http.ResponseWriter, r *http.Request) (any, error) {
	return nil, a.m.Store.UpdateSettings(func(s *store.Settings) {
		s.Helpers = slices.DeleteFunc(s.Helpers, func(h store.Helper) bool { return h.ID == r.PathValue("helper") })
	})
}

// checkHelper finds the helper with this name and password. An unknown name takes as long
// as a wrong password, so names can't be guessed.
func (a *auth) checkHelper(name, password string) *store.Helper {
	s := a.st.Settings()
	hash := s.PasswordHash
	var found *store.Helper
	for i, h := range s.Helpers {
		if strings.EqualFold(h.Name, strings.TrimSpace(name)) {
			found, hash = &s.Helpers[i], h.Hash
		}
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return nil
	}
	return found
}

// helperKey is what a helper's session is signed with. It holds the password hash, so a
// new password ends their old sessions.
func helperKey(h *store.Helper, expiry string) string {
	return "helper:" + h.ID + ":" + h.Hash + ":" + expiry
}

func (a *api) command(u *user, r *http.Request, w http.ResponseWriter) (any, error) {
	var b struct{ Command string }
	if err := body(w, r, &b); err != nil {
		return nil, err
	}
	b.Command = strings.TrimSpace(b.Command)
	if b.Command == "" || strings.ContainsAny(b.Command, "\r\n") {
		return nil, errors.New("Type one command")
	}
	if !u.mayRun(b.Command) {
		return nil, errors.New("You aren't allowed to do that. Ask the owner.")
	}
	id := r.PathValue("id")
	a.note(u, id, b.Command)
	return nil, a.m.Console(id, b.Command)
}

func (a *api) setAccess(u *user, r *http.Request, w http.ResponseWriter) (any, error) {
	var b struct {
		Player string
		On     bool
	}
	if err := body(w, r, &b); err != nil {
		return nil, err
	}
	id, list := r.PathValue("id"), r.PathValue("list")
	if !u.Owner && list != "allowed" && list != "priority" {
		return nil, errors.New("Only the owner can choose admins")
	}
	if err := a.m.SetAccess(id, list, b.Player, b.On); err != nil {
		return nil, err
	}
	a.note(u, id, "changed "+map[string]string{"allowed": "the whitelist", "priority": "who is always let in"}[list]+" for "+b.Player)
	return nil, nil
}

func (a *api) ban(u *user, r *http.Request, w http.ResponseWriter) (any, error) {
	var b struct{ On bool }
	if err := body(w, r, &b); err != nil {
		return nil, err
	}
	id, player := r.PathValue("id"), r.PathValue("player")
	if err := a.m.Ban(id, player, b.On); err != nil {
		return nil, err
	}
	what := "banned "
	if !b.On {
		what = "unbanned "
	}
	a.note(u, id, what+player)
	return nil, nil
}

func (a *api) power(u *user, r *http.Request, w http.ResponseWriter) (any, error) {
	act := r.PathValue("action")
	if !u.Owner {
		switch act {
		case "start", "stop", "restart", "cancel":
			// Only the owner may call off an install, a restore or the like.
			if v := a.m.View(r.PathValue("id")); act == "cancel" && (v == nil || v.Operation == nil || v.Operation.Name != "Stopping" && v.Operation.Name != "Restarting" && v.Operation.Name != "Updating and restarting") {
				return nil, errors.New("You can only cancel a stop or a restart")
			}
		default:
			return nil, errors.New("You aren't allowed to do that. Ask the owner.")
		}
		what := act
		if warn, _ := strconv.Atoi(r.URL.Query().Get("warn")); warn > 0 {
			what += " with " + strconv.Itoa(warn) + " minutes of warning"
		}
		a.note(u, r.PathValue("id"), what)
	}
	return a.action(w, r)
}
