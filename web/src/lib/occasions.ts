// Quick starts for the add-occasion form. Pure: the page passes today in.
import { maxDay } from './foto.ts';
import type { Day } from './calendar.ts';

export interface Preset {
  key: 'navidad' | 'reyes' | 'amigo';
  label: string;
  nombre: string;
  /** YYYY-MM-DD, or "" when the person has to choose. */
  fecha: string;
  /** `amigo` is the secret draw: no carta, and its day is voted later. */
  tipo: 'grupo' | 'amigo';
}

const pad = (n: number) => String(n).padStart(2, '0');
const iso = (y: number, m: number, d: number) => `${y}-${pad(m)}-${pad(d)}`;

/** The next YYYY-MM-DD (today included) on which month/day comes round; 29 Feb becomes the 28th in common years. */
export function nextDate(month: number, day: number, today: Date): string {
  const at = (year: number) => iso(year, month, Math.min(day, maxDay(month, year)));
  const y = today.getFullYear();
  const here = at(y);
  return here >= iso(y, today.getMonth() + 1, today.getDate()) ? here : at(y + 1);
}

/** Navidad, Reyes and Amigo invisible; the first two carry the year of their next date. */
export function occasionPresets(today: Date): Preset[] {
  const navidad = nextDate(12, 25, today);
  const reyes = nextDate(1, 6, today);
  return [
    { key: 'navidad', label: `Navidad ${navidad.slice(0, 4)}`, nombre: `Navidad ${navidad.slice(0, 4)}`, fecha: navidad, tipo: 'grupo' },
    { key: 'reyes', label: `Reyes ${reyes.slice(0, 4)}`, nombre: `Reyes ${reyes.slice(0, 4)}`, fecha: reyes, tipo: 'grupo' },
    { key: 'amigo', label: 'Amigo invisible', nombre: 'Amigo invisible', fecha: '', tipo: 'amigo' },
  ];
}

/** Name and date of a birthday occasion; the date stays empty while the birthday is unknown. */
export function birthdayOccasion(nombre: string, cumple: Day | null, today: Date): { nombre: string; fecha: string } {
  if (!cumple) return { nombre: `Cumple ${nombre}`, fecha: '' };
  const fecha = nextDate(cumple.mes, cumple.dia, today);
  return { nombre: `Cumple ${nombre} ${fecha.slice(0, 4)}`, fecha };
}

export type FirstKind = 'reyes' | 'navidad' | 'cumple' | 'amigo' | 'otra';

/**
 * The occasion a new family starts with. Reyes, Navidad and cumple carry the year in their name (O3),
 * so next year gets its own cartas; for cumple, `fecha` is a birth date and only its day and month count.
 */
export function firstOccasion(kind: FirstKind, nombre: string, fecha: string, today: Date): { nombre: string; fecha: string; tipo: Preset['tipo'] } {
  if (kind === 'amigo' || kind === 'otra') return { nombre: nombre.trim(), fecha, tipo: kind === 'amigo' ? 'amigo' : 'grupo' };
  const named = (label: string, next: string) => ({ nombre: `${label} ${next.slice(0, 4)}`, fecha: next, tipo: 'grupo' as const });
  if (kind === 'reyes') return named('Reyes Magos', nextDate(1, 6, today));
  if (kind === 'navidad') return named('Navidad', nextDate(12, 25, today));
  const [, month, day] = fecha.split('-').map(Number);
  return named('Cumpleaños', nextDate(month, day, today));
}
