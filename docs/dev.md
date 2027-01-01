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
| `PUBLIC_URL` | empty (`http://localhost:4321` in dev) | Public base URL (emails, OAuth); https required in production |
| `DATABASE_PATH` | `./data/familista.sqlite` | SQLite file (dir auto-created) |
| `DEV` | `false` | Dev mode: text logs, mail logged |
| `RESEND_API_KEY` | empty | Email via Resend SMTP; required in production |
| `MAIL_FROM` | `Familista <hola@alvarofernandez.dev>` | Sender |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | empty | Google sign-in (hidden if unset) |
| `TURNSTILE_SITE_KEY`, `TURNSTILE_SECRET_KEY` | empty (Cloudflare test keys in dev) | Turnstile; required in production |
| `ADMIN_ADDR` | empty (no listener) | Read-only admin API, loopback only (see `admin-api.md`) |
| `METRICS_TOKEN` | empty | Token of the admin API, at least 32 characters; required with `ADMIN_ADDR` |
| `PRUEBAS` | `false` | Test sign-in and test family members; preprod only, never in production |
| `PROXIMAMENTE` | `false` | Coming-soon page: no API and no sign-in |

Without `DEV=1` the server refuses to start unless `PUBLIC_URL` (https), `RESEND_API_KEY` and both Turnstile keys are set.

## Dev mail

With `DEV=1` and no `RESEND_API_KEY`, every email is printed to the server's stdout instead of being sent, magic link and 6-digit code included. To sign in locally: open http://localhost:4321/entrar, enter any address, then open the printed link (or type the code).
