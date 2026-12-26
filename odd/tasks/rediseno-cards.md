# Rediseño de cards — data that reads at a glance, on every screen

Source: owner request 2026-12-26 (better visual structure of the data in the cards; much better design of every card,
component and screen, each person's profile above all; keep improving speed and fluidity; finished work goes straight to
prod). Baseline taken the same day on a local build: 20 screens, 390x844 and 1280x860, light and dark, plus a slow phone.

| # | Decision | Status |
|---|---|---|
| D1 | One card grammar everywhere: a visual lead (face, date leaf, shop photo), the name, one line of facts, one state or action | Decided |
| D2 | Permanent edit/delete/move buttons leave the cards: one "Más opciones" button opens a native popover menu. Moving wishes is its own "Ordenar" mode, so several moves need one tap each. Rejected: swipe gestures (hidden, no keyboard) | Decided |
| D3 | An occasion leads with a calendar leaf and a countdown in words; the next one of each family travels inside `/api/familias`, no extra request | Decided |
| D4 | A wish shows the shop's photo, name and price, already stored by the server | Decided |
| D5 | A person's profile takes the colour they chose: a tinted header, birthday countdown, sizes as tiles, likes and dislikes as two clear blocks | Decided |
| D6 | The look, tokens, motion rules and reservation secrecy of `salto-calidad` stay; Gluten only for screen titles, family names on covers and numbers of 28 px or more | Decided |
| D7 | No new dependency. New icons come from the brand generator; every component change is mirrored in `brand/components/index.src.html` | Decided |

## Findings of the baseline

- Inicio: big, nearly empty covers; nothing says what comes next; "Crear otra familia" twice.
- Familia: occasion rows squeezed by two permanent buttons; a letter where the kind of occasion should be; no countdown.
- Personas: every row looks the same; four stacked buttons and a loose card.
- Ocasión: flat hero; an empty carta looks like a full one.
- Carta: own wishes carry four icon buttons each; photo and shop are stored but never shown; in someone else's carta price, link and action take three lines.
- Perfil: label/value list, no birthday countdown, colour unused; own form ends with a save button several screens down.
- Ajustes, Invitar: loose "Salir", long labels cut in fixed-height buttons, five similar actions.
- Desktop: one narrow column with full-width buttons.
- Slow phone, cold: FCP 2.0-2.1 s, LCP 2.3-2.6 s, 511-558 KB. Gluten is 140 KB, sidebar logos load on phones, cartas make requests they do not need (`/reservas` answers 403 to the holder, every family's occasions).

## Tasks

- [ ] T1 Speed: Gluten subset, no sidebar logos on phones, no wasted requests on cartas, next occasion inside `/api/familias`.
- [ ] T2 Shared pieces: new icons, date leaf, countdown, "Más opciones" menu, card grammar in CSS, buttons that wrap.
- [ ] T3 Inicio and Familia: family card with what comes next, occasion cards, grid on desktop.
- [ ] T4 Ocasión and Personas: hero with countdown, cartas full/empty, person cards.
- [ ] T5 Carta (own and others): wish card with photo, shop and price; menu and "Ordenar".
- [ ] T6 Perfil: person header in their colour, birthday, size tiles, likes; own form in sections with save always at hand.
- [ ] T7 Forms and the rest: Añadir deseo, Invitar, Nueva, Ajustes, Sugerencias, sign-in and amigo room on the same grammar.
- [ ] T8 Skeletons and brand reference in step; full pass (phone/desktop, 320 px, dark, large text, reduced motion, WebKit), tests, perf against the baseline.
- [ ] T9 Prod.
