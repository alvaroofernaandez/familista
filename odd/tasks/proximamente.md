# Próximamente: lock prod, refresh README

Owner request (2026-12-02): README with every current feature, repo link in the GitHub
description, and prod behind a "Próximamente" page nobody can sign in or sign up from.
Preprod stays behind Cloudflare Access (verified: 302 to cloudflareaccess.com).

## Tasks

- [x] PX-1 `PROXIMAMENTE=true` config flag (internal/app/config.go), off by default.
- [x] PX-2 Coming-soon mode in the handler: `/health` keeps working; no API routes are
      mounted (every `/api/*` is 404, so no sign-in, sign-up or invite); hashed assets
      still serve; every other GET path renders the "Próximamente" page (200, no-store).
      Tests first (handler_test.go).
- [x] PX-3 Astro page `web/src/pages/proximamente.astro` with the brand look, no links
      into the app, no service worker registration.
- [x] PX-4 Deploy skill health check accepts the coming-soon page on prod.
- [x] PX-5 sumi-panel (via panel session): prod `env: PROXIMAMENTE: 'true'`; compose.yml
      passes `PROXIMAMENTE` and `PRUEBAS` (PRUEBAS is set in project.yml but not listed
      in compose `environment:`, so it may never reach the container).
- [x] PX-6 README: every current feature (cartas, familias, perfiles, ocasiones, amigo
      invisible, sugerencias, PWA, fondos temáticos...), matching the current style.
- [x] PX-7 `gh repo edit --homepage https://familista.alvarofernandez.dev`.
- [x] PX-8 Push, deploy prod (owner said "producción"), verify the public page.
