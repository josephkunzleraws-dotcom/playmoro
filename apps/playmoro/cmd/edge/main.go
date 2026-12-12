package main

import (
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"playmoro/site"
)

func main() {
	overlap := proxy(env("OVERLAP_URL", "http://127.0.0.1:8081"))
	shadow := proxy(env("SHADOW_URL", "http://127.0.0.1:8082"))
	kingdom := kingdomSite()
	addr := ":" + env("PORT", "8080")
	log.Printf("edge listening on %s", addr)
	err := http.ListenAndServe(addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch host(r.Host) {
		case "shadow.playmoro.io":
			shadow.ServeHTTP(w, r)
		case "kingdom.playmoro.io":
			kingdom.ServeHTTP(w, r)
		default:
			overlap.ServeHTTP(w, r)
		}
	}))
	log.Fatal(err)
}

func kingdomSite() http.Handler {
	files, err := fs.Sub(site.Kingdom(), "web")
	if err != nil {
		log.Fatal(err)
	}
	static := http.FileServer(http.FS(files))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		static.ServeHTTP(w, r)
	})
}

func proxy(raw string) *httputil.ReverseProxy {
	target, err := url.Parse(raw)
	if err != nil {
		log.Fatal(err)
	}
	p := httputil.NewSingleHostReverseProxy(target)
	p.Transport = &http.Transport{
		ResponseHeaderTimeout: 30 * time.Second,
	}
	return p
}

func host(value string) string {
	name, _, _ := strings.Cut(value, ":")
	return strings.ToLower(name)
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
