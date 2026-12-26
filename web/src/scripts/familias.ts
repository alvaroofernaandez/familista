// Shared helpers of the family pages. Every piece of user content reaches the
// page through textContent or attributes, never through innerHTML.

import { message as baseMessage } from './api';
import { ownMessage } from '../lib/messages';

/** Invite code kept while the person signs in (the magic link may open in a new tab). */
export const PENDING_INVITE_KEY = 'familista.invitacion';

/** A member shown in the avatar stack of a family card. */
export type Persona = { id: number; nombre: string; foto: string; color: string };
export type Familia = { id: number; nombre: string; rol: 'admin' | 'miembro'; miembros: number; portada: string; personas: Persona[]; proxima: Ocasion | null };
export type Miembro = {
  perfilId: number;
  nombre: string;
  rol: 'admin' | 'miembro';
  gestionado: boolean;
  gestor?: string;
  tuyo: boolean;
  yo: boolean;
  deseos: number;
  foto: string;
  color: string;
  /** A test account (preprod only). */
  prueba?: boolean;
};
export type Invitacion = { code: string; url: string; expiresAt: string };
export type Detalle = {
  id: number;
  nombre: string;
  rol: 'admin' | 'miembro';
  miembros: Miembro[];
  invitacion: Invitacion | null;
  portada: string;
};
export type Ocasion = {
  id: number;
  nombre: string;
  fecha: string;
  anual: boolean;
  /** `cumple` is the birthday of `perfilId`; `grupo` gives every member a carta; `amigo` is the secret draw (no carta, `fecha` may be "" until voted). */
  tipo: 'grupo' | 'cumple' | 'amigo';
  perfilId?: number;
  proxima: string;
  dias: number;
  pasada?: boolean;
};
export type Perfil = { id: number; nombre: string; propio: boolean; foto: string; color: string };

const messages: Record<string, string> = {
  invalid_name: 'Escribe un nombre de hasta 60 letras.',
  last_admin: 'Antes de irte, nombra a otra persona administradora: la familia necesita al menos una.',
  admins_only: 'Eso solo lo pueden hacer quienes administran la familia.',
  managed_perfil: 'Un perfil que gestiona otra persona no puede administrar la familia.',
  own_perfil: 'Tu propio perfil no se puede borrar.',
  has_wishes: 'Esta ocasión ya tiene deseos de otras personas. No se puede cambiar su tipo ni la persona.',
  too_many_families: 'Ya estás en 20 familias, el máximo. Sal de alguna para unirte a otra.',
  too_many_perfiles: 'Ya gestionas 30 personas, el máximo.',
  too_many_occasions: 'Esta familia ya tiene 100 ocasiones próximas, el máximo. Borra alguna para añadir otra.',
  invalid_deseo: 'Revisa el deseo: necesita un título y, si pones precio, algo como 19,90. El enlace es opcional.',
  carta_full: 'La carta está llena: borra algún deseo antes de añadir más.',
  invalid_occasion: 'Revisa la ocasión: pon un nombre de hasta 60 letras y una fecha válida.',
  not_found: 'No encontramos eso. Puede que ya no exista.',
  invalid_email: 'Revisa el correo: parece que le falta algo.',
  mail_unavailable: 'Ahora mismo no podemos enviar correos. Comparte el enlace tú.',
  invite_not_found: 'Esta invitación ya no vale. Pide un enlace nuevo a tu familia.',
  invalid_profile: 'Revisa tu perfil: alguna frase, talla o lista es demasiado larga, o la fecha no existe.',
  invalid_foto: 'No hemos podido usar esa foto. Elige otra.',
  not_yours: 'Solo puedes editar tu perfil y los de las personas que gestionas.',
  too_large: 'La foto pesa demasiado, incluso reducida. Prueba con otra.',
  unsupported_type: 'Ese archivo no es una foto que podamos usar. Elige una imagen JPG, PNG o WebP.',
  too_many: 'Has subido demasiadas fotos seguidas. Espera un rato y vuelve a intentarlo.',
  already_drawn: 'El sorteo ya está hecho: a partir de ahí no se puede votar ni cambiar a quien participa.',
  not_enough_participants: 'Hacen falta al menos 3 personas para sortear.',
  closed: 'Esta votación ya está cerrada.',
  duplicate: 'Esa opción ya está propuesta.',
  no_votes: 'Todavía no ha votado nadie: no hay opción ganadora.',
  not_participant: 'Solo quienes participan en el amigo invisible pueden votar o proponer.',
  invalid_valor: 'Revisa el valor: un importe en euros (de 1 a 10000) o un día que no haya pasado.',
  invalid_vote: 'No hemos podido registrar ese voto. Inténtalo de nuevo.',
  unreadable_photo: 'No hemos podido leer esa foto. Elige otra.',
};

export function message(code: string): string {
  return ownMessage(messages, code) ?? baseMessage(code);
}

/** Creates an element with optional class and text (set as textContent). */
export function el<K extends keyof HTMLElementTagNameMap>(tag: K, className = '', text?: string): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

/** A brand icon from the sprite. */
export function icon(name: string): SVGSVGElement {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('class', 'icon');
  svg.setAttribute('width', '24');
  svg.setAttribute('height', '24');
  svg.setAttribute('aria-hidden', 'true');
  const use = document.createElementNS(ns, 'use');
  use.setAttribute('href', `/icons/sprite.svg#i-${name}`);
  svg.append(use);
  return svg;
}

/** What a person looks like: the photo URL and the avatar colour, both "" when unset. */
export type Look = { foto?: string; color?: string };

/**
 * The brand avatar: the photo when there is one, else the first letter of the
 * name on the colour the person chose (or a tone picked from the id).
 */
export function avatar(name: string, id: number, managed = false, size = '', look: Look = {}): HTMLElement {
  const first = Array.from(name.trim())[0] ?? '?';
  const a = el('span', ['avatar', size && `avatar--${size}`, managed && 'avatar--managed'].filter(Boolean).join(' '), first.toLocaleUpperCase('es'));
  if (look.color) a.dataset.color = look.color;
  else a.dataset.tone = String((id % 4) + 1);
  if (look.foto) {
    const img = el('img', 'avatar__img');
    img.src = look.foto;
    img.alt = '';
    img.loading = 'lazy';
    img.decoding = 'async';
    // A photo that fails to load leaves the initial showing.
    img.addEventListener('error', () => img.remove(), { once: true });
    a.append(img);
  }
  a.setAttribute('aria-hidden', 'true');
  return a;
}

export function badge(text: string, iconName?: string, variant = ''): HTMLElement {
  const b = el('span', variant ? `badge badge--${variant}` : 'badge');
  if (iconName) b.append(icon(iconName));
  b.append(text);
  return b;
}

/** "2 personas", "1 persona". */
export function people(n: number): string {
  return n === 1 ? '1 persona' : `${n} personas`;
}

/** "1 deseo", "4 deseos". */
export function deseos(n: number): string {
  return n === 1 ? '1 deseo' : `${n} deseos`;
}

/** "6 de enero de 2027" from a YYYY-MM-DD string (no time zone shifts). */
export function longDate(iso: string): string {
  const [y, m, d] = iso.split('-').map(Number);
  return new Date(y, m - 1, d).toLocaleDateString('es-ES', { day: 'numeric', month: 'long', year: 'numeric' });
}

/**
 * Asks for confirmation with the page's <dialog id="confirm">; resolves true on accept.
 * `title` is a question ("¿Quitar este deseo?"), `accept` the exact verb ("Quitar deseo"),
 * `iconName` a sprite icon shown in the title and on the accept button.
 */
export function confirmAction(title: string, body: string, accept: string, iconName = 'borrar'): Promise<boolean> {
  const dialog = document.querySelector<HTMLDialogElement>('#confirm')!;
  dialog.querySelector<HTMLElement>('.dialog__title')!.replaceChildren(icon(iconName), ` ${title}`);
  dialog.querySelector<HTMLElement>('.dialog__body')!.textContent = body;
  dialog.querySelector<HTMLButtonElement>('[value="ok"]')!.replaceChildren(icon(iconName), ` ${accept}`);
  dialog.returnValue = '';
  dialog.showModal();
  return new Promise((resolve) => {
    dialog.addEventListener('close', () => resolve(dialog.returnValue === 'ok'), { once: true });
  });
}

const HUES = ['tinta', 'corona', 'lacre', 'acebo', 'ciruela', 'arena'];
const NS = 'http://www.w3.org/2000/svg';
// The hand-drawn star of the sprite, scattered: x, y, size, turn in degrees.
const STARS = [[14, 10, 30, -14], [92, 74, 18, 12], [150, 6, 22, 20], [224, 64, 36, -8], [280, 10, 22, 16], [296, 82, 26, -20], [48, 86, 16, 8], [196, 14, 14, -6]];

/** The tint of a family without a photo, picked by id. */
export const familyHue = (id: number): string => HUES[id % HUES.length];

/** The hand-drawn stars behind a cover or a header. */
export function stars(flip = false): SVGSVGElement {
  const svg = document.createElementNS(NS, 'svg');
  svg.setAttribute('class', 'fam-card__stars');
  svg.setAttribute('viewBox', '0 0 320 120');
  svg.setAttribute('preserveAspectRatio', 'xMidYMid slice');
  svg.setAttribute('aria-hidden', 'true');
  if (flip) svg.setAttribute('data-flip', '');
  for (const [x, y, size, turn] of STARS) {
    const use = document.createElementNS(NS, 'use');
    use.setAttribute('href', '/icons/sprite.svg#i-deseo-estrella');
    use.setAttribute('x', String(x));
    use.setAttribute('y', String(y));
    use.setAttribute('width', String(size));
    use.setAttribute('height', String(size));
    use.setAttribute('transform', `rotate(${turn} ${x + size / 2} ${y + size / 2})`);
    svg.append(use);
  }
  return svg;
}

/** The drawn cover of a family without a photo: stars on a tint picked by id, and the initial. */
export function drawnCover(f: { id: number; nombre: string }): HTMLElement {
  const cover = el('span', 'fam-card__cover');
  const initial = el('span', 'fam-card__initial', Array.from(f.nombre.trim())[0] ?? '?');
  initial.setAttribute('aria-hidden', 'true');
  cover.append(stars(f.id % 2 === 1), initial);
  return cover;
}
