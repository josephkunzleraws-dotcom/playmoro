# Letter Duel

A two-player word race. Both people get the same six letters, already shuffled. In 90 seconds, score as many 3 to 6 letter words as you can from those letters. A letter can be used only as often as it appears on the rack.

The catch is the other player. You share a 4-character game code, and the game keeps both seats in SQLite. A word scores only for the first player to enter it. You can see their score move, but not their words, until the clock stops.

| Length | Points |
| --- | ---: |
| 3 | 100 |
| 4 | 400 |
| 5 | 800 |
| 6 | 1600 |

## Run

```bash
go run ./cmd/letterduel
```

Open http://127.0.0.1:8080. Start a game, send the code, and join from another browser (a private window, if you are both on one computer). The database file is `data/letterduel.db`.

`PORT` changes the listen port. `LETTERDUEL_DB` changes the database path.

## Docker

```bash
docker build -t letter-duel .
docker run --rm -p 8080:8080 -v letter-duel:/data letter-duel
```

`GET /healthz` returns `ok`. The process listens on `PORT` (default 8080).

## ECS

This image is meant to run as its own service, separate from any other game. Use one task: SQLite is a file on that task, not a shared database. Mount a volume at `/data` if games should survive a new task, and set `LETTERDUEL_DB=/data/letterduel.db`. Point the target group at container port 8080 and use `GET /healthz` as the health check.

## Word list

Guesses have to be common English words of 3 to 6 letters. The list is the overlap of the public-domain ENABLE word list and words with at least 400 hits in the 2018 Hermit Dave English frequency list. The dealer shuffles a frequent 6-letter word from that list, so the rack always has a long word in it.

`LETTERDUEL_ROUND` overrides the 90 second round, for example `15s`. `LETTERDUEL_COUNTDOWN` overrides the 5 second countdown.
