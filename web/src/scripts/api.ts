// Small client for the JSON API, shared by the sign-in pages.
import { showToast } from './toast';
import { ownMessage } from '../lib/messages';
import { forgetData, forgetPerson } from '../lib/recuerdo';

/** Where the browser goes once signed in (cuentas.AfterSignInPath). */
export const AFTER_SIGN_IN = '/inicio';

/** Remembers the address between the sign-in and check-email pages. */
export const EMAIL_KEY = 'familista.email';

export type Result<T> = { ok: true; status: number; data: T } | { ok: false; status: number; code: string };

type Method = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

/** A POST that changes nothing: the link goes in the body so no log keeps it. */
const READS_ONLY = '/api/enlaces/vista';

// The layout and the page often ask for the same thing at the same moment: one request answers both.
const inFlight = new Map<string, Promise<Result<unknown>>>();

export function api<T = unknown>(method: Method, path: string, body?: unknown): Promise<Result<T>> {
  if (method !== 'GET') return request<T>(method, path, body);
  const running = inFlight.get(path) ?? request(method, path).finally(() => inFlight.delete(path));
  inFlight.set(path, running);
  return running as Promise<Result<T>>;
}

async function request<T>(method: Method, path: string, body?: unknown): Promise<Result<T>> {
  let res: Response;
  try {
    res = await fetch(path, {
      method,
      credentials: 'same-origin',
      headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    return { ok: false, status: 0, code: 'offline' };
  }
  // What the tab remembers: void after any change, and gone with the person (signed out, expired, signing in).
  if (res.status === 401 || (res.ok && method !== 'GET' && path.startsWith('/api/auth/'))) forgetPerson();
  else if (res.ok && method !== 'GET' && path !== READS_ONLY) forgetData();
  const data = res.status === 204 ? null : await res.json().catch(() => null);
  if (res.ok) return { ok: true, status: res.status, data: data as T };
  const code = data && typeof data.error === 'string' ? data.error : 'internal';
  return { ok: false, status: res.status, code };
}

// Error codes from the API mapped to copy. Nothing technical reaches the page.
const messages: Record<string, string> = {
  invalid_email: 'Revisa el correo: parece que le falta algo.',
  turnstile_failed: 'No hemos podido comprobar que eres tú. Inténtalo otra vez.',
  rate_limited: 'Has pedido muchos enlaces seguidos. Espera un rato y vuelve a intentarlo.',
  mail_failed: 'No hemos podido enviar el correo. Inténtalo de nuevo en un momento.',
  invalid_code: 'Ese código no vale o ya ha caducado. Revisa el correo o pide un enlace nuevo.',
  invalid_link: 'Este enlace ya no vale. Pide uno nuevo y entra en un momento.',
  google: 'No hemos podido entrar con Google. Prueba otra vez o usa tu correo.',
  invalid_preferences: 'No hemos podido guardar ese cambio. Inténtalo de nuevo.',
  invalid_suggestion: 'Cuéntanos tu idea con algo más de detalle (entre 10 y 2000 letras).',
  confirmation_required: 'Escribe BORRAR para confirmar.',
  offline: 'Parece que no hay conexión. Inténtalo otra vez cuando vuelva.',
};

export function message(code: string): string {
  return ownMessage(messages, code) ?? 'Algo no ha ido bien. Inténtalo de nuevo en un momento.';
}

/** Shows text as an error toast in an inline region (see Alert.astro); empty text clears it. `retry` adds an "Intentar otra vez" button. */
export function showAlert(region: HTMLElement | null, text: string, retry?: () => void): void {
  if (!region) return;
  region.replaceChildren();
  region.hidden = text === '';
  if (!text) return;
  const scene = document.querySelector<HTMLTemplateElement>('#scene-ups');
  if (retry && scene) region.append(failure(text, scene, retry));
  else showToast(text, { kind: 'error', region });
  region.scrollIntoView({ block: 'nearest' });
}

/** A screen that could not load has nothing else to show: the drawing, what happened and the way out. */
function failure(text: string, scene: HTMLTemplateElement, retry: () => void): HTMLElement {
  const box = document.createElement('div');
  box.className = 'card';
  const body = document.createElement('div');
  body.className = 'empty';
  box.setAttribute('role', 'alert');
  const say = document.createElement('p');
  say.className = 'empty__title';
  say.textContent = text;
  const again = document.createElement('button');
  again.type = 'button';
  again.className = 'btn';
  again.textContent = 'Intentar otra vez';
  again.addEventListener('click', () => {
    busy(again, 'Un momento…');
    retry();
  });
  body.append(scene.content.cloneNode(true), say, again);
  box.append(body);
  return box;
}

/** An answer faster than this changes nothing on the button: a label that flashes reads as a glitch. */
const BUSY_DELAY_MS = 180;

/**
 * Marks a button busy with a temporary label; returns a function that restores it.
 * The button keeps its width: when the label and the ring do not fit, only the ring shows.
 */
export function busy(button: HTMLButtonElement, label: string): () => void {
  const before = Array.from(button.childNodes);
  const width = button.style.width;
  button.disabled = true;
  button.setAttribute('data-waiting', '');
  const timer = setTimeout(() => {
    button.style.width = `${button.offsetWidth}px`;
    button.removeAttribute('data-waiting');
    button.setAttribute('aria-busy', 'true');
    const text = document.createElement('span');
    text.textContent = label;
    button.replaceChildren(text);
    if (button.scrollWidth > button.clientWidth) text.className = 'sr-only';
  }, BUSY_DELAY_MS);
  return () => {
    clearTimeout(timer);
    button.removeAttribute('data-waiting');
    button.removeAttribute('aria-busy');
    button.style.width = width;
    button.disabled = false;
    button.replaceChildren(...before);
  };
}
