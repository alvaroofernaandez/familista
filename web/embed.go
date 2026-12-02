// Package web exposes the built Astro site (web/dist) as an fs.FS.
//
// The site must be built (`pnpm -C web build`) before `go build`; make build,
// the Dockerfile and CI all do that. Only web/dist/.keep is tracked, so the
// embed pattern is never empty and plain `go test`/`go vet` work without a
// frontend build (the served FS is then simply empty).
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Dist returns the built site rooted at its index.html.
func Dist() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // the path is a compile-time constant
	}
	return sub
}
