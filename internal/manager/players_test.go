package manager

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/rcon"
)

func TestHistoryCountsVisitsAndTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "players", "x.json")
	h, _ := openHistory(path)
	anna := []rcon.Player{{Name: "Anna", ID: "0002AA"}}
	t0 := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	for _, s := range []int{0, 9, 18, 18 + 60, 3600, 3609} {
		if _, err := h.seen(anna, t0.Add(time.Duration(s)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	h.seen([]rcon.Player{{Name: "Bob", ID: "0002bb"}}, t0.Add(2*time.Hour))
	h, err := openHistory(path) // as after a restart
	if err != nil {
		t.Fatal(err)
	}
	l := h.all()
	if len(l) != 2 || l[0].Name != "Bob" {
		t.Fatalf("%+v", l)
	}
	if a := l[1]; a.Count != 2 || !a.First.Equal(t0) || len(a.Visits) != 2 || a.Seconds < 78 {
		t.Errorf("%+v", a)
	}
}

func TestBanOfSomeoneOffline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.json")
	h, _ := openHistory(path)
	h.setBan("0002aa", true, true)
	h, _ = openHistory(path)
	if l := h.all(); len(l) != 1 || !l[0].Banned || !l[0].Pending {
		t.Fatalf("%+v", l)
	}
	if b, _ := h.seen([]rcon.Player{{Name: "Anna", ID: "0002AA"}}, time.Now()); len(b) != 1 || b[0].Name != "Anna" {
		t.Errorf("a banned player was let in: %+v", b)
	}
	h.setBan("0002AA", false, false)
	if b, _ := h.seen([]rcon.Player{{Name: "Anna", ID: "0002aa"}}, time.Now()); len(b) != 0 {
		t.Error("still banned")
	}
}

func TestNewerVersion(t *testing.T) {
	for _, c := range []struct {
		have, latest string
		want         bool
	}{
		{"1.0.0", "v1.0.1", true}, {"1.9.0", "v1.10.0", true}, {"1.2.0", "v1.2", false}, {"2.0.0", "v1.9.9", false},
		{"dev-abc1234", "v1.0.0", false}, {"1.0.0", "nightly", false}, {"1.0.0", "v2<script>", false},
	} {
		if got := newer(c.have, c.latest); got != c.want {
			t.Errorf("newer(%q, %q) = %v", c.have, c.latest, got)
		}
	}
}
