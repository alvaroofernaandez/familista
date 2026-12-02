# Preprod fixes: photos, email logo, mobile scroll, loader

Goal: fix four bugs the owner found testing preprod on a phone and a desktop.
Each task is one commit; the plan and its deck are the first commit.

## Findings (before fixing)

- F1 `web/src/scripts/crop.ts` decodes with `createImageBitmap(file)`, which
  cannot read HEIC on most browsers, and throws; `familia/index.astro` and
  `perfil/index.astro` turn every throw into "No hemos podido leer esa foto".
  Safari also ignores `toBlob('image/webp')` and returns PNG, which is 5-10x
  bigger than the 400 KB cap, so the photo is rejected even when it decodes.
- F2 The email logo is an `<img src=PUBLIC_URL/email/logo.png>`. Preprod is
  behind Cloudflare Access, so mail clients get a login page, not an image.
  Mail goes out over SMTP (Resend), not the HTTP API, so the logo travels as an
  inline `multipart/related` part with a `Content-ID`, referenced as `cid:`.
- F3 To be confirmed in a browser at 375 and 390 px.
- F4 There is no shared loader: every screen shows plain "Cargando…" text. The
  only animated placeholder is the `.skeleton` shimmer of the link card.

## Tasks

- [x] F1 Photos: when the browser cannot decode the file, fall back to an
  `<img>` decode; when WebP is not honoured, encode JPEG and keep walking the
  quality ladder; sniff the real type on the server for every type the client
  can send. Pure logic first (node:test, Go sniff test), RED before code.
- [x] F2 Email logo: `mail.Message` gets inline parts; the SMTP sender wraps
  HTML in `multipart/related` with the logo PNG (resized small) under
  `cid:familista-logo`; templates use the cid; the dev log sender is untouched;
  the `/email/logo.png` route and `AssetsBaseURL` go away. Go tests first.
- [x] F3 Mobile scroll: clip the decorative wallpaper layer so it never widens
  or lengthens the page. Verify `scrollWidth == clientWidth` at 375 and 390 px
  on inicio, familia, carta, perfil, entrar, ocasion.
- [x] F4 Loader: one `Loading.astro` component (skeleton shimmer, `role=status`,
  reduced-motion safe) added to the brand components page and used on every
  screen that showed plain loading text (inicio, familia, personas, invitar,
  ocasion, carta, deseo, perfil, unirse).
- [x] F6 Form card header: reuse the sugerencias "¿Qué te gustaría?" header (soft
  yellow round badge with an animated hand-drawn icon, centred title and lede)
  on /familia/invitar and every sibling single-purpose form card that fits;
  reduced motion respected; checked at 375 and 1440 px.
- [x] F7 Admin resumen labels: optional Spanish `etiqueta` on runtime values,
  db.tablas and rendimiento.rutas (schema stays 1); golden test first, then
  docs/admin-api.md and the sample JSON.
- [x] F8 /familia/personas: remove the header "Invitar" button; add the same
  full-width secondary "Invitar" button in the list above "Añadir a alguien
  sin cuenta", same admin-only rule and link; header checked at 375 and 1440 px.
- [x] F5 Verify: headless browser run, `go vet ./...`, `go test -race -count=1`
  (all but /brand/), `make test`, `make build`.

## Not verifiable here

Real iPhone HEIC capture, and a real mail client rendering the inline logo.

## Follow-ups after the e625bd3 build

- [x] G1 /familia/personas: "Invitar" is the primary (filled navy) button.
- [x] G2 Deploys must reach installed users: find why preprod shows a stale
  /familia/invitar (service worker and Cache-Control), fix HTML freshness,
  non-hashed assets and SW cache keyed by revision; Go tests for the headers.
- [x] G3 The wallpaper never adds scroll: measure every screen at 393x852,
  375x667 and 430x932 with and without tab bar and install banner; make the art
  a fixed clipped layer behind the content.
- [x] G4 Taller family covers: 1600x900 crop and taller display boxes, existing
  1600x600 covers still fine with object-fit: cover.
