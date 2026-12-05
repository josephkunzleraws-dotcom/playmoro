package game

import (
	_ "embed"
	"encoding/json"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const (
	Rounds  = 7
	Seconds = 30
)

var points = map[string]int{
	"obvious":  10,
	"familiar": 30,
	"uncommon": 60,
	"deep":     100,
}

type Prompt struct {
	ID        string   `json:"id"`
	A         string   `json:"a"`
	B         string   `json:"b"`
	Line      string   `json:"line"`
	Spotlight []string `json:"spotlight"`
	Answers   []Answer `json:"answers"`
}

type Answer struct {
	Text    string   `json:"text"`
	Tier    string   `json:"tier"`
	Aliases []string `json:"aliases"`
}

type PublicPrompt struct {
	ID   string `json:"id"`
	A    string `json:"a"`
	B    string `json:"b"`
	Line string `json:"line"`
}

type Result struct {
	Recognized bool     `json:"recognized"`
	Empty      bool     `json:"empty"`
	Raw        string   `json:"raw"`
	Canonical  string   `json:"canonical,omitempty"`
	Tier       string   `json:"tier,omitempty"`
	Points     int      `json:"points"`
	Examples   []string `json:"examples,omitempty"`
}

//go:embed prompts.json
var promptFile []byte

//go:embed days.json
var dayFile []byte

type DayPlan struct {
	Title string   `json:"title"`
	IDs   []string `json:"ids"`
}

type DayCard struct {
	Date  string `json:"date"`
	Title string `json:"title"`
	Today bool   `json:"today"`
}

var catalog []Prompt
var plans []DayPlan

func init() {
	if err := json.Unmarshal(promptFile, &catalog); err != nil {
		panic(err)
	}
	if err := json.Unmarshal(dayFile, &plans); err != nil {
		panic(err)
	}
	if len(plans) < 30 {
		panic("need at least 30 overlap days")
	}
	for _, plan := range plans {
		if len(plan.IDs) != Rounds {
			panic("day " + plan.Title + " needs 7 prompts")
		}
		for _, id := range plan.IDs {
			if _, ok := ByID(id); !ok {
				panic("unknown prompt " + id)
			}
		}
	}
}

func Daily(day string) []Prompt {
	plan := plans[indexFor(day)]
	out := make([]Prompt, 0, len(plan.IDs))
	for _, id := range plan.IDs {
		prompt, ok := ByID(id)
		if !ok {
			continue
		}
		out = append(out, prompt)
	}
	return out
}

func Title(day string) string {
	return plans[indexFor(day)].Title
}

// Archive lists the thirty days ending on today, newest first.
func Archive(today string) []DayCard {
	start, err := time.Parse("2006-01-02", today)
	if err != nil {
		start = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	out := make([]DayCard, 30)
	for i := 0; i < 30; i++ {
		date := start.AddDate(0, 0, -i).Format("2006-01-02")
		out[i] = DayCard{Date: date, Title: Title(date), Today: i == 0}
	}
	return out
}

// Playable reports whether day is today or one of the previous 29 days.
func Playable(today, day string) bool {
	a, errA := time.Parse("2006-01-02", today)
	b, errB := time.Parse("2006-01-02", day)
	if errA != nil || errB != nil {
		return false
	}
	delta := int(a.Sub(b).Hours() / 24)
	return delta >= 0 && delta < 30
}

func indexFor(day string) int {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return 0
	}
	epoch := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	n := int(t.Sub(epoch).Hours() / 24)
	if n < 0 {
		n = -n
	}
	return n % len(plans)
}

func ByID(id string) (Prompt, bool) {
	for _, prompt := range catalog {
		if prompt.ID == id {
			return prompt, true
		}
	}
	return Prompt{}, false
}

func Publish(prompts []Prompt) []PublicPrompt {
	out := make([]PublicPrompt, len(prompts))
	for i, prompt := range prompts {
		out[i] = PublicPrompt{ID: prompt.ID, A: prompt.A, B: prompt.B, Line: prompt.Line}
	}
	return out
}

func Grade(prompt Prompt, raw string) Result {
	query := Norm(raw)
	if query == "" {
		return Result{Empty: true}
	}
	trimmed := strings.TrimSpace(raw)
	for _, answer := range prompt.Answers {
		names := append([]string{answer.Text}, answer.Aliases...)
		for _, name := range names {
			if Norm(name) == query {
				return accepted(answer, trimmed)
			}
		}
	}
	for i := range prompt.Answers {
		answer := &prompt.Answers[i]
		names := append([]string{answer.Text}, answer.Aliases...)
		for _, name := range names {
			normalized := Norm(name)
			if len([]rune(normalized)) < 5 {
				continue
			}
			if editDistance(query, normalized) == 1 {
				return accepted(*answer, trimmed)
			}
		}
	}
	return Result{Raw: trimmed, Examples: examples(prompt)}
}

func accepted(answer Answer, raw string) Result {
	return Result{
		Recognized: true,
		Raw:        raw,
		Canonical:  answer.Text,
		Tier:       answer.Tier,
		Points:     points[answer.Tier],
	}
}

func examples(prompt Prompt) []string {
	if len(prompt.Spotlight) > 0 {
		return append([]string(nil), prompt.Spotlight...)
	}
	limit := 5
	if len(prompt.Answers) < limit {
		limit = len(prompt.Answers)
	}
	out := make([]string, limit)
	for i := 0; i < limit; i++ {
		out[i] = prompt.Answers[i].Text
	}
	return out
}

func Norm(value string) string {
	decomposed := norm.NFKD.String(strings.ToLower(value))
	var b strings.Builder
	b.Grow(len(decomposed))
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		switch {
		case r == '&':
			b.WriteString(" and ")
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func editDistance(left, right string) int {
	lr := []rune(left)
	rr := []rune(right)
	if abs(len(lr)-len(rr)) > 1 {
		return 9
	}
	row := make([]int, len(rr)+1)
	for i := range row {
		row[i] = i
	}
	for i := 1; i <= len(lr); i++ {
		previous := i - 1
		row[0] = i
		for j := 1; j <= len(rr); j++ {
			saved := row[j]
			cost := 1
			if lr[i-1] == rr[j-1] {
				cost = 0
			}
			row[j] = min(previous+cost, row[j]+1, row[j-1]+1)
			previous = saved
		}
	}
	return row[len(rr)]
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
