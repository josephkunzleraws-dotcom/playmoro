package puzzle

import "testing"

func TestKnownObjectShadows(t *testing.T) {
	// A corner of three cubes: two on the floor and one stacked on the first.
	cells := []Cell{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}}
	front, side, top := project(4, cells)
	if !front[0][0] || !front[0][1] || !front[1][0] || front[1][1] {
		t.Fatalf("front = %#v", front)
	}
	if !side[0][0] || !side[1][0] || side[0][1] {
		t.Fatalf("side = %#v", side)
	}
	if !top[0][0] || !top[0][1] || top[1][0] {
		t.Fatalf("top = %#v", top)
	}
}

func TestBudgetIsAnExactCover(t *testing.T) {
	cells := []Cell{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}}
	front, side, top := project(4, cells)
	p := Puzzle{Size: 4, Front: grid(front), Side: grid(side), Top: grid(top)}
	if got := MinBlocks(p); got != 3 {
		t.Fatalf("corner budget %d", got)
	}
	day := Daily("2026-12-05")
	allowed := possible(day.Size, bits(day.Front), bits(day.Side), bits(day.Top))
	if day.Budget < 1 || day.Budget >= len(allowed) {
		t.Fatalf("budget %d, allowed %d", day.Budget, len(allowed))
	}
}

func TestSolutionCoversAndAGapDoesNot(t *testing.T) {
	p := Daily("2026-12-04")
	if p.Size != Size {
		t.Fatalf("size %d", p.Size)
	}
	// Rebuild a covering by filling every cell the shadows allow, then
	// confirm the hidden generator's own rule: the served shadows are
	// internally consistent.
	allowed := possible(p.Size, bits(p.Front), bits(p.Side), bits(p.Top))
	if len(allowed) < 6 {
		t.Fatalf("allowed %d", len(allowed))
	}
	if !Covers(p, allowed) {
		t.Fatal("filling every cell the shadows allow should cover them")
	}
	if Covers(p, nil) {
		t.Fatal("an empty build casts no shadow")
	}
}

func TestDailyIsStableAndVaries(t *testing.T) {
	a := Daily("2026-12-04")
	b := Daily("2026-12-04")
	if !same(bits(a.Front), bits(b.Front)) || !same(bits(a.Side), bits(b.Side)) || !same(bits(a.Top), bits(b.Top)) {
		t.Fatal("the same day changed its shadows")
	}
	if len(puzzles()) < 60 {
		t.Fatalf("only %d unique puzzles", len(puzzles()))
	}
	seen := map[string]bool{}
	for day := 1; day <= 28; day++ {
		date := "2026-12-" + two(day)
		p := Daily(date)
		key := dump(p.Front) + dump(p.Side) + dump(p.Top)
		if seen[key] {
			t.Fatalf("duplicate puzzle on %s", date)
		}
		seen[key] = true
		if !Covers(p, possible(p.Size, bits(p.Front), bits(p.Side), bits(p.Top))) {
			t.Fatalf("%s shadows cannot be covered", date)
		}
	}
}

func two(n int) string {
	if n < 10 {
		return "0" + string(rune('0'+n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

func dump(g [][]int) string {
	s := ""
	for _, row := range g {
		for _, v := range row {
			if v != 0 {
				s += "#"
			} else {
				s += "."
			}
		}
	}
	return s
}
