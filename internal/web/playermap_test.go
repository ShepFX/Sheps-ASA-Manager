package web

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ShepFX/sheps-asa-manager/internal/manager"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

func TestPlayerMapSite(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	m := manager.New(ctx, st, "http://127.0.0.1:1")
	s := m.Defaults()
	s.Name, s.SessionName, s.Map, s.AdminPassword = "One", "One", "TheIsland_WP", "hunter2"
	s.InstallDir, s.PlayerMap = filepath.Join(dir, "one"), true
	if err := m.Create(s); err != nil {
		t.Fatal(err)
	}
	secret := st.Server(s.ID).MapSecret
	h := MapHandler(m, fstest.MapFS{"index.html": {Data: []byte("manager")}, "map.html": {Data: []byte("map")}})
	const home, outside = "192.168.1.20", "203.0.113.9"
	feed := "K|" + secret + "~V|1|TheIsland_WP~"
	for _, c := range []struct {
		name string
		q    req
		want int
		text string
	}{
		{"the page", req{method: "GET", path: "/", from: home}, 200, "map"},
		{"the positions", req{method: "GET", path: "/api/map", from: home}, 200, `"name":"One"`},
		{"someone outside", req{method: "GET", path: "/api/map", from: outside}, 403, ""},
		{"the manager's page", req{method: "GET", path: "/index.html", from: home}, 404, ""},
		{"the manager's settings", req{method: "GET", path: "/api/settings", from: "127.0.0.1"}, 404, ""},
		{"a file list", req{method: "GET", path: "/assets/", from: home}, 404, ""},
		{"an unknown picture", req{method: "GET", path: "/maps/..%2fmanager.json", from: home}, 404, ""},
		{"a report", req{method: "POST", path: "/api/mod?server=" + s.ID, body: feed, from: home}, 200, "accepted"},
		{"a question", req{method: "POST", path: "/api/mod?server=" + s.ID, body: "K|" + secret + "~Q|1~", from: home}, 200, "G|0~N|TheIsland_WP~"},
		{"a wrong secret", req{method: "POST", path: "/api/mod?server=" + s.ID, body: "K|x~V|1|TheIsland_WP~", from: home}, 401, ""},
	} {
		c.q.host = "192.168.1.5:8471"
		w := do(h, c.q)
		if w.Code != c.want || !strings.Contains(w.Body.String(), c.text) {
			t.Errorf("%s: %d %s", c.name, w.Code, w.Body)
		}
		if strings.Contains(w.Body.String(), secret) || strings.Contains(w.Body.String(), "hunter2") {
			t.Errorf("%s: gives away a secret", c.name)
		}
	}
	st.UpdateSettings(func(s *store.Settings) { s.MapPublic = true })
	if w := do(h, req{method: "GET", path: "/api/map", host: "x", from: outside}); w.Code != 200 {
		t.Errorf("made public, but someone outside got %d", w.Code)
	}
}
