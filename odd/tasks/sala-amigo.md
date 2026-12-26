# The amigo invisible room

Owner, 2026-12-26 (loop): clearer data in the cards, better design of every component and screen, and keep it fast.
The room is the screen the last rounds did not reach.

## What is wrong today

- People change colour: the room ignores the colour each one chose, and so do the result card and the reveal.
- "Amigo invisible" is written three times before the first piece of data.
- After the draw the closed polls take most of the page to say one figure each, and explain twice that voting is over.
- After the draw with no day voted, the header still says the day is being voted.
- Who takes part is a list of tall rows with nothing to do in them.
- Keyboard: after reserving a wish in WebKit the focus falls to the page instead of staying on the card.

## Decisions

| Id | Decision | Status |
| --- | --- | --- |
| D1 | `GET /api/ocasiones/{id}/amigo` adds `color` to each person (additive). Members of the family already see it everywhere else | Decided |
| D2 | People are faces with their name, each opening their profile, with "Aquí" under who has the room open. The rows with a switch stay only for who can use the switch: an admin before the draw | Decided |
| D3 | After the draw one card, "Lo acordado", says the budget and the day in two boxes of one size. A poll with votes that an admin still has to close keeps its card | Decided |
| D4 | The kind of the occasion is not repeated when it is also its name | Decided |
| D5 | No new dependency | Decided |

## Tasks

- [x] T1 The chosen colour in the room, the result and the reveal.
- [x] T2 Faces for the people of the room.
- [x] T3 "Lo acordado" after the draw, and a header that tells the truth and does not repeat itself.
- [x] T4 Focus stays on the card after reserving.
- [x] T5 Brand reference; check dark, contrast, very large text, 320 px, WebKit and Firefox.
- [x] T6 Prod: `sha-3e65dd7`, 2026-12-26. Health 200, `/entrar` 200. Not rechecked in high contrast.
