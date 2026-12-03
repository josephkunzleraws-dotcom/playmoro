package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/josephkunzleraws-dotcom/letter-duel/internal/game"
	_ "modernc.org/sqlite"
)

const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

var (
	ErrNotFound  = errors.New("No game with that code")
	ErrFull      = errors.New("That game already has two players")
	ErrPlayer    = errors.New("You are not in this game")
	ErrDuplicate = errors.New("You already have that word")
	ErrTaken     = errors.New("The other player already took that word")
	ErrPhase     = errors.New("The round is not open")
)

// Game is one table: a shared rack and up to two players.
type Game struct {
	Code     string
	Letters  string
	Answers  []string
	StartsAt time.Time
	EndsAt   time.Time
	Players  []Player
}

// Player is a seat at the table.
type Player struct {
	ID    string
	Name  string
	Seat  int
	Finds []Find
}

// Find is a word a player has locked in.
type Find struct {
	Word   string
	Points int
}

// Store is the SQLite database shared by both players.
type Store struct {
	db *sql.DB
}

// Open creates the database file and schema. Parent directories are created.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA busy_timeout = 5000`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA journal_mode = WAL`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		db.Close()
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS games (
  code TEXT PRIMARY KEY,
  letters TEXT NOT NULL DEFAULT '',
  answers TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  starts_at INTEGER NOT NULL DEFAULT 0,
  ends_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS players (
  id TEXT PRIMARY KEY,
  game_code TEXT NOT NULL REFERENCES games(code),
  name TEXT NOT NULL,
  seat INTEGER NOT NULL CHECK (seat IN (1, 2)),
  UNIQUE (game_code, seat)
);
CREATE TABLE IF NOT EXISTS finds (
  game_code TEXT NOT NULL,
  player_id TEXT NOT NULL REFERENCES players(id),
  word TEXT NOT NULL,
  points INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (game_code, word)
);`)
	if err != nil {
		return err
	}
	return s.claimWordsOnce()
}

// claimWordsOnce rebuilds an older finds table whose key allowed both
// players to score the same word. The first row kept is the one inserted first.
func (s *Store) claimWordsOnce() error {
	var ddl string
	if err := s.db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'finds'`).Scan(&ddl); err != nil {
		return err
	}
	if strings.Contains(ddl, "PRIMARY KEY (game_code, word)") {
		return nil
	}
	if _, err := s.db.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		return err
	}
	defer s.db.Exec(`PRAGMA foreign_keys = ON`)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`
CREATE TABLE finds_new (
  game_code TEXT NOT NULL,
  player_id TEXT NOT NULL REFERENCES players(id),
  word TEXT NOT NULL,
  points INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (game_code, word)
);
INSERT INTO finds_new (game_code, player_id, word, points, created_at)
SELECT game_code, player_id, word, points, created_at
FROM finds
WHERE rowid IN (SELECT MIN(rowid) FROM finds GROUP BY game_code, word);
DROP TABLE finds;
ALTER TABLE finds_new RENAME TO finds;`); err != nil {
		return err
	}
	return tx.Commit()
}

// Create starts a waiting game and seats the host.
func (s *Store) Create(ctx context.Context, name string, now time.Time) (code, playerID string, err error) {
	name = game.CleanName(name, "Player 1")
	for i := 0; i < 8; i++ {
		code = newCode()
		playerID = newID()
		err = s.withTx(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, `INSERT INTO games (code, created_at) VALUES (?, ?)`, code, now.UnixMilli()); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, `INSERT INTO players (id, game_code, name, seat) VALUES (?, ?, ?, 1)`, playerID, code, name)
			return err
		})
		if err == nil {
			return code, playerID, nil
		}
		if isUnique(err) {
			continue
		}
		return "", "", err
	}
	return "", "", fmt.Errorf("could not allocate a game code")
}

// DealFunc builds a rack and every accepted word for it.
type DealFunc func() (letters string, answers []string)

// Join seats the second player and, when the table is full, deals the rack
// and starts the clock.
func (s *Store) Join(ctx context.Context, code, name string, deal DealFunc, countdown, round time.Duration, now time.Time) (string, error) {
	name = game.CleanName(name, "Player 2")
	playerID := newID()
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM games WHERE code = ?`, code).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrNotFound
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM players WHERE game_code = ?`, code).Scan(&n); err != nil {
			return err
		}
		if n >= 2 {
			return ErrFull
		}
		seat := n + 1
		if _, err := tx.ExecContext(ctx, `INSERT INTO players (id, game_code, name, seat) VALUES (?, ?, ?, ?)`, playerID, code, name, seat); err != nil {
			if isUnique(err) {
				return ErrFull
			}
			return err
		}
		if seat != 2 {
			return nil
		}
		letters, answers := deal()
		raw, err := json.Marshal(answers)
		if err != nil {
			return err
		}
		starts := now.Add(countdown)
		ends := starts.Add(round)
		_, err = tx.ExecContext(ctx, `UPDATE games SET letters = ?, answers = ?, starts_at = ?, ends_at = ? WHERE code = ?`,
			letters, string(raw), starts.UnixMilli(), ends.UnixMilli(), code)
		return err
	})
	if err != nil {
		return "", err
	}
	return playerID, nil
}

// Submit locks in one word for a player while the round is open.
func (s *Store) Submit(ctx context.Context, code, playerID, word string, points int, now time.Time) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		var letters string
		var starts, ends int64
		err := tx.QueryRowContext(ctx, `SELECT letters, starts_at, ends_at FROM games WHERE code = ?`, code).Scan(&letters, &starts, &ends)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var seat int
		err = tx.QueryRowContext(ctx, `SELECT seat FROM players WHERE id = ? AND game_code = ?`, playerID, code).Scan(&seat)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPlayer
		}
		if err != nil {
			return err
		}
		ms := now.UnixMilli()
		if letters == "" || ms < starts || ms >= ends {
			return ErrPhase
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO finds (game_code, player_id, word, points, created_at) VALUES (?, ?, ?, ?, ?)`,
			code, playerID, word, points, ms)
		if isUnique(err) {
			var owner string
			qerr := tx.QueryRowContext(ctx, `SELECT player_id FROM finds WHERE game_code = ? AND word = ?`, code, word).Scan(&owner)
			if qerr == nil && owner == playerID {
				return ErrDuplicate
			}
			return ErrTaken
		}
		return err
	})
}

// Load reads a game, its players, and their words.
func (s *Store) Load(ctx context.Context, code string) (Game, error) {
	var g Game
	var answers string
	var starts, ends int64
	err := s.db.QueryRowContext(ctx, `SELECT code, letters, answers, starts_at, ends_at FROM games WHERE code = ?`, code).
		Scan(&g.Code, &g.Letters, &answers, &starts, &ends)
	if errors.Is(err, sql.ErrNoRows) {
		return Game{}, ErrNotFound
	}
	if err != nil {
		return Game{}, err
	}
	g.StartsAt = fromMilli(starts)
	g.EndsAt = fromMilli(ends)
	if answers != "" {
		if err := json.Unmarshal([]byte(answers), &g.Answers); err != nil {
			return Game{}, err
		}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, seat FROM players WHERE game_code = ? ORDER BY seat`, code)
	if err != nil {
		return Game{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Player
		if err := rows.Scan(&p.ID, &p.Name, &p.Seat); err != nil {
			return Game{}, err
		}
		g.Players = append(g.Players, p)
	}
	if err := rows.Err(); err != nil {
		return Game{}, err
	}
	byID := map[string]*Player{}
	for i := range g.Players {
		byID[g.Players[i].ID] = &g.Players[i]
	}
	finds, err := s.db.QueryContext(ctx, `SELECT player_id, word, points FROM finds WHERE game_code = ? ORDER BY points DESC, word ASC`, code)
	if err != nil {
		return Game{}, err
	}
	defer finds.Close()
	for finds.Next() {
		var id string
		var f Find
		if err := finds.Scan(&id, &f.Word, &f.Points); err != nil {
			return Game{}, err
		}
		if p := byID[id]; p != nil {
			p.Finds = append(p.Finds, f)
		}
	}
	return g, finds.Err()
}

func (s *Store) withTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func fromMilli(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

func newCode() string {
	b := make([]byte, 4)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		if err != nil {
			b[i] = 'A'
			continue
		}
		b[i] = codeAlphabet[n.Int64()]
	}
	return string(b)
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte(time.Now().Format(time.RFC3339Nano)))[:32]
	}
	return hex.EncodeToString(b)
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE")
}
