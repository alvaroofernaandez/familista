# Brand system — Familista

Goal: a professional, restrictive brand and design system that covers everything the mini app ships,
so feature work needs almost no visual corrections. Logo kit v1 (`brand/logo/kit/`) is the starting point.

Scope: identity rules, tokens, typography, icons, illustrations, UI components and screens,
transactional emails (react-email), social/OG and marketing templates, README, brand manual.
Out of scope: email sending provider, app scaffolding beyond what emails need, copywriting for the landing page body.

## Decisions

| ID | Decision | Status |
|---|---|---|
| D1 | UI typefaces: Schibsted Grotesk (body, UI) + Gluten (display, headings) | Decided 2026-12-02 |
| D2 | Light + dark themes from v1, plus a Settings page where each person personalises the interface | Decided 2026-12-02 |
| D6 | Personalisation axes, all token-driven via `data-*` attributes on `<html>`: theme (system/light/dark), accent (4 brand-safe options), text size (4 steps), density (comfortable/compact), reading font (Schibsted Grotesk / Atkinson Hyperlegible Next), handwritten headings on/off, reduced motion, high contrast | Decided 2026-12-02 |
| D7 | Typefaces: Gluten (display), Schibsted Grotesk (UI, default), Atkinson Hyperlegible Next (easy-reading option). No monospace in the UI | Decided 2026-12-02 |
| D8 | Nothing technical ever reaches the UI or an email: no ids, UUIDs, error codes, stack traces, HTTP statuses, raw URLs as labels, or jargon (token, null, undefined, server, database). Enforced by the glossary in T2 and a copy test in T5/T9 | Decided 2026-12-02 |
| D3 | Email sending provider | Deferred to the app plan |
| D4 | Emails live in the app repo (`emails/`), rendered server-side with `@react-email/render`; React is server-only | Default |
| D5 | Tokens: one DTCG JSON source → `tokens.css` (CSS variables + Tailwind v4 `@theme`) | Default |

## Tasks

- [x] T1 Repo bootstrap: `git init`, `.gitignore`, `package.json` (pnpm), commit logo kit v1.
- [x] T2 Foundations: purpose, values, personality, voice and tone, Spanish microcopy rules, glossary (carta, deseo, reservar, ocasión, familia), what the brand never says.
- [x] T3 Colour: 50–950 scales for Tinta, Corona, Lacre and a warm neutral; semantic colours (success, warning, danger, info); light theme (+ dark if D2); usage ratio; full contrast matrix.
- [x] T4 Typography: chosen UI faces (D1), self-hosted woff2 subsets (latin + latin-ext), type scale, line heights, tracking, rules.
- [x] T5 Tokens: `brand/tokens/tokens.json` → `src/styles/tokens.css`; spacing, radius, borders, shadows, motion, z-index, breakpoints. RED first: a Vitest test that every text/background token pair declared as text meets WCAG AA.
- [x] T6 Icons: 24 hand-drawn icons on a 24 px grid, same stroke and wobble rules as the symbol; SVG files + sprite; usage rules.
- [x] T7 Illustrations and patterns: empty states (no wishes, no family, invite expired, 404, offline), seasonal pattern tile, stickers.
- [x] T8 Components and screens: buttons, inputs, select, textarea, checkbox, cards, wish item, reservation states (holder vs family), avatars (account and managed profile), badges, toasts, dialogs, navigation, link preview card, empty states; screens: sign-up, create family, family home, member list, list detail, add wish, invite share, join via invite, settings, suggestions. Published as a Claude artifact.
- [x] T9 Emails (react-email): shared layout and components; templates: welcome, family invite, member joined (admins), reservation confirmation (reserver), reserved wish removed (reserver), occasion reminder, suggestion received, suggestion shipped; Spanish copy, preview text, plain-text part, dark-mode safe. Clerk auth email templates (verification code, magic link) styled to match. RED first: render tests, and a test that no email addressed to a list holder contains reservation data.
- [x] T10 Social and marketing: OG images (default, invite, list), README banner, launch formats (1080×1080, 1080×1920, 1600×900), landing hero layout.
- [x] T11 Brand manual: one HTML + PDF manual compiling T2–T10, with approval rules and misuse.
- [x] T12 Review pass: render everything, open in Preview, fix, commit per task.

## Risks

- Time: this is about 1–1.5 days against a launch this week. The design system prevents rework later, so it stays.
- Reservation privacy leaks through email are the main product risk; T9 tests it.
- Font licences: only OFL faces.

## Additions 2026-12-02

| ID | Decision | Status |
|---|---|---|
| D9 | No Python anywhere. Brand generators are Go (`brand/tools/hand` package + `brand/tools/cmd/<tool>`), rasterised with `rsvg-convert`, PNGs optimised with `oxipng` | Decided 2026-12-02 |
| D10 | GitHub repo `familista`, private like `pen`; README in the pen style: image-first, almost no text, nothing technical visible | Decided 2026-12-02 |

- [x] T13 Go tooling: port every `brand/tools/*.py` to Go, regenerate all outputs, delete the Python; redraw the `reservado` icon so it reads at 16 px.
- [x] T14 Wallpapers: decorative backgrounds for sign-in, family home, list, invite/join, settings and empty pages; light, dark and high contrast; desktop and mobile; calm behind content.
- [x] T15 Repository and README: create the GitHub repo, README hero and cards composed from brand assets.

## Additions 2026-12-02 (stack)

| ID | Decision | Status |
|---|---|---|
| D11 | All-Go app, no Node anywhere: one Go binary, `html/template` server rendering, htmx or plain JS for interactivity, SQLite/libSQL, Clerk and Anthropic Go SDKs. Supersedes the Astro plan | Decided 2026-12-02 |
| D12 | Emails are Go `html/template` + plain-text templates rendered by the app; supersedes D4 (react-email) | Decided 2026-12-02 |
| D13 | Tokens compile to plain CSS custom properties (no Tailwind, no `@theme` blocks); supersedes the Tailwind part of D5. Web assets live in `web/static/` (`css/tokens.css`, `fonts/`) for `embed` | Decided 2026-12-02 |

- [x] T16 Port T2–T5 tooling to Go: token builder (`brand/tools/cmd/tokens`), contrast and build tests as `go test` with the same 48 pairs and thresholds (RED first by mutating a token), specimens renderer; move `src/styles/tokens.css` → `web/static/css/tokens.css` and `public/fonts/` → `web/static/fonts/`; delete `package.json`, `pnpm-lock.yaml`, `scripts/`, `tests/`, `src/`, `public/`.
- [x] T17 Status icons: hand-drawn icons for badge, notice, toast and dialog variants (info, success, warning, danger, highlight, count-free roles and states), wired into components and screens, artifact republished.
- T9 now uses Go templates (D12); its RED tests become `go test`.

## Additions 2026-12-02 (licence)

| ID | Decision | Status |
|---|---|---|
| D14 | Repo public for review, all rights reserved (no open-source licence); brand reserved; OFL fonts keep their licence; PRs only with written rights assignment. Supersedes the "private" part of D10. App is a public free SaaS | Decided 2026-12-02 |

## Additions 2026-12-02 (frontend)

| ID | Decision | Status |
|---|---|---|
| D15 | Frontend is Astro (SSR, Node adapter) with `.astro` components that reuse the brand CSS (`tokens.css`, `components.css`) and markup from `brand/components` unchanged; backend is a Go JSON API (SQLite/libSQL, Clerk, emails D12). Supersedes the frontend part of D11; Node is allowed only in the frontend app. Reservation privacy is enforced in the Go API, never in the frontend | Decided 2026-12-02; SSR/Node part superseded by D16 in `odd/tasks/app.md` (static Astro embedded in the Go binary) |
