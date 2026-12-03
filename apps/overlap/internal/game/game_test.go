package game

import "testing"

func TestDailyIsStable(t *testing.T) {
	first := Daily("2026-12-01")
	second := Daily("2026-12-01")
	if len(first) != Rounds || len(second) != Rounds {
		t.Fatalf("got %d and %d rounds", len(first), len(second))
	}
	for i := range first {
		if first[i].ID != second[i].ID {
			t.Fatalf("day shuffled differently at %d", i)
		}
	}
	other := Daily("2026-12-02")
	same := true
	for i := range first {
		if first[i].ID != other[i].ID {
			same = false
		}
	}
	if same {
		t.Fatal("expected a different set on the next day")
	}
}

func TestGrade(t *testing.T) {
	prompt, ok := ByID("car-animal")
	if !ok {
		t.Fatal("missing car prompt")
	}
	mustang := Grade(prompt, "Mustang")
	if !mustang.Recognized || mustang.Canonical != "Mustang" || mustang.Points != 10 {
		t.Fatalf("mustang: %+v", mustang)
	}
	if Grade(prompt, "Mustag").Canonical != "Mustang" {
		t.Fatal("typo was not accepted")
	}
	if Grade(prompt, "ford mustang").Canonical != "Mustang" {
		t.Fatal("alias was not accepted")
	}
	miss := Grade(prompt, "Camry")
	if miss.Recognized || len(miss.Examples) != 5 || miss.Examples[0] != "Impala" {
		t.Fatalf("miss: %+v", miss)
	}
	blank := Grade(prompt, "  ")
	if !blank.Empty || blank.Points != 0 {
		t.Fatalf("blank: %+v", blank)
	}
}
