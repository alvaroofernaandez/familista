# Development

## Prerequisites

Go (version in `go.mod`), Node 26, pnpm 10 (`corepack enable`). Docker is only needed to build the image.

## Commands

- `make dev` runs the Go server on :8080 (`DEV=1`) and `astro dev` on :4321 together. Open http://localhost:4321; Astro proxies `/api`, `/i` and `/health` to Go. Ctrl-C stops both.
- `make test` runs `go test ./...` and `astro check`. `go test -short ./...` skips the smoke test (it builds and runs the real binary). Brand tests (`./brand/...`) need harfbuzz and rsvg-convert; CI skips them.
- `make build` installs web deps, builds the static site into `web/dist` and compiles `bin/familista` (static, no cgo) with the site embedded. `go:embed` reads `web/dist`, so build the site before `go build`; only `web/dist/.keep` is tracked so plain `go test` works without a build.
- `make fmt` formats the Go code.
- `docker build -t familista:dev --build-arg REVISION=$(git rev-parse HEAD) .` builds the image. `familista healthcheck` probes `/health` (distroless has no curl).

## Environment

Copy `.env.example` for reference; the binary reads the process environment only.

| Variable | Default | Purpose |
|---|---|---|
| `ADDR` | `:8080` | Listen address |
| `PUBLIC_URL` | empty | Public base URL (emails, OAuth) |
| `DATABASE_PATH` | `./data/familista.sqlite` | SQLite file (dir auto-created) |
| `DEV` | `false` | Dev mode: text logs, mail logged |
| `RESEND_API_KEY`, `MAIL_FROM` | empty | Email via Resend SMTP |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | empty | Google sign-in (hidden if unset) |
| `TURNSTILE_SITE_KEY`, `TURNSTILE_SECRET_KEY` | empty | Turnstile (test keys in dev) |

## Dev mail

Arrives with A2: with `DEV=1` the sender logs each message and magic link to the server's stdout instead of sending it.
