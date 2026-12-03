package dict

import (
	"bufio"
	"embed"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"

	"github.com/josephkunzleraws-dotcom/letter-duel/internal/game"
)

//go:embed words.txt seeds.txt
var files embed.FS

// Dict is the word list used to deal a rack and to accept guesses.
type Dict struct {
	words []string
	set   map[string]struct{}
	seeds []string
}

// Load reads the embedded word list. Words are common English words of
// 3 to 6 letters. Seeds are frequent 6-letter words the dealer draws from,
// so the rack is always a real word with its letters mixed.
func Load() (*Dict, error) {
	words, err := readLines("words.txt")
	if err != nil {
		return nil, err
	}
	seeds, err := readLines("seeds.txt")
	if err != nil {
		return nil, err
	}
	d := &Dict{
		words: words,
		set:   make(map[string]struct{}, len(words)),
		seeds: seeds,
	}
	for _, w := range words {
		d.set[w] = struct{}{}
	}
	kept := seeds[:0]
	for _, s := range seeds {
		if _, ok := d.set[s]; ok && len(s) == game.MaxLength {
			kept = append(kept, s)
		}
	}
	d.seeds = kept
	if len(d.words) < 1000 || len(d.seeds) < 100 {
		return nil, fmt.Errorf("word list is too small (%d words, %d seeds)", len(d.words), len(d.seeds))
	}
	return d, nil
}

func readLines(name string) ([]string, error) {
	f, err := files.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []string
	s := bufio.NewScanner(f)
	for s.Scan() {
		w := strings.TrimSpace(s.Text())
		if w == "" || strings.HasPrefix(w, "#") {
			continue
		}
		out = append(out, w)
	}
	return out, s.Err()
}

// Contains reports whether word is on the list.
func (d *Dict) Contains(word string) bool {
	_, ok := d.set[word]
	return ok
}

// Solve lists every word on the list that can be spelled from rack,
// longest first.
func (d *Dict) Solve(rack string) []string {
	var out []string
	for _, w := range d.words {
		if len(w) <= len(rack) && game.CanSpell(rack, w) {
			out = append(out, w)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i]) != len(out[j]) {
			return len(out[i]) > len(out[j])
		}
		return out[i] < out[j]
	})
	return out
}

// Deal shuffles a common 6-letter word. It prefers a rack with a
// comfortable number of answers so the round is neither empty nor endless.
func (d *Dict) Deal() (string, []string) {
	n := len(d.seeds)
	if n > 800 {
		n = 800
	}
	bestRack := ""
	var best []string
	bestDist := 1 << 30
	for i := 0; i < 60; i++ {
		seed := d.seeds[rand.IntN(n)]
		answers := d.Solve(seed)
		dist := abs(len(answers) - 20)
		rack := mix(seed)
		if len(answers) >= 12 && len(answers) <= 36 {
			return rack, answers
		}
		if dist < bestDist {
			bestDist = dist
			bestRack = rack
			best = answers
		}
	}
	if bestRack == "" {
		seed := d.seeds[0]
		return mix(seed), d.Solve(seed)
	}
	return bestRack, best
}

func mix(seed string) string {
	b := []byte(seed)
	rand.Shuffle(len(b), func(i, j int) {
		b[i], b[j] = b[j], b[i]
	})
	if string(b) == seed && len(b) > 1 {
		b[0], b[1] = b[1], b[0]
	}
	return string(b)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
