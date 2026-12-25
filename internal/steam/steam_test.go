package steam

import "testing"

func TestParseProgress(t *testing.T) {
	s, p, ok := ParseProgress(" Update state (0x61) downloading, progress: 12.34 (1 / 2)")
	if !ok || s != "downloading" || p != 12.34 {
		t.Fatalf("%q %v %v", s, p, ok)
	}
}

func TestParseLatestBuild(t *testing.T) {
	in := `"depots" { "branches"
	{
		"public"
		{
			"buildid"		"20123"
			"timeupdated" "1"
		}
		"beta" { "buildid" "9" }
	} }`
	if got := ParseLatestBuild(in); got != "20123" {
		t.Fatal(got)
	}
}
