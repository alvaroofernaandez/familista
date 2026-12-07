# Audit 2 fixes — bugs across backend and web

Source: three read-only audits on 2026-12-07 (backend platform, backend domain, web).
No high-severity finding, no authz gap, no reservation or pairing leak. Only findings
traced in code are listed; the key ones were re-checked by hand.
Already done in the same session: `.gitattributes` keeps generated brand HTML out of
GitHub's language bar (f31041f).

Skipped on purpose:
- `METRICS_TOKEN` minimum length: the live secret length is unknown, a new check could stop prod from booting.
- Per-email sign-in cap lock-out: design trade-off already chosen in audit 1 (S1).
- Admin check outside the write tx in `ocasiones` create/update: a narrow interleave, no user path.
- Per-account caps on perfiles, families and occasions: a new feature, not a bug.
- Reminder lost if the process is down for the rest of the day: startup already ticks once.

## Backend (Go) — branch main

- [ ] D1 Redoing an amigo draw drops participants who are no longer members of the family before drawing (`amigo/sorteo.go`).
- [ ] D2 Leaving or being removed from a family deletes the `cumple` occasions of the perfiles that leave, so no reminder goes out about someone outside the family (`familias/store.go` removeAccount, `familias.go` handleRemove managed branch).
- [ ] D3 Amigo polls and participants: the "not drawn / not closed" check runs inside the same tx as the write; a concurrent second close answers 409 `closed`, not 500 (`amigo/votaciones.go`, `amigo/participantes.go`).
- [ ] D4 An open poll can still be closed after the draw, so the date poll does not stay undecided forever; votes and options stay locked (`amigo/votaciones.go`; web keeps the close button for the admin).
- [ ] D5 PATCH of an occasion answers 409 when changing its tipo or perfil would strand other perfiles' wishes (`ocasiones/ocasiones.go`; web message for the code).
- [ ] D6 The amigo live stream ends when the account is no longer a member (re-check on each heartbeat) (`amigo/directo.go`).
- [ ] P1 Coming-soon mode does not start the reminder scheduler (`app/app.go`).
- [ ] P2 The 404 page wrapper only rewrites 200; 304/206/416 pass through (`app/handler.go` statusOverride).
- [ ] P3 Metrics do not record unauthenticated 4xx writes (`metricas/metricas.go`).
- [ ] P4 Per-IP rate limits key IPv6 clients by their /64 (`cuentas/clientip.go`).
- [ ] P5 Text emails: drop the `\n`→`\r\n` rewrite, `quotedprintable` already emits CRLF and the rewrite doubled CRLF input (`mail/mail.go`).
- [ ] P6 Shutdown stops both servers even when the admin one times out (`app/app.go`).

## Web — worktree, merged after

- [ ] W1 Service worker precache follows `/_astro` module imports, so shared chunks (api, familias) work offline (`web/static/sw.js`).
- [ ] W2 Editing a wish of 10.000 € or more saves: the price field is filled with a plain decimal that `parseEuros` accepts (`scripts/cartas.ts`, `carta/deseo.astro`).
- [ ] W3 First "Cumpleaños" occasion takes the next occurrence of the entered day and month, via `lib/occasions` nextDate (no local copy) (`familia/nueva.astro`).
- [ ] W4 Adding a managed person: a retry after the family step failed reuses the created perfil, no duplicate (`familia/personas.astro`).
- [ ] W5 A second reveal never freezes: the close handler of an old run does not stop the new one (`scripts/reveal.ts`).
- [ ] W6 Service worker: a navigation answered with 5xx falls back to the cached page (`web/static/sw.js`).
- [ ] W7 Amigo stream: one reconnect timer; stop retrying on 401/404 (`scripts/amigo.ts`).
- [ ] W8 `message()` reads only own keys (`?error=constructor` shows the default text) (`scripts/api.ts`, `scripts/familias.ts`).
- [ ] W9 Saving a new wish keeps the button disabled until navigation (no duplicate) (`carta/deseo.astro`).
- [ ] W10 "Proponer" budget is busy while sending; a failed amigo chunk import shows the alert (`scripts/amigo.ts`, `familia/ocasion.astro`).
- [ ] W11 Birthday sheet focus trap includes the year select; photo upload 401 goes to `/entrar` (`scripts/birthday.ts`, `scripts/crop.ts`).

## Gates

`go vet ./...`, `go test -race ./...`, `make test`, `make build`. RED test first for every
logic fix that has a seam. Commit per task, no push.
