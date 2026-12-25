package manager

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/ini"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

func setup(t *testing.T) (*Manager, *store.Server) {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	m := New(ctx, st, "http://127.0.0.1:8470")
	s := m.Defaults()
	s.Name, s.SessionName = "Test", "My Server"
	if err := m.Create(s); err != nil {
		t.Fatal(err)
	}
	return m, s
}

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuildArgs(t *testing.T) {
	s := &store.Server{Map: "TheIsland_WP", Port: 7777, RCONPort: 27020, MaxPlayers: 30, AdminPassword: "secret", SessionName: "A B",
		Platforms: []string{"PC", "XSX"}, ClusterID: "c1", Flags: []string{"ForceRespawnDinos"}, ExtraArgs: `?Foo=1 -bar="a b"`,
		Mods: []store.Mod{{ID: 10, Enabled: true}, {ID: 11}, {ID: 12, Enabled: true, Passive: true}, {ID: 13, Enabled: true}}}
	got := BuildArgs(s, "/clusters")
	if got[0] != "TheIsland_WP?listen?Port=7777?RCONEnabled=True?RCONPort=27020?Foo=1" {
		t.Error(got[0])
	}
	for _, want := range []string{"-mods=10,13", "-passivemods=12", "-ServerPlatform=PC+XSX", "-clusterid=c1",
		"-ClusterDirOverride=" + filepath.Join("/clusters", "c1"), "-ForceRespawnDinos", "-bar=a b", "-NoBattlEye"} {
		if !slices.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	if strings.Contains(strings.Join(got, " "), "secret") {
		t.Error("the admin password must not be on the command line")
	}
}

func TestValidateRejectsPortClash(t *testing.T) {
	m, s := setup(t)
	o := m.Defaults()
	if o.Port == s.Port || o.RCONPort == s.RCONPort {
		t.Fatal("defaults must pick free ports")
	}
	o.Name, o.SessionName, o.Port = "Other", "Other", s.Port
	if err := m.Create(o); err == nil {
		t.Fatal("expected a port clash")
	}
}

func TestApplyConfigKeepsUserSettings(t *testing.T) {
	m, s := setup(t)
	f := ini.Parse("[ServerSettings]\nXPMultiplier=3\nServerAdminPassword=old\n")
	if err := m.SaveINI(s.ID, "gus", f); err != nil {
		t.Fatal(err)
	}
	if err := m.applyConfig(s); err != nil {
		t.Fatal(err)
	}
	got, _ := ini.Load(filepath.Join(liveConfigDir(s), "GameUserSettings.ini"))
	for k, want := range map[string]string{"XPMultiplier": "3", "ServerAdminPassword": s.AdminPassword, "RCONEnabled": "True"} {
		if v, _ := got.Get("ServerSettings", k); v != want {
			t.Errorf("%s = %q, want %q", k, v, want)
		}
	}
}

func TestBackupAndRestore(t *testing.T) {
	m, s := setup(t)
	world := filepath.Join(savedDir(s), "SavedArks", "TheIsland_WP", "TheIsland_WP.ark")
	dated := filepath.Join(savedDir(s), "SavedArks", "TheIsland_WP", "TheIsland_WP_01.02.2026_10.00.00.ark")
	later := filepath.Join(savedDir(s), "SavedArks", "TheIsland_WP", "newtribe.arktribe")
	put(t, world, "one")
	put(t, dated, "game copy")
	name, err := m.createBackup(s, "manual")
	if err != nil {
		t.Fatal(err)
	}
	put(t, world, "two")
	put(t, later, "x")
	if err := m.restoreBackup(s, name, false); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(world); string(b) != "one" {
		t.Errorf("world is %q", b)
	}
	if _, err := os.Stat(later); err == nil {
		t.Error("a file made after the backup should be gone")
	}
	if _, err := os.Stat(dated); err != nil {
		t.Error("the game's own copies should be left alone")
	}
	z, err := zip.OpenReader(filepath.Join(m.backupDir(s.ID), name))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 1 {
		t.Errorf("backup holds %d files, want only the live world", len(z.File))
	}
}

func TestDamagedBackupLeavesWorldAlone(t *testing.T) {
	m, s := setup(t)
	world := filepath.Join(savedDir(s), "SavedArks", "w.ark")
	put(t, world, "safe")
	put(t, filepath.Join(m.backupDir(s.ID), "20260101-000000_manual.zip"), "not a zip")
	if err := m.restoreBackup(s, "20260101-000000_manual.zip", false); err == nil {
		t.Fatal("expected an error")
	}
	if b, _ := os.ReadFile(world); string(b) != "safe" {
		t.Error("the world was touched")
	}
}

func TestBackupPathRefusesTraversal(t *testing.T) {
	m, s := setup(t)
	if _, err := m.BackupPath(s.ID, "../../manager.json"); err == nil {
		t.Fatal("expected refusal")
	}
}

func TestDue(t *testing.T) {
	at := time.Date(2026, 1, 4, 6, 0, 0, 0, time.Local) // a Sunday
	for _, c := range []struct {
		s    store.Schedule
		want bool
	}{
		{store.Schedule{Enabled: true, Time: "06:00"}, true},
		{store.Schedule{Enabled: false, Time: "06:00"}, false},
		{store.Schedule{Enabled: true, Time: "06:01"}, false},
		{store.Schedule{Enabled: true, Time: "06:00", Days: []int{1, 2}}, false},
		{store.Schedule{Enabled: true, EveryHours: 6}, true},
		{store.Schedule{Enabled: true, EveryHours: 4}, false},
	} {
		if got := due(c.s, at); got != c.want {
			t.Errorf("%+v: got %v", c.s, got)
		}
	}
}

func TestSpawnsOnlyForCurrentMap(t *testing.T) {
	m, s := setup(t)
	m.SaveINI(s.ID, "game", ini.Parse("[/script/shootergame.shootergamemode]\nConfigAddNPCSpawnEntriesContainer=(mine)\n"))
	s.Spawns = []store.Spawn{
		{Map: "TheIsland_WP", Creature: "Griffin_Character_BP_C", Areas: []string{"DinoSpawnEntriesMountain_C"}, Rarity: "rare"},
		{Map: "TheIsland_WP", Creature: "Owl_Character_BP_C", Areas: []string{"DinoSpawnEntriesMountain_C"}, Rarity: "normal"},
		{Map: "Extinction_WP", Creature: "Rex", Areas: []string{"X"}, Rarity: "rare"},
	}
	_, game, err := m.render(s)
	if err != nil {
		t.Fatal(err)
	}
	want := `[/script/shootergame.shootergamemode]
ConfigAddNPCSpawnEntriesContainer=(mine)
ConfigAddNPCSpawnEntriesContainer=(NPCSpawnEntriesContainerClassString="DinoSpawnEntriesMountain_C",NPCSpawnEntries=((AnEntryName="Added_Griffin_Character_BP_C",EntryWeight=0.02,NPCsToSpawnStrings=("/Game/PrimalEarth/Dinos/Griffin/Griffin_Character_BP.Griffin_Character_BP_C")),(AnEntryName="Added_Owl_Character_BP_C",EntryWeight=0.06,NPCsToSpawnStrings=("/Game/Extinction/Dinos/Owl/Owl_Character_BP.Owl_Character_BP_C"))),NPCSpawnLimits=((NPCClassString="/Game/PrimalEarth/Dinos/Griffin/Griffin_Character_BP.Griffin_Character_BP_C",MaxPercentageOfDesiredNumToAllow=0.01),(NPCClassString="/Game/Extinction/Dinos/Owl/Owl_Character_BP.Owl_Character_BP_C",MaxPercentageOfDesiredNumToAllow=0.04)))
`
	if game.String() != want {
		t.Fatalf("got:\n%s", game)
	}
}

func TestBoosts(t *testing.T) {
	weekend := store.Boost{Enabled: true, StartDay: 5, StartTime: "18:00", EndDay: 1, EndTime: "06:00", Rates: map[string]float64{"XPMultiplier": 2}}
	at := func(day, hour int) time.Time { return time.Date(2026, 1, 4+day, hour, 0, 0, 0, time.Local) }
	for _, c := range []struct {
		t    time.Time
		want bool
	}{{at(5, 17), false}, {at(5, 18), true}, {at(6, 3), true}, {at(0, 12), true}, {at(1, 5), true}, {at(1, 6), false}, {at(3, 12), false}} {
		if got := boostActive(weekend, c.t); got != c.want {
			t.Errorf("%s: got %v", c.t.Format("Mon 15:04"), got)
		}
	}
	m, s := setup(t)
	m.SaveINI(s.ID, "gus", ini.Parse("[ServerSettings]\nXPMultiplier=1.5\n"))
	m.Update(s.ID, func(s *store.Server) error { s.Boosts = []store.Boost{weekend}; return nil })
	if got, _ := m.DynamicConfig(s.ID, at(6, 0)); got != "XPMultiplier=3\n" {
		t.Errorf("during: %q", got)
	}
	if got, _ := m.DynamicConfig(s.ID, at(3, 0)); got != "XPMultiplier=1.5\n" {
		t.Errorf("outside: %q", got)
	}
}

func TestChatLines(t *testing.T) {
	got := chatLines("Bob (Rexy): hello: there\nSERVER: [Island] Ann: hi\nAdminCmd: x\n\n")
	if !reflect.DeepEqual(got, []string{"Rexy: hello: there"}) {
		t.Fatalf("%q", got)
	}
}

func TestTailFollowsRecreatedLog(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.log")
	put(t, p, "old\n")
	l := tail{path: p}
	l.skip(0)
	if got := l.read(); got != nil {
		t.Fatalf("read old lines: %q", got)
	}
	os.Rename(p, p+".1")
	put(t, p, "new1\nnew2\npart")
	if got := l.read(); !reflect.DeepEqual(got, []string{"new1", "new2"}) {
		t.Fatalf("%q", got)
	}
}

func TestEveryOfferedCreatureHasAPath(t *testing.T) {
	src, err := os.ReadFile("../../web/src/creatures.ts")
	if err != nil {
		t.Fatal(err)
	}
	ids := regexp.MustCompile(`', '([A-Za-z_]+_Character_BP\w*)', \[`).FindAllStringSubmatch(string(src), -1)
	if len(ids) != len(creatureFolders) {
		t.Errorf("%d creatures offered, %d paths", len(ids), len(creatureFolders))
	}
	for _, id := range ids {
		if creatureFolders[id[1]+"_C"] == "" {
			t.Errorf("%s has no path", id[1])
		}
	}
}
