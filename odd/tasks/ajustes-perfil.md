# Ajustes, Mi perfil, Familia and the two headers

Owner, 2026-12-26: much better UI/UX, design and style for Ajustes with all its components, micro-interactions
and subpages; the same for the main Familia page, the two headers and "Mi perfil". Added the same day: much better
presentation of every carta, own and other people's, and consistency in the whole app: same sizes whatever the content.

## What is wrong today

- Headers: 137 px of a phone before any content; on a computer the logo shows twice and the title does not line up with the content.
- Ajustes: controls without a sample of what they do; "Borrar mi cuenta" next to a switch; `/ajustes/sesion` repeats the account and nothing links to it.
- Mi perfil: a long form with a save button far below, not the profile the family sees.
- Cartas: a wish is as tall as its text and photo happen to be, so a grid of them looks uneven. The same with tiles, sizes and family cards.
- Familia: an almost empty cover, people hidden behind three overlapping circles.

## Decisions

| Id | Decision | Status |
| --- | --- | --- |
| D1 | Headers: on phones both rows stay, slimmer; the title row says one useful line under the title and gets its shadow only once the page moves. On a computer it is one row: the logo lives in the sidebar, the title lines up with the content, the own avatar at the end | Decided |
| D2 | Ajustes shows what each choice does: themes as small drawn screens, text sizes as letters at their size. Starts with who you are | Decided |
| D3 | The account moves to `/ajustes/cuenta` (sign out, everywhere, delete). `/ajustes/sesion` goes | Decided |
| D4 | Mi perfil is the page the family sees; each block is edited in its own sheet and saved there. Empty blocks ask to be filled in. No page-long form, no save bar | Decided |
| D5 | Familia: everybody's face with their name in one strip, each opening their profile; Invitar ends the strip | Decided |
| D6 | Movement answers a tap (the choice slides, the theme fades in, a save confirms itself) and is off with "Reducir movimiento" | Decided |
| D7 | Same sizes everywhere: cards of one grid share their height, titles take two lines at most (whole on opening), photos have one shape, state and action always sit in the same place | Decided |
| D8 | A carta opens with whose it is and how it goes (wishes, reserved for others, the starred one); its owner never sees anything about reservations | Decided |
| D9 | No new dependency, no API change | Decided |

## Tasks

- [x] T1 The two headers, phone and computer.
- [ ] T2 Ajustes and `/ajustes/cuenta`, with their controls.
- [ ] T3 Mi perfil: the page the family sees, edited block by block.
- [ ] T4 Familia and Inicio.
- [ ] T5 Cartas, own and other people's: header, wish card, detail.
- [ ] T6 Same sizes in every grid and list of the app.
- [ ] T7 Brand reference in step; check dark, high contrast, very large text, 320 px, WebKit and Firefox.
- [ ] T8 Prod.
