package steam

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseProgress(t *testing.T) {
	s, p, ok := ParseProgress(" Update state (0x61) downloading, progress: 12.34 (1 / 2)")
	if !ok || s != "downloading" || p != 12.34 {
		t.Fatalf("%q %v %v", s, p, ok)
	}
}

func TestParseBranches(t *testing.T) {
	in := `"depots" { "2430931" { "manifests" { "public" { "gid" "1" } } } "branches"
	{
		"public"
		{
			"buildid"		"20123"
			"timeupdated" "5"
		}
		"secret" { "buildid" "9" "pwdrequired" "1" }
		"public_test_realm" { "buildid" "19000" "description" "Try {out} the \\"new\\" stuff" }
	} "privatebranches" "1" } "other" { "x" { "buildid" "3" } }`
	got := ParseBranches(in)
	if len(got) != 2 || got[0] != (Branch{Name: Stable, Build: "20123", Updated: 5}) || got[1].Name != Experimental || got[1].Build != "19000" {
		t.Fatalf("%+v", got)
	}
	if ParseBranches("nothing") != nil {
		t.Error("found branches in nothing")
	}
}

func TestInstallArgs(t *testing.T) {
	dir := t.TempDir()
	has := func(branch string) bool {
		return strings.Contains(strings.Join(installArgs(dir, branch, true), " "), "-beta "+branch+" validate")
	}
	if has(Stable) {
		t.Error("names the branch on a normal install")
	}
	if !has(Experimental) {
		t.Error("the experimental branch is not asked for")
	}
	os.MkdirAll(filepath.Join(dir, "steamapps"), 0o755)
	os.WriteFile(filepath.Join(dir, "steamapps", "appmanifest_"+AppID+".acf"), []byte(`"UserConfig" { "BetaKey" "public_test_realm" }`), 0o644)
	if InstalledBranch(dir) != Experimental || !has(Stable) {
		t.Error("does not go back to stable")
	}
}

func TestNoBuildDuringTheFirstInstall(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "steamapps"), 0o755)
	for build, want := range map[string]string{"0": "", "27643206": "27643206"} {
		os.WriteFile(filepath.Join(dir, "steamapps", "appmanifest_"+AppID+".acf"), []byte("\"buildid\"\t\t\""+build+"\""), 0o644)
		if got := InstalledBuild(dir); got != want {
			t.Errorf("%s: %q", build, got)
		}
	}
}
