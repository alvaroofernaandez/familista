# Occasions inside the family, one carta per occasion

Goal: a family's occasions ("Navidad 2026", "Cumple Álvaro 2026") live on the
family screen, and each occasion has its own cartas. A group occasion (Navidad)
gives every member a carta; a birthday gives a carta only to the person it is
about, and everyone else in the family sees it and reserves from it.
Reservations belong to one occasion and never carry over to the next.

## Decisions

| ID | Decision | Status |
|---|---|---|
| O1 | One carta per perfil per occasion (owner chose it over one carta shown in several occasions) | Decided 2026-12-02 (owner) |
| O2 | `ocasiones.tipo` is `grupo` or `cumple`. `cumple` requires `perfil_id`, a member of the family; `grupo` forbids it | Proposed |
| O3 | One occasion per year: new occasions are never `anual`, since the year is part of the name and reservations must reset. Legacy `anual = 1` rows keep working for reminders. The `anual` column stays (lossless) | Proposed |
| O4 | Migration `0012_cartas_por_ocasion.sql`: `deseos.ocasion_id NOT NULL` (table rebuild). Existing wishes go to a new group occasion "Lista general" in the perfil's first family (lowest `familia_id`). Reservations ride along, because they are keyed by deseo. Nothing is deleted | Proposed |
| O5 | "Copiar deseos de otra ocasión": from your carta in one occasion you can copy wishes from your carta in another one. The copies have no reservations | Proposed |
| O6 | `listas` reads `ocasiones` by SQL; feature packages never import each other (`internal/architecture_test.go`) | Constraint |
| O7 | API: `GET /api/familias/{f}/ocasiones/{o}` returns the occasion and its visible cartas. The carta, deseos, order and reservas endpoints move under `/api/ocasiones/{o}/perfiles/{p}/…`. Endpoints addressed by deseo id derive the occasion from the deseo. The old `/api/perfiles/{p}/carta` routes are removed together with their frontend callers | Proposed |
| O8 | The free-text `deseos.ocasion` label (0009) leaves the UI; the column stays | Proposed |
| O9 | "Mi carta" tab: your carta in the next upcoming occasion you take part in; with none, the family list | Proposed |
| O10 | `/familia/ocasiones` folds into the family screen and redirects to it | Proposed |

## Tasks

- [x] O-1 Migration 0012 + `ocasiones` `tipo` rules, RED first: seeded deseos and reservas survive the migration and each deseo gets an occasion; `tipo` validation in create and update.
- [x] O-2 `listas` scoped by occasion: `cartaOf(ocasion, perfil, cuenta)`, the new routes, a 30-wish cap and the order per occasion. Tests: a birthday only admits the honoree's carta, a group admits every member, and anyone outside the family gets 404.
- [x] O-3 `reservas` scoped by occasion: the same wish in two occasions reserves independently, and the owner still never sees reservations.
- [x] O-4 Occasion detail endpoint with its cartas (wish counts), copy-from-another-occasion endpoint, `themes.ts` keyed by `tipo`, reminders still skip the honoree.
- [x] O-5 Family screen: list of occasions, the next one highlighted with its countdown, and an add form with a "Para todos / Cumpleaños de…" choice; `/familia/ocasiones` redirects.
- [x] O-6 Occasion screen and carta pages: open an occasion to see its cartas; `carta` and `carta/deseo` take `?ocasion=`; the "Mi carta" tab follows O9; the copy action is in the carta.
- [ ] O-7 Verify and clean up: `familias.go` wish counts, the `inicio` copy, the smoke test, screenshots at 375 and 1440 in light and dark, `make test`, `make build`.

## Coordination

The form-controls agent (C-2, C-2b) is editing form markup in `familia/ocasiones.astro`, `carta/deseo.astro` and `perfil`. Tasks O-5 and O-6 start after C-2 is committed. O-1 to O-4 are backend only and can start now.
