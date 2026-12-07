# Audit 2 fixes — bugs across backend and web

Source: three read-only audits on 2026-12-07 (backend platform, backend domain, web).
No high-severity finding, no authz gap, no reservation or pairing leak. Only findings
traced in code are listed; the key ones were re-checked by hand.
Already done in the same session: `.gitattributes` keeps generated brand HTML out of
GitHub's language bar (f31041f).

The five findings first skipped (metrics token length, per-email lock-out, admin
check outside the tx, per-account caps, missed reminders) are tasks E1–E5: the owner
asked to fix them too (2026-12-07).

## Backend (Go) — branch main

- [x] D1 Redoing an amigo draw drops participants who are no longer members of the family before drawing (`amigo/sorteo.go`).
- [x] D2 Leaving or being removed from a family deletes the `cumple` occasions of the perfiles that leave, so no reminder goes out about someone outside the family (`familias/store.go` removeAccount, `familias.go` handleRemove managed branch).
- [x] D3 Amigo polls and participants: the "not drawn / not closed" check runs inside the same tx as the write; a concurrent second close answers 409 `closed`, not 500 (`amigo/votaciones.go`, `amigo/participantes.go`).
- [x] D4 An open poll can still be closed after the draw, so the date poll does not stay undecided forever; votes and options stay locked (`amigo/votaciones.go`; web keeps the close button for the admin).
- [x] D5 PATCH of an occasion answers 409 when changing its tipo or perfil would strand other perfiles' wishes (`ocasiones/ocasiones.go`; web message for the code).
- [x] D6 The amigo live stream ends when the account is no longer a member (re-check on each heartbeat) (`amigo/directo.go`).
- [x] P1 Coming-soon mode does not start the reminder scheduler (`app/app.go`).
- [x] P2 The 404 page wrapper only rewrites 200; 304/206/416 pass through (`app/handler.go` statusOverride).
- [x] P3 Metrics do not record unauthenticated 4xx writes (`metricas/metricas.go`).
- [x] P4 Per-IP rate limits key IPv6 clients by their /64 (`cuentas/clientip.go`).
- [x] P5 Text emails: drop the `\n`→`\r\n` rewrite, `quotedprintable` already emits CRLF and the rewrite doubled CRLF input (`mail/mail.go`).
- [x] P6 Shutdown stops both servers even when the admin one times out (`app/app.go`).

## Web — worktree, merged after

- [x] W1 Service worker precache follows `/_astro` module imports, so shared chunks (api, familias) work offline (`web/static/sw.js`).
- [x] W2 Editing a wish of 10.000 € or more saves: the price field is filled with a plain decimal that `parseEuros` accepts (`scripts/cartas.ts`, `carta/deseo.astro`).
- [x] W3 First "Cumpleaños" occasion takes the next occurrence of the entered day and month, via `lib/occasions` nextDate (no local copy) (`familia/nueva.astro`).
- [x] W4 Adding a managed person: a retry after the family step failed reuses the created perfil, no duplicate (`familia/personas.astro`).
- [x] W5 A second reveal never freezes: the close handler of an old run does not stop the new one (`scripts/reveal.ts`).
- [x] W6 Service worker: a navigation answered with 5xx falls back to the cached page (`web/static/sw.js`).
- [x] W7 Amigo stream: one reconnect timer; stop retrying on 401/404 (`scripts/amigo.ts`).
- [x] W8 `message()` reads only own keys (`?error=constructor` shows the default text) (`scripts/api.ts`, `scripts/familias.ts`).
- [x] W9 Saving a new wish keeps the button disabled until navigation (no duplicate) (`carta/deseo.astro`).
- [x] W10 "Proponer" budget is busy while sending; a failed amigo chunk import shows the alert (`scripts/amigo.ts`, `familia/ocasion.astro`).
- [x] W11 Birthday sheet focus trap includes the year select; photo upload 401 goes to `/entrar` (`scripts/birthday.ts`, `scripts/crop.ts`). The trap already matched: `select.ts` swaps the year select for a `tabindex=0` combobox; only the 401 changed.

## Former skips — branch main

- [x] E1 `Validate` refuses a `METRICS_TOKEN` under 32 characters whenever `ADMIN_ADDR` is set; docs say how to generate one (`.env.example` still pending: the agent may not read it) (`app/config.go`, `docs/admin-api.md`). The live secret must be checked before the next deploy.
- [x] E2 Sign-in emails: the per-address cap counts per (address, client /64 or IP) at 5 an hour, plus 20 an hour per address overall, so one attacker cannot lock a person out with 5 requests (`cuentas/cuentas.go`).
- [x] E3 Occasions create, update and delete check the admin role, the perfil and the stranded wishes inside the write transaction (`ocasiones/ocasiones.go`).
- [x] E4 Caps answer 409: 20 families per account on create and invite join (`too_many_families`), 30 managed perfiles per account (`too_many_perfiles`), 100 upcoming occasions per family on create and on an update that makes one upcoming (`too_many_occasions`); web messages for the three codes (`familias`, `ocasiones`, `web/src/scripts/familias.ts`).
- [x] E5 Reminders missed while the process was down go out up to 2 days late, with the real days left, only for occasions that existed on the day they were due; the claim key is unchanged (`ocasiones/recordatorios.go`).

## Gates

`go vet ./...`, `go test -race ./...`, `make test`, `make build`. RED test first for every
logic fix that has a seam. Commit per task, no push.
