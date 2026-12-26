package web

import (
	"encoding/json"
	"testing"
)

// The game asks for its admins with HEAD and then GET, from this machine, without signing in.
func TestAdminsForTheGame(t *testing.T) {
	h := site(t)
	call := func(method, path, body string) (int, string, string) {
		w := do(h, req{method: method, path: path, body: body, host: "localhost:8470", from: "127.0.0.1"})
		return w.Code, w.Header().Get("Content-Length"), w.Body.String()
	}
	_, _, made := call("POST", "/api/servers", `{"name":"A","sessionName":"A"}`)
	var s struct{ ID string }
	json.Unmarshal([]byte(made), &s)
	at := "/admins/" + s.ID + ".txt"
	if c, n, b := call("GET", at, ""); c != 200 || n != "0" || b != "" {
		t.Errorf("no admins: %d %s %q", c, n, b)
	}
	for _, p := range []string{"0002aaa", "0002bbb"} {
		call("POST", "/api/servers/"+s.ID+"/access/admins", `{"player":"`+p+`","on":true}`)
	}
	if c, _, b := call("GET", at, ""); c != 200 || b != "0002aaa\r\n0002bbb\r\n" {
		t.Errorf("%d %q", c, b)
	}
	if c, n, _ := call("HEAD", at, ""); c != 200 || n != "18" {
		t.Errorf("HEAD: %d %s", c, n)
	}
	if c, _, _ := call("GET", "/admins/nobody.txt", ""); c != 404 {
		t.Errorf("unknown server: %d", c)
	}
}
