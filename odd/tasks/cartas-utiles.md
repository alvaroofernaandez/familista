# Every card says what you came to find out

Owner, 2026-12-26 (loop): better structure of the data in the cards, better UI/UX in every screen and in each person's
profile, and faster. Seventh round, from looking at the 17 screens at 390 and 1280.

## What is wrong today

- Occasion: the cartas with wishes end up below the empty ones, and none says how many wishes are still free to give.
- The profile of somebody who has told nothing is a name and a line that sends you to a carta that may be empty too.
- "Ver su carta" without an occasion asks for every family and every occasion, one request each, before it opens.
- The price of a shop is almost never read: of 7 real product pages that let themselves be read, 1 declares it in the tags
  we read; the others use JSON-LD (4) or microdata (2), and one of them (IKEA) 1.2 MB into the page.
- A wish without a photo shows a blue star, the same drawing that means "mucha ilusión".
- The amigo room before the draw is six screens long: each row repeats in words what its switch says.

## Decisions

| Id | Decision | Status |
| --- | --- | --- |
| D1 | How many wishes are left goes in its own answer, `GET /api/ocasiones/{id}/reservas`, inside `reservas`: the only package that reads reservations. Rejected: adding it to the occasion, which the browser remembers | Decided |
| D2 | That answer leaves out every carta the viewer owns or manages, and is never remembered in the browser | Decided |
| D3 | Order of the cartas: yours, the ones you manage, then those with wishes, then the empty ones | Decided |
| D4 | `GET /api/perfiles/{id}/cartas`: the upcoming cartas of a person in the families you share, and how many wishes each has. Nothing about reservations | Decided |
| D5 | Price from JSON-LD and microdata, only in euros and only when every price declared for the product agrees. No price is better than a wrong one | Decided |
| D6 | The page of a shop is read as it arrives and only as far as needed, up to 2 MB (was 512 KB, always whole) | Decided |
| D7 | No new dependency | Decided |

## Tasks

- [x] T1 Shop link: price, name and photo from JSON-LD and microdata; stop reading when all is known. RED first.
- [x] T2 Occasion: how many are left and how many you give; cartas with wishes first. RED first, secrecy included.
- [x] T3 Profile: the person's cartas, straight to each one; an honest text when there is nothing.
- [x] T4 Wish without a photo: a gift in its own colour. Amigo room: shorter rows, centred draw.
- [x] T5 Speed: measure before and after, the opening of a carta from a profile included.
  Slow phone, median of 3: a carta opened without its occasion 1.72 s → 1.39 s; occasion and profile unchanged (1.2 s).
- [x] T6 Brand reference; check phone, computer, dark, high contrast, very large text, 320 px, WebKit and Firefox.
- [x] T7 Prod. sha-5a799ad live since 2026-12-26T22:21:35Z, health ok 200, public checks ok. Loop stopped by the owner after this round.
