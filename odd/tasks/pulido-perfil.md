# Profile photo, sizes, family cards and loading states

Goal: the profile photo sticks the moment you pick it and shows in the top bar;
sizes are picked from lists instead of typed; family cards look finished, with
or without a cover photo; and every page shows a skeleton while it loads and
animates into the next one.

## Findings

- The photo upload works (`fotos` rows 1-3 exist for cuenta 1) but `perfiles.foto_id`
  stays empty: the photo only sticks after "Guardar", which sits below the fold, and
  the toast is the only hint. `PUT /api/perfiles/1/perfil` returns 200 when called.
  Leaving the page drops the photo and every other unsaved field.
- The top bar avatar reads `GET /api/perfiles` once per page load, so a new photo
  only shows there after a reload.

## Decisions

| ID | Decision | Status |
|---|---|---|
| P1 | Picking a photo saves it at once through `PUT /api/perfiles/{p}/foto` (`{fotoId}` or `null` to remove), not through the whole-profile PUT, so unsaved fields are not saved by surprise | Proposed |
| P2 | After a photo change the page dispatches `familista:perfil` and the top bar repaints its avatar without a reload | Proposed |
| P3 | Leaving `/perfil` with unsaved changes asks for confirmation (`beforeunload`) | Proposed |
| P4 | Sizes: three custom selects (the C-1 combobox) — "Parte de arriba" (kids 2-16 años, XS-XXXL), "Pantalón" (kids 2-16 años, EU 32-56) and "Calzado" (EU 16-50 with half sizes), each with "Prefiero no decirlo". Migration adds `talla_pantalon`; `talla_ropa` keeps the top size. Old free-text values that are not in a list are kept and shown as an extra option | Proposed |
| P5 | A family without a cover gets a drawn cover: the brand star pattern tinted by family id, with the family's initial in the hand-drawn style; no photo upload needed | Proposed |
| P6 | Family card: cover with a soft vignette, name, member avatar stack, "La administras" badge, next occasion with countdown once O-5 lands; whole card is one link with hover lift and focus ring | Proposed |
| P7 | Loading: each page renders a skeleton of its own layout (cards on `inicio`, wishes on `carta`, form on `perfil`, list on `sugerencias`) with a shimmer, swapped for content with a fade | Proposed |
| P8 | Page transitions: cross-document View Transitions (`@view-transition { navigation: auto }`), no dependency; the top bar and tab bar stay put, content slides by direction of the tab, the family cover morphs into the family header. Reduced motion gets a plain cross-fade. Browsers without support navigate as today | Proposed |

## Tasks

- [x] P-1 Photo saves on pick (P1), top bar repaints (P2), unsaved-changes guard (P3). RED first: Go test for `PUT /api/perfiles/{p}/foto` (claims, replaces and drops the old photo, refuses someone else's photo).
- [x] P-2 Sizes as custom selects (P4): migration `talla_pantalon`, server validation of the lists, legacy value kept. Tests for the lists and the legacy value.
- [x] P-3 Family cards and drawn cover (P5, P6) on `inicio`.
- [x] P-4 Skeletons per page (P7) and View Transitions (P8). Done in salto-calidad T3 and T4 (fe4fbe2, 8edc8a1).
- [ ] P-5 Verify: screenshots 375 and 1440, light and dark, reduced motion; `make test`, `make build`.

## Coordination

- P-1 and P-2 edit `web/src/pages/perfil/index.astro`, which the birthday-picker work (C-2b) has uncommitted: they start after C-2b is committed.
- P-3 touches `inicio.astro`; O-5 rewrites `familia/index.astro`. P-3 does not touch the family screen.
- P-4 touches `App.astro` and every page's markup: it runs after O-5/O-6 or rebases onto them.
