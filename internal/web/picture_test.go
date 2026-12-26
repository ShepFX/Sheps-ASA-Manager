package web

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestServerPicture(t *testing.T) {
	h := site(t)
	call := func(method, path, body string) (int, string, string) {
		w := do(h, req{method: method, path: "/api" + path, body: body, host: "localhost:8470", from: "127.0.0.1"})
		return w.Code, w.Header().Get("Content-Type"), w.Body.String()
	}
	_, _, made := call("POST", "/servers", `{"name":"A","sessionName":"A","picture":"forged"}`)
	var s struct{ ID string }
	json.Unmarshal([]byte(made), &s)
	at := "/servers/" + s.ID + "/picture"
	png := "\x89PNG\r\n\x1a\n" + strings.Repeat("x", 100)
	if c, _, _ := call("GET", at, ""); c != 404 {
		t.Errorf("a picture before one was chosen: %d", c)
	}
	for _, bad := range []string{"", "<svg onload=alert(1)>", "<html><script>", png + strings.Repeat("x", 600<<10)} {
		if c, _, _ := call("PUT", at, bad); c == 200 {
			t.Errorf("accepted %.20q", bad)
		}
	}
	if c, _, b := call("PUT", at, png); c != 200 {
		t.Fatal(b)
	}
	call("PUT", "/servers/"+s.ID, `{"picture":"forged"}`)
	if c, kind, b := call("GET", at, ""); c != 200 || kind != "image/png" || b != png {
		t.Errorf("%d %s", c, kind)
	}
	call("DELETE", at, "")
	if c, _, _ := call("GET", at, ""); c != 404 {
		t.Errorf("still there after removing it: %d", c)
	}
}
