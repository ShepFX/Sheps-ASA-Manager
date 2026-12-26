// Package web serves the browser interface and its API.
package web

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/curseforge"
	"github.com/ShepFX/sheps-asa-manager/internal/ini"
	"github.com/ShepFX/sheps-asa-manager/internal/manager"
	"github.com/ShepFX/sheps-asa-manager/internal/proton"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

type api struct {
	m       *manager.Manager
	auth    *auth
	version string
}

type handler func(w http.ResponseWriter, r *http.Request) (any, error)

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, err error) {
	reply(w, code, map[string]string{"error": err.Error()})
}

func body(w http.ResponseWriter, r *http.Request, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20))
	if err := d.Decode(v); err != nil {
		return errors.New("The request could not be read: " + err.Error())
	}
	return nil
}

func (a *api) open(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := h(w, r)
		if err != nil {
			fail(w, http.StatusBadRequest, err)
			return
		}
		if v == nil {
			v = map[string]bool{"ok": true}
		}
		reply(w, http.StatusOK, v)
	}
}

// guard lets only the owner through.
func (a *api) guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := a.auth.who(r)
		if u == nil {
			fail(w, http.StatusUnauthorized, errors.New("Sign in first"))
			return
		}
		if !u.Owner {
			fail(w, http.StatusForbidden, errors.New("Only the owner can do that"))
			return
		}
		h(w, r)
	}
}

// Handler builds the whole site. setupCode lets a remote browser choose the first password.
func Handler(m *manager.Manager, ui fs.FS, version, setupCode string) http.Handler {
	a := &api{m: m, version: version, auth: &auth{st: m.Store, setupCode: setupCode, fails: map[string][]time.Time{}}}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/session", a.open(func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return map[string]any{"state": a.auth.state(r), "helpers": len(m.Store.Settings().Helpers) > 0}, nil
	}))
	mux.HandleFunc("POST /api/login", a.open(a.login))
	mux.HandleFunc("POST /api/setup", a.open(a.setup))

	on := func(pattern string, h handler) { mux.HandleFunc(pattern, a.guard(a.open(h))) }
	help := func(pattern string, h func(*user, *http.Request, http.ResponseWriter) (any, error), rights ...string) {
		mux.HandleFunc(pattern, a.guarded(h, rights...))
	}
	help("POST /api/logout", func(_ *user, _ *http.Request, w http.ResponseWriter) (any, error) {
		http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1})
		return nil, nil
	})
	on("POST /api/password", a.password)
	mux.HandleFunc("GET /api/events", a.events)
	on("GET /api/helpers", a.getHelpers)
	on("POST /api/helpers", a.putHelper)
	on("DELETE /api/helpers/{helper}", a.deleteHelper)
	on("GET /api/settings", a.getSettings)
	on("PUT /api/settings", a.putSettings)
	on("POST /api/webhooks/test", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var hook store.Webhook
		if err := body(w, r, &hook); err != nil {
			return nil, err
		}
		if err := manager.CheckWebhook(&hook); err != nil {
			return nil, err
		}
		return nil, m.TestWebhook(r.Context(), hook)
	})
	on("POST /api/updates", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return nil, m.CheckUpdates(r.Context())
	})

	on("GET /api/new", func(http.ResponseWriter, *http.Request) (any, error) { return m.Defaults(), nil })
	on("POST /api/inspect", a.inspect)
	on("POST /api/servers", a.create)
	on("PUT /api/servers/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, m.Update(r.PathValue("id"), func(s *store.Server) error { return patch(w, r, s) })
	})
	on("DELETE /api/servers/{id}", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return nil, m.Remove(r.PathValue("id"), r.URL.Query().Get("files") == "true")
	})
	mux.HandleFunc("GET /api/servers/{id}/picture", a.serverPicture)
	on("PUT /api/servers/{id}/picture", a.setPicture)
	on("DELETE /api/servers/{id}/picture", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return nil, m.SetPicture(r.PathValue("id"), nil)
	})
	help("POST /api/servers/{id}/do/{action}", a.power, canPower)
	on("GET /api/servers/{id}/log", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return m.Log(r.PathValue("id")), nil
	})
	on("GET /api/servers/{id}/command", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		s := m.Store.Server(r.PathValue("id"))
		if s == nil {
			return nil, errors.New("no such server")
		}
		return manager.BuildArgs(s, m.Store.Settings().ClusterDir), nil
	})
	help("POST /api/servers/{id}/console", a.command, canPlayers, canWorld)

	on("GET /api/servers/{id}/ini/{file}", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		f, err := m.INI(r.PathValue("id"), r.PathValue("file"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"entries": f.Entries(), "text": f.String()}, nil
	})
	on("PUT /api/servers/{id}/ini/{file}", a.putINI)

	help("GET /api/servers/{id}/access", func(u *user, r *http.Request, _ http.ResponseWriter) (any, error) {
		return m.AccessLists(r.PathValue("id"))
	}, canBan)
	help("POST /api/servers/{id}/access/{list}", a.setAccess, canBan)
	help("GET /api/servers/{id}/players", func(_ *user, r *http.Request, _ http.ResponseWriter) (any, error) {
		return m.Players(r.PathValue("id"))
	}, canPlayers, canBan)
	help("POST /api/servers/{id}/players/{player}/ban", a.ban, canBan)
	on("DELETE /api/servers/{id}/players/{player}", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return nil, m.Forget(r.PathValue("id"), r.PathValue("player"))
	})
	on("POST /api/servers/{id}/copy", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var b struct{ To, Parts []string }
		if err := body(w, r, &b); err != nil {
			return nil, err
		}
		return nil, m.CopySetup(r.PathValue("id"), b.To, b.Parts)
	})
	on("GET /api/servers/{id}/backups", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return m.Backups(r.PathValue("id"))
	})
	on("POST /api/servers/{id}/backups/{file}/restore", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return nil, m.Restore(r.PathValue("id"), r.PathValue("file"), r.URL.Query().Get("config") == "true")
	})
	on("DELETE /api/servers/{id}/backups/{file}", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		p, err := a.backup(r)
		if err != nil {
			return nil, err
		}
		return nil, os.Remove(p)
	})
	mux.HandleFunc("GET /api/servers/{id}/backups/{file}", a.guard(func(w http.ResponseWriter, r *http.Request) {
		p, err := a.backup(r)
		if err != nil {
			fail(w, http.StatusNotFound, err)
			return
		}
		w.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(p)+`"`)
		http.ServeFile(w, r, p)
	}))

	on("GET /api/map", func(http.ResponseWriter, *http.Request) (any, error) { return m.PlayerMaps(), nil })
	mux.HandleFunc("GET /maps/{file}", a.guard(picture(m)))
	on("GET /api/mods/search", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		q := r.URL.Query()
		cat, _ := strconv.Atoi(q.Get("category"))
		idx, _ := strconv.Atoi(q.Get("index"))
		return m.CurseForge().Search(r.Context(), q.Get("q"), q.Get("sort"), cat, max(0, idx))
	})
	on("GET /api/mods/categories", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return m.CurseForge().Categories(r.Context())
	})
	on("GET /api/mods/{mod}/description", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		id, err := strconv.Atoi(r.PathValue("mod"))
		if err != nil {
			return nil, err
		}
		return m.CurseForge().Description(r.Context(), id)
	})
	on("POST /api/mods/lookup", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var ids []int
		if err := body(w, r, &ids); err != nil {
			return nil, err
		}
		found, err := m.CurseForge().Lookup(r.Context(), ids)
		if errors.Is(err, curseforge.ErrNoKey) {
			return []curseforge.Mod{}, nil // the list still works, just without names
		}
		return found, err
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { fail(w, http.StatusNotFound, errors.New("not found")) })

	// The game itself fetches this and can't sign in. It holds nothing but rates.
	mux.HandleFunc("GET /dynamic/{file}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := strings.CutSuffix(r.PathValue("file"), ".ini")
		text := ""
		if ok {
			text, ok = m.DynamicConfig(id, time.Now())
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(text))
	})

	// The game fetches its admins here, with HEAD and then GET, and can't sign in either.
	// The server's random ID in the address is what keeps the list private.
	mux.HandleFunc("GET /admins/{file}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := strings.CutSuffix(r.PathValue("file"), ".txt")
		if !ok || m.Store.Server(id) == nil {
			http.NotFound(w, r)
			return
		}
		text, err := m.AdminList(id)
		if err != nil {
			fail(w, http.StatusInternalServerError, err) // an empty list would take everyone's rights away
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Length", strconv.Itoa(len(text)))
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(text))
	})

	files := http.FileServerFS(ui)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})

	cross := http.NewCrossOriginProtection()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secure(w.Header())
		cross.Handler(mux).ServeHTTP(w, r)
	})
}

func secure(h http.Header) {
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' https: data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
}

func (a *api) login(w http.ResponseWriter, r *http.Request) (any, error) {
	var b struct{ Name, Password string }
	if err := body(w, r, &b); err != nil {
		return nil, err
	}
	var helper *store.Helper
	ok := func() bool {
		if strings.TrimSpace(b.Name) == "" {
			return a.auth.checkPassword(b.Password)
		}
		helper = a.auth.checkHelper(b.Name, b.Password)
		return helper != nil
	}
	if err := a.auth.attempt(r, ok); err != nil {
		return nil, err
	}
	a.auth.grant(w, r, helper)
	return nil, nil
}

func (a *api) setup(w http.ResponseWriter, r *http.Request) (any, error) {
	var b struct{ Code, Password string }
	if err := body(w, r, &b); err != nil {
		return nil, err
	}
	if a.m.Store.Settings().PasswordHash != "" {
		return nil, errors.New("A password is already set")
	}
	if err := a.auth.attempt(r, func() bool { return a.auth.checkCode(b.Code) }); err != nil {
		return nil, err
	}
	if err := a.auth.setPassword(b.Password); err != nil {
		return nil, err
	}
	a.auth.grant(w, r, nil)
	return nil, nil
}

func (a *api) password(w http.ResponseWriter, r *http.Request) (any, error) {
	var b struct{ Current, Password string }
	if err := body(w, r, &b); err != nil {
		return nil, err
	}
	if a.m.Store.Settings().PasswordHash != "" {
		if err := a.auth.attempt(r, func() bool { return a.auth.checkPassword(b.Current) }); err != nil {
			return nil, errors.New("The current password is wrong")
		}
	}
	if err := a.auth.setPassword(b.Password); err != nil {
		return nil, err
	}
	a.auth.grant(w, r, nil)
	return nil, nil
}

// events streams changes. It starts with a full snapshot, so a reconnect is a resync.
func (a *api) events(w http.ResponseWriter, r *http.Request) {
	u := a.auth.who(r)
	if u == nil {
		fail(w, http.StatusUnauthorized, errors.New("Sign in first"))
		return
	}
	rc := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	ch, stop := a.m.Subscribe()
	defer stop()
	send := func(v any) bool {
		b, err := json.Marshal(v)
		if err != nil {
			return false
		}
		if _, err := w.Write(append(append([]byte("data: "), b...), '\n', '\n')); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	if !send(map[string]any{"type": "init", "data": map[string]any{
		"servers": u.views(a.m.Views()), "host": a.m.Host(), "version": a.version, "me": u}}) {
		return
	}
	beat := time.NewTicker(25 * time.Second)
	defer beat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-beat.C:
			// What a helper may see is worked out afresh when it changes: they reconnect.
			if now := a.auth.who(r); now == nil || !slices.Equal(now.Can, u.Can) || !slices.Equal(now.servers, u.servers) {
				return
			}
			if _, err := w.Write([]byte(": hi\n\n")); err != nil || rc.Flush() != nil {
				return
			}
		case e, ok := <-ch:
			if !ok {
				return
			}
			if mine := u.event(e); mine != nil && !send(mine) {
				return
			}
		}
	}
}

type settingsView struct {
	store.Settings
	HasPassword bool `json:"hasPassword"`
}

func (a *api) getSettings(http.ResponseWriter, *http.Request) (any, error) {
	s := a.m.Store.Settings()
	v := settingsView{s, s.PasswordHash != ""}
	v.PasswordHash, v.SessionSecret, v.Helpers = "", "", nil
	return v, nil
}

func (a *api) putSettings(w http.ResponseWriter, r *http.Request) (any, error) {
	cur := a.m.Store.Settings()
	n := cur
	n.Webhooks, n.Helpers = nil, nil // decoding into the old lists would mix the two
	if err := body(w, r, &n); err != nil {
		return nil, err
	}
	for _, d := range []string{n.ServersDir, n.BackupDir, n.ClusterDir, n.SteamCMDDir} {
		if !filepath.IsAbs(d) {
			return nil, errors.New("Folders must be full paths")
		}
	}
	if n.ProtonPath != "" {
		if st, err := os.Stat(n.ProtonPath); err != nil || st.IsDir() {
			return nil, errors.New("The custom Proton path must point to an existing proton script")
		}
	}
	if !proton.ValidVersion(n.ProtonVersion) {
		return nil, errors.New("The Proton version must look like GE-Proton10-34")
	}
	if n.Webhooks == nil {
		n.Webhooks = cur.Webhooks
	}
	for i := range n.Webhooks {
		if err := manager.CheckWebhook(&n.Webhooks[i]); err != nil {
			return nil, err
		}
	}
	n.DiscordURL = ""
	if n.MapPort < 1024 || n.MapPort > 65535 {
		return nil, errors.New("The player map's port must be between 1024 and 65535")
	}
	n.CurseForgeKey = strings.TrimSpace(n.CurseForgeKey)
	return nil, a.m.Store.UpdateSettings(func(s *store.Settings) {
		n.PasswordHash, n.SessionSecret, n.Helpers = s.PasswordHash, s.SessionSecret, s.Helpers
		*s = n
	})
}

func (a *api) inspect(w http.ResponseWriter, r *http.Request) (any, error) {
	var b struct{ Dir string }
	if err := body(w, r, &b); err != nil {
		return nil, err
	}
	if !filepath.IsAbs(b.Dir) {
		return nil, errors.New("Enter the full path of the folder")
	}
	if !manager.Installed(b.Dir) {
		return nil, errors.New("There is no ARK: Survival Ascended server in that folder")
	}
	f, err := ini.Load(filepath.Join(b.Dir, "ShooterGame", "Saved", "Config", "WindowsServer", "GameUserSettings.ini"))
	if err != nil {
		return nil, err
	}
	name, _ := f.Get("SessionSettings", "SessionName")
	admin, _ := f.Get("ServerSettings", "ServerAdminPassword")
	join, _ := f.Get("ServerSettings", "ServerPassword")
	return map[string]string{"sessionName": name, "adminPassword": admin, "joinPassword": join}, nil
}

// patch overlays the fields that were sent. Lists are replaced, never merged item by item.
func patch(w http.ResponseWriter, r *http.Request, s *store.Server) error {
	var in map[string]json.RawMessage
	if err := body(w, r, &in); err != nil {
		return err
	}
	for k, list := range map[string]func(){
		"platforms": func() { s.Platforms = nil }, "flags": func() { s.Flags = nil },
		"mods": func() { s.Mods = nil }, "boosts": func() { s.Boosts = nil }, "spawns": func() { s.Spawns = nil }, "schedules": func() { s.Schedules = nil },
	} {
		if _, ok := in[k]; ok {
			list()
		}
	}
	b, _ := json.Marshal(in)
	if err := json.Unmarshal(b, s); err != nil {
		return errors.New("The request could not be read: " + err.Error())
	}
	return nil
}

func (a *api) create(w http.ResponseWriter, r *http.Request) (any, error) {
	s := a.m.Defaults()
	id, managed := s.ID, s.InstallDir
	if err := patch(w, r, s); err != nil {
		return nil, err
	}
	s.ID, s.PID, s.PIDCreated, s.LaunchHash, s.StartedAt = id, 0, 0, "", time.Time{}
	s.Picture = ""
	// The form was filled in with an earlier set of defaults; its folder belongs to that ID.
	if s.InstallDir == "" || !manager.Installed(s.InstallDir) && filepath.Dir(s.InstallDir) == filepath.Dir(managed) {
		s.InstallDir = managed
	}
	if err := a.m.Create(s); err != nil {
		return nil, err
	}
	return map[string]string{"id": s.ID}, nil
}

func (a *api) action(_ http.ResponseWriter, r *http.Request) (any, error) {
	id, q := r.PathValue("id"), r.URL.Query()
	warn, _ := strconv.Atoi(q.Get("warn"))
	warn = min(120, max(0, warn))
	switch r.PathValue("action") {
	case "install":
		return nil, a.m.Install(id, q.Get("validate") == "true")
	case "start":
		return nil, a.m.Start(id)
	case "stop":
		return nil, a.m.Stop(id, warn)
	case "restart":
		return nil, a.m.Restart(id, warn, q.Get("update") == "true")
	case "kill":
		return nil, a.m.Kill(id)
	case "cancel":
		return nil, a.m.Cancel(id)
	case "backup":
		return nil, a.m.Backup(id, "manual")
	case "import":
		s := a.m.Store.Server(id)
		if s == nil {
			return nil, errors.New("no such server")
		}
		if err := a.m.ImportConfig(s); err != nil {
			return nil, err
		}
		a.m.Push(id)
		return nil, nil
	}
	return nil, errors.New("no such action")
}

func (a *api) putINI(w http.ResponseWriter, r *http.Request) (any, error) {
	var b struct {
		Text   *string     `json:"text"`
		Set    []ini.Entry `json:"set"`
		Delete []ini.Entry `json:"delete"`
	}
	if err := body(w, r, &b); err != nil {
		return nil, err
	}
	id, file := r.PathValue("id"), r.PathValue("file")
	if a.m.Store.Server(id) == nil {
		return nil, errors.New("no such server")
	}
	if b.Text != nil {
		return nil, a.m.SaveINI(id, file, ini.Parse(*b.Text))
	}
	f, err := a.m.INI(id, file)
	if err != nil {
		return nil, err
	}
	for _, e := range append(append([]ini.Entry{}, b.Set...), b.Delete...) {
		if e.Section == "" || e.Key == "" || strings.ContainsAny(e.Section+e.Key+e.Value, "\r\n") {
			return nil, errors.New("Settings must fit on one line")
		}
	}
	for _, e := range b.Set {
		f.Set(e.Section, e.Key, e.Value)
	}
	for _, e := range b.Delete {
		f.Delete(e.Section, e.Key)
	}
	return nil, a.m.SaveINI(id, file, f)
}

func (a *api) backup(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if a.m.Store.Server(id) == nil {
		return "", errors.New("no such server")
	}
	return a.m.BackupPath(id, r.PathValue("file"))
}
