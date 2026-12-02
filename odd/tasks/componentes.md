# Custom form controls with motion

Goal: every form control in the app is our own brand-drawn component, the same on
every browser (iPhone included), with transitions and animations, and fully usable
by keyboard and screen reader.

## Decisions

| ID | Decision | Status |
|---|---|---|
| C1 | Select: own listbox component (button + popup `role="listbox"`, ARIA combobox pattern from the APG), progressive enhancement of the existing `<select>`: the native select stays in the DOM (hidden, still submitted and the source of truth), so forms and scripts keep working and no-JS still works | Decided 2026-12-02 (owner chose "Componente propio" over `appearance: base-select`) |
| C2 | Keyboard: Enter/Space/Alt+Down open, arrows move, Home/End, type-ahead, Escape closes and returns focus, Tab closes and moves on. Click outside closes. The popup flips up when there is no room below and never causes page or horizontal scroll | Decided 2026-12-02 |
| C3 | Checkbox, radio and swatch: native inputs restyled with CSS (`appearance: none` + drawn check/dot with a stroke animation); no JS. Date: native `<input type="date">` restyled field with our calendar icon (its picker stays native: a custom date picker is out of scope). File: hidden input behind our button with the chosen-file state. Number and range restyled with CSS | Decided 2026-12-02 |
| C4 | Motion with the tokens (`--dur-*`, `--ease-*`): popup scale+fade from its anchor, option hover/selection slide, check stroke draw, focus ring grow. All collapse under `prefers-reduced-motion` (tokens already go to 1 ms) | Decided 2026-12-02 |
| C5 | Light, dark and contrast-more themes; forced-colors falls back to system colours. Targets at least 44 px | Decided 2026-12-02 |

## Tasks

- [ ] C-1 Select, RED first: pure keyboard/selection logic in `web/src/lib/` tested with `node --test`; component script and CSS; enhance every `<select>` (perfil, familia/nueva, familia/ocasiones, carta/deseo).
- [ ] C-2 Checkbox, radio, swatch, date, file, number, range restyled across ajustes, perfil, familia, carta and PhotoCrop.
- [ ] C-3 Verify: screenshots 375 and 1440, light and dark, closed and open select, every control state (hover, focus, checked, disabled, invalid); keyboard walk-through of the select; no page or horizontal scroll; `make test`, `make build`.
