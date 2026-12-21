import assert from 'node:assert/strict';
import { test } from 'node:test';
import { birthdayOccasion, firstOccasion, nextDate, occasionPresets } from '../src/lib/occasions.ts';

const d = (y: number, m: number, day: number) => new Date(y, m - 1, day);

test('nextDate is the next time the day comes round, today included', () => {
  assert.equal(nextDate(12, 25, d(2026, 12, 2)), '2026-12-25');
  assert.equal(nextDate(12, 25, d(2026, 12, 25)), '2026-12-25');
  assert.equal(nextDate(12, 25, d(2026, 12, 26)), '2027-12-25');
  assert.equal(nextDate(1, 6, d(2026, 12, 2)), '2027-01-06');
});

test('29 February falls on the 28th in a year that has none', () => {
  assert.equal(nextDate(2, 29, d(2026, 3, 1)), '2027-02-28');
  assert.equal(nextDate(2, 29, d(2027, 3, 1)), '2028-02-29');
});

test('presets carry the year of their next date and their tipo (amigo for the draw)', () => {
  const [navidad, reyes, amigo] = occasionPresets(d(2026, 12, 2));
  assert.deepEqual(navidad, { key: 'navidad', label: 'Navidad 2026', nombre: 'Navidad 2026', fecha: '2026-12-25', tipo: 'grupo' });
  assert.equal(reyes.nombre, 'Reyes 2027');
  assert.equal(reyes.fecha, '2027-01-06');
  assert.equal(amigo.nombre, 'Amigo invisible');
  assert.equal(amigo.fecha, '');
  assert.equal(amigo.tipo, 'amigo');
  assert.equal(navidad.tipo, 'grupo');
});

test('a birthday occasion is named after the person and dated on their next birthday', () => {
  assert.deepEqual(birthdayOccasion('Lucía', { dia: 3, mes: 3, anio: 1990 }, d(2026, 12, 2)), { nombre: 'Cumple Lucía 2027', fecha: '2027-03-03' });
  assert.deepEqual(birthdayOccasion('Lucía', null, d(2026, 12, 2)), { nombre: 'Cumple Lucía', fecha: '' });
});

test('the first occasion of a family: presets carry the year of their next date', () => {
  const today = d(2026, 12, 21);
  assert.deepEqual(firstOccasion('reyes', '', '', today), { nombre: 'Reyes Magos 2027', fecha: '2027-01-06', tipo: 'grupo' });
  assert.deepEqual(firstOccasion('navidad', '', '', today), { nombre: 'Navidad 2026', fecha: '2026-12-25', tipo: 'grupo' });
  assert.deepEqual(firstOccasion('cumple', '', '1990-03-03', today), { nombre: 'Cumpleaños 2027', fecha: '2027-03-03', tipo: 'grupo' });
});

test('the first occasion can be an amigo invisible, dated or not, or one of your own', () => {
  const today = d(2026, 12, 21);
  assert.deepEqual(firstOccasion('amigo', ' Amigo invisible ', '', today), { nombre: 'Amigo invisible', fecha: '', tipo: 'amigo' });
  assert.deepEqual(firstOccasion('amigo', 'Cena', '2027-01-04', today), { nombre: 'Cena', fecha: '2027-01-04', tipo: 'amigo' });
  assert.deepEqual(firstOccasion('otra', ' Boda de Ana ', '2027-06-12', today), { nombre: 'Boda de Ana', fecha: '2027-06-12', tipo: 'grupo' });
});
