# Test accounts and test members for preprod

Goal: on preprod, real people (the owner and his brother, each on a phone) can
sign in with one tap and fill a family with fake members, so features such as
the amigo invisible draw can be tried without real emails or more people.

## Decisions

- P1 One switch, `PRUEBAS=true`, read in `Config` and off by default. Preprod
  sets it; prod never does. When off, the routes are not registered (404) and
  the UI shows nothing.
- P2 "Entrar con una cuenta de prueba" on `/entrar`: one POST creates a cuenta
  with an invented Spanish name and an email under `prueba.invalid` (reserved
  TLD, never deliverable), creates its own perfil and starts a normal session.
  No email, no Google, no Turnstile.
- P3 "Añadir 3 miembros de prueba" in a family, admins only: creates 3 test
  cuentas, each with its own perfil joined to the family as a normal member.
  Nobody signs in as them; they exist to fill draws, polls and lists.
- P4 Test cuentas are marked (`prueba` column) so they can be listed and
  deleted later, and so a badge "Prueba" can show next to them.
- P5 The frontend learns the switch from an existing public config/status
  endpoint if there is one, otherwise a tiny `GET /api/pruebas` that only
  exists when the switch is on.
- P6 Abuse guard even on preprod: the sign-in endpoint reuses the existing
  per-IP limiter if `cuentas` has one.

## Tasks

- [x] PT-1 Migration: `prueba` flag on cuentas. Config `Pruebas` from
  `PRUEBAS`. Tests: flag parsing, default off.
- [x] PT-2 Backend: `POST /api/pruebas/cuenta` (P2) and
  `POST /api/familias/{id}/pruebas` (P3), registered only when on. Tests:
  routes 404 when off; sign-in returns a session cookie; members join as non-admin;
  non-admin gets 403; emails end in `@prueba.invalid`.
- [x] PT-3 Frontend: button on `/entrar`, button in the family screen for admins,
  "Prueba" badge. Matches brand components.
- [ ] PT-4 Verify: two isolated browsers sign in as test accounts, invite each
  other, add members, run an amigo draw; `go vet`, `go test -race`,
  `make test`, `make build`. Tell the panel session to set `PRUEBAS=true` on
  preprod only.
