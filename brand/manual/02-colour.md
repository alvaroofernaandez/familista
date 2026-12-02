# 02 · Colour

Source of truth: `brand/tokens/tokens.json`. Generated CSS: `web/static/css/tokens.css`. Specimen: `brand/colour/colour-system.png`. Every text/background pair below is enforced by `brand/tools/tokens/contrast_test.go` for every theme × accent × contrast combination (32 combinations plus defaults).

## Brand anchors (fixed, from the logo)

| Name | Hex | Pinned at |
|---|---|---|
| Tinta | `#2D4E9C` | `tinta-700` |
| Corona | `#F7C843` | `corona-400` |
| Lacre | `#E94B3C` | `lacre-500` |
| Papel | `#FFFDF6` | `arena-50` |

## Scales (50 to 950)

Built in OKLCH around the anchors (hue kept, lightness stepped, chroma tapered at the ends). Neutral is **arena**: a warm, slightly yellow grey (hue ~85, chroma ≤ 0.014), not blue-grey and not cream-terracotta.

| Step | tinta | corona | lacre | arena | acebo | ciruela |
|---|---|---|---|---|---|---|
| 50 | `#F7FAFF` | `#FEFAEF` | `#FFF8F7` | `#FFFDF6` | `#F5FCF6` | `#FFF8FD` |
| 100 | `#D3E2F7` | `#FDEECA` | `#FED9D3` | `#F8F4EC` | `#D6E6D9` | `#EDDBE8` |
| 200 | `#B4C9E8` | `#FBE2A3` | `#FDB8AD` | `#ECE7DE` | `#B7D0BC` | `#DAC0D3` |
| 300 | `#96B0D9` | `#F9D579` | `#FB9586` | `#D8D4CA` | `#99BA9F` | `#C7A5BE` |
| 400 | `#7998CA` | `#F7C843` | `#F37362` | `#BBB7AE` | `#7BA584` | `#B48BA9` |
| 500 | `#5E7FBB` | `#D5A31C` | `#E94B3C` | `#9C988F` | `#5D9069` | `#A17195` |
| 600 | `#4567AC` | `#B08212` | `#C5322A` | `#7B7770` | `#3E7B4F` | `#8E5881` |
| 700 | `#2D4E9C` | `#8C6201` | `#A31717` | `#5E5A54` | `#2A623B` | `#7B3F6E` |
| 800 | `#203976` | `#664506` | `#7C080E` | `#45423C` | `#174A28` | `#5E2B53` |
| 900 | `#132652` | `#442A00` | `#560006` | `#2B2924` | `#033315` | `#43173A` |
| 950 | `#081431` | `#231200` | `#330002` | `#181612` | `#001D08` | `#290522` |

Acebo (holly green) and ciruela (plum) are not logo colours: they exist for the success state and the user accents.

## Usage ratio

| Share | Colour | Where |
|---|---|---|
| ~60% | Papel / arena | Page, cards, whitespace |
| ~25% | Tinta | Text, strokes, primary actions, links |
| ~10% | Corona | Highlights, the "Reservado" badge, illustration fills |
| ~5% | Lacre | The seal: one small accent per screen (a dot, a ribbon, a count) |

Rules: Corona and Lacre never carry body text. Corona is never used as a thin line or text on Papel (1.55:1). Lacre text only at 24 px+ or bold 19 px+ (large text). One accent colour per screen: the user's chosen accent replaces Tinta for actions and links; the logo keeps its own colours.

## Semantic tokens

Same names in every theme; values change per `data-theme`, `data-accent`, `data-contrast`. Light values shown.

| Token | Light | Role |
|---|---|---|
| `bg` | `arena-50` | Page |
| `surface`, `surface-raised` | white | Cards, dialogs |
| `surface-sunken` | `arena-100` | Wells, inputs' surroundings |
| `border` | `arena-300` | Decorative dividers (not tested as UI) |
| `border-strong` | `arena-600` | Input borders (UI, 3:1) |
| `ink` | `tinta-900` | Primary text |
| `ink-muted` | `arena-700` | Secondary text, placeholders |
| `ink-inverse` | `arena-50` | Text on `ink` (toasts, tooltips) |
| `highlight` / `highlight-fg` | `corona-300` / `tinta-950` | Crown-yellow badge |
| `accent`, `accent-hover`, `accent-fg` | accent solid, hover, text on it | Primary buttons |
| `accent-text` | accent, text-safe | Links, small coloured text |
| `accent-display` | accent | Large coloured headings (3:1) |
| `accent-soft` / `accent-soft-fg` | tint / text on it | Chips, selected rows |
| `accent-ring` | accent | Focus ring (UI) |
| `{success,warning,danger,info}-{bg,fg,border}` | see below | Alerts, toasts, field states |

| State | bg | fg | border | Family |
|---|---|---|---|---|
| success | `acebo-100` | `acebo-900` | `acebo-600` | acebo |
| warning | `corona-100` | `corona-900` | `corona-700` | corona |
| danger | `lacre-100` | `lacre-900` | `lacre-600` | lacre |
| info | `tinta-100` | `tinta-900` | `tinta-600` | tinta |

Status is never conveyed by colour alone: always an icon or word too.

## Themes

| Theme | bg | surface | raised | sunken | ink | muted |
|---|---|---|---|---|---|---|
| Light | `#FFFDF6` | `#FFFFFF` | `#FFFFFF` | `#F8F4EC` | `#132652` | `#5E5A54` |
| Dark ("noche de tinta") | `#081431` | `#132652` | `#203976` | `#080F24` | `#F8F4EC` | `#BBB7AE` |

Dark is a deep ink-blue night, never pure black; text is warm paper (`arena-100`), not white. Selection: `data-theme="system"` follows the OS through `prefers-color-scheme`.

## High contrast (`data-contrast="more"`)

Raises the bar from AA to **AAA for text (7:1)** and 4.5:1 for large text and UI. Light: `ink` becomes `tinta-950`, borders and muted text darken, status text uses the 950 steps. Dark: background `#050A1A`, sunken `#000000`, borders and rings lighten, status text white. It composes with every accent and theme.

## User accents (D6)

| Accent | Light solid | Dark solid | Why |
|---|---|---|---|
| tinta (default) | `#2D4E9C` | `#7998CA` | The brand itself |
| lacre | `#C5322A` | `#F37362` | Logo red, deepened from `#E94B3C` so white text reaches 5.3:1 |
| acebo | `#3E7B4F` | `#7BA584` | Holly green: the Christmas colour that is not red, and the one most people ask for |
| ciruela | `#7B3F6E` | `#B48BA9` | A warm plum: a distinctly different hue that still sits well with Tinta and Corona |

Each accent defines the same eight tokens (`accent`, `accent-hover`, `accent-fg`, `accent-text`, `accent-soft`, `accent-soft-fg`, `accent-display`, `accent-ring`) for light, dark and both high-contrast variants. Corona is deliberately not an accent: it cannot carry text on Papel.

## Contrast results

Lowest margins found in the test run (ratio versus required):

| Combination | Tightest pair | Ratio | Required |
|---|---|---|---|
| light / acebo | `accent-fg` on `accent` | 4.97 | 4.5 |
| light / lacre | `accent-fg` on `accent` | 5.34 | 4.5 |
| dark / tinta | `ink-muted` on `surface-raised` | 5.50 | 4.5 |
| light / tinta | `ink-muted` on `surface-sunken` | 6.24 | 4.5 |
| any / high contrast | `ink-muted` on `surface-sunken` | 9.13 | 7 |

The full matrix (48 declared pairs) is in `brand/colour/colour-system.png`. Thresholds: text 4.5, large text 3, UI and focus ring 3 (high contrast: 7, 4.5, 4.5). They are never weakened to make a palette pass; change the palette instead.

## Rules

- Never use a primitive (`tinta-500`) in components. Use semantic tokens so themes, accents and high contrast work.
- New text/background combinations must be added to `$extensions.familista.pairs` in `tokens.json` so they are tested.
- Overlays use `overlay`, shadows use `shadow-color`: no hard-coded rgba.
- Corona on Papel only as a fill with Tinta text on it, never as text or a hairline.
