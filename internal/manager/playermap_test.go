package manager

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/rcon"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

func TestMeasure(t *testing.T) {
	// A map that runs from -300000 to 500000 across and -200000 to 600000 down.
	var rec strings.Builder
	for i := range 64 {
		n := float64(i - 32)
		w := n * math.Abs(n) * 4000
		gps := func(lo float64) float64 { return math.Max(0, math.Min(9999, math.Round((w-lo)/800000*1000))) }
		fmt.Fprintf(&rec, "X=%.0f Y=%.0f;", gps(-200000), gps(-300000))
	}
	b := measure(rec.String())
	if b == nil {
		t.Fatal("no result")
	}
	for _, c := range [][2]float64{{b.minX, -300000}, {b.maxX, 500000}, {b.minY, -200000}, {b.maxY, 600000}} {
		if math.Abs(c[0]-c[1]) > 2000 {
			t.Errorf("got %.0f, want %.0f", c[0], c[1])
		}
	}
	if measure("X=0 Y=0;") != nil {
		t.Error("a short record was accepted")
	}
}

func TestMapView(t *testing.T) {
	now := time.Now()
	online := []rcon.Player{{Name: "Anna", ID: "ABC"}}
	report := func(text string) positions {
		p, ok := parseReport(text)
		if !ok {
			t.Fatalf("rejected %q", text)
		}
		p.at = now.Add(-5 * time.Second)
		return p
	}
	s := &store.Server{Map: "TheIsland_WP"}
	v := mapView(s, true, online, report("K|s~V|1|TheIsland_WP~P|abc|123456|X=0.0 Y=-171450.0 Z=10.0~P|def||X=1.0 Y=2.0 Z=3.0~"), now)
	if len(v.Players) != 2 || v.Players[0].Name != "Anna" || v.Players[0].Lat != 25 || v.Players[0].Lon != 50 || v.Age != 5 {
		t.Fatalf("%+v", v)
	}
	if v.Players[1].Name != "Joining" {
		t.Errorf("unknown player is called %q", v.Players[1].Name)
	}

	s.Map = "Genesis_WP"
	v = mapView(s, true, online, report("K|s~V|1|Genesis_WP~P|abc||X=0 Y=0 Z=200000~"), now)
	if v.Players[0].Layer != 1 {
		t.Errorf("a player in the ocean is on layer %d", v.Players[0].Layer)
	}

	s.Map = "SomeMod_WP"
	if v = mapView(s, true, online, report("K|s~V|1|SomeMod_WP~P|abc||X=0 Y=0 Z=1~"), now); len(v.Players) != 0 {
		t.Error("placed a player on a map of unknown size")
	}

	s.Map = "TheIsland_WP"
	old := report("K|s~V|1|TheIsland_WP~P|abc||X=0 Y=1 Z=1~")
	if v = mapView(s, true, online, old, now.Add(5*time.Minute)); len(v.Players) != 0 {
		t.Error("shows positions that are minutes old")
	}
	if v = mapView(s, false, online, old, now); len(v.Players) != 0 {
		t.Error("shows players on a stopped server")
	}
	if _, ok := parseReport("K|s~V|1|TheIsland_WP~RS|1~R|x|1,1:3~"); ok {
		t.Error("a resource scan replaced the players")
	}
}
