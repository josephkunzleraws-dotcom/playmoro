package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/josephkunzleraws-dotcom/letter-duel/internal/dict"
	"github.com/josephkunzleraws-dotcom/letter-duel/internal/server"
	"github.com/josephkunzleraws-dotcom/letter-duel/internal/store"
)

func main() {
	words, err := dict.Load()
	if err != nil {
		log.Fatal(err)
	}
	dbPath := env("LETTERDUEL_DB", "data/letterduel.db")
	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	srv := server.New(st, words, server.Config{
		Round:     durationEnv("LETTERDUEL_ROUND", 90*time.Second),
		Countdown: durationEnv("LETTERDUEL_COUNTDOWN", 5*time.Second),
	})
	addr := ":" + env("PORT", "8080")
	log.Printf("letter-duel listening on %s (database %s)", addr, dbPath)
	log.Fatal(http.ListenAndServe(addr, srv.Handler()))
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		log.Fatalf("%s must be a duration such as 90s, got %q", key, v)
	}
	return d
}
