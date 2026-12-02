import { api } from './api';
import type { CartaOccasion } from '../lib/cartas-ocasion';

// Types and helpers of the carta page. User content reaches the page through
// textContent or attributes only, never innerHTML.

export type Preview = { titulo: string; imagen: string; sitio: string };
export type Deseo = {
  id: number;
  titulo: string;
  enlace: string;
  nota: string;
  precioCents: number | null;
  ilusion: boolean;
  ocasion: string;
  preview: Preview | null;
};
export type OcasionRef = { id: number; nombre: string; tipo: 'grupo' | 'cumple' };
export type Carta = {
  ocasion: OcasionRef;
  perfil: { id: number; nombre: string; editable: boolean; foto: string; color: string };
  deseos: Deseo[];
};
/** Deseo id -> reserved by the viewer. Absent = free. Never loaded for owners. */
export type Reservas = Map<number, boolean>;
export type DeseoInput = {
  titulo: string;
  enlace: string;
  nota: string;
  precioCents: number | null;
  ilusion: boolean;
  ocasion: string;
};

/** Where a screen shows a toast after navigating (read once by the carta page). */
export const TOAST_KEY = 'familista.toast';

/** 1299 -> "12,99 €". */
export function euros(cents: number): string {
  return (cents / 100).toLocaleString('es-ES', { style: 'currency', currency: 'EUR' });
}

/** "12,99" or "12.5" -> cents; "" -> null; unusable -> undefined. */
export function parseEuros(text: string): number | null | undefined {
  const t = text.trim().replace(/\s|€/g, '');
  if (t === '') return null;
  if (!/^\d{1,7}([.,]\d{1,2})?$/.test(t)) return undefined;
  return Math.round(Number(t.replace(',', '.')) * 100);
}

/** Every occasion of every family of the person, each tagged with its family. */
export async function loadOccasions(): Promise<CartaOccasion[]> {
  const fs = await api<{ familias: { id: number }[] }>('GET', '/api/familias');
  if (!fs.ok) return [];
  const lists = await Promise.all(
    fs.data.familias.map(async (f) => {
      const r = await api<{ ocasiones: Omit<CartaOccasion, 'familiaId'>[] }>('GET', `/api/familias/${f.id}/ocasiones`);
      return r.ok ? r.data.ocasiones.map((o) => ({ ...o, familiaId: f.id })) : [];
    }),
  );
  return lists.flat();
}
