# Brand tools

Go only, run from the repo root. Shared code: `scene/` (canvas, stickers, letters, rasterise), `hand/` (seeded hand-drawn strokes, CPython-compatible
`random`) and `logo/` (symbol drawings, wordmark placement). PNGs need `rsvg-convert` on PATH.

| Tool | One-liner | Writes |
|---|---|---|
| icons | `go run ./brand/tools/cmd/icons` | `brand/icons/svg/*.svg`, `sprite.svg`, `icons-sheet.png` |
| illustrations | `go run ./brand/tools/cmd/illustrations` | `brand/illustrations`, `brand/patterns`, `brand/stickers`, sheet PNG |
| kit | `go run ./brand/tools/cmd/kit` | `brand/logo/kit/{svg,png,web}`, `_sizes.json`, `_meta.json` |
| board | `go run ./brand/tools/cmd/board` | `brand/logo/kit/board/*.svg` + PNG (run after `kit`) |
| build2 | `go run ./brand/tools/cmd/build2` | `brand/logo/explorations/proposals-v2` (8 proposals, sheets, overview) |
| readme | `go run ./brand/tools/cmd/readme` | `docs/readme` (hero, cards, pasos) |
| social | `go run ./brand/tools/cmd/social` | `brand/social` (OG, lanzamiento, portada), SVG + PNG |
| wallpapers | `go run ./brand/tools/cmd/wallpapers` | `brand/wallpapers` (fondos leen `tokens.json`) |
| wordmarks | `go run ./brand/tools/cmd/wordmarks -fonts brand/fonts -out brand/tools/wordmarks.json` | outlined wordmarks (needs `hb-shape` and `hb-vector`, `brew install harfbuzz`) |

Every output is seeded: same input, same bytes. `wordmarks.json` is the canonical cache read by `kit` and
`build2`. Only Gluten ships in `brand/fonts`, so `wordmarks` rebuilds `p8` and keeps the other entries.
harfbuzz prints 6 decimals, so a rebuild moves the digits by about 1e-5 font units (same shapes, different
bytes): regenerate it only when the wordmark changes. `favicon.ico` is pixel-identical when rebuilt but its
PNG compression differs from the committed file.
