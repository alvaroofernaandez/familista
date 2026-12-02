# 03 · Typography

Source of truth: `brand/tokens/tokens.json` (`font.*`, `headings`, `readingFont`, `textSize`). Generated CSS: `src/styles/tokens.css`. Specimen: `brand/typography/type-system.png`. All faces are SIL OFL 1.1; licence texts sit next to the files in `public/fonts/`.

## Families

| Role | Family | Axes kept | Files |
|---|---|---|---|
| Display and headings (display, h1, h2) | Gluten | `wght` 100-900, `slnt` | `Gluten.woff2` |
| UI and body (default) | Schibsted Grotesk | `wght` 400-900 | `SchibstedGrotesk.woff2`, `-Italic` |
| Easy reading (user option) | Atkinson Hyperlegible Next | `wght` 200-800 | `AtkinsonHyperlegibleNext.woff2`, `-Italic` |

No monospace anywhere in the UI (D7).

## Self-hosting

- Files live in `public/fonts/` and are declared by `@font-face` in `tokens.css` with `font-display: swap`. No third-party font host.
- Subset (about 515 glyphs for Gluten, 392 Schibsted, 320 Atkinson): Basic Latin, Latin-1, Latin Extended-A/B, Latin Extended Additional, general punctuation (U+2010-203A), `€ № ™ − ≈ ≠ ≤ ≥ ← ↑ → ↓ ● ✓`. All OpenType layout features and variable axes kept, hinting dropped.
- Built with `hb-subset` (HarfBuzz) and `woff2_compress`, from the upstream TTFs (Gluten master: `brand/fonts/Gluten-Variable.ttf`; the others from `github.com/google/fonts`, `ofl/schibstedgrotesk` and `ofl/atkinsonhyperlegiblenext`).
- Sizes: Gluten 140 KB, Schibsted 57 + 61 KB, Atkinson 40 + 43 KB. Preload only `SchibstedGrotesk.woff2`; preload `Gluten.woff2` on pages with a display heading.

Reproduce a subset:

```sh
hb-subset SchibstedGrotesk[wght].ttf --unicodes="U+0020-007E,U+00A0-024F,U+1E00-1EFF,U+2010-203A,U+20AC,U+2116,U+2122,U+2190-2193,U+2212,U+2248,U+2260,U+2264,U+2265,U+25CF,U+2713" \
  --layout-features='*' --no-hinting --output-file=out.ttf && woff2_compress out.ttf
```

## Roles and scale

Root font size is 17 px (`--root-size`; 15 / 17 / 19 / 21 px for `data-text-size` s / m / l / xl). All sizes are in `rem`, so the text-size setting scales everything. Only headings are fluid.

| Role | Family and weight | Size token | Size (m) | Line height | Tracking |
|---|---|---|---|---|---|
| display | Gluten 600 | `--fs-display` `clamp(2.75rem, 1.7rem + 4.4vw, 4.75rem)` | 47 to 81 px | 1.1 | -0.01em |
| h1 | Gluten 600 | `--fs-h1` `clamp(2.125rem, 1.5rem + 2.6vw, 3.25rem)` | 36 to 55 px | 1.2 | -0.005em |
| h2 | Gluten 600 | `--fs-h2` `clamp(1.75rem, 1.35rem + 1.6vw, 2.25rem)` | 30 to 38 px | 1.2 | -0.005em |
| h3 | Schibsted 650 | `--fs-h3` 1.5rem | 25.5 px | 1.3 | -0.005em |
| h4 | Schibsted 650 | `--fs-h4` 1.25rem | 21 px | 1.3 | 0 |
| lead | Schibsted 400 | `--fs-lead` 1.1875rem | 20 px | 1.65 | 0 |
| body | Schibsted 400 | `--fs-body` 1rem | 17 px | 1.55 | 0 |
| small | Schibsted 400 | `--fs-small` 0.875rem | 15 px | 1.55 | 0 |
| label | Schibsted 600 | `--fs-xs` 0.8125rem | 14 px | 1.55 | +0.02em |
| button | Schibsted 600 | `--fs-body` | 17 px | single line | 0 |
| numeric | Schibsted 500, `tabular-nums` | `--fs-body` | 17 px | 1.55 | 0 |

Line-height tokens: `tight` 1.1, `snug` 1.2, `heading` 1.3, `body` 1.55, `relaxed` 1.65. Easy reading raises body line height to 1.65.

Numeric role: prices, counts, dates in tables and countdowns use `font-variant-numeric: tabular-nums` so columns align (`12,50 €` over `24,90 €`).

Max line length: **64 ch** for body (`--measure-body`), **44 ch** in narrow columns (`--measure-narrow`). Headings use `text-wrap: balance`.

Minimum rendered size: 14 px (label). Never below, even at the smallest text size setting.

## When Gluten is allowed

| Allowed | Never |
|---|---|
| display, h1, h2 | Body text, paragraphs, lists |
| The wordmark (outlined SVG, already drawn) | Buttons, links, chips, tabs |
| Short decorative titles on illustrations and social images | Inputs, labels, helper text, errors |
| | Numbers, prices, dates, tables |
| | Anything under 28 px |

Gluten is wide and loud: more than one Gluten heading per view competes with itself. h3 and below are always Schibsted.

## Handwritten headings off (`data-headings="plain"`)

`--font-heading` switches from Gluten to Schibsted Grotesk, `--heading-weight` from 600 to 700 and `--heading-tracking` to -0.015em. display, h1 and h2 keep their sizes and line heights. Layouts must not depend on Gluten's width: Schibsted is narrower, so nothing may be sized to fit a Gluten heading exactly. If Gluten fails to load, the stack is `Gluten, Schibsted Grotesk, ui-rounded, system-ui, sans-serif`.

## Easy reading (`data-font="easy"`)

`--font-body` becomes Atkinson Hyperlegible Next and body line height 1.65. Headings are unaffected (use `data-headings` for those). h3 and h4 follow the body family.

## Tailwind

`font-display` resolves to `--font-heading` (so it respects the headings setting), `font-sans` to `--font-body`. Size utilities: `text-display`, `text-h1`, `text-h2`, `text-h3`, `text-h4`, `text-lead`, `text-body`, `text-small`, `text-xs`.

## Rules

- One weight step per hierarchy level; never fake bold or italic.
- No uppercase text for sentences; labels stay in sentence case.
- No letter-spacing on body text.
- Spanish punctuation must render: check `¿ ¡ ñ á é í ó ú ü €` in every release (all present in the subsets).
