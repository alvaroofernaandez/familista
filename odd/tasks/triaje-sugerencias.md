# Triaje de sugerencias — suggestions become public issues without personal data

Goal: `/triaje` reads the pending suggestions from prod, drafts an anonymous issue for each, and publishes only what the owner approves.

| # | Decision | Status |
|---|---|---|
| D1 | The repo is public, so an issue is rewritten from scratch and never quotes the suggestion | Decided |
| D2 | Nothing is published without the owner's approval of that draft | Decided |
| D3 | A project skill does the triage with the owner's `gh`; no GitHub or AI key on the server | Decided |
| D4 | Prod access goes through a subcommand of the binary (`familista sugerencias …`): it never prints the author and can only mark a suggestion as reviewed. No raw SQL on the VPS | Decided |
| D5 | A discarded suggestion keeps showing "Recibida" to its author; `revisada_at` only takes it out of the queue | Decided |
| D6 | The form and the privacy page say that ideas are reviewed with AI and may be published rewritten | Decided |

## Tasks

- [x] T1 `familista sugerencias [mirando|descartar <id>]` with tests; migration `0018` adds `revisada_at` (`internal/sugerencias`, `internal/app`, `internal/db/migrations`).
- [x] T2 Form note and privacy page (`web/src/pages/sugerencias/index.astro`, `web/src/pages/privacidad.astro`).
- [x] T3 Skill `.claude/skills/triaje` with the remote script.
- [x] T4 Verify: `go vet ./...`, `go test -race ./...`, `make test`, `make build`, subcommand run on a local database.

Out of scope: marking suggestions as "hecha" when the issue closes; running on a schedule.
