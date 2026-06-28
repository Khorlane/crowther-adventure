package game

import "testing"

func TestParseCommandPreservesA5Behavior(t *testing.T) {
	got := parseCommand("BUILDING ROAD")
	if got.first != "BUILD" || got.second != "ROAD" {
		t.Fatalf("parseCommand = %#v, want BUILD and ROAD", got)
	}

	lower := parseCommand("building")
	if lower.first != "build" {
		t.Fatalf("lowercase token = %q, want source-preserving build", lower.first)
	}
}

func TestWorldVocabularyUsesFirstSourceMatch(t *testing.T) {
	world := loadWorld()
	if got := world.vocabulary["ROCK"]; got != 15 {
		t.Fatalf("ROCK code = %d, want first source match 15", got)
	}
	if got := world.vocabulary["STEPS"]; got != 34 {
		t.Fatalf("STEPS code = %d, want first source match 34", got)
	}
}
