package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"overlap/internal/game"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("run not found")
var ErrFinished = errors.New("run already finished")
var ErrRound = errors.New("play the rounds in order")

type Run struct {
	Code       string              `json:"code"`
	Name       string              `json:"name"`
	Day        string              `json:"day"`
	CreatedAt  time.Time           `json:"createdAt"`
	FinishedAt *time.Time          `json:"finishedAt,omitempty"`
	Score      int                 `json:"score"`
	Prompts    []game.PublicPrompt `json:"prompts"`
	Answers    []Saved             `json:"answers"`
	Done       bool                `json:"done"`
}

type Saved struct {
	Round int `json:"round"`
	game.Result
	PromptID string `json:"promptId"`
	A        string `json:"a"`
	B        string `json:"b"`
}

type BoardEntry struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
	Code  string `json:"code"`
}

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	statements := []string{
		`PRAGMA journal_mode = WAL`,
		`PRAGMA busy_timeout = 5000`,
		`CREATE TABLE IF NOT EXISTS runs (
			code TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			day TEXT NOT NULL,
			prompt_ids TEXT NOT NULL,
			created_at TEXT NOT NULL,
			finished_at TEXT,
			score INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS answers (
			code TEXT NOT NULL,
			round INTEGER NOT NULL,
			prompt_id TEXT NOT NULL,
			raw TEXT NOT NULL,
			canonical TEXT NOT NULL,
			recognized INTEGER NOT NULL,
			empty INTEGER NOT NULL,
			tier TEXT NOT NULL,
			points INTEGER NOT NULL,
			examples TEXT NOT NULL,
			PRIMARY KEY (code, round)
		)`,
		`CREATE INDEX IF NOT EXISTS runs_day ON runs (day)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Rename(code, name string) error {
	res, err := s.db.Exec(`UPDATE runs SET name = ? WHERE code = ?`, name, code)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) Create(code, name, day string, prompts []game.Prompt) (Run, error) {
	ids := make([]string, len(prompts))
	for i, prompt := range prompts {
		ids[i] = prompt.ID
	}
	_, err := s.db.Exec(
		`INSERT INTO runs (code, name, day, prompt_ids, created_at, score) VALUES (?, ?, ?, ?, ?, 0)`,
		code, name, day, strings.Join(ids, ","), time.Now().UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return Run{}, err
	}
	return s.Get(code)
}

func (s *Store) Answer(code string, round int, result game.Result) (Run, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Run{}, err
	}
	defer tx.Rollback()

	var promptIDs, finished sql.NullString
	var score int
	err = tx.QueryRow(`SELECT prompt_ids, finished_at, score FROM runs WHERE code = ?`, code).Scan(&promptIDs, &finished, &score)
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, ErrNotFound
	}
	if err != nil {
		return Run{}, err
	}
	if finished.Valid {
		return Run{}, ErrFinished
	}
	ids := strings.Split(promptIDs.String, ",")
	if round < 0 || round >= len(ids) {
		return Run{}, ErrRound
	}
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM answers WHERE code = ?`, code).Scan(&count); err != nil {
		return Run{}, err
	}
	if count != round {
		return Run{}, ErrRound
	}
	examples := strings.Join(result.Examples, "|")
	recognized, empty := 0, 0
	if result.Recognized {
		recognized = 1
	}
	if result.Empty {
		empty = 1
	}
	if _, err := tx.Exec(
		`INSERT INTO answers (code, round, prompt_id, raw, canonical, recognized, empty, tier, points, examples) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		code, round, ids[round], result.Raw, result.Canonical, recognized, empty, result.Tier, result.Points, examples,
	); err != nil {
		return Run{}, err
	}
	score += result.Points
	var finishedAt any
	if round == len(ids)-1 {
		finishedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if _, err := tx.Exec(`UPDATE runs SET score = ?, finished_at = COALESCE(?, finished_at) WHERE code = ?`, score, finishedAt, code); err != nil {
		return Run{}, err
	}
	if err := tx.Commit(); err != nil {
		return Run{}, err
	}
	return s.Get(code)
}

func (s *Store) Get(code string) (Run, error) {
	var run Run
	var ids, created string
	var finished sql.NullString
	err := s.db.QueryRow(
		`SELECT code, name, day, prompt_ids, created_at, finished_at, score FROM runs WHERE code = ?`, code,
	).Scan(&run.Code, &run.Name, &run.Day, &ids, &created, &finished, &run.Score)
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, ErrNotFound
	}
	if err != nil {
		return Run{}, err
	}
	run.CreatedAt, err = time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return Run{}, err
	}
	if finished.Valid {
		t, err := time.Parse(time.RFC3339Nano, finished.String)
		if err != nil {
			return Run{}, err
		}
		run.FinishedAt = &t
		run.Done = true
	}
	for _, id := range strings.Split(ids, ",") {
		prompt, ok := game.ByID(id)
		if !ok {
			return Run{}, fmt.Errorf("unknown prompt %s", id)
		}
		run.Prompts = append(run.Prompts, game.PublicPrompt{ID: prompt.ID, A: prompt.A, B: prompt.B, Line: prompt.Line})
	}
	rows, err := s.db.Query(
		`SELECT round, prompt_id, raw, canonical, recognized, empty, tier, points, examples FROM answers WHERE code = ? ORDER BY round`,
		code,
	)
	if err != nil {
		return Run{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var saved Saved
		var recognized, empty int
		var examples string
		if err := rows.Scan(&saved.Round, &saved.PromptID, &saved.Raw, &saved.Canonical, &recognized, &empty, &saved.Tier, &saved.Points, &examples); err != nil {
			return Run{}, err
		}
		saved.Recognized = recognized == 1
		saved.Empty = empty == 1
		if examples != "" {
			saved.Examples = strings.Split(examples, "|")
		}
		if saved.Round >= 0 && saved.Round < len(run.Prompts) {
			saved.A = run.Prompts[saved.Round].A
			saved.B = run.Prompts[saved.Round].B
		}
		run.Answers = append(run.Answers, saved)
	}
	if run.Answers == nil {
		run.Answers = []Saved{}
	}
	return run, rows.Err()
}

func (s *Store) Board(day string) ([]BoardEntry, error) {
	rows, err := s.db.Query(
		`SELECT name, score, code FROM runs WHERE day = ? AND finished_at IS NOT NULL ORDER BY score DESC, finished_at ASC LIMIT 20`,
		day,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	board := []BoardEntry{}
	for rows.Next() {
		var entry BoardEntry
		if err := rows.Scan(&entry.Name, &entry.Score, &entry.Code); err != nil {
			return nil, err
		}
		board = append(board, entry)
	}
	return board, rows.Err()
}
