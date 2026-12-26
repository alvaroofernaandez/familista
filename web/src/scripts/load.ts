// Fetching what a screen shows. The first paint of a visit uses what this tab remembers of the same
// answers (lib/recuerdo.ts); the server's copy follows and paints again only when it is different.
import { api, type Result } from './api';
import { worthIt } from '../lib/adelanto';
import { recall, remember } from '../lib/recuerdo';

type Results<T extends unknown[]> = { [K in keyof T]: Result<T[K]> };

const visited = new Set<string>();
const keyOf = (paths: string[]) => `data:${paths.join(' ')}`;

export async function load<T extends unknown[]>(paths: string[], paint: (...results: Results<T>) => void): Promise<void> {
  const key = keyOf(paths);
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

/**
 * Gets the next screens ready (lib/adelanto.ts): once this one is quiet, asks for what they show and remembers it
 * as if they had been visited. One screen at a time, and the first failure ends it: it is only a head start.
 */
export function warm(screens: string[][]): void {
  if (!worthIt(navigator)) return;
  const run = async () => {
    for (const paths of screens) {
      if (recall(keyOf(paths))) continue;
      const results = await Promise.all(paths.map((p) => api('GET', p)));
      if (!results.every((r) => r.ok)) return;
      remember(keyOf(paths), results.map((r) => (r.ok ? r.data : null)));
    }
  };
  if ('requestIdleCallback' in window) requestIdleCallback(run, { timeout: 2000 });
  else setTimeout(run, 500);
}

/** The screen's title, in the bar and in the browser tab. Remembered so the next visit has it from the start. */
export function setTitle(text: string, tab = text): void {
  document.querySelector<HTMLElement>('#topbar-title')!.textContent = text;
  document.title = `${tab} · Familista`;
  remember(`title:${location.pathname}${location.search}`, text);
}

/** The line under the title. Remembered like the title. */
export function setSub(text: string): void {
  document.querySelector<HTMLElement>('#topbar-sub')!.textContent = text;
  remember(`sub:${location.pathname}${location.search}`, text);
}
