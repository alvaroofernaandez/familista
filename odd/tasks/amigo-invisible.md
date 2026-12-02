# Amigo invisible, a live draw instead of a carta

Goal: "Amigo invisible" stops being a group occasion like Navidad. It is a
secret one-to-one exchange: a live draw tells each person who they give to,
the family votes live on a maximum spend and on the day to swap gifts, and
there is no carta, no wish list and no reservation.

## Decisions

| ID | Decision | Status |
|---|---|---|
| A1 | `ocasiones.tipo` gains `amigo`. An `amigo` occasion has no carta, deseos or reservas: `listas` and `reservas` answer 404 for it, and the occasion screen shows the draw room instead of cartas | Decided 2026-12-02 (owner) |
| A2 | Participants default to every family member; the admin can remove someone before the draw. A draw needs 3 or more participants | Proposed |
| A3 | The draw runs on the server with `crypto/rand` as a random derangement (no one draws themselves). Owner chose no exclusions | Decided 2026-12-02 (owner) |
| A4 | Each account sees only the result of the perfiles it owns (its own, and any child perfil it manages). Nobody, the admin included, can read anyone else's pair; the API never returns the full set | Proposed |
| A5 | Budget: amounts are proposed (10, 20, 30, 50 € seeded, anyone adds another), one vote per participant, counts update live, the admin closes the vote and the most voted wins (ties go to the lower amount) | Decided 2026-12-02 (owner) |
| A6 | Exchange date: the same vote mechanics with proposed days; on close the winner becomes `ocasiones.fecha` (ties go to the earlier day) | Decided 2026-12-02 (owner) |
| A7 | Real time via Server-Sent Events on stdlib `net/http`, no new dependency: `GET /api/ocasiones/{o}/directo`. An in-process hub fans out events per occasion (presence, votes, poll closed, draw started). Each stream clears its write deadline with `http.ResponseController` because the server's `WriteTimeout` is 30 s. One binary, so no broker | Proposed |
| A8 | The draw is shown live: the admin presses "Sortear", every open page gets `sorteo` at once and plays the same animation (names shuffling, then a reveal of your own result). Anyone who opens the page later sees the result directly, with a replay button | Proposed |
| A9 | Once drawn, participants and polls are locked. The admin can redo the draw only with a confirmation, and every result changes | Proposed |
| A10 | The service worker never touches `/api/` streams (SSE must not be cached) | Constraint |
| A11 | A new feature package `internal/amigo`; it reads `ocasiones` and `miembros` by SQL and imports no other feature package (`internal/architecture_test.go`) | Constraint |

## Tasks

- [x] AI-1 Migration 0014: `ocasiones.tipo` accepts `amigo`; tables `amigo_participantes`, `amigo_parejas` (giver → receiver, unique both ways), `amigo_opciones` (kind presupuesto|fecha, value) and `amigo_votos` (one per participant and kind). RED first: the tipo check, and the migration keeps existing occasions.
- [x] AI-2 `internal/amigo` draw: a derangement over n ≥ 3, deterministic under an injected rand for tests; a property test over many seeds (a permutation, no fixed point). Draw, redraw and lock rules; A4 visibility (another account's pair is never returned).
- [x] AI-3 Polls: add option, vote, change vote, close (admin only), tie rules A5/A6, the date winner written to `ocasiones.fecha`; `listas`/`reservas` return 404 for `amigo`.
- [ ] AI-4 Live hub and `GET …/directo` SSE: subscribe and unsubscribe per occasion, presence, events published after each write commits; a test with `httptest` reading the stream; the write deadline is cleared; the service worker skips it.
- [ ] AI-5 Frontend: the "Amigo invisible" preset creates `tipo: amigo`; the occasion screen for `amigo` shows the room (who is here, both polls with live bars, participants, the admin "Sortear" button) and no cartas; `EventSource` with reconnect.
- [ ] AI-6 Draw animation and reveal: a name shuffle that slows into the result, reduced-motion fallback (a direct reveal), "Volver a ver" replay, brand tokens and icons only.
- [ ] AI-7 Verify: two browsers in the same room (vote in one, see it in the other; draw in one, both animate), screenshots at 375 and 1440 in light and dark, `make test`, `make build`.
