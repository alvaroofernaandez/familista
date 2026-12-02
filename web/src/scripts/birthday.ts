// Birthday picker in a bottom sheet (components/BirthdaySheet.astro, task C-2b).
// pickBirthday() resolves with the chosen day, null when the date is removed, or undefined
// when the sheet is dismissed (Escape, backdrop, close button or dragging it down).
import { monthGrid, moveDay, type Day } from '../lib/calendar';
import { maxDay } from '../lib/foto';

const MIN_YEAR = 1900;

/** What the same sheet picks: a birthday (optional year, the past) or, with `yearRequired`, a plain date. */
export interface PickOptions {
  title?: string;
  /** No "Sin año" and no "Quitar la fecha": the result always has a year. */
  yearRequired?: boolean;
  minYear?: number;
  maxYear?: number;
}
/** Dragging the sheet down further than this closes it. */
const CLOSE_DRAG_PX = 96;
/** Upper bound for the closing animation when animationend never comes. */
const CLOSE_FALLBACK_MS = 600;
const GRID_KEYS = new Set(['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown', 'Home', 'End', 'PageUp', 'PageDown']);

const monthName = (m: number) => new Date(2000, m - 1, 1).toLocaleDateString('es-ES', { month: 'long' });
const dayLabel = (d: Day) => `${d.dia} de ${monthName(d.mes)}${d.anio ? ` de ${d.anio}` : ''}`;
const same = (a: Day | null, b: Day) => !!a && a.dia === b.dia && a.mes === b.mes && a.anio === b.anio;

export function pickBirthday(initial: Day | null, trigger: HTMLElement, opts: PickOptions = {}): Promise<Day | null | undefined> {
  const sheet = document.querySelector<HTMLDialogElement>('#cumple-sheet')!;
  const q = <T extends HTMLElement>(sel: string) => sheet.querySelector<T>(sel)!;
  const days = q<HTMLTableSectionElement>('#cal-days');
  const month = q('#cal-month');
  const year = q<HTMLSelectElement>('#cal-year');
  const prev = q<HTMLButtonElement>('#cal-prev');
  const next = q<HTMLButtonElement>('#cal-next');
  const now = new Date();
  const minYear = opts.minYear ?? MIN_YEAR;
  const maxYear = opts.maxYear ?? now.getFullYear();
  const required = opts.yearRequired ?? false;
  const today: Day = { dia: now.getDate(), mes: now.getMonth() + 1, anio: now.getFullYear() };

  // The sheet is shared, so its title, year list and "Quitar la fecha" follow the caller each time.
  q('#cumple-sheet-title').textContent = opts.title ?? 'Tu cumpleaños';
  q('.sheet__actions').hidden = required;
  const years = [];
  for (let y = maxYear; y >= minYear; y--) years.push(new Option(String(y), String(y)));
  year.replaceChildren(...(required ? [] : [new Option('Sin año', '')]), ...years);

  let focus: Day = initial ? { ...initial } : required ? { ...today, dia: 1 } : { dia: 1, mes: today.mes, anio: null };
  let shown = '';
  const ac = new AbortController();
  const on = { signal: ac.signal };

  /** Draws the month of `focus`; rows are only rebuilt (and animate in) when the month changes. */
  function render(moveFocus: boolean) {
    const key = `${focus.mes}/${focus.anio}`;
    if (key !== shown) {
      shown = key;
      month.textContent = focus.anio ? `${monthName(focus.mes)} de ${focus.anio}` : monthName(focus.mes);
      year.value = focus.anio ? String(focus.anio) : '';
      q('#cal-weekdays').hidden = focus.anio === null;
      q('#cal-hint').hidden = focus.anio !== null;
      prev.disabled = focus.anio === minYear && focus.mes === 1;
      next.disabled = focus.anio === maxYear && focus.mes === 12;
      days.replaceChildren(
        ...monthGrid(focus.anio, focus.mes).map((week) => {
          const tr = document.createElement('tr');
          for (const dia of week) {
            const td = document.createElement('td');
            if (dia) {
              const d = { dia, mes: focus.mes, anio: focus.anio };
              td.className = 'cal__day';
              td.textContent = String(dia);
              td.dataset.dia = String(dia);
              td.setAttribute('aria-label', dayLabel(d));
              td.setAttribute('aria-selected', String(same(initial, d)));
              if (same(today, d)) td.setAttribute('aria-current', 'date');
            }
            tr.append(td);
          }
          return tr;
        }),
      );
    }
    for (const td of days.querySelectorAll<HTMLElement>('.cal__day')) td.tabIndex = Number(td.dataset.dia) === focus.dia ? 0 : -1;
    if (moveFocus) days.querySelector<HTMLElement>('[tabindex="0"]')?.focus();
  }

  return new Promise((resolve) => {
    let done = false;
    const finish = (value: Day | null | undefined) => {
      if (done) return;
      done = true;
      ac.abort();
      let closed = false;
      const closing = new AbortController();
      const end = () => {
        if (closed) return;
        closed = true;
        closing.abort();
        sheet.removeAttribute('data-closing');
        sheet.style.transform = '';
        sheet.close();
        trigger.focus();
        resolve(value);
      };
      sheet.style.transition = '';
      sheet.setAttribute('data-closing', '');
      sheet.addEventListener('animationend', (e) => e.target === sheet && end(), { signal: closing.signal });
      setTimeout(end, CLOSE_FALLBACK_MS);
    };

    days.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        return finish({ ...focus });
      }
      if (!GRID_KEYS.has(e.key)) return;
      e.preventDefault();
      focus = moveDay(focus, e.key, e.shiftKey, minYear, maxYear);
      render(true);
    }, on);
    days.addEventListener('click', (e) => {
      const td = (e.target as Element).closest<HTMLElement>('.cal__day');
      if (td) finish({ ...focus, dia: Number(td.dataset.dia) });
    }, on);
    prev.addEventListener('click', () => { focus = moveDay(focus, 'PageUp', false, minYear, maxYear); render(false); }, on);
    next.addEventListener('click', () => { focus = moveDay(focus, 'PageDown', false, minYear, maxYear); render(false); }, on);
    year.addEventListener('change', () => {
      const anio = year.value ? Number(year.value) : null;
      focus = { mes: focus.mes, anio, dia: Math.min(focus.dia, maxDay(focus.mes, anio ?? undefined)) };
      render(false);
    }, on);
    q('#cal-clear').addEventListener('click', () => finish(null), on);
    q('[data-close]').addEventListener('click', () => finish(undefined), on);
    sheet.addEventListener('cancel', (e) => { e.preventDefault(); finish(undefined); }, on);
    // Focus trap: Tab wraps inside the sheet instead of leaving for the browser chrome.
    sheet.addEventListener('keydown', (e) => {
      if (e.key !== 'Tab') return;
      const stops = [...sheet.querySelectorAll<HTMLElement>('button:not([disabled]), [tabindex="0"]')].filter((el) => el.getClientRects().length > 0);
      const first = stops[0];
      const last = stops[stops.length - 1];
      if (e.shiftKey && document.activeElement === first) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && document.activeElement === last) {
        e.preventDefault();
        first.focus();
      }
    }, on);
    // A click on the backdrop lands on the dialog itself, outside its box.
    sheet.addEventListener('click', (e) => {
      if (e.target !== sheet) return;
      const r = sheet.getBoundingClientRect();
      if (e.clientY < r.top || e.clientY > r.bottom || e.clientX < r.left || e.clientX > r.right) finish(undefined);
    }, on);

    // Drag the grip or the title down to dismiss.
    let startY: number | null = null;
    let dy = 0;
    for (const handle of sheet.querySelectorAll<HTMLElement>('[data-drag]')) {
      handle.addEventListener('pointerdown', (e) => {
        if ((e.target as Element).closest('button')) return;
        startY = e.clientY;
        dy = 0;
        handle.setPointerCapture(e.pointerId);
        sheet.style.transition = 'none';
      }, on);
      handle.addEventListener('pointermove', (e) => {
        if (startY === null) return;
        dy = Math.max(0, e.clientY - startY);
        sheet.style.transform = `translateY(${dy}px)`;
      }, on);
      const release = () => {
        if (startY === null) return;
        startY = null;
        if (dy > CLOSE_DRAG_PX) return finish(undefined);
        sheet.style.transition = 'transform var(--dur-base) var(--ease-out)';
        sheet.style.transform = '';
      };
      handle.addEventListener('pointerup', release, on);
      handle.addEventListener('pointercancel', release, on);
    }

    shown = '';
    render(false);
    sheet.showModal();
    render(true);
  });
}
