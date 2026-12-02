// Keyboard and placement logic of the custom select (APG select-only combobox).
// Pure functions; scripts/select.ts wires them to the DOM.

export type Intent =
  | 'open' | 'open-first' | 'open-last' | 'close' | 'select' | 'select-tab'
  | 'next' | 'prev' | 'first' | 'last' | 'page-down' | 'page-up' | 'type' | 'none';

/** Options jumped by PageUp and PageDown. */
const PAGE = 10;
/** Distance from the viewport edge and from the field, in px. */
const MARGIN = 8;
const GAP = 6;
/** Below wins while it has room for this much list (about four options): no jumping for a few px. */
const COMFORT = 200;

const printable = (key: string) => key.length === 1 && key !== ' ';

/**
 * What a key does to the combobox. `alt` is the Alt modifier; `typing` is true while a
 * type-ahead search is in progress, so Space joins the search instead of selecting.
 */
export function keyIntent(key: string, open: boolean, alt = false, typing = false): Intent {
  if (!open) {
    if (key === 'ArrowDown' || key === 'ArrowUp' || key === 'Enter' || key === ' ') return 'open';
    if (key === 'Home') return 'open-first';
    if (key === 'End') return 'open-last';
    return printable(key) ? 'type' : 'none';
  }
  if (key === ' ') return typing ? 'type' : 'select';
  if (printable(key)) return 'type';
  switch (key) {
    case 'ArrowDown': return 'next';
    case 'ArrowUp': return alt ? 'select' : 'prev';
    case 'Home': return 'first';
    case 'End': return 'last';
    case 'PageDown': return 'page-down';
    case 'PageUp': return 'page-up';
    case 'Enter': return 'select';
    case 'Escape': return 'close';
    case 'Tab': return 'select-tab';
    default: return 'none';
  }
}

/** The option a navigation intent lands on: disabled options are skipped and the ends do not wrap. */
export function move(disabled: boolean[], current: number, intent: Intent): number {
  const last = disabled.length - 1;
  const step = (from: number, dir: 1 | -1, count = 1) => {
    let found = current;
    for (let i = from, left = count; i >= 0 && i <= last; i += dir) {
      if (disabled[i]) continue;
      found = i;
      if (--left === 0) break;
    }
    return found;
  };
  switch (intent) {
    case 'next': return step(current + 1, 1);
    case 'prev': return step(current - 1, -1);
    case 'first': case 'open-first': return step(0, 1);
    case 'last': case 'open-last': return step(last, -1);
    case 'page-down': return step(current + 1, 1, PAGE);
    case 'page-up': return step(current - 1, -1, PAGE);
    default: return current;
  }
}

const fold = (s: string) => s.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase().trim();

/**
 * The option a type-ahead `buffer` matches by the start of its label (case and accents
 * ignored). A fresh letter, or the same letter repeated, searches from the next option and
 * cycles; a longer word keeps the current option if it still matches. No match keeps current.
 */
export function typeahead(labels: string[], disabled: boolean[], current: number, buffer: string): number {
  const query = fold(buffer);
  if (!query) return current;
  const repeated = [...query].every((c) => c === query[0]);
  const needle = repeated ? query[0] : query;
  const start = repeated ? current + 1 : Math.max(current, 0);
  const n = labels.length;
  for (let k = 0; k < n; k++) {
    const i = (((start + k) % n) + n) % n;
    if (!disabled[i] && fold(labels[i]).startsWith(needle)) return i;
  }
  return current;
}

/**
 * Where the list opens for a field spanning `top`..`bottom` when the usable part of the viewport
 * runs from `minY` to `maxY` (a sticky tab bar shortens it) and the list wants `wanted` px:
 * below while it fits or still has comfortable room, else the roomier side, never taller than that side allows.
 */
export function placement(top: number, bottom: number, minY: number, maxY: number, wanted: number): { above: boolean; maxHeight: number } {
  const below = maxY - bottom - MARGIN - GAP;
  const above = top - minY - MARGIN - GAP;
  const flip = below < Math.min(wanted, COMFORT) && above > below;
  return { above: flip, maxHeight: Math.max(0, Math.min(wanted, flip ? above : below)) };
}
