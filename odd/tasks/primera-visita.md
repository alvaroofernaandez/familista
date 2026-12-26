# Primera visita — the first look at every screen, and the first look at Familista

Source: owner request 2026-12-26 (keep the loop going: better UI/UX on every screen, more speed and fluidity; finished
and verified work goes straight to prod). Baseline taken the same day on a local build of `c257718` behind an HTTP/2 +
brotli proxy, slow phone (CPU x4, 150 ms): FCP 1.0 s, data on screen 1.1-1.2 s, CLS 0. The 2.0-2.3 s of
`rediseno-cards` were measured without compression.

| # | Decision | Status |
|---|---|---|
| D1 | The invitation page shows only what it already receives (family, who invites, how many). No faces, dates or cartas: anyone holding the link can open it without an account | Decided |
| D2 | Once a screen is idle it fetches the answers of the few screens that come next and keeps them in the tab, like a visit does. The next screen still asks the server and repaints if something changed. Rejected: keeping answers in localStorage or in the service worker (personal data left on a shared device) | Decided |
| D3 | Somebody else's carta and its reservations are never fetched ahead nor remembered | Decided |
| D4 | Nothing is fetched ahead with data saving on, nor without a connection | Decided |

## Tasks

- [x] T1 Invitation: brand, the family's drawn cover with the face of who invites, three lines on what Familista is; the expired one in step.
- [x] T2 First visits at once: Inicio warms its families, Familia its next occasions, Ocasión the own carta. RED first.
- [x] T3 Check what `rediseno-cards` left open: sign-in screens and Firefox; fix what shows up.
- [x] T4 Prod: `sha-3691d86`, 2026-12-26.
