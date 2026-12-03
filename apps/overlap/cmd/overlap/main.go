package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"overlap/internal/server"
	"overlap/internal/store"

	_ "time/tzdata"
)

//go:embed all:dist
var web embed.FS

func main() {
	dbPath := env("OVERLAP_DB", "data/overlap.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	files, err := fs.Sub(web, "dist")
	if err != nil {
		log.Fatal(err)
	}
	addr := ":" + env("PORT", "8080")
	log.Printf("overlap listening on %s", addr)
	if err := http.ListenAndServe(addr, server.New(st, files).Handler()); err != nil {
		log.Fatal(err)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
