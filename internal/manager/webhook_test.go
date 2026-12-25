package manager

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

func TestWebhookChoosesEventsAndServers(t *testing.T) {
	got := make(chan event, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var e event
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &e)
		got <- e
	}))
	defer srv.Close()
	st, _ := store.Open(t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := New(ctx, st, "")
	var ids []string
	for _, n := range []string{"One", "Two"} {
		s := m.Defaults()
		s.Name, s.SessionName = n, n
		if err := m.Create(s); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, s.ID)
	}
	st.UpdateSettings(func(s *store.Settings) {
		s.Webhooks = []store.Webhook{
			{Name: "a", URL: srv.URL, Enabled: true, Events: []string{"join"}, Servers: ids[:1]},
			{Name: "off", URL: srv.URL, Events: []string{"join", "leave"}},
		}
	})
	one, _, _ := m.get(ids[0])
	two, _, _ := m.get(ids[1])
	two.emit("join", "Wrong server", "")
	one.emit("leave", "Wrong event", "")
	one.emit("join", "Anna", "")
	select {
	case e := <-got:
		if e.Event != "join" || e.Title != "Anna joined" || e.Player != "Anna" || e.Server.Name != "One" {
			t.Errorf("%+v", e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("nothing arrived")
	}
	select {
	case e := <-got:
		t.Errorf("unexpected %+v", e)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestWebhookBodies(t *testing.T) {
	d := store.Webhook{URL: "https://discord.com/api/webhooks/1/x"}
	b := string(webhookBody(d, event{Event: "chat", Title: "@everyone", Text: strings.Repeat("x", 3000)}))
	if !strings.Contains(b, `"allowed_mentions":{"parse":[]}`) || len(b) > 2500 {
		t.Error(b)
	}
	if isDiscord("https://discord.com.evil.example/api/webhooks/1") || isDiscord("https://example.com/discord.com/api/") {
		t.Error("mistook another site for Discord")
	}
	for _, bad := range []string{"", "ftp://x", "file:///etc/passwd", "example.com"} {
		if CheckWebhook(&store.Webhook{URL: bad}) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestWebhookRetriesWhenBusyAndHidesTheAddress(t *testing.T) {
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if n++; n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}))
	if err := sendWebhook(t.Context(), store.Webhook{URL: srv.URL}, event{Event: "start"}); err != nil || n != 2 {
		t.Errorf("%v after %d tries", err, n)
	}
	addr := srv.URL
	srv.Close()
	ctx, stop := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer stop()
	if err := sendWebhook(ctx, store.Webhook{URL: addr + "/secret"}, event{Event: "start"}); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("got %v", err)
	}
}
