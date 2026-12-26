// What this tab remembers so a screen seen before paints at once: the own avatar ("yo"), titles
// ("title:<address>", "sub:<address>") and answers of the API ("data:<paths>"). It lives in sessionStorage, never in the
// service worker cache, and belongs to one person: a new sign-in in any tab of the browser voids it.
const PREFIX = 'familista.ver.';
/** Changes with every sign-in or sign-out; what was remembered under another value is ignored. */
const PERSON = 'familista.persona';

const person = () => localStorage.getItem(PERSON) ?? '';

function drop(prefix: string): void {
  const keys = Array.from({ length: sessionStorage.length }, (_, i) => sessionStorage.key(i) ?? '');
  for (const k of keys) if (k.startsWith(prefix)) sessionStorage.removeItem(k);
}

export function recall<T>(key: string): T | null {
  try {
    const kept = JSON.parse(sessionStorage.getItem(PREFIX + key) ?? 'null') as { person: string; value: T } | null;
    return kept && kept.person === person() ? kept.value : null;
  } catch {
    return null;
  }
}

export function remember(key: string, value: unknown): void {
  try {
    sessionStorage.setItem(PREFIX + key, JSON.stringify({ person: person(), value }));
  } catch {}
}

/** Something changed on the server: remembered answers may be old. */
export function forgetData(): void {
  try {
    drop(`${PREFIX}data:`);
  } catch {}
}

/** The person leaves or another one is about to come in. */
export function forgetPerson(): void {
  try {
    localStorage.setItem(PERSON, String(Date.now() + Math.random()));
    drop(PREFIX);
  } catch {}
}
