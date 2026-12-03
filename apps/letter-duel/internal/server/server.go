package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/josephkunzleraws-dotcom/letter-duel/internal/dict"
	"github.com/josephkunzleraws-dotcom/letter-duel/internal/game"
	"github.com/josephkunzleraws-dotcom/letter-duel/internal/store"
	"github.com/josephkunzleraws-dotcom/letter-duel/internal/web"
)

const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// Config sets the round clock. A zero Round means 90 seconds.
// Countdown may be zero, which starts the round as soon as the second player joins.
type Config struct {
	Round     time.Duration
	Countdown time.Duration
	Now       func() time.Time
}

// Server is the HTTP API and the page.
type Server struct {
	store     *store.Store
	dict      *dict.Dict
	round     time.Duration
	countdown time.Duration
	now       func() time.Time
}

func New(st *store.Store, words *dict.Dict, cfg Config) *Server {
	if cfg.Round <= 0 {
		cfg.Round = 90 * time.Second
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Server{store: st, dict: words, round: cfg.Round, countdown: cfg.Countdown, now: cfg.Now}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok\n")
	})
	mux.HandleFunc("POST /api/games", s.create)
	mux.HandleFunc("POST /api/games/{code}/join", s.join)
	mux.HandleFunc("GET /api/games/{code}", s.get)
	mux.HandleFunc("POST /api/games/{code}/words", s.submit)
	mux.HandleFunc("GET /", s.page)
	return mux
}

func (s *Server) page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(web.Page)
}

type nameBody struct {
	Name string `json:"name"`
}

type wordBody struct {
	PlayerID string `json:"playerId"`
	Word     string `json:"word"`
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var body nameBody
	if err := readJSON(w, r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "Could not read that")
		return
	}
	code, id, err := s.store.Create(r.Context(), body.Name, s.now())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "Could not start a game")
		return
	}
	s.writeState(w, r, code, id)
}

func (s *Server) join(w http.ResponseWriter, r *http.Request) {
	code, err := cleanCode(r.PathValue("code"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var body nameBody
	if err := readJSON(w, r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "Could not read that")
		return
	}
	id, err := s.store.Join(r.Context(), code, body.Name, s.dict.Deal, s.countdown, s.round, s.now())
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	s.writeState(w, r, code, id)
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	code, err := cleanCode(r.PathValue("code"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	playerID := strings.TrimSpace(r.URL.Query().Get("player"))
	if playerID == "" {
		writeErr(w, http.StatusBadRequest, "Missing player")
		return
	}
	s.writeState(w, r, code, playerID)
}

func (s *Server) submit(w http.ResponseWriter, r *http.Request) {
	code, err := cleanCode(r.PathValue("code"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var body wordBody
	if err := readJSON(w, r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "Could not read that")
		return
	}
	word, err := game.Normalize(body.Word)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	g, err := s.store.Load(r.Context(), code)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if _, ok := findPlayer(g, body.PlayerID); !ok {
		writeErr(w, http.StatusNotFound, store.ErrPlayer.Error())
		return
	}
	switch statusOf(g, s.now()) {
	case "waiting":
		writeErr(w, http.StatusBadRequest, "Waiting for the other player")
		return
	case "countdown":
		writeErr(w, http.StatusBadRequest, "Hold on, the clock has not started")
		return
	case "finished":
		writeErr(w, http.StatusBadRequest, "The round is over")
		return
	}
	if !game.CanSpell(g.Letters, word) {
		writeErr(w, http.StatusBadRequest, "Use only the letters on the table")
		return
	}
	if !s.dict.Contains(word) {
		writeErr(w, http.StatusBadRequest, "Not in the word list")
		return
	}
	if err := s.store.Submit(r.Context(), code, body.PlayerID, word, game.Points(word), s.now()); err != nil {
		if errors.Is(err, store.ErrPhase) {
			s.writePhase(w, r, code)
			return
		}
		writeStoreErr(w, err)
		return
	}
	s.writeState(w, r, code, body.PlayerID)
}

func (s *Server) writePhase(w http.ResponseWriter, r *http.Request, code string) {
	g, err := s.store.Load(r.Context(), code)
	if err != nil {
		writeErr(w, http.StatusBadRequest, store.ErrPhase.Error())
		return
	}
	switch statusOf(g, s.now()) {
	case "waiting":
		writeErr(w, http.StatusBadRequest, "Waiting for the other player")
	case "countdown":
		writeErr(w, http.StatusBadRequest, "Hold on, the clock has not started")
	case "finished":
		writeErr(w, http.StatusBadRequest, "The round is over")
	default:
		writeErr(w, http.StatusBadRequest, store.ErrPhase.Error())
	}
}

func (s *Server) writeState(w http.ResponseWriter, r *http.Request, code, playerID string) {
	view, err := s.view(r.Context(), code, playerID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

type wordJSON struct {
	Word   string `json:"word"`
	Points int    `json:"points"`
}

type sideJSON struct {
	Name      string     `json:"name"`
	Score     int        `json:"score"`
	WordCount int        `json:"wordCount"`
	Words     []wordJSON `json:"words"`
}

type stateJSON struct {
	PlayerID   string    `json:"playerId"`
	Code       string    `json:"code"`
	Status     string    `json:"status"`
	Letters    []string  `json:"letters"`
	You        sideJSON  `json:"you"`
	Opponent   *sideJSON `json:"opponent"`
	StartsAt   int64     `json:"startsAt"`
	EndsAt     int64     `json:"endsAt"`
	ServerNow  int64     `json:"serverNow"`
	DurationMs int64     `json:"durationMs"`
	Possible   int       `json:"possible"`
	Missed     []string  `json:"missed,omitempty"`
}

func (s *Server) view(ctx context.Context, code, playerID string) (stateJSON, error) {
	g, err := s.store.Load(ctx, code)
	if err != nil {
		return stateJSON{}, err
	}
	you, ok := findPlayer(g, playerID)
	if !ok {
		return stateJSON{}, store.ErrPlayer
	}
	now := s.now()
	status := statusOf(g, now)
	reveal := status == "finished"
	out := stateJSON{
		PlayerID:   playerID,
		Code:       g.Code,
		Status:     status,
		Letters:    lettersOf(g.Letters, status),
		You:        sideOf(you, true),
		StartsAt:   millis(g.StartsAt),
		EndsAt:     millis(g.EndsAt),
		ServerNow:  now.UnixMilli(),
		DurationMs: s.round.Milliseconds(),
		Possible:   possibleOf(g, status),
	}
	if other, ok := opponent(g, playerID); ok {
		side := sideOf(other, reveal)
		out.Opponent = &side
	}
	if reveal {
		out.Missed = missed(g)
	}
	return out, nil
}

func sideOf(p store.Player, revealWords bool) sideJSON {
	side := sideJSON{
		Name:      p.Name,
		WordCount: len(p.Finds),
		Words:     []wordJSON{},
	}
	for _, f := range p.Finds {
		side.Score += f.Points
		if revealWords {
			side.Words = append(side.Words, wordJSON{Word: f.Word, Points: f.Points})
		}
	}
	if !revealWords {
		side.Words = nil
	}
	return side
}

func lettersOf(letters, status string) []string {
	if status == "waiting" || letters == "" {
		return []string{}
	}
	out := make([]string, len(letters))
	for i := 0; i < len(letters); i++ {
		out[i] = strings.ToUpper(letters[i : i+1])
	}
	return out
}

func possibleOf(g store.Game, status string) int {
	if status == "waiting" {
		return 0
	}
	return len(g.Answers)
}

func missed(g store.Game) []string {
	found := map[string]bool{}
	for _, p := range g.Players {
		for _, f := range p.Finds {
			found[f.Word] = true
		}
	}
	var out []string
	for _, w := range g.Answers {
		if !found[w] {
			out = append(out, w)
		}
	}
	if out == nil {
		out = []string{}
	}
	return out
}

func findPlayer(g store.Game, id string) (store.Player, bool) {
	for _, p := range g.Players {
		if p.ID == id {
			return p, true
		}
	}
	return store.Player{}, false
}

func opponent(g store.Game, id string) (store.Player, bool) {
	for _, p := range g.Players {
		if p.ID != id {
			return p, true
		}
	}
	return store.Player{}, false
}

func statusOf(g store.Game, now time.Time) string {
	if len(g.Players) < 2 || g.Letters == "" {
		return "waiting"
	}
	if now.Before(g.StartsAt) {
		return "countdown"
	}
	if !now.Before(g.EndsAt) {
		return "finished"
	}
	return "playing"
}

func millis(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

func cleanCode(raw string) (string, error) {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if len(code) != 4 {
		return "", errors.New("The game code is 4 characters")
	}
	for _, r := range code {
		if !strings.ContainsRune(codeAlphabet, r) {
			return "", errors.New("That code uses a character this game skips")
		}
	}
	return code, nil
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<14)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeStoreErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrPlayer):
		writeErr(w, http.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrFull):
		writeErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, store.ErrDuplicate), errors.Is(err, store.ErrTaken), errors.Is(err, store.ErrPhase):
		writeErr(w, http.StatusBadRequest, err.Error())
	default:
		writeErr(w, http.StatusInternalServerError, "Something went wrong")
	}
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
