// Calendar logic of the birthday picker (perfil): the month grid and keyboard moves.
// Pure functions. A birthday may have no year; then February has 29 days and the grid
// shows no weekdays (they would mean nothing).
import { maxDay } from './foto.ts';

export type Day = { dia: number; mes: number; anio: number | null };

const days = (mes: number, anio: number | null) => maxDay(mes, anio ?? undefined);

/** Blank cells before the 1st: Monday-first weekday of the 1st, or none without a year. */
function offset(anio: number | null, mes: number): number {
  return anio === null ? 0 : (new Date(Date.UTC(anio, mes - 1, 1)).getUTCDay() + 6) % 7;
}

/** The month as weeks of seven cells, Monday first; null cells are outside the month. */
export function monthGrid(anio: number | null, mes: number): (number | null)[][] {
  const cells: (number | null)[] = Array(offset(anio, mes)).fill(null);
  for (let dia = 1; dia <= days(mes, anio); dia++) cells.push(dia);
  while (cells.length % 7) cells.push(null);
  const weeks: (number | null)[][] = [];
  for (let i = 0; i < cells.length; i += 7) weeks.push(cells.slice(i, i + 7));
  return weeks;
}

/** Month `delta` months away, the day clamped to its length (31 Jan + 1 = 28/29 Feb). */
function addMonths(d: Day, delta: number): Day {
  const index = d.mes - 1 + delta;
  const mes = (((index % 12) + 12) % 12) + 1;
  const anio = d.anio === null ? null : d.anio + Math.floor(index / 12);
  return { dia: Math.min(d.dia, days(mes, anio)), mes, anio };
}

function addDays(d: Day, delta: number): Day {
  let { dia, mes, anio } = d;
  dia += delta;
  while (dia < 1) {
    ({ mes, anio } = addMonths({ dia: 1, mes, anio }, -1));
    dia += days(mes, anio);
  }
  while (dia > days(mes, anio)) {
    dia -= days(mes, anio);
    ({ mes, anio } = addMonths({ dia: 1, mes, anio }, 1));
  }
  return { dia, mes, anio };
}

/**
 * Where a grid key takes the focused day: arrows by day and week, Home/End to the ends of
 * its week row, PageUp/PageDown by month (with Shift by year, only when there is a year).
 * A move that would leave minYear..maxYear, or any other key, keeps the day.
 */
export function moveDay(d: Day, key: string, shift: boolean, minYear: number, maxYear: number): Day {
  const col = (offset(d.anio, d.mes) + d.dia - 1) % 7;
  let next: Day;
  switch (key) {
    case 'ArrowLeft': next = addDays(d, -1); break;
    case 'ArrowRight': next = addDays(d, 1); break;
    case 'ArrowUp': next = addDays(d, -7); break;
    case 'ArrowDown': next = addDays(d, 7); break;
    case 'Home': next = { ...d, dia: Math.max(1, d.dia - col) }; break;
    case 'End': next = { ...d, dia: Math.min(days(d.mes, d.anio), d.dia + 6 - col) }; break;
    case 'PageUp': case 'PageDown': {
      const dir = key === 'PageUp' ? -1 : 1;
      if (shift && d.anio === null) return d;
      next = addMonths(d, dir * (shift ? 12 : 1));
      break;
    }
    default: return d;
  }
  if (next.anio !== null && (next.anio < minYear || next.anio > maxYear)) return d;
  return next;
}

/** Whether a birthday is a real day: the month exists, the day fits it, the year is in range. */
export function validBirthday(d: Day, minYear: number, maxYear: number): boolean {
  if (!Number.isInteger(d.mes) || d.mes < 1 || d.mes > 12) return false;
  if (d.anio !== null && (!Number.isInteger(d.anio) || d.anio < minYear || d.anio > maxYear)) return false;
  return Number.isInteger(d.dia) && d.dia >= 1 && d.dia <= days(d.mes, d.anio);
}
