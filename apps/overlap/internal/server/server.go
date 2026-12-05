package server

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"overlap/internal/game"
	"overlap/internal/store"
)

type Server struct {
	store *store.Store
	now   func() time.Time
	files fs.FS
}

func New(st *store.Store, files fs.FS) *Server {
	return &Server{store: st, now: time.Now, files: files}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/today", s.today)
	mux.HandleFunc("POST /api/runs", s.create)
	mux.HandleFunc("GET /api/runs/{code}", s.get)
	mux.HandleFunc("POST /api/runs/{code}/name", s.rename)
	mux.HandleFunc("POST /api/runs/{code}/answers", s.answer)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
	})
	if s.files != nil {
		mux.Handle("/", spa(s.files))
	}
	return mux
}

func (s *Server) today(w http.ResponseWriter, r *http.Request) {
	today := s.day()
	day := r.URL.Query().Get("day")
	if day == "" {
		day = today
	} else if !game.Playable(today, day) {
		writeError(w, http.StatusBadRequest, errors.New("that day is not in the last 30"))
		return
	}
	board, err := s.store.Board(day)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"day":     day,
		"today":   today,
		"board":   board,
		"archive": game.Archive(today),
	})
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
		Day  string `json:"day"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, errors.New("send a name"))
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = "Player"
	}
	if utf8.RuneCountInString(name) > 24 {
		writeError(w, http.StatusBadRequest, errors.New("name is too long"))
		return
	}
	code, err := newCode()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	day := s.day()
	if body.Day != "" {
		if !game.Playable(day, body.Day) {
			writeError(w, http.StatusBadRequest, errors.New("that day is not in the last 30"))
			return
		}
		day = body.Day
	}
	run, err := s.store.Create(code, name, day, game.Daily(day))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, run)
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	run, err := s.store.Get(r.PathValue("code"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (s *Server) rename(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, errors.New("send a name"))
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = "Player"
	}
	if utf8.RuneCountInString(name) > 24 {
		writeError(w, http.StatusBadRequest, errors.New("name is too long"))
		return
	}
	code := r.PathValue("code")
	if err := s.store.Rename(code, name); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	run, err := s.store.Get(code)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (s *Server) answer(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Answer string `json:"answer"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2048)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, errors.New("send an answer"))
		return
	}
	if utf8.RuneCountInString(body.Answer) > 80 {
		writeError(w, http.StatusBadRequest, errors.New("answer is too long"))
		return
	}
	code := r.PathValue("code")
	current, err := s.store.Get(code)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	round := len(current.Answers)
	if round >= len(current.Prompts) {
		writeError(w, http.StatusConflict, store.ErrFinished)
		return
	}
	prompt, ok := game.ByID(current.Prompts[round].ID)
	if !ok {
		writeError(w, http.StatusInternalServerError, errors.New("missing prompt"))
		return
	}
	run, err := s.store.Answer(code, round, game.Grade(prompt, body.Answer))
	if errors.Is(err, store.ErrRound) || errors.Is(err, store.ErrFinished) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (s *Server) day() string {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		loc = time.UTC
	}
	return s.now().In(loc).Format("2006-01-02")
}

func newCode() (string, error) {
	const alphabet = "abcdefghjkmnpqrstuvwxyz23456789"
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	for i, b := range buf {
		buf[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(buf), nil
}

func spa(files fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(files))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			name := strings.TrimPrefix(r.URL.Path, "/")
			if f, err := files.Open(name); err == nil {
				f.Close()
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		fileServer.ServeHTTP(w, r2)
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
