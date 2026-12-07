# Pulido QA — fixes from the preprod browser pass

Source: browser pass on preprod at `sha-3560176` (2026-12-07), two test accounts, desktop only.
Goal: fix the five small findings before v1.0.0. The prod `METRICS_TOKEN` check is the owner's (OpenBao), not a task here.

| # | Decision | Status |
|---|---|---|
| D1 | Layout shifts are fixed by reserving the space up front, not by moving content later | Decided |
| D2 | The family-name phrasing reuses the rule `unirse.astro` already applies (no second copy) | Decided |
| D3 | Own cartas come first for every member: own perfil, then the perfiles they manage, then the rest in the current order | Decided |
| D4 | After the draw, a poll's badge and actions must agree with what the server accepts; take the smallest change that makes them agree | Decided |

## Tasks

- [ ] Q1 `/entrar`: the Turnstile widget no longer pushes the buttons down when it loads (reserve its height before it renders) (`web/src/pages/entrar/index.astro`).
- [ ] Q2 Add/edit wish: the link preview slot is shown as soon as the link field has text, so the card filling in later does not move the fields below (`web/src/pages/carta/deseo.astro`).
- [ ] Q3 Invite page: "unirse a la familia Familia QA" says "unirse a la familia QA", with the same rule as `unirse.astro:79`, shared rather than copied (`familia/invitar.astro`, `unirse.astro`).
- [ ] Q4 Occasion page: your own carta is listed first, then the ones you manage, for every member, not only the creator (`familia/ocasion.astro` or the API order behind it).
- [ ] Q5 Amigo polls after the draw: no "Abierta" badge and no "Cerrar votación" when the votes can no longer change, or the server and UI otherwise agree (`web/src/scripts/amigo.ts`, server side if needed).
- [ ] Q6 Verify: `go vet ./...`, `go test -race ./...`, `make test`, `make build`.
