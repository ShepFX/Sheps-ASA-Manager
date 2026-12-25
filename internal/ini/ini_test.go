package ini

import (
	"path/filepath"
	"testing"
)

const sample = `; keep me
[ServerSettings]
XPMultiplier=1.0
ServerPVE=False

[/Script/ShooterGame.ShooterGameMode]
ConfigOverrideItemMaxQuantity=(A)
ConfigOverrideItemMaxQuantity=(B)
`

func TestSetReplacesAddsAndPreserves(t *testing.T) {
	f := Parse(sample)
	f.Set("serversettings", "xpmultiplier", "3")
	f.Set("ServerSettings", "RCONPort", "27020")
	f.Set("SessionSettings", "SessionName", "Hi")
	want := `; keep me
[ServerSettings]
xpmultiplier=3
ServerPVE=False
RCONPort=27020

[/Script/ShooterGame.ShooterGameMode]
ConfigOverrideItemMaxQuantity=(A)
ConfigOverrideItemMaxQuantity=(B)

[SessionSettings]
SessionName=Hi
`
	if got := f.String(); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDeleteOnlyInSection(t *testing.T) {
	f := Parse("[A]\nK=1\n[B]\nK=2\n")
	f.Delete("A", "K")
	if got := f.String(); got != "[A]\n[B]\nK=2\n" {
		t.Fatalf("got %q", got)
	}
}

func TestSetCollapsesDuplicates(t *testing.T) {
	f := Parse("[A]\nK=1\nX=0\nK=2\n")
	f.Set("A", "K", "3")
	if got := f.String(); got != "[A]\nK=3\nX=0\n" {
		t.Fatalf("got %q", got)
	}
}

func TestNonASCIIRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a", "x.ini")
	f := Parse("")
	f.Set("SessionSettings", "SessionName", "Köln 🦖")
	if err := f.Save(p); err != nil {
		t.Fatal(err)
	}
	g, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := g.Get("SessionSettings", "SessionName"); v != "Köln 🦖" {
		t.Fatalf("got %q", v)
	}
}
