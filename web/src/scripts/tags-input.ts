// A list typed one entry at a time: chips with a remove button and a text box that adds on
// Enter, comma, the + button or leaving the box. The hidden textarea stays the value.
import { addItems, joinItems, splitItems } from '../lib/foto';

const MAX = 10;

export function tagsInput(area: HTMLTextAreaElement, entry: HTMLInputElement, add: HTMLButtonElement, list: HTMLUListElement) {
  const set = (items: string[]) => {
    area.value = joinItems(items);
    render();
    // The form hears about it like any other field.
    area.dispatchEvent(new Event('change', { bubbles: true }));
  };

  const chip = (text: string, i: number) => {
    const li = document.createElement('li');
    li.className = 'badge badge--accent tag-input__chip';
    const label = document.createElement('span');
    label.textContent = text;
    const remove = document.createElement('button');
    remove.type = 'button';
    remove.className = 'tag-input__remove';
    remove.setAttribute('aria-label', `Quitar ${text}`);
    remove.innerHTML = '<svg class="icon" aria-hidden="true"><use href="/icons/sprite.svg#i-cerrar"></use></svg>';
    remove.addEventListener('click', () => {
      set(splitItems(area.value).filter((_, j) => j !== i));
      entry.focus();
    });
    li.append(label, remove);
    return li;
  };

  function render() {
    const items = splitItems(area.value);
    list.replaceChildren(...items.map(chip));
    list.hidden = items.length === 0;
    const full = items.length >= MAX;
    entry.disabled = add.disabled = full;
    entry.placeholder = full ? 'Ya tienes 10' : items.length ? 'Añade otra…' : entry.dataset.placeholder ?? '';
  }

  const commit = () => {
    if (!entry.value.trim()) return;
    set(addItems(splitItems(area.value), entry.value, MAX));
    entry.value = '';
  };

  entry.dataset.placeholder = entry.placeholder;
  entry.addEventListener('keydown', (e) => {
    if (e.key === 'Enter' || e.key === ',') {
      e.preventDefault();
      commit();
    } else if (e.key === 'Backspace' && entry.value === '') {
      const items = splitItems(area.value);
      if (items.length) set(items.slice(0, -1));
    }
  });
  // Pasting "a, b, c" adds all three at once.
  entry.addEventListener('input', () => {
    if (entry.value.includes(',')) commit();
  });
  entry.addEventListener('blur', commit);
  add.addEventListener('click', () => {
    commit();
    entry.focus();
  });

  render();
  return render;
}
