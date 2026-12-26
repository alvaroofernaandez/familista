# Paste the link and the wish fills itself in

Owner, 2026-12-26 (loop): better UI/UX in every component and screen, and faster. Adding a wish is what people do most,
and the brand reference already draws three states of the link card (read, reading, could not read) the app never had.

## What is wrong today

- Pasting a shop link does nothing until saving: the person types by hand a name and a price the shop page already says.
- Saving waits for the shop, up to 10 s (5 s the page, 5 s its photo), with the button busy.
- A missing name or a wrong price is a message at the top; the field itself is not marked.
- Writing five wishes takes five trips from the carta to the form.

## Decisions

| Id | Decision | Status |
| --- | --- | --- |
| D1 | `POST /api/enlaces/vista` reads a link before saving: name, shop, price and photo. Signed-in only, 60 an hour per account, through the same guarded fetcher as saving (public addresses only) | Decided |
| D2 | The photo travels inside the answer. The address of the shop's image never reaches the browser, as today | Decided |
| D3 | What was read is kept in memory 10 minutes, per account, 32 links at most, so saving does not ask the shop again. Rejected: a table, for something that lives minutes | Decided |
| D4 | Only empty fields are filled in. What the person wrote is never touched | Decided |
| D5 | The price is read only when the page declares it in euros. Rejected: guessing it from the text | Decided |
| D6 | The drawn header of Invitar, Crear familia and Sugerencias stays: the owner asked for it (F6 of `preprod-fixes`) | Decided |
| D7 | No new dependency | Decided |

## Tasks

- [x] T1 Server: read a link ahead, its price, its limit, and saving without asking twice. RED first.
- [x] T2 Form: the three states of the link card, fields filled in, each error on its field.
- [x] T3 "Guardar y añadir otro".
- [x] T4 The five open dependency alerts (`domutils`, `css-what`, build only), if the build stays the same.
- [x] T5 Brand reference; check phone, computer, dark, very large text, 320 px, WebKit and Firefox.
- [x] T6 Prod: `sha-18b2a3c`, 2026-12-26. Health 200, public sign-in page 200, link reader refuses signed-out requests (401).
