package web

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ShepFX/sheps-asa-manager/internal/manager"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

func TestHelperSeesAndDoesOnlyWhatTheOwnerAllows(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := manager.New(t.Context(), st, "")
	h := Handler(m, fstest.MapFS{}, "test", "code")
	var ids []string
	for _, n := range []string{"Mine", "Other"} {
		s := m.Defaults()
		s.Name, s.SessionName, s.JoinPassword = n, n, "join-secret"
		if err := m.Create(s); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, s.ID)
	}
	call := func(method, path, body, cookie string) *httptest.ResponseRecorder {
		return do(h, req{method: method, path: "/api" + path, body: body, host: "localhost:8470", from: "127.0.0.1", cookie: cookie})
	}
	signIn := func(body string) string {
		return strings.Split(call("POST", "/login", body, "").Header().Get("Set-Cookie"), ";")[0]
	}
	helper := `{"name":"Sam","password":"sam-password","can":["power","players"],"servers":["` + ids[0] + `"]`
	if w := call("POST", "/helpers", helper+"}", ""); w.Code == 200 {
		t.Fatal("a helper was made before the owner had a password")
	}
	call("POST", "/password", `{"password":"owner-password"}`, "")
	owner := signIn(`{"password":"owner-password"}`)
	if w := call("POST", "/helpers", helper+"}", owner); w.Code != 200 {
		t.Fatal(w.Body)
	}
	if signIn(`{"name":"Sam","password":"owner-password"}`) != "" || signIn(`{"password":"sam-password"}`) != "" {
		t.Error("the passwords got mixed up")
	}
	sam := signIn(`{"name":"sam","password":"sam-password"}`)
	mine, other := "/servers/"+ids[0], "/servers/"+ids[1]
	allowed := func(w *httptest.ResponseRecorder) bool {
		return w.Code != 401 && w.Code != 403 && !strings.Contains(w.Body.String(), "allowed") && !strings.Contains(w.Body.String(), "nly the owner")
	}
	for _, c := range []struct {
		method, path, body string
		want               bool
	}{
		{"GET", mine + "/players", "", true},
		{"POST", mine + "/do/start", "", true},
		{"POST", mine + "/console", `{"command":"ServerChat hello"}`, true},
		{"POST", mine + "/console", `{"command":"KickPlayer 0002aa"}`, true},
		{"POST", mine + "/console", `{"command":"ServerChat hello | DoExit"}`, false},
		{"POST", mine + "/console", `{"command":"KickPlayer 0002aa | DoExit"}`, false},
		{"POST", mine + "/console", `{"command":"BanPlayer 0002aa"}`, false},
		{"POST", mine + "/console", `{"command":"DestroyWildDinos"}`, false},
		{"POST", mine + "/players/0002aa/ban", `{"on":true}`, false},
		{"GET", mine + "/access", "", false},
		{"POST", mine + "/do/kill", "", false},
		{"POST", mine + "/do/install", "", false},
		{"POST", mine + "/do/import", "", false},
		{"GET", mine + "/log", "", false},
		{"GET", mine + "/ini/gus", "", false},
		{"GET", mine + "/command", "", false},
		{"GET", mine + "/backups", "", false},
		{"PUT", mine, "{}", false},
		{"DELETE", mine, "", false},
		{"POST", mine + "/copy", "{}", false},
		{"GET", other + "/players", "", false},
		{"POST", other + "/do/start", "", false},
		{"POST", other + "/console", `{"command":"ServerChat hello"}`, false},
		{"GET", "/settings", "", false},
		{"PUT", "/settings", "{}", false},
		{"GET", "/helpers", "", false},
		{"POST", "/helpers", helper + "}", false},
		{"POST", "/password", `{"password":"taken-over"}`, false},
		{"POST", "/servers", "{}", false},
		{"GET", "/new", "", false},
		{"GET", "/map", "", false},
	} {
		if w := call(c.method, c.path, c.body, sam); allowed(w) != c.want {
			t.Errorf("%s %s %s: %d %s", c.method, c.path, c.body, w.Code, w.Body)
		}
	}
	u := &user{Name: "Sam", servers: ids[:1]}
	v := u.views(m.Views())
	if len(v) != 1 || v[0].JoinPassword != "" || v[0].AdminPassword != "" || v[0].InstallDir != "" || v[0].Name != "Mine" {
		t.Errorf("%+v", v[0].Server)
	}
	if u.event(manager.Event{Type: "log", Server: ids[0]}) != nil || u.event(manager.Event{Type: "server", Server: ids[1], Data: m.View(ids[1])}) != nil {
		t.Error("a helper got an event they shouldn't")
	}
	for _, w := range []*httptest.ResponseRecorder{call("GET", "/settings", "", owner), call("GET", "/helpers", "", owner)} {
		if strings.Contains(w.Body.String(), "$2a$") {
			t.Error("a password hash leaked")
		}
	}
	id := st.Settings().Helpers[0].ID
	call("PUT", "/settings", `{"helpers":[]}`, owner)
	if len(st.Settings().Helpers) != 1 {
		t.Error("saving the settings dropped the helpers")
	}
	call("POST", "/helpers", `{"id":"`+id+`","name":"Sam","password":"another-one","can":["power"]}`, owner)
	if w := call("GET", mine+"/players", "", sam); w.Code != 401 {
		t.Errorf("an old session survived a new password: %d", w.Code)
	}
}
