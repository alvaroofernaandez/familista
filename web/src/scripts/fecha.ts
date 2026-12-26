// The date field of a form: a button that says the chosen day and opens the calendar sheet.
import { pickBirthday } from './birthday';
import { longDate } from './familias';

interface DateField {
  /** YYYY-MM-DD, or "" until a day is picked. */
  value: string;
}

/** Wires `button.date-field`; `years` gives the first and last year to choose from. */
export function dateField(button: HTMLButtonElement, title: string, years: () => [first: number, last: number]): DateField {
  const text = button.querySelector<HTMLElement>('.date-field__value')!;
  const error = document.getElementById(`${button.id}-error`)!;
  let iso = '';
  const field: DateField = {
    get value() {
      return iso;
    },
    set value(next) {
      iso = next;
      text.textContent = iso ? longDate(iso) : 'Elige el día';
      button.toggleAttribute('data-empty', !iso);
      if (!iso) return;
      button.removeAttribute('aria-invalid');
      error.hidden = true;
    },
  };
  button.addEventListener('click', async () => {
    const [anio, mes, dia] = iso.split('-').map(Number);
    const [first, last] = years();
    const picked = await pickBirthday(iso ? { dia, mes, anio } : null, button, {
      title,
      yearRequired: true,
      minYear: Math.min(first, iso ? anio : first),
      maxYear: Math.max(last, iso ? anio : last),
    });
    if (picked?.anio) field.value = `${picked.anio}-${String(picked.mes).padStart(2, '0')}-${String(picked.dia).padStart(2, '0')}`;
  });
  return field;
}
