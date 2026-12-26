# Salto de calidad — UI/UX, motion and speed on every screen

Source: owner request 2026-12-26 (whole platform, phones first; animations, transitions, states, custom animated SVGs in the
hagaharness StatusArt style adapted to Familista; skeletons, loader, components, performance; no visual jumps or wrong
micro-interactions). Baseline taken the same day on a local build: 20 screens, 390x844 and 1280x860, light and dark.

| # | Decision | Status |
|---|---|---|
| D1 | Familista keeps its hand-drawn look (offset shadows, opaque cards, wallpapers). From hagaharness we take the technique (layered inline SVG scenes on theme tokens, CSS-only motion), not the look | Decided |
| D2 | Scenes come from the brand generator (`brand/tools/cmd/illustrations`), one theme-aware file per scene; the existing light/dark illustrations keep their bytes | Decided |
| D3 | Motion only on transform and opacity, with the existing tokens; `data-motion` and `prefers-reduced-motion` leave everything still and usable | Decided |
| D4 | No new dependency. Page-to-page transitions are the browser's own (`@view-transition`); browsers without it navigate as today | Decided |
| D5 | The holder's cartas keep the secrecy rules of the brand README: nothing about reservations, not even an animation | Decided |
| D6 | Personal data is never written to the service worker cache; what a tab remembers to avoid title and avatar jumps goes to `sessionStorage` and is dropped on sign-out | Decided |
| D7 | Every component change is mirrored in `brand/components/index.src.html` | Decided |

## Findings of the baseline

- Preferences are only fetched on `/ajustes`: on a new device the dark theme, text size, etc. do not apply anywhere until that screen is opened, and "Del móvil" (the default) shows light on a dark phone.
- `/css/*.css` has no version in its URL and Cloudflare keeps it 4 h: after a deploy people can get new HTML with old CSS.
- The amigo room shifts 0.455 CLS while loading. Every screen shows the same three-line skeleton whatever comes next; titles and avatar pop in late.
- On phones, rows with badges squeeze the name into 3-5 lines (Personas, Ocasiones, "Ver la familia"); loose text sits on top of the wallpaper art in cartas.
- Reserving, moving or deleting a wish waits for the API and three more requests, then repaints the whole list.
- The chosen colour in Ajustes is marked with a cross. Dialogs and toasts vanish with no exit. Hover styles stick on touch screens.

## Tasks

- [x] T1 Preferences on every signed-in screen; the default follows the phone's theme from the first paint.
- [x] T2 Speed: versioned CSS/JS URLs, instant shells from the service worker, previous build kept one generation; every signed-in screen is precached, so no separate prefetch.
- [x] T3 Motion base: page-to-page transitions with a still header and tab bar, press feedback, hover only where there is hover, dialog and toast exits, content entrance, button busy without width change, error shake.
- [x] T4 Skeletons shaped like what is coming, on every screen; titles and avatar without jumps.
- [x] T5 Animated scenes: generator, component, the six existing states and the new ones (loading letter, sent, check your mail, error, draw), used on every screen that has the state.
- [x] T6 Phone layout of rows, family summary, cover, text over the wallpaper, collapsing header; colour swatch mark.
- [x] T7 Cartas: immediate reserve/release/move/delete with undo on failure, animated reorder and filters.
- [x] T8 Amigo invisible: no jump while loading, poll bars that grow, a better reveal.
- [x] T9 Forms: same date picker everywhere, sheets that close the same way, sign-in and mail screens.
- [x] T10 Brand reference in step; full pass on phone/desktop, light/dark, reduced motion, large text; `make test`, `make build`.
- [x] T11 Deploy with the panel session. Preprod (sumi-panel #279) and prod (#280) on sha-cdc8296, 2026-12-26.
