package store

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

func TestMigrateKeepsTheFirstClaim(t *testing.T) {
	path := t.TempDir() + "/old.db"
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
CREATE TABLE games (
  code TEXT PRIMARY KEY,
  letters TEXT NOT NULL DEFAULT '',
  answers TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  starts_at INTEGER NOT NULL DEFAULT 0,
  ends_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE players (
  id TEXT PRIMARY KEY,
  game_code TEXT NOT NULL REFERENCES games(code),
  name TEXT NOT NULL,
  seat INTEGER NOT NULL CHECK (seat IN (1, 2)),
  UNIQUE (game_code, seat)
);
CREATE TABLE finds (
  game_code TEXT NOT NULL,
  player_id TEXT NOT NULL REFERENCES players(id),
  word TEXT NOT NULL,
  points INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (game_code, player_id, word)
);
INSERT INTO games (code, letters, created_at, starts_at, ends_at) VALUES ('ABCD', 'catxxx', 1, 1, 100000);
INSERT INTO players (id, game_code, name, seat) VALUES ('host', 'ABCD', 'Ada', 1), ('guest', 'ABCD', 'Bea', 2);
INSERT INTO finds (game_code, player_id, word, points, created_at) VALUES
  ('ABCD', 'host', 'cat', 100, 10),
  ('ABCD', 'guest', 'cat', 100, 20);`)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()

	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	g, err := st.Load(context.Background(), "ABCD")
	if err != nil {
		t.Fatal(err)
	}
	var claims int
	var owner string
	for _, p := range g.Players {
		for _, f := range p.Finds {
			if f.Word == "cat" {
				claims++
				owner = p.ID
			}
		}
	}
	if claims != 1 || owner != "host" {
		t.Fatalf("claims=%d owner=%s", claims, owner)
	}

	err = st.Submit(context.Background(), "ABCD", "guest", "cat", 100, time.UnixMilli(30))
	if err != ErrTaken {
		t.Fatalf("second claim: %v", err)
	}
}
