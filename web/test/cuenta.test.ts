import { test } from 'node:test';
import assert from 'node:assert/strict';
import { countdown, leaf, nextBirthday } from '../src/lib/cuenta.ts';

test('a countdown reads as people say it', () => {
  assert.equal(countdown(0), 'Es hoy');
  assert.equal(countdown(1), 'Es mañana');
  assert.equal(countdown(2), 'Faltan 2 días');
  assert.equal(countdown(60), 'Faltan 60 días');
  assert.equal(countdown(61), 'Faltan 2 meses');
  assert.equal(countdown(340), 'Faltan 11 meses');
  assert.equal(countdown(365), 'Falta 1 año');
  assert.equal(countdown(800), 'Faltan 2 años');
});

test('a leaf shows the day, the short month and the weekday of a YYYY-MM-DD, whatever the time zone', () => {
  assert.deepEqual(leaf('2027-01-06'), { dia: '6', mes: 'ene', semana: 'miércoles' });
  assert.deepEqual(leaf('2026-09-30'), { dia: '30', mes: 'sep', semana: 'miércoles' });
});

test('the next birthday: its day, how far it is and the age when the year is known', () => {
  const today = new Date(2026, 11, 26);
  assert.deepEqual(nextBirthday({ dia: 3, mes: 1, anio: 1990 }, today), { fecha: '2027-01-03', dias: 8, edad: 37 });
  assert.deepEqual(nextBirthday({ dia: 26, mes: 12, anio: null }, today), { fecha: '2026-12-26', dias: 0, edad: null });
  assert.deepEqual(nextBirthday({ dia: 29, mes: 2, anio: 2020 }, today), { fecha: '2027-02-28', dias: 64, edad: 7 });
  // Across the clock change a day is still a day.
  assert.equal(nextBirthday({ dia: 1, mes: 4, anio: null }, new Date(2026, 2, 28, 23, 30)).dias, 4);
});
