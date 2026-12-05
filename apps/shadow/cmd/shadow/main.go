package main

import (
	"log"
	"net/http"
	"os"

	"shadow/internal/server"
)

func main() {
	addr := ":" + env("PORT", "8080")
	log.Printf("shadow listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, server.Handler()))
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
