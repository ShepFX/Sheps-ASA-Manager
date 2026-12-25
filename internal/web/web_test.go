package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ShepFX/sheps-asa-manager/internal/manager"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

func site(t *testing.T) http.Handler {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return Handler(manager.New(ctx, st, "http://127.0.0.1:1"), fstest.MapFS{"index.html": {Data: []byte("hi")}}, "test", "the-code")
}

type req struct{ method, path, body, host, from, cookie, origin string }

func do(h http.Handler, q req) *httptest.ResponseRecorder {
	r := httptest.NewRequest(q.method, q.path, strings.NewReader(q.body))
	r.Host, r.RemoteAddr = q.host, q.from+":1000"
	if q.cookie != "" {
		r.Header.Set("Cookie", q.cookie)
	}
	if q.origin != "" {
		r.Header.Set("Origin", q.origin)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestWhoMayUseItWithoutAPassword(t *testing.T) {
	h := site(t)
	for _, c := range []struct {
		name string
		q    req
		want int
	}{
		{"this machine", req{host: "localhost:8470", from: "127.0.0.1"}, 200},
		{"another machine", req{host: "10.0.0.5:8470", from: "10.0.0.9"}, 401},
		{"a rebinding web page", req{host: "evil.example", from: "127.0.0.1"}, 401},
	} {
		c.q.method, c.q.path = "GET", "/api/settings"
		if w := do(h, c.q); w.Code != c.want {
			t.Errorf("%s: %d, want %d", c.name, w.Code, c.want)
		}
	}
	w := do(h, req{method: "POST", path: "/api/servers", body: "{}", host: "localhost:8470", from: "127.0.0.1", origin: "https://evil.example"})
	if w.Code != http.StatusForbidden {
		t.Errorf("cross-site request got %d", w.Code)
	}
}

func TestSetupLoginAndLockout(t *testing.T) {
	h := site(t)
	far := func(path, body, cookie string) *httptest.ResponseRecorder {
		return do(h, req{method: "POST", path: path, body: body, host: "box:8470", from: "10.0.0.9", cookie: cookie})
	}
	if w := far("/api/setup", `{"code":"wrong","password":"longenough"}`, ""); w.Code == 200 {
		t.Fatal("a wrong setup code was accepted")
	}
	w := far("/api/setup", `{"code":"the-code","password":"longenough"}`, "")
	if w.Code != 200 {
		t.Fatal(w.Body)
	}
	cookie := strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	get := func(cookie, host, from string) int {
		return do(h, req{method: "GET", path: "/api/settings", host: host, from: from, cookie: cookie}).Code
	}
	if c := get(cookie, "box:8470", "10.0.0.9"); c != 200 {
		t.Errorf("signed in: %d", c)
	}
	if c := get(cookie+"0", "box:8470", "10.0.0.9"); c != 401 {
		t.Errorf("forged cookie: %d", c)
	}
	if c := get("", "localhost:8470", "127.0.0.1"); c != 401 {
		t.Errorf("a password must apply on this machine too: %d", c)
	}
	if w := do(h, req{method: "GET", path: "/api/settings", host: "box:8470", from: "10.0.0.9", cookie: cookie}); strings.Contains(w.Body.String(), "$2a$") {
		t.Error("the password hash leaked")
	}
	for range 5 {
		far("/api/login", `{"password":"nope"}`, "")
	}
	if w := far("/api/login", `{"password":"longenough"}`, ""); w.Code == 200 {
		t.Error("no lockout after 5 wrong passwords")
	}
}
