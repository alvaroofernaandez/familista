import assert from 'node:assert/strict';
import { test } from 'node:test';
import { monthGrid, moveDay, validBirthday, type Day } from '../src/lib/calendar.ts';

const _ = null;

test('monthGrid lays a month out in Monday-first weeks', () => {
  // 1 December 2026 is a Tuesday.
  const dec = monthGrid(2026, 12);
  assert.equal(dec.length, 5);
  assert.deepEqual(dec[0], [_, 1, 2, 3, 4, 5, 6]);
  assert.deepEqual(dec[4], [28, 29, 30, 31, _, _, _]);
  // 1 February 2026 is a Sunday; 2026 is not a leap year.
  const feb = monthGrid(2026, 2);
  assert.deepEqual(feb[0], [_, _, _, _, _, _, 1]);
  assert.deepEqual(feb.at(-1), [23, 24, 25, 26, 27, 28, _]);
  assert.equal(monthGrid(2024, 2).flat().filter(Boolean).length, 29);
});

test('monthGrid without a year has no weekdays and allows 29 February', () => {
  const feb = monthGrid(null, 2);
  assert.deepEqual(feb[0], [1, 2, 3, 4, 5, 6, 7]);
  assert.deepEqual(feb.at(-1), [29, _, _, _, _, _, _]);
  assert.equal(feb.length, 5);
});

const d = (dia: number, mes: number, anio: number | null): Day => ({ dia, mes, anio });
const go = (from: Day, key: string, shift = false) => moveDay(from, key, shift, 1900, 2026);

test('moveDay walks days and weeks across months and years', () => {
  assert.deepEqual(go(d(14, 3, 1990), 'ArrowRight'), d(15, 3, 1990));
  assert.deepEqual(go(d(1, 3, 1990), 'ArrowLeft'), d(28, 2, 1990));
  assert.deepEqual(go(d(28, 12, 2025), 'ArrowDown'), d(4, 1, 2026));
  assert.deepEqual(go(d(3, 1, 2026), 'ArrowUp'), d(27, 12, 2025));
});

test('moveDay without a year wraps within the calendar year and keeps 29 February', () => {
  assert.deepEqual(go(d(1, 3, null), 'ArrowLeft'), d(29, 2, null));
  assert.deepEqual(go(d(31, 12, null), 'ArrowRight'), d(1, 1, null));
  assert.deepEqual(go(d(31, 3, null), 'PageUp'), d(29, 2, null));
  assert.deepEqual(go(d(10, 3, null), 'Home'), d(8, 3, null));
  assert.deepEqual(go(d(10, 3, null), 'End'), d(14, 3, null));
  assert.deepEqual(go(d(10, 3, null), 'PageDown', true), d(10, 3, null));
});

test('moveDay: PageUp/PageDown change month (Shift: year), Home/End go to the ends of the week', () => {
  assert.deepEqual(go(d(31, 1, 2026), 'PageDown'), d(28, 2, 2026));
  assert.deepEqual(go(d(29, 2, 2024), 'PageUp', true), d(28, 2, 2023));
  assert.deepEqual(go(d(10, 12, 2025), 'PageDown', true), d(10, 12, 2026));
  // December 2026: the 10th is a Thursday, its week runs 7..13.
  assert.deepEqual(go(d(10, 12, 2026), 'Home'), d(7, 12, 2026));
  assert.deepEqual(go(d(10, 12, 2026), 'End'), d(13, 12, 2026));
  assert.deepEqual(go(d(3, 12, 2026), 'Home'), d(1, 12, 2026));
  assert.deepEqual(go(d(29, 12, 2026), 'End'), d(31, 12, 2026));
});

test('moveDay stays inside the allowed years and ignores other keys', () => {
  assert.deepEqual(go(d(31, 12, 2026), 'ArrowRight'), d(31, 12, 2026));
  assert.deepEqual(go(d(1, 1, 1900), 'ArrowLeft'), d(1, 1, 1900));
  assert.deepEqual(go(d(10, 5, 2026), 'PageDown', true), d(10, 5, 2026));
  assert.deepEqual(go(d(10, 5, 2026), 'x'), d(10, 5, 2026));
});

test('validBirthday checks the day against the month and the year range', () => {
  assert.equal(validBirthday(d(29, 2, null), 1900, 2026), true);
  assert.equal(validBirthday(d(29, 2, 2024), 1900, 2026), true);
  assert.equal(validBirthday(d(29, 2, 2023), 1900, 2026), false);
  assert.equal(validBirthday(d(31, 4, null), 1900, 2026), false);
  assert.equal(validBirthday(d(0, 4, null), 1900, 2026), false);
  assert.equal(validBirthday(d(1, 13, null), 1900, 2026), false);
  assert.equal(validBirthday(d(1, 1, 1899), 1900, 2026), false);
  assert.equal(validBirthday(d(1, 1, 2027), 1900, 2026), false);
});
