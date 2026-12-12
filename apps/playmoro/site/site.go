package site

import "embed"

//go:embed all:web
var Files embed.FS

func Kingdom() embed.FS {
	return Files
}
