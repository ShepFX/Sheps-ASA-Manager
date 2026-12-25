package store

import (
	"path/filepath"
	"testing"
)

func TestOldDiscordAddressBecomesAWebhook(t *testing.T) {
	dir := t.TempDir()
	first, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	first.UpdateSettings(func(s *Settings) { s.DiscordURL = "https://discord.com/api/webhooks/1/x" })
	if files, _ := filepath.Glob(filepath.Join(dir, "*.json")); len(files) == 0 {
		t.Fatal("nothing was saved")
	}
	for range 2 { // opening again must not add a second one
		s, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		s.UpdateSettings(func(*Settings) {})
		if w := s.Settings().Webhooks; len(w) != 1 || !w[0].Enabled || w[0].URL != "https://discord.com/api/webhooks/1/x" || s.Settings().DiscordURL != "" {
			t.Errorf("%+v", s.Settings())
		}
	}
}
