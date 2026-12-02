# Familista — Logo kit v1

Hand-drawn envelope crowned like a letter to the Three Kings, with a Gluten wordmark.
The wobble is deliberate: it should look written by a child, never like a stock icon.

## Files

| Folder | Contents |
|---|---|
| `svg/` | Masters. `symbol`, `symbol-small`, `horizontal`, `stacked`, `wordmark`, each in four colourways (`` = full colour on Paper, `-reversed` = on Ink, `-black`, `-white`), plus `app-icon` and `app-icon-maskable` |
| `png/` | Transparent PNG of every master (1200 px wide; small cut and icons 512 px) |
| `web/` | `favicon.ico` (16/32/48), `favicon.svg`, `apple-touch-icon.png`, `icon-192/512.png`, `icon-maskable-512.png`, `site.webmanifest`, `head.html` |
| `board/` | Presentation: `01-cover`, `02-mockups`, `03-specs` (SVG + PNG) |

All artwork is outlined paths: no live text, rasters, filters or masks.

## Which version

- **Horizontal** is the default (app header, web, documents).
- **Stacked** when width is tight (cover, social posts, square formats).
- **Symbol** alone only where the name is already present nearby (avatar, stamp, loading).
- **Small cut** (`symbol-small`) from 16 to 48 px: thicker strokes, no fine wobble. Never use the full symbol below 49 px.

## Clear space and minimum size

- Clear space on all four sides: **x = the height of the crown** (≈ 60/256 of the symbol height).
- Minimum: horizontal 120 px / 30 mm wide; stacked 72 px / 20 mm wide; symbol 49 px; small cut 16 px.

## Colour

| Name | Role | HEX | RGB | CMYK (approx.) |
|---|---|---|---|---|
| Tinta | Primary, text, strokes | `#2D4E9C` | 45 78 156 | 71 50 0 39 |
| Corona | Crown fill, highlights | `#F7C843` | 247 200 67 | 0 19 73 3 |
| Lacre | Pearls, small accents | `#E94B3C` | 233 75 60 | 0 68 74 9 |
| Papel | Background | `#FFFDF6` | 255 253 246 | 0 1 4 0 |

CMYK values are a naive conversion: confirm with a print proof. No Pantone match has been chosen.

Measured WCAG contrast:

| Pair | Ratio | Use |
|---|---|---|
| Tinta on Papel | 7.69:1 | Any text (AA, AAA) |
| Tinta on Corona | 4.96:1 | Text (AA) |
| Lacre on Papel | 3.73:1 | Graphics and text ≥ 24 px only |
| Corona on Papel | 1.55:1 | Never for text or thin lines |

## Approved backgrounds

Papel, white, Tinta (use `-reversed`), and any photo dark or light enough to keep 4.5:1 against the version used.
On Corona or Lacre fills use `-black`/`-white` only if contrast holds; full colour on Corona hides the crown.

## Don't

Stretch, recolour, rotate, redraw the wobble, add shadows or gradients, set the name in another font,
or place the logo on a background without contrast.

## Typography

- Wordmark: **Gluten** (Etcetera Type Co, SIL Open Font License 1.1, see `OFL-Gluten.txt`), weight 640, lowercase, outlined with harfbuzz kerning.
- UI typefaces are decided in the design system, not here.

## Open items

- Trademark search not done (OEPM / EUIPO) before launch.
- Wobble is generated with a fixed seed; any redraw must come from the SVG masters, not be regenerated.
