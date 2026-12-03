package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/josephkunzleraws-dotcom/letter-duel/internal/dict"
	"github.com/josephkunzleraws-dotcom/letter-duel/internal/game"
	"github.com/josephkunzleraws-dotcom/letter-duel/internal/store"
)

func TestMatch(t *testing.T) {
	words, err := dict.Load()
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(t.TempDir() + "/game.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })

	now := time.Date(2026, 12, 2, 20, 0, 0, 0, time.UTC)
	srv := New(st, words, Config{
		Round:     time.Minute,
		Countdown: 0,
		Now:       func() time.Time { return now },
	})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	page, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(page.Body)
	page.Body.Close()
	if page.StatusCode != 200 || !bytes.Contains(body, []byte("New game")) {
		t.Fatalf("page status %d", page.StatusCode)
	}
	health, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	health.Body.Close()
	if health.StatusCode != 200 {
		t.Fatalf("health %d", health.StatusCode)
	}

	host := postJSON(t, ts.URL+"/api/games", `{"name":"Ada Lovelace"}`)
	if host.Status != "waiting" || len(host.Letters) != 0 || host.Opponent != nil {
		t.Fatalf("host waiting state: %+v", host)
	}
	if host.You.Name != "Ada Lovelace" {
		t.Fatalf("name %q", host.You.Name)
	}

	guest := postJSON(t, ts.URL+"/api/games/"+host.Code+"/join", `{"name":"Bea"}`)
	if guest.Status != "playing" || len(guest.Letters) != 6 {
		t.Fatalf("guest start: status %s letters %v", guest.Status, guest.Letters)
	}
	if guest.Opponent == nil || guest.Opponent.Name != "Ada Lovelace" {
		t.Fatalf("opponent: %+v", guest.Opponent)
	}
	again := getJSON(t, ts.URL+"/api/games/"+host.Code+"?player="+host.PlayerID)
	if strings.Join(again.Letters, "") != strings.Join(guest.Letters, "") {
		t.Fatalf("racks differ %v vs %v", again.Letters, guest.Letters)
	}

	rack := strings.ToLower(strings.Join(guest.Letters, ""))
	answers := words.Solve(rack)
	if len(answers) == 0 {
		t.Fatal("no answers")
	}
	word := answers[0]
	scored := postJSON(t, ts.URL+"/api/games/"+host.Code+"/words", `{"playerId":"`+host.PlayerID+`","word":"`+word+`"}`)
	if scored.You.Score != game.Points(word) || scored.You.WordCount != 1 {
		t.Fatalf("score %+v want %d", scored.You, game.Points(word))
	}
	hidden := getJSON(t, ts.URL+"/api/games/"+host.Code+"?player="+guest.PlayerID)
	raw, _ := json.Marshal(hidden)
	if strings.Contains(string(raw), `"word":"`+word+`"`) {
		t.Fatalf("opponent could see %s in %s", word, raw)
	}
	if hidden.Opponent == nil || hidden.Opponent.Score != game.Points(word) || hidden.Opponent.WordCount != 1 {
		t.Fatalf("hidden score: %+v", hidden.Opponent)
	}

	dup := postRaw(t, ts.URL+"/api/games/"+host.Code+"/words", `{"playerId":"`+host.PlayerID+`","word":"`+word+`"}`)
	if dup.StatusCode != 400 || !strings.Contains(dup.Body, "You already have") {
		t.Fatalf("duplicate: %d %s", dup.StatusCode, dup.Body)
	}
	taken := postRaw(t, ts.URL+"/api/games/"+host.Code+"/words", `{"playerId":"`+guest.PlayerID+`","word":"`+word+`"}`)
	if taken.StatusCode != 400 || !strings.Contains(taken.Body, "took") {
		t.Fatalf("taken: %d %s", taken.StatusCode, taken.Body)
	}
	guestAfter := getJSON(t, ts.URL+"/api/games/"+host.Code+"?player="+guest.PlayerID)
	if guestAfter.You.Score != 0 || guestAfter.You.WordCount != 0 {
		t.Fatalf("guest scored a taken word: %+v", guestAfter.You)
	}
	if guestAfter.Opponent == nil || guestAfter.Opponent.Score != game.Points(word) {
		t.Fatalf("host score changed: %+v", guestAfter.Opponent)
	}
	bad := postRaw(t, ts.URL+"/api/games/"+host.Code+"/words", `{"playerId":"`+host.PlayerID+`","word":"qqqq"}`)
	if bad.StatusCode != 400 {
		t.Fatalf("bad word: %d %s", bad.StatusCode, bad.Body)
	}

	third := postRaw(t, ts.URL+"/api/games/"+host.Code+"/join", `{"name":"Cam"}`)
	if third.StatusCode != 409 {
		t.Fatalf("third player: %d %s", third.StatusCode, third.Body)
	}

	now = now.Add(2 * time.Minute)
	done := getJSON(t, ts.URL+"/api/games/"+host.Code+"?player="+guest.PlayerID)
	if done.Status != "finished" {
		t.Fatalf("status %s", done.Status)
	}
	found := false
	for _, w := range done.Opponent.Words {
		if w.Word == word {
			found = true
		}
	}
	if !found {
		t.Fatalf("finished view hid %s: %+v", word, done.Opponent.Words)
	}
	late := postRaw(t, ts.URL+"/api/games/"+host.Code+"/words", `{"playerId":"`+guest.PlayerID+`","word":"cat"}`)
	if late.StatusCode != 400 || !strings.Contains(late.Body, "over") {
		t.Fatalf("late word: %d %s", late.StatusCode, late.Body)
	}
}

type clientState struct {
	PlayerID string   `json:"playerId"`
	Code     string   `json:"code"`
	Status   string   `json:"status"`
	Letters  []string `json:"letters"`
	You      side     `json:"you"`
	Opponent *side    `json:"opponent"`
	Missed   []string `json:"missed"`
}

type side struct {
	Name      string `json:"name"`
	Score     int    `json:"score"`
	WordCount int    `json:"wordCount"`
	Words     []struct {
		Word   string `json:"word"`
		Points int    `json:"points"`
	} `json:"words"`
}

func postJSON(t *testing.T, url, body string) clientState {
	t.Helper()
	res := postRaw(t, url, body)
	if res.StatusCode != 200 {
		t.Fatalf("POST %s -> %d %s", url, res.StatusCode, res.Body)
	}
	var st clientState
	if err := json.Unmarshal([]byte(res.Body), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

func getJSON(t *testing.T, url string) clientState {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		t.Fatalf("GET %s -> %d %s", url, res.StatusCode, raw)
	}
	var st clientState
	if err := json.Unmarshal(raw, &st); err != nil {
		t.Fatal(err)
	}
	return st
}

type rawResponse struct {
	StatusCode int
	Body       string
}

func postRaw(t *testing.T, url, body string) rawResponse {
	t.Helper()
	res, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return rawResponse{StatusCode: res.StatusCode, Body: string(raw)}
}
