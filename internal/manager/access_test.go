package manager

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ShepFX/sheps-asa-manager/internal/ini"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

func TestAccessLists(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	m := New(ctx, st, "")
	s := m.Defaults()
	s.Name, s.SessionName = "One", "One"
	if err := m.Create(s); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(savedDir(s), "AllowedCheaterAccountIDs.txt")
	os.MkdirAll(filepath.Dir(file), 0o755)
	os.WriteFile(file, []byte("\ufeffAAA1\r\nBBB2\r\n"), 0o644)
	check := func(want ...string) {
		t.Helper()
		got, err := m.AccessLists(s.ID)
		if err != nil || !slices.Equal(got["admins"], want) {
			t.Errorf("got %q %v, want %q", got["admins"], err, want)
		}
	}
	check("AAA1", "BBB2")
	if err := m.SetAccess(s.ID, "admins", "ccc3", true); err != nil {
		t.Fatal(err)
	}
	m.SetAccess(s.ID, "admins", "aaa1", true) // the same player in other letters
	check("BBB2", "ccc3", "aaa1")
	m.SetAccess(s.ID, "admins", "bbb2", false)
	check("ccc3", "aaa1")
	for _, bad := range []string{"", "a b", "x\ny", "../x"} {
		if m.SetAccess(s.ID, "admins", bad, true) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if m.SetAccess(s.ID, "../admins", "x", true) == nil {
		t.Error("accepted an unknown list")
	}
}

func TestAdminListURL(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	m := New(ctx, st, "http://127.0.0.1:8470")
	s := m.Defaults()
	s.Name, s.SessionName = "One", "One"
	if err := m.Create(s); err != nil {
		t.Fatal(err)
	}
	ours := `"http://127.0.0.1:8470/admins/` + s.ID + `.txt"`
	check := func(own, want string) {
		t.Helper()
		gus := ini.Parse("[ServerSettings]\nAdminListURL=" + own + "\n")
		if err := m.setAdminList(s.ID, gus); err != nil {
			t.Fatal(err)
		}
		if got, _ := gus.Get("ServerSettings", "AdminListURL"); got != want {
			t.Errorf("%s became %s, want %s", own, got, want)
		}
	}
	check("", ours)
	check(`"http://127.0.0.1:9000/admins/copied.txt"`, ours)
	check(`"https://example.com/a.txt"`, `"https://example.com/a.txt"`)
	before := m.launchHash(s)
	m.SetAccess(s.ID, "admins", "0002abc", true)
	if m.launchHash(s) != before {
		t.Error("adding an admin asks for a restart")
	}
	check(`"https://example.com/a.txt"`, ours)
}
