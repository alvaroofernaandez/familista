# App — Familista

Goal: ship the Familista mini app (family wish lists with secret reservations) on the personal VPS,
reusing the brand system unchanged, with the lightest stack and the least friction to develop.

Scope: Astro frontend, Go API, SQLite, own auth (magic link + code, Google, Turnstile), Resend email,
Docker image, CI, sumi-panel project. Out of scope: native apps, payments, AI features.

## Decisions

| ID | Decision | Status |
|---|---|---|
| D16 | One Go binary serves everything: the Astro site built as **static** files and embedded with `embed`, the JSON API under `/api`, SQLite. Supersedes D15's "SSR, Node adapter": Node runs only at build time and in dev | Decided 2026-12-02 |
| D17 | Frontend: Astro static pages + small vanilla TS modules per page (no UI framework). Pages reuse `web/static/css/tokens.css`, `components.css` and the markup of `brand/components` unchanged. Dynamic data uses query strings (`/lista?id=…`), so no server routing is needed except `/i/{code}`, where Go injects OG meta into the built `join` page | Decided 2026-12-02 |
| D18 | Backend: stdlib `net/http` (`ServeMux` method patterns), `database/sql` + `modernc.org/sqlite` (no cgo), numbered `.sql` migrations embedded and applied on boot. No ORM, no codegen, no router or DI library | Decided 2026-12-02 |
| D19 | Layout is screaming per feature: `internal/{cuentas,familias,listas,reservas,ocasiones,sugerencias}` plus `internal/{app,db,email,mail,web}`. Each feature package holds its handlers, SQL and tests. Interfaces only where there is a second implementation (mail sender: Resend SMTP / dev log) | Decided 2026-12-02 |
| D20 | Auth: own. Magic link (32-byte token, SHA-256 stored, 15 min, single use) + 6-digit code fallback; Google via `golang.org/x/oauth2` (PKCE) + `coreos/go-oidc` (`openid email profile`), linked by verified email; Cloudflare Turnstile on the email form, verified server-side; session = random 32-byte cookie token, hash stored, `HttpOnly; Secure; SameSite=Lax`, 30 days sliding; "sign out everywhere"; rate limits per email and per IP; identical answer whether the account exists or not | Decided 2026-12-02 |
| D21 | Email: Resend over SMTP (`smtp.resend.com:465`, user `resend`, password `RESEND_API_KEY`) with `net/smtp`, no SDK; sender `Familista <hola@alvarofernandez.dev>`. In dev the sender logs the message and the magic link to stdout | Decided 2026-12-02 |
| D22 | Dev loop: `make dev` runs `go run ./cmd/familista` (:8080) and `astro dev` (:4321, proxies `/api` and `/i` to :8080) together; `make test` = `go test ./...` + `astro check`; `make build` = Astro build then `go build`. Dev needs no secrets: dev mail logger, Turnstile test keys, Google hidden when unset | Decided 2026-12-02 |
| D23 | Tests (archsieve): unit tests in memory; HTTP tests with `httptest` + real SQLite in `t.TempDir()`; `architecture_test.go` (import allowlist via `go list`, planted-violation self-test); `hygiene_test.go` (no `time.Sleep`, no `os.MkdirTemp`, no `err.Error()` comparisons); one smoke test against the real binary; the reservation privacy test (the list owner never sees who reserved, in API or email) | Decided 2026-12-02 |
| D24 | Deploy: sumi-panel project `familista`, env `prod` only, `familista.alvarofernandez.dev`, `access: false`, host port 18110, image `ghcr.io/alvaroofernaandez/familista:sha-<7>` pushed by GitHub Actions; secrets in OpenBao `secret/projects/familista/prod`; nightly SQLite backup; hardened container (read_only, cap_drop ALL, no-new-privileges, healthcheck `/health`) | Decided 2026-12-02 |
| D3 | Email provider: Resend (domain `alvarofernandez.dev`, eu-west-1) | Decided 2026-12-02 |

## Domain

- **Cuenta** (person who signs in) owns **perfiles**: their own plus managed ones (a child, a grandparent without email).
- **Familia**: members are perfiles; roles `admin` / `miembro`; joined through an **invitación** link (`/i/{code}`, 14 days, revocable).
- **Carta** (list): belongs to one perfil, has **deseos** (title, note, link, price hint, priority).
- **Reserva**: a member reserves a deseo of someone else's carta. The carta owner (and whoever manages that perfil) never sees reservations; everyone else sees "reservado" and, for their own, "lo has reservado tú".
- **Ocasión**: birthday or date per perfil or family; reminder emails N days before.
- **Sugerencia**: product feedback sent from Settings.

## Tasks

- [x] A1 Base: Astro project in `web/` (static, `publicDir: static`), `web/embed.go`; `cmd/familista` server with `/health`, embedded site, `internal/db` migrations runner; `internal/app` config from env; Makefile; `.env.example`; Dockerfile (multi-stage, distroless, non-root 10001); CI workflow (test, build, push `sha-<7>` to ghcr); architecture + hygiene tests; smoke test. RED first: migrations runner and health smoke.
- [x] A2 Accounts: magic link + code, sessions, Turnstile, rate limits, Google sign-in, `internal/mail` (SMTP + dev logger), sign-in / check-email / settings session pages. RED first: token single use and expiry, no account enumeration, rate limit.
- [x] A3 Families and invites: create family, members, managed perfiles, invite link with OG meta, join page, admin roles, leave/remove. RED first: invite expiry/revocation, non-member gets 404.
- [x] A4 Cartas and deseos: CRUD, ordering, link preview card (server fetch of title/image with timeouts and size cap). RED first: only owner/manager edits.
- [x] A4b Preview images: the server downloads the image through the SSRF-safe client (1 MiB, sniffed JPEG/PNG/GIF/WebP only), stores it in `deseo_imagenes` and serves it at `GET /api/deseos/{id}/imagen`; the CSP stays `img-src 'self' data:`. RED first: SVG/HTML/oversize rejected, private IP never contacted, non-member 404.
- [x] A5 Reservations: reserve, release, holder vs family views, emails (confirmation, reserved wish removed). RED first: the privacy test across API and email.
- [x] A6 Occasions and reminders: dates, daily in-process scheduler, reminder emails, idempotent per day. RED first: reminder sent once.
- [x] A7 Settings and suggestions: personalisation (D6) persisted per cuenta, sign out everywhere, delete account, suggestions with email.
- [x] A8 Launch: landing, privacy and terms pages, 404, sumi-panel `projects/familista` + DNS route, first deploy, README link. Launched 2026-12-16 (sumi-panel #255); `/` redirects to `/entrar` instead of a landing.
- [x] A9 Desktop layout: from 64rem the signed-in pages get the brand sidebar (Inicio, the person's families, Ajustes, sign out) and a wide main area with columns (`.app-cols`, optional `aside` and `nav` slots in `layouts/App.astro`; `Ajustes` reuses it); sign-in card centred on the brand stars from 48rem; two-column landing hero from 64rem. Mobile unchanged.

## Risks

- Reservation privacy leak: guarded by one test that walks every API response and email for a holder.
- Email deliverability on the root domain: DMARC already `p=none`; watch Resend logs on first sends.
- Google OAuth client needs a manual step in Google Cloud Console (user): sign-in with Google ships hidden until the env vars exist.
- Remote steps (push, deploy with Ansible) need the user's go-ahead at that moment.
