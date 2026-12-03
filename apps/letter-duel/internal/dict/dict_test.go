package dict

import (
	"testing"

	"github.com/josephkunzleraws-dotcom/letter-duel/internal/game"
)

func TestLoadAndSolve(t *testing.T) {
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !d.Contains("people") || !d.Contains("cat") || d.Contains("zzzz") {
		t.Fatal("word list does not look right")
	}
	answers := d.Solve("really")
	joined := map[string]bool{}
	for _, w := range answers {
		joined[w] = true
		if !game.CanSpell("really", w) {
			t.Fatalf("solve returned %q which really cannot spell", w)
		}
	}
	for _, want := range []string{"really", "early", "relay"} {
		if !joined[want] {
			t.Fatalf("missing %q in %v", want, answers)
		}
	}
	barely := map[string]bool{}
	for _, w := range d.Solve("barely") {
		barely[w] = true
	}
	for _, want := range []string{"bale", "blare", "barely"} {
		if !barely[want] {
			t.Fatalf("missing %q from barely", want)
		}
	}
	if joined["people"] {
		t.Fatal("people is not in really")
	}
	if len(answers) > 1 && len(answers[0]) < len(answers[len(answers)-1]) {
		t.Fatal("expected longest words first")
	}
}

func TestDeal(t *testing.T) {
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 15; i++ {
		rack, answers := d.Deal()
		if len(rack) != 6 {
			t.Fatalf("rack %q", rack)
		}
		if len(answers) == 0 {
			t.Fatal("empty deal")
		}
		seen := false
		for _, w := range answers {
			if !d.Contains(w) || !game.CanSpell(rack, w) {
				t.Fatalf("bad answer %q for %q", w, rack)
			}
			if len(w) == 6 {
				seen = true
			}
		}
		if !seen {
			t.Fatalf("rack %q has no 6-letter word", rack)
		}
	}
}
