// How a date is told in the cards: the countdown, the calendar leaf and the next birthday.
// Pure: the page passes today in.
import type { Day } from './calendar.ts';
import { nextDate } from './occasions.ts';

const MESES = ['ene', 'feb', 'mar', 'abr', 'may', 'jun', 'jul', 'ago', 'sep', 'oct', 'nov', 'dic'];
const SEMANA = ['domingo', 'lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado'];

/** "Es hoy", "Es mañana", "Faltan 12 días", "Faltan 3 meses", "Falta 1 año". */
export function countdown(dias: number): string {
  if (dias === 0) return 'Es hoy';
  if (dias === 1) return 'Es mañana';
  if (dias <= 60) return `Faltan ${dias} días`;
  if (dias < 350) return `Faltan ${Math.round(dias / 30.44)} meses`;
  const years = Math.max(1, Math.round(dias / 365.25));
  return years === 1 ? 'Falta 1 año' : `Faltan ${years} años`;
}

/** What the calendar leaf of a YYYY-MM-DD shows. */
export function leaf(iso: string): { dia: string; mes: string; semana: string } {
  const [y, m, d] = iso.split('-').map(Number);
  return { dia: String(d), mes: MESES[m - 1], semana: SEMANA[new Date(Date.UTC(y, m - 1, d)).getUTCDay()] };
}

/** The next time a birthday comes round, today included; the age only when the year is known. */
export function nextBirthday(c: Day, today: Date): { fecha: string; dias: number; edad: number | null } {
  const fecha = nextDate(c.mes, c.dia, today);
  const [y, m, d] = fecha.split('-').map(Number);
  const dias = Math.round((Date.UTC(y, m - 1, d) - Date.UTC(today.getFullYear(), today.getMonth(), today.getDate())) / 86_400_000);
  return { fecha, dias, edad: c.anio === null ? null : y - c.anio };
}
