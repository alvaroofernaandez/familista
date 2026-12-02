.PHONY: dev test build fmt web-deps

# Run the Go server (DEV=1) and the Astro dev server together; Ctrl-C stops both.
# A local .env (git-ignored, shell syntax: KEY=value) is loaded when present, so
# Google sign-in and the like use the real keys; without it dev runs on defaults.
dev: web-deps
	@set -a; if [ -f .env ]; then . ./.env; fi; set +a; \
	trap 'kill 0' INT TERM EXIT; \
	DEV=1 go run ./cmd/familista & \
	pnpm -C web dev & \
	wait

# `go test` needs web/dist for go:embed (only web/dist/.keep is tracked), so the
# site is not required to run Go tests. Brand tests need system tools (harfbuzz,
# rsvg-convert) and run with `go test ./brand/...`; CI skips them.
test: web-deps
	go test ./...
	pnpm -C web exec astro check
	pnpm -C web test

web-deps:
	pnpm -C web install --frozen-lockfile

build:
	pnpm -C web install --frozen-lockfile
	pnpm -C web build
	CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o bin/familista ./cmd/familista

fmt:
	gofmt -w cmd internal web/embed.go
