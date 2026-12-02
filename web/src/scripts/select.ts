// Custom select (decision C1/C2 of odd/tasks/componentes.md): every <select class="select">
// inside a .select-wrap gets a brand-drawn combobox and listbox (APG select-only combobox).
// The native select stays in the DOM, hidden from pointer, keyboard and screen reader: it is
// still submitted and stays the source of truth. Setting select.value or selectedIndex from a
// script, replacing its options or toggling disabled / aria-invalid is reflected on screen.
import { keyIntent, move, placement, typeahead, type Intent } from '../lib/listbox';
import { avatar } from './familias';

const SVG = 'http://www.w3.org/2000/svg';
const TYPEAHEAD_MS = 600;
/** Bars stuck to the bottom of the viewport that the list must not open under. */
const BOTTOM_BARS = '.tabbar';
let uid = 0;

function checkIcon(): SVGSVGElement {
  const svg = document.createElementNS(SVG, 'svg');
  svg.setAttribute('viewBox', '0 0 16 16');
  svg.setAttribute('aria-hidden', 'true');
  svg.classList.add('select-option__check');
  const path = document.createElementNS(SVG, 'path');
  path.setAttribute('d', 'M3 8.6 6.4 12 13 4.2');
  path.setAttribute('pathLength', '1');
  svg.append(path);
  return svg;
}

/** The person's avatar when the option names one (data-avatar-id, -foto, -color, -managed). */
function media(o: HTMLOptionElement | undefined): HTMLElement[] {
  const d = o?.dataset;
  if (!o || !d?.avatarId) return [];
  return [avatar(o.label || o.text, Number(d.avatarId), d.avatarManaged === 'true', 'sm', { foto: d.avatarFoto, color: d.avatarColor })];
}

function enhance(select: HTMLSelectElement) {
  const wrap = select.closest<HTMLElement>('.select-wrap');
  if (!wrap || wrap.dataset.enhanced) return;
  wrap.dataset.enhanced = '';
  const id = select.id || `select-${++uid}`;
  select.id = id;

  const combo = document.createElement('div');
  combo.className = 'select select-combo';
  combo.id = `${id}-combo`;
  combo.tabIndex = 0;
  combo.setAttribute('role', 'combobox');
  combo.setAttribute('aria-haspopup', 'listbox');
  combo.setAttribute('aria-expanded', 'false');
  combo.setAttribute('aria-controls', `${id}-list`);
  const value = document.createElement('span');
  value.className = 'select-combo__value';
  combo.append(value);

  const list = document.createElement('div');
  list.className = 'select-list';
  list.id = `${id}-list`;
  list.setAttribute('role', 'listbox');
  list.tabIndex = -1;

  // The <label for> names the combobox; clicking it focuses the combobox, not the hidden select.
  const labels = [...(select.labels ?? [])];
  for (const label of labels) {
    label.id ||= `${id}-label`;
    label.addEventListener('click', (e) => {
      e.preventDefault();
      if (!combo.hasAttribute('aria-disabled')) combo.focus();
    });
  }
  if (labels.length) {
    combo.setAttribute('aria-labelledby', labels.map((l) => l.id).join(' '));
    list.setAttribute('aria-labelledby', labels.map((l) => l.id).join(' '));
  } else if (select.hasAttribute('aria-label')) {
    combo.setAttribute('aria-label', select.getAttribute('aria-label')!);
    list.setAttribute('aria-label', select.getAttribute('aria-label')!);
  }
  const described = select.getAttribute('aria-describedby');
  if (described) combo.setAttribute('aria-describedby', described);

  select.tabIndex = -1;
  select.setAttribute('aria-hidden', 'true');
  select.classList.add('select-native');
  select.after(combo, list);

  let open = false;
  let active = -1;
  let buffer = '';
  let bufferTimer = 0;
  let rows: HTMLElement[] = [];

  const proto = HTMLSelectElement.prototype;
  const desc = (name: 'value' | 'selectedIndex') => Object.getOwnPropertyDescriptor(proto, name)!;
  const options = () => [...select.options];
  const disabledList = () => options().map((o) => o.disabled);
  const labelsList = () => options().map((o) => o.label || o.text);

  function build() {
    rows = options().map((o, i) => {
      const row = document.createElement('div');
      row.className = 'select-option';
      row.id = `${id}-opt-${i}`;
      row.setAttribute('role', 'option');
      row.dataset.index = String(i);
      if (o.disabled) row.setAttribute('aria-disabled', 'true');
      const text = document.createElement('span');
      text.className = 'select-option__text';
      text.textContent = o.label || o.text;
      row.append(...media(o), text, checkIcon());
      return row;
    });
    list.replaceChildren(...rows);
    sync();
  }

  function sync() {
    const i = select.selectedIndex;
    const o = select.options[i];
    const label = document.createElement('span');
    label.className = 'select-combo__text';
    label.textContent = o ? o.label || o.text : '';
    value.replaceChildren(...media(o), label);
    rows.forEach((r, k) => r.setAttribute('aria-selected', String(k === i)));
    if (select.disabled) combo.setAttribute('aria-disabled', 'true');
    else combo.removeAttribute('aria-disabled');
    combo.tabIndex = select.disabled ? -1 : 0;
    const invalid = select.getAttribute('aria-invalid');
    if (invalid) combo.setAttribute('aria-invalid', invalid);
    else combo.removeAttribute('aria-invalid');
    if (select.disabled && open) close();
  }

  function setActive(i: number) {
    rows[active]?.classList.remove('is-active');
    active = i;
    const row = rows[i];
    if (!row) {
      combo.removeAttribute('aria-activedescendant');
      return;
    }
    row.classList.add('is-active');
    combo.setAttribute('aria-activedescendant', row.id);
    // Scroll inside the list only: scrollIntoView would also scroll the page.
    if (row.offsetTop < list.scrollTop) list.scrollTop = row.offsetTop;
    else if (row.offsetTop + row.offsetHeight > list.scrollTop + list.clientHeight)
      list.scrollTop = row.offsetTop + row.offsetHeight - list.clientHeight;
  }

  // The usable band of the viewport: the sticky tab bar (phones) covers its bottom.
  function band() {
    let maxY = window.innerHeight;
    for (const bar of document.querySelectorAll<HTMLElement>(BOTTOM_BARS)) {
      const b = bar.getBoundingClientRect();
      if (b.height && b.bottom >= maxY - 1) maxY = Math.min(maxY, b.top);
    }
    return { minY: 0, maxY };
  }

  const self: OpenSelect = { contains: (n) => wrap!.contains(n), close: () => close(), position: () => position() };

  function position() {
    const { minY, maxY } = band();
    let r = combo.getBoundingClientRect();
    // A field hidden under the tab bar comes into view first, so the list has room to open from it.
    if (r.bottom > maxY) {
      window.scrollBy(0, r.bottom - maxY + 8);
      r = combo.getBoundingClientRect();
    }
    list.style.maxHeight = '';
    // At most about seven options tall (Hick), whatever the room.
    const rem = parseFloat(getComputedStyle(document.documentElement).fontSize) || 16;
    const wanted = Math.min(list.scrollHeight + 4, rem * 20);
    const p = placement(r.top, r.bottom, minY, maxY, wanted);
    wrap!.toggleAttribute('data-above', p.above);
    list.style.maxHeight = `${p.maxHeight}px`;
  }

  function openList(intent: Intent = 'open') {
    if (open || select.disabled) return;
    if (rows.length !== select.options.length) build();
    open = true;
    openSelects.add(self);
    wrap!.setAttribute('data-open', '');
    combo.setAttribute('aria-expanded', 'true');
    position();
    const current = select.selectedIndex;
    setActive(intent === 'open' ? (current >= 0 ? current : move(disabledList(), -1, 'next')) : move(disabledList(), current, intent));
  }

  function close() {
    if (!open) return;
    open = false;
    openSelects.delete(self);
    wrap!.removeAttribute('data-open');
    combo.setAttribute('aria-expanded', 'false');
    rows[active]?.classList.remove('is-active');
    combo.removeAttribute('aria-activedescendant');
    active = -1;
  }

  function commit(i: number) {
    const o = select.options[i];
    if (!o || o.disabled) return;
    if (select.selectedIndex !== i) {
      desc('selectedIndex').set!.call(select, i);
      sync();
      select.dispatchEvent(new Event('input', { bubbles: true }));
      select.dispatchEvent(new Event('change', { bubbles: true }));
    }
  }

  function type(char: string) {
    buffer += char;
    clearTimeout(bufferTimer);
    bufferTimer = window.setTimeout(() => (buffer = ''), TYPEAHEAD_MS);
    const from = open ? active : select.selectedIndex;
    const i = typeahead(labelsList(), disabledList(), from, buffer);
    if (open) setActive(i);
    else commit(i);
  }

  combo.addEventListener('keydown', (e) => {
    if (e.ctrlKey || e.metaKey) return;
    const intent = keyIntent(e.key, open, e.altKey, buffer !== '');
    if (intent === 'none') return;
    if (intent !== 'select-tab') e.preventDefault();
    switch (intent) {
      case 'open': case 'open-first': case 'open-last':
        openList(e.altKey ? 'open' : intent);
        break;
      case 'close':
        close();
        break;
      case 'select': case 'select-tab':
        commit(active);
        close();
        break;
      case 'type':
        // Closed: APG lets type-ahead change the value directly, like the native select.
        type(e.key);
        break;
      default:
        setActive(move(disabledList(), active, intent));
    }
  });

  combo.addEventListener('click', () => (open ? close() : openList()));
  combo.addEventListener('focusout', (e) => {
    if (!wrap!.contains(e.relatedTarget as Node | null)) close();
  });
  // Keep focus on the combobox while the pointer picks an option.
  list.addEventListener('mousedown', (e) => e.preventDefault());
  list.addEventListener('pointermove', (e) => {
    const row = (e.target as Element).closest<HTMLElement>('.select-option');
    if (row && !row.hasAttribute('aria-disabled') && Number(row.dataset.index) !== active) setActive(Number(row.dataset.index));
  });
  list.addEventListener('click', (e) => {
    const row = (e.target as Element).closest<HTMLElement>('.select-option');
    if (!row || row.hasAttribute('aria-disabled')) return;
    commit(Number(row.dataset.index));
    close();
    combo.focus();
  });

  // Something focusing the native select (validation, a script) lands on the combobox.
  select.addEventListener('focus', () => combo.focus());
  select.addEventListener('change', sync);
  select.form?.addEventListener('reset', () => setTimeout(sync));

  // Programmatic value / selectedIndex changes fire no event: reflect them through the instance.
  for (const name of ['value', 'selectedIndex'] as const) {
    const d = desc(name);
    Object.defineProperty(select, name, {
      configurable: true,
      get() { return d.get!.call(this); },
      set(v) { d.set!.call(this, v); sync(); },
    });
  }
  new MutationObserver(() => {
    close();
    build();
  }).observe(select, {
    childList: true, subtree: true, characterData: true, attributes: true,
    attributeFilter: ['disabled', 'aria-invalid', 'selected', 'label'],
  });

  build();
}

// One pointerdown and one resize listener serve every select; only the open ones are in the set.
type OpenSelect = { contains: (n: Node) => boolean; close: () => void; position: () => void };
const openSelects = new Set<OpenSelect>();
document.addEventListener('pointerdown', (e) => {
  for (const s of [...openSelects]) if (!s.contains(e.target as Node)) s.close();
});
window.addEventListener('resize', () => openSelects.forEach((s) => s.position()));

export function enhanceSelects(root: ParentNode = document) {
  root.querySelectorAll<HTMLSelectElement>('.select-wrap > select.select').forEach(enhance);
}

enhanceSelects();
