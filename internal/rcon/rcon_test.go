package rcon

import (
	"reflect"
	"testing"
)

func TestParsePlayers(t *testing.T) {
	got := ParsePlayers("0. Bob, 0002aa\n1. Smith, John, 0002bb\n")
	want := []Player{{"Bob", "0002aa"}, {"Smith, John", "0002bb"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
	if len(ParsePlayers("No Players Connected")) != 0 {
		t.Fatal("expected nobody")
	}
}
