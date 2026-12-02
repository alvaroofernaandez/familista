# UI match — Familista app = brand reference

Goal: the running app looks and behaves exactly like `brand/components/index.html` (sections
`pantallas`, `navegacion`, `vacios`, `deseos`, `avisos`) and `brand/components/README.md`.
Audit (2026-12-02) found differences in navigation, wallpapers, markup, copy and missing screens.

## Decisions

| ID | Decision | Status |
|---|---|---|
| U1 | The reference wins on markup, classes, copy, icons, order, navigation and wallpapers. App CSS outside `tokens.css`/`components.css` is removed unless a screen has no reference counterpart | Decided 2026-12-02 (owner: "sin ningún ápice de diferencia") |
| U2 | Earlier owner decisions stay: sign-in is magic link + code, no password (D20); invitations last 14 days (A3). Their screens use the reference card, wallpaper and copy, with only the fields and numbers those decisions need | Decided 2026-12-02 |
| U3 | Screens with no reference counterpart (landing, privacy, terms, 404, code screen, link landing, `/inicio`, ocasiones, session/delete account) stay, built only from reference components, topbar and wallpaper | Decided 2026-12-02 |
| U4 | Navigation = reference: `.app-shell` with `.tabbar` on phones (Familia, Mi carta, Sugerencias, Ajustes) and `.sidebar` from 48rem (same items + Salir); per-screen `.topbar` with title and action | Decided 2026-12-02 |
| U5 | Data the reference shows and the API lacks is added in the backend, test first: deseo priority ("Es el que más ilusión me hace") and ocasión, wish counts per member, the person's suggestions with status, invite by email | Decided 2026-12-02 |

## Tasks

- [x] U-1 Shell: wallpapers shipped to `web/static` and applied per screen (`.wallpaper`, `--wp-*`, safe zone, opaque cards); `App.astro` uses `.app-shell`/`.app-main`, tabbar + sidebar from 48rem, per-screen topbar slot; toasts in `toast-region`; `Confirm.astro` copy and icons; empty-state illustrations (`sin-deseos`, `sin-conexion`, `todo-reservado`). Auth, unirse, 404, landing and legal pages on the reference components.
- [x] U-2 Backend for the reference data (U5), RED first per endpoint.
- [x] U-3 Familia: crear familia, inicio de la familia (countdown card, "Cartas de la familia"), personas, invitar (standalone screen, email invite), `/inicio`, ocasiones.
- [x] U-4 Carta: owner and family views with reference `.wish` markup, `data-reservation`, chips, añadir deseo screen with `link-card`, toasts, empty states.
- [x] U-5 Ajustes (four cards, preview) and Sugerencias screen with list and statuses.
- [ ] U-6 Verify: screenshots at 375 and 1280 against the reference frames, light and dark; `make test`, `make build`.
