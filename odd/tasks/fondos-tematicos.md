# Richer wallpapers that frame the content, plus seasonal themes

Goal: every wallpaper has more hand-drawn detail arranged as an irregular frame
around the content (never under it, never louder than it), and the app shows
themed wallpapers by date: Christmas from 1 December to 6 January, and birthday,
wedding, baby and secret-santa themes for the matching occasion.

## Decisions

| ID | Decision | Status |
|---|---|---|
| F1 | Frame, not scatter: motifs hug the safe zone along an irregular band (varying depth per edge, clusters and gaps), bigger and denser at the outer edge, smaller and sparser near the content. Safe-zone ink stays at or under the current README limit (8 %, today 0.4 %); a test fails if any wallpaper puts ink in its safe zone above it, or if any edge band is empty | Decided 2026-12-02 (owner: "rodeando irregularmente al contenido") |
| F2 | More detail on the existing ten screens (same scenes, richer: secondary motifs, small textures, hatching), same palette, stroke and file budget (< 40 KB each) | Decided 2026-12-02 |
| F3 | Seasonal themes by date: `navidad` (tree, baubles, holly, snow, the three crowns, gift tags) replaces the frame on every app screen from 1 Dec to 6 Jan (Europe/Madrid calendar day). Rest of the year, the normal screen wallpaper | Decided 2026-12-02 (owner chose "Por fecha") |
| F4 | Occasion themes: `cumpleanos` (cake, balloons, candles), `boda` (rings, bells, flowers), `bebe` (rattle, clouds, little socks), `amigo-invisible` (envelopes with question marks, wrapped mystery boxes). Chosen from the occasion name (keywords, accent- and case-insensitive) or a birthday linked to a perfil; shown where that single occasion is the subject (the ocasiones screen for its next occasion within 30 days, and its own view if there is one). No schema change | Decided 2026-12-02 |
| F5 | Theme wallpapers are one set per theme (light, dark, hc x desktop, mobile) with a generic, conservative safe zone so they fit any screen; contrast-more keeps hc, forced-colors removes them, as today | Decided 2026-12-02 |
| F7 | Art direction (owner: "deben ser fondos con sentido artístico"): the F-1 frame reads as random confetti. Each wallpaper becomes a composed scene: one hero motif, a few supporting ones and small accents (clear size hierarchy), a path or curve that leads the eye towards the content, deliberate negative space, two or three colours per scene, no repeated motif side by side. Still around the content, never under it | Decided 2026-12-02 |
| F6 | Theme choice is a pure TS helper (`themeFor(date, occasion?)`) tested with `node --test`; pages only apply its result | Decided 2026-12-02 |

## Tasks

- [x] F-1 Generator, RED first: safe-zone and edge-band tests in `brand/tools/cmd/wallpapers`; irregular frame layout helper; richer detail on the ten screens; regenerate, copy to `web/static/wallpapers`, update `brand/wallpapers/README.md` and the sheet.
- [x] F-2 Theme scenes: `navidad`, `cumpleanos`, `boda`, `bebe`, `amigo-invisible` (light, dark, hc; desktop, mobile), same tests.
- [x] F-3 App, RED first: `themeFor` helper and tests; `--wp-*` CSS vars for themes; layouts apply navidad by date and occasion themes on the ocasiones screen.
- [x] F-4 Verify: screenshots 375 and 1440, light and dark, of inicio, carta, familia, ocasiones and acceso, normal and with navidad forced; no content over drawing, no horizontal or page scroll; `make test`, `make build`.
- [x] F-5 Recompose F7: replace the random frame fill with composed scenes for the 10 screens and 5 themes (acceso first); keep the safe-zone and edge tests green; review each wallpaper alone and under the UI.
