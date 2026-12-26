// The pieces every card is made of: the calendar leaf, the countdown, the stars behind a header
// and the "Más opciones" menu. User content only through textContent.
import { countdown, leaf } from '../lib/cuenta';
import { occasionLook } from '../lib/themes';
import { badge, el, icon, type Ocasion } from './familias';

type Dated = Pick<Ocasion, 'nombre' | 'tipo' | 'proxima'> & { fecha?: string };

/** The calendar leaf of an occasion, in its colour. Decorative: the date is always in words next to it. */
export function dateLeaf(o: Dated, size: '' | 'sm' | 'lg' = ''): HTMLElement {
  const look = occasionLook(o);
  const box = el('span', size ? `leaf leaf--${size}` : 'leaf');
  box.dataset.hue = look.hue;
  box.setAttribute('aria-hidden', 'true');
  if (!o.proxima || o.fecha === '') {
    const day = el('span', 'leaf__day');
    day.append(icon(look.icon));
    box.append(el('span', 'leaf__month', '¿día?'), day);
    return box;
  }
  const d = leaf(o.proxima);
  box.append(el('span', 'leaf__month', d.mes), el('span', 'leaf__day', d.dia));
  return box;
}

/** "Faltan 12 días"; yellow in the last week. */
export function countdownBadge(dias: number): HTMLElement {
  return badge(countdown(dias), 'reloj', dias <= 7 ? 'highlight' : '');
}

const TONES = ['tinta', 'acebo', 'corona', 'lacre'];

/** One tint (data-hue) per id, always the same. */
export const tone = (id: number): string => TONES[id % TONES.length];

/** The tint of a person: the colour they chose, or the one their circle gets by itself. */
export const personHue = (id: number, color: string): string => color || tone(id);

export type MenuItem = { label: string; icon: string; href?: string; danger?: boolean; run?: () => void };

const native = 'popover' in HTMLElement.prototype;
let menus = 0;

/** The one button for what can be done with a card, and the menu it opens. `label` says whose it is. */
export function moreMenu(label: string, items: MenuItem[]): HTMLElement {
  const box = el('span', 'more');
  const button = el('button', 'btn btn--ghost btn--icon');
  button.type = 'button';
  button.setAttribute('aria-label', label);
  button.append(icon('mas'));
  const menu = el('div', 'menu');
  menu.id = `menu-${++menus}`;
  menu.setAttribute('role', 'group');
  menu.setAttribute('aria-label', label);

  const isOpen = () => (native ? menu.matches(':popover-open') : !menu.hidden);
  let openedAt = 0;
  // The menu stays where it opened, so it goes when the page moves; a scroll that was already settling does not count.
  const onScroll = () => {
    if (Math.abs(scrollY - openedAt) > 8) close();
  };
  const close = () => {
    removeEventListener('scroll', onScroll);
    if (!isOpen()) return;
    if (native) menu.hidePopover();
    else menu.hidden = true;
  };
  // Beside its button, above it when there is no room below.
  const place = () => {
    const at = button.getBoundingClientRect();
    const { clientWidth, clientHeight } = document.documentElement;
    const above = at.bottom + items.length * 52 + 24 > clientHeight;
    Object.assign(menu.style, {
      right: `${Math.max(8, clientWidth - at.right)}px`,
      top: above ? 'auto' : `${at.bottom + 4}px`,
      bottom: above ? `${clientHeight - at.top + 4}px` : 'auto',
    });
    openedAt = scrollY;
    addEventListener('scroll', onScroll, { passive: true });
  };

  items.forEach((item, i) => {
    const b = item.href ? el('a', 'menu__item') : el('button', 'menu__item');
    if (b instanceof HTMLAnchorElement) b.href = item.href!;
    else b.type = 'button';
    if (item.danger) b.classList.add('menu__item--danger');
    b.autofocus = i === 0;
    b.append(icon(item.icon), item.label);
    b.addEventListener('click', () => {
      close();
      item.run?.();
    });
    menu.append(b);
  });

  if (native) {
    menu.popover = 'auto';
    button.popoverTargetElement = menu;
    menu.addEventListener('beforetoggle', (e) => {
      if ((e as ToggleEvent).newState !== 'open') return;
      // Safari does not focus a pressed button, and the menu gives focus back to whatever had it.
      button.focus({ preventScroll: true });
      place();
    });
  } else {
    // Phones without popovers (iOS 16 and older): the same menu, closed by the next tap anywhere.
    menu.hidden = true;
    button.setAttribute('aria-expanded', 'false');
    button.addEventListener('click', (e) => {
      e.stopPropagation();
      const open = menu.hidden;
      menu.hidden = !open;
      button.setAttribute('aria-expanded', String(open));
      if (!open) return;
      place();
      document.addEventListener('click', () => {
        close();
        button.setAttribute('aria-expanded', 'false');
      }, { once: true });
    });
  }
  box.append(button, menu);
  return box;
}
