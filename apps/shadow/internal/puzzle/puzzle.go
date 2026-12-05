// Package puzzle builds a daily shadow reconstruction.
//
// A puzzle is a small stack of cubes. The player sees the three orthographic
// shadows and has to place cubes that cast exactly those shadows. Many shapes
// can share a shadow, so the generator keeps a little ambiguity on purpose.
package puzzle

import (
	"math/rand"
	"sync"
	"time"
)

const Size = 4

// Cell is one cube. Y is up. X runs left to right in the front view.
// Z runs from the back of the object toward the front.
type Cell struct {
	X int `json:"x"`
	Y int `json:"y"`
	Z int `json:"z"`
}

// Puzzle is what the player is shown. The hidden shape stays on the server.
type Puzzle struct {
	Date   string  `json:"date"`
	Size   int     `json:"size"`
	Front  [][]int `json:"front"`
	Side   [][]int `json:"side"`
	Top    [][]int `json:"top"`
	Budget int     `json:"budget"`
}

// Daily returns the puzzle for a calendar day, formatted YYYY-MM-DD.
// The same date always returns the same shadows, and nearby days differ.
func Daily(date string) Puzzle {
	list := puzzles()
	n := 0
	if t, err := time.Parse("2006-01-02", date); err == nil {
		epoch := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		n = int(t.Sub(epoch).Hours() / 24)
		if n < 0 {
			n = -n
		}
	}
	p := list[n%len(list)]
	p.Date = date
	p.Budget = MinBlocks(p)
	return p
}

// MinBlocks is the smallest number of cubes that cast exactly these shadows.
func MinBlocks(p Puzzle) int {
	cells := possible(p.Size, bits(p.Front), bits(p.Side), bits(p.Top))
	type pix struct{ kind, a, b int }
	var need []pix
	add := func(kind int, g [][]int) {
		for a, row := range g {
			for b, v := range row {
				if v != 0 {
					need = append(need, pix{kind, a, b})
				}
			}
		}
	}
	add(0, p.Front)
	add(1, p.Side)
	add(2, p.Top)
	index := map[pix]int{}
	for i, px := range need {
		index[px] = i
	}
	cover := make([]uint64, len(cells))
	for i, c := range cells {
		for _, px := range []pix{{0, c.Y, c.X}, {1, c.Y, c.Z}, {2, c.Z, c.X}} {
			if bit, ok := index[px]; ok {
				cover[i] |= 1 << uint(bit)
			}
		}
	}
	var target uint64
	for i := range need {
		target |= 1 << uint(i)
	}
	best := len(cells) + 1
	var walk func(i, used int, got uint64)
	walk = func(i, used int, got uint64) {
		if got == target {
			if used < best {
				best = used
			}
			return
		}
		if i == len(cells) || used >= best {
			return
		}
		walk(i+1, used+1, got|cover[i])
		walk(i+1, used, got)
	}
	if len(cells) > 0 {
		walk(0, 0, 0)
	}
	if best > len(cells) {
		return len(cells)
	}
	return best
}

var (
	once    sync.Once
	catalog []Puzzle
)

func puzzles() []Puzzle {
	once.Do(func() {
		rng := rand.New(rand.NewSource(4))
		seen := map[string]bool{}
		for attempt := 0; len(catalog) < 180 && attempt < 20000; attempt++ {
			count := 5 + rng.Intn(5)
			cells := grow(rng, Size, count)
			if cells == nil || !shaped(cells) {
				continue
			}
			front, side, top := project(Size, cells)
			extra := len(possible(Size, front, side, top)) - len(cells)
			if extra < 2 || extra > 18 || thin(front) || thin(side) || thin(top) {
				continue
			}
			key := shadowKey(front, side, top)
			if seen[key] {
				continue
			}
			seen[key] = true
			catalog = append(catalog, Puzzle{
				Size:  Size,
				Front: grid(front),
				Side:  grid(side),
				Top:   grid(top),
			})
		}
	})
	return catalog
}

func shadowKey(grids ...[][]bool) string {
	s := ""
	for _, g := range grids {
		for _, row := range g {
			for _, on := range row {
				if on {
					s += "1"
				} else {
					s += "0"
				}
			}
		}
		s += "|"
	}
	return s
}

// Covers reports whether cells cast exactly the puzzle's three shadows.
func Covers(p Puzzle, cells []Cell) bool {
	front, side, top := project(p.Size, cells)
	return same(front, bits(p.Front)) && same(side, bits(p.Side)) && same(top, bits(p.Top))
}

func grow(rng *rand.Rand, n, count int) []Cell {
	start := Cell{rng.Intn(n), 0, rng.Intn(n)}
	have := map[Cell]bool{start: true}
	cells := []Cell{start}
	for len(cells) < count {
		from := cells[rng.Intn(len(cells))]
		dirs := []Cell{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
		rng.Shuffle(len(dirs), func(i, j int) { dirs[i], dirs[j] = dirs[j], dirs[i] })
		placed := false
		for _, d := range dirs {
			next := Cell{from.X + d.X, from.Y + d.Y, from.Z + d.Z}
			if next.X < 0 || next.Y < 0 || next.Z < 0 || next.X >= n || next.Y >= n || next.Z >= n {
				continue
			}
			if have[next] {
				continue
			}
			have[next] = true
			cells = append(cells, next)
			placed = true
			break
		}
		if !placed {
			return nil
		}
	}
	return cells
}

func shaped(cells []Cell) bool {
	if len(cells) == 0 {
		return false
	}
	ys := map[int]bool{}
	xs := map[int]bool{}
	zs := map[int]bool{}
	for _, c := range cells {
		ys[c.Y] = true
		xs[c.X] = true
		zs[c.Z] = true
	}
	return len(ys) >= 2 && len(xs) >= 2 && len(zs) >= 2
}

func thin(g [][]bool) bool {
	filled := 0
	for _, row := range g {
		for _, on := range row {
			if on {
				filled++
			}
		}
	}
	return filled < 3
}

func project(n int, cells []Cell) (front, side, top [][]bool) {
	front = blank(n)
	side = blank(n)
	top = blank(n)
	for _, c := range cells {
		if c.X < 0 || c.Y < 0 || c.Z < 0 || c.X >= n || c.Y >= n || c.Z >= n {
			continue
		}
		front[c.Y][c.X] = true
		side[c.Y][c.Z] = true
		top[c.Z][c.X] = true
	}
	return front, side, top
}

func possible(n int, front, side, top [][]bool) []Cell {
	var out []Cell
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if !front[y][x] {
				continue
			}
			for z := 0; z < n; z++ {
				if side[y][z] && top[z][x] {
					out = append(out, Cell{x, y, z})
				}
			}
		}
	}
	return out
}

func blank(n int) [][]bool {
	g := make([][]bool, n)
	for i := range g {
		g[i] = make([]bool, n)
	}
	return g
}

func grid(g [][]bool) [][]int {
	out := make([][]int, len(g))
	for y := range g {
		out[y] = make([]int, len(g[y]))
		for x, on := range g[y] {
			if on {
				out[y][x] = 1
			}
		}
	}
	return out
}

func bits(g [][]int) [][]bool {
	out := make([][]bool, len(g))
	for y := range g {
		out[y] = make([]bool, len(g[y]))
		for x, v := range g[y] {
			out[y][x] = v != 0
		}
	}
	return out
}

func same(a, b [][]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for y := range a {
		if len(a[y]) != len(b[y]) {
			return false
		}
		for x := range a[y] {
			if a[y][x] != b[y][x] {
				return false
			}
		}
	}
	return true
}
