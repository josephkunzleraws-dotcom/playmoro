# Overlap

A daily solo game. Everyone gets the same seven category pairs. You have 30 seconds to name one thing that fits both. Rarer answers score more. Scores are saved, and each finished run has a link you can send.

## Run

```bash
npm install
npm run build
go run ./cmd/overlap
```

Open http://127.0.0.1:8080.

For UI work, run the API with `go run ./cmd/overlap` and the Vite dev server with `npm run dev`. Vite proxies `/api` to port 8080.

The database file is `data/overlap.db`. Set `OVERLAP_DB` and `PORT` to move them.

## Server

Grading and the answer list live in the Go server. The browser only receives the two categories, then the result for the answer you just submitted.

A Docker image serves the built page and the API from one binary:

```bash
docker build -t overlap .
docker run --rm -p 8080:8080 -v overlap-data:/data overlap
```
