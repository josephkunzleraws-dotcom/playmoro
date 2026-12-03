package game

import (
	"errors"
	"strings"
	"unicode"
)

const (
	MinLength = 3
	MaxLength = 6
)

// Points rewards longer words. A six-letter word is worth more than
// several short ones, so the full rack is the prize.
func Points(word string) int {
	switch len(word) {
	case 3:
		return 100
	case 4:
		return 400
	case 5:
		return 800
	case 6:
		return 1600
	default:
		return 0
	}
}

// Normalize lowercases a guess and checks that it is 3 to 6 letters.
func Normalize(raw string) (string, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return "", errors.New("Type a word")
	}
	for _, r := range raw {
		if r < 'a' || r > 'z' {
			return "", errors.New("Letters only")
		}
	}
	if len(raw) < MinLength || len(raw) > MaxLength {
		return "", errors.New("Words are 3 to 6 letters")
	}
	return raw, nil
}

// CanSpell reports whether word can be built from rack without reusing
// a letter more times than it appears.
func CanSpell(rack, word string) bool {
	var have [26]int
	for i := 0; i < len(rack); i++ {
		ch := rack[i]
		if ch < 'a' || ch > 'z' {
			return false
		}
		have[ch-'a']++
	}
	for i := 0; i < len(word); i++ {
		ch := word[i]
		if ch < 'a' || ch > 'z' {
			return false
		}
		have[ch-'a']--
		if have[ch-'a'] < 0 {
			return false
		}
	}
	return true
}

// CleanName trims a display name and falls back when it is empty.
func CleanName(raw, fallback string) string {
	var b strings.Builder
	b.Grow(len(raw))
	prevSpace := false
	for _, r := range strings.TrimSpace(raw) {
		if unicode.IsControl(r) {
			continue
		}
		if unicode.IsSpace(r) {
			if prevSpace || b.Len() == 0 {
				continue
			}
			b.WriteByte(' ')
			prevSpace = true
			continue
		}
		b.WriteRune(r)
		prevSpace = false
	}
	name := strings.TrimSpace(b.String())
	runes := []rune(name)
	if len(runes) > 16 {
		name = strings.TrimSpace(string(runes[:16]))
	}
	if name == "" {
		return fallback
	}
	return name
}
