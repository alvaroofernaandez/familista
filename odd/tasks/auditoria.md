# Audit fixes — security, bugs, performance, UX

Source: four read-only audits on 2026-12-02 (security, backend correctness,
frontend/UX/a11y, performance). Only traced findings are listed. Baseline:
`go vet` clean, `go test -race` green, `astro check` 0 errors, web tests 68/68.

Skipped on purpose:
- Response compression: prod sits behind Cloudflare, which already serves brotli.
- `/api/auth/code` attempt cap per row: it is the brute-force guard; the magic link still works.
- `ADMIN_ADDR` loopback-only: the panel reaches the admin listener over the Docker network.

## Backend (Go) — branch main

- [ ] B1 Leaving or being removed from a family deletes that account's `amigo_participantes` (undrawn occasions) and `reservas` in the family (`familias/store.go` removeAccount/leave, `cuentas` ForgetAccount).
- [ ] B2 Deleting a perfil or account that is in a drawn amigo resets that draw (`amigo_sorteos` + `amigo_parejas`) so the admin re-draws, instead of leaving a broken chain.
- [ ] B3 A family cover photo is readable by every member, even after its uploader left (`fotos.handleGet`).
- [ ] B4 `mail.Send` ignores the QUIT error after the server accepted DATA (no duplicate reminders / false 502).
- [ ] B5 SQLite DSN `_txlock=immediate` so read-then-write transactions never fail with SQLITE_BUSY.
- [ ] B6 Migration: indexes `perfiles(foto_id)`, `familias(portada_id)`.
- [ ] S1 `/api/auth/email` verifies Turnstile before spending per-email / per-IP limits (no lock-out of a victim).
- [ ] S2 Metrics record only matched routes and skip 401/404/405/429 (no unbounded `eventos` growth from junk POSTs).
- [ ] S3 Live stream (`/directo`) capped per account.
- [ ] S4 Invitation email: per-recipient limit so the official sender cannot be used to spam one address.
- [ ] S5 Request log redacts invite codes (`/i/{code}`, `/api/invitaciones/{code}`).
- [ ] S6 `clientIP` resolves the real client behind Cloudflare: when the proxy-appended XFF hop is a Cloudflare range, use `CF-Connecting-IP`.
- [ ] P1 Static: fonts, wallpapers, img, icons get `max-age` + `stale-while-revalidate`; ETag computed once per file and cached.

## Frontend (web/) — worktree, merged after

- [ ] F1 amigo: reconnect EventSource on bfcache `pageshow`.
- [ ] F2 A 404 on a mutating action reloads the list and toasts "ya no existe" instead of replacing the page (carta, personas, invitar).
- [ ] F3 `busy()` restores child nodes (keeps button icons).
- [ ] F4 carta move focus: no selector built from user text.
- [ ] F5 Busy/disabled state on draw, re-draw, close poll, rename, leave, delete occasion, remove member, remove wish.
- [ ] F6 Copy sheet: request sequence token; no double open.
- [ ] F7 Visible errors: sign-out failure, 409 on reserve ("alguien lo acaba de reservar"), first-occasion create failure.
- [ ] F8 Edit-wish form stays hidden when its load failed.
- [ ] F9 Custom select: one shared document/window listener.
- [ ] F10 Service worker: navigation falls back to the cached shell after ~3.5 s.
- [ ] F11 Alerts scroll into view; error toasts stay ≥8 s; no double live announcement.
- [ ] F12 Invite link shown in a readonly input (copy fallback works).
- [ ] F13 Occasion and copy sheets stay open with the error inside on failure.
- [ ] F14 Wish link: prepend `https://` when the scheme is missing; field-level error copy.
- [ ] F15 Retry button on load errors; confirm "cerrar sesión en todos"; empty-suggestion message; busy during photo/cover upload.
- [ ] F16 Inputs ≥16px (no iOS zoom); tap targets ≥44px; `viewport-fit=cover`.
- [ ] F17 Topbar title is the page `h1`; heading order; crop `pointercancel`.
- [ ] F18 Remove dead code and dead CSS selectors listed by the audit.
- [ ] P2 Preload the UI font; drop Gluten from the SW core precache.
- [ ] P3 carta: no duplicate `/carta` fetch; reservas in parallel; occasions loaded once.

## Gates

`go vet ./...`, `go test -race ./...`, `make test`, `make build`. Commit per task, no push.
