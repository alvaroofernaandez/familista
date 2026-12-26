// Personalisation (D6) in the page modules. The blocking script
// /js/preferences.js applies the cached copy before paint; here the server's
// copy wins and refreshes the cache.
import { api } from './api';

export type Preferences = {
  theme: string;
  accent: string;
  textSize: string;
  density: string;
  font: string;
  headings: string;
  motion: string;
  contrast: string;
};

type Helper = {
  apply(p: Partial<Preferences>): void;
  remember(p: Partial<Preferences>): void;
  forget(): void;
  kept(): Partial<Preferences>;
};

declare global {
  interface Window {
    familistaPrefs?: Helper;
  }
}

/** Shows prefs now and keeps them for the next page load on this device. */
export function show(prefs: Partial<Preferences>): void {
  window.familistaPrefs?.apply(prefs);
  window.familistaPrefs?.remember(prefs);
}

/** The copy of this device, "{}" until the first sync. */
export const kept = (): Partial<Preferences> => window.familistaPrefs?.kept() ?? {};

/** Drops the local copy, e.g. after the account is deleted. */
export function forget(): void {
  window.familistaPrefs?.forget();
}

/** Fetches the signed-in person's preferences and applies them. */
export async function sync(): Promise<Preferences | null> {
  const r = await api<Preferences>('GET', '/api/me/preferences');
  if (!r.ok) return null;
  show(r.data);
  return r.data;
}

const SYNCED = 'familista.preferences.synced';

/** Once per tab: brings the saved look to a device that has not opened Ajustes yet. */
export async function syncOnce(): Promise<void> {
  try {
    if (sessionStorage.getItem(SYNCED)) return;
    if (await sync()) sessionStorage.setItem(SYNCED, '1');
  } catch {}
}
