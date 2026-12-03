package game

import "testing"

func TestPoints(t *testing.T) {
	if Points("cat") != 100 || Points("stone") != 800 || Points("letter") != 1600 {
		t.Fatalf("points: cat=%d stone=%d letter=%d", Points("cat"), Points("stone"), Points("letter"))
	}
	if Points("ab") != 0 || Points("toolong") != 0 {
		t.Fatal("out of range words should score nothing")
	}
}

func TestNormalize(t *testing.T) {
	got, err := Normalize("  Early ")
	if err != nil || got != "early" {
		t.Fatalf("normalize: %q %v", got, err)
	}
	if _, err := Normalize("cat1"); err == nil {
		t.Fatal("expected letters only")
	}
	if _, err := Normalize("to"); err == nil {
		t.Fatal("expected length error")
	}
}

func TestCanSpell(t *testing.T) {
	if !CanSpell("letter", "eel") || !CanSpell("letter", "letter") {
		t.Fatal("letter should spell eel and letter")
	}
	if CanSpell("letter", "little") {
		t.Fatal("letter has no i")
	}
	if CanSpell("stone", "soon") {
		t.Fatal("stone has one o")
	}
}

func TestCleanName(t *testing.T) {
	if got := CleanName("  Ada   Lovelace  ", "Player 1"); got != "Ada Lovelace" {
		t.Fatalf("clean: %q", got)
	}
	if got := CleanName("   ", "Player 2"); got != "Player 2" {
		t.Fatalf("fallback: %q", got)
	}
	long := CleanName("abcdefghijklmnopqrstuvwxyz", "Player 1")
	if len([]rune(long)) != 16 {
		t.Fatalf("truncated to %d", len([]rune(long)))
	}
}
