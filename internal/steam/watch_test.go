package steam

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestFollowReadsProgressAsItHappens(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	c := CMD{Dir: t.TempDir()}
	log := filepath.Join(c.Dir, "logs", "console_log.txt")
	os.MkdirAll(filepath.Dir(log), 0o755)
	os.WriteFile(log, []byte("[2026-12-24 10:00:00]  Update state (0x61) downloading, progress: 99.00 (1 / 2)\n"), 0o644)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	type step struct {
		stage string
		p     float64
	}
	got := make(chan step, 10)
	var live atomic.Bool
	go c.follow(ctx, 10*time.Millisecond, t.TempDir(), &live, func(s string, p float64) { got <- step{s, p} })
	time.Sleep(50 * time.Millisecond)
	f, _ := os.OpenFile(log, os.O_APPEND|os.O_WRONLY, 0)
	defer f.Close()
	for _, w := range []struct {
		text string
		want step
	}{
		{"[2026-12-25 13:00:00]  Update state (0x61) downloading, progress: 12.34 (1 / 2)\r\n", step{"downloading", 12.34}},
		{"[2026-12-25 13:00:01]  Update state (0x81) verifying update, progress: 50.00 (1 / 2)\n", step{"verifying update", 50}},
	} {
		f.WriteString(w.text[:40]) // a line can arrive in two parts
		time.Sleep(30 * time.Millisecond)
		f.WriteString(w.text[40:])
		select {
		case s := <-got:
			if s != w.want {
				t.Errorf("got %+v, want %+v", s, w.want)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("no progress")
		}
	}
	if !live.Load() {
		t.Error("not marked as live")
	}
}
