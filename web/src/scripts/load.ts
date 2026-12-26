// Fetching what a screen shows. The first paint of a visit uses what this tab remembers of the same
// answers (lib/recuerdo.ts); the server's copy follows and paints again only when it is different.
import { api, type Result } from './api';
import { recall, remember } from '../lib/recuerdo';

type Results<T extends unknown[]> = { [K in keyof T]: Result<T[K]> };

const visited = new Set<string>();

export async function load<T extends unknown[]>(paths: string[], paint: (...results: Results<T>) => void): Promise<void> {
  const key = `data:${paths.join(' ')}`;
  const kept = visited.has(key) ? null : recall<T>(key);
  visited.add(key);
  if (kept) {
    // Seen before: it is simply there, without the entrance of something new.
    document.documentElement.setAttribute('data-instant', '');
    paint(...(kept.map((data) => ({ ok: true, status: 200, data })) as Results<T>));
  }
  const results = (await Promise.all(paths.map((p) => api('GET', p)))) as Results<T>;
  if (results.every((r) => r.ok)) {
    const data = results.map((r) => (r.ok ? r.data : null));
    remember(key, data);
    if (kept && JSON.stringify(kept) === JSON.stringify(data)) return;
  }
  paint(...results);
}

/** The screen's title, in the bar and in the browser tab. Remembered so the next visit has it from the start. */
export function setTitle(text: string, tab = text): void {
  document.querySelector<HTMLElement>('#topbar-title')!.textContent = text;
  document.title = `${tab} · Familista`;
  remember(`title:${location.pathname}${location.search}`, text);
}
