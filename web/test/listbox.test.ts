import assert from 'node:assert/strict';
import { test } from 'node:test';
import { keyIntent, move, placement, typeahead } from '../src/lib/listbox.ts';

test('keyIntent: closed combobox opens with arrows, Enter, Space and Alt+Down', () => {
  assert.equal(keyIntent('ArrowDown', false), 'open');
  assert.equal(keyIntent('ArrowDown', false, true), 'open');
  assert.equal(keyIntent('ArrowUp', false), 'open');
  assert.equal(keyIntent('Enter', false), 'open');
  assert.equal(keyIntent(' ', false), 'open');
  assert.equal(keyIntent('Home', false), 'open-first');
  assert.equal(keyIntent('End', false), 'open-last');
  assert.equal(keyIntent('m', false), 'type');
  assert.equal(keyIntent('Escape', false), 'none');
  assert.equal(keyIntent('Tab', false), 'none');
  assert.equal(keyIntent('Shift', false), 'none');
});

test('keyIntent: open listbox moves, selects, closes and types', () => {
  assert.equal(keyIntent('ArrowDown', true), 'next');
  assert.equal(keyIntent('ArrowUp', true), 'prev');
  assert.equal(keyIntent('ArrowUp', true, true), 'select');
  assert.equal(keyIntent('Home', true), 'first');
  assert.equal(keyIntent('End', true), 'last');
  assert.equal(keyIntent('PageDown', true), 'page-down');
  assert.equal(keyIntent('PageUp', true), 'page-up');
  assert.equal(keyIntent('Enter', true), 'select');
  assert.equal(keyIntent(' ', true), 'select');
  assert.equal(keyIntent(' ', true, false, true), 'type');
  assert.equal(keyIntent('Escape', true), 'close');
  assert.equal(keyIntent('Tab', true), 'select-tab');
  assert.equal(keyIntent('ñ', true), 'type');
});

test('move skips disabled options and stops at the ends', () => {
  const disabled = [false, true, false, false, true];
  assert.equal(move(disabled, 0, 'next'), 2);
  assert.equal(move(disabled, 2, 'prev'), 0);
  assert.equal(move(disabled, 3, 'next'), 3);
  assert.equal(move(disabled, 0, 'prev'), 0);
  assert.equal(move(disabled, 2, 'first'), 0);
  assert.equal(move(disabled, 0, 'last'), 3);
  assert.equal(move([true, false, false], 2, 'first'), 1);
  assert.equal(move(disabled, -1, 'next'), 0);
  const many = Array<boolean>(30).fill(false);
  assert.equal(move(many, 3, 'page-down'), 13);
  assert.equal(move(many, 25, 'page-down'), 29);
  assert.equal(move(many, 5, 'page-up'), 0);
  assert.equal(move(disabled, 2, 'open'), 2);
});

test('typeahead matches the start of a label, ignoring case and accents', () => {
  const labels = ['—', 'Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio', 'Julio', 'Ágape'];
  const off = labels.map(() => false);
  assert.equal(typeahead(labels, off, 0, 'm'), 3);
  assert.equal(typeahead(labels, off, 0, 'ma'), 3);
  assert.equal(typeahead(labels, off, 3, 'may'), 5);
  assert.equal(typeahead(labels, off, 0, 'ju'), 6);
  assert.equal(typeahead(labels, off, 0, 'jul'), 7);
  assert.equal(typeahead(labels, off, 0, 'a'), 4);
  assert.equal(typeahead(labels, off, 4, 'a'), 8);
  assert.equal(typeahead(labels, off, 0, 'zz'), 0);
});

test('typeahead cycles through options when the same letter repeats', () => {
  const labels = ['Marzo', 'Mayo', 'Junio'];
  const off = [false, false, false];
  assert.equal(typeahead(labels, off, 0, 'm'), 1);
  assert.equal(typeahead(labels, off, 1, 'mm'), 0);
  assert.equal(typeahead(labels, [false, true, false], 0, 'm'), 0);
});

test('placement opens below when it fits and flips above when it does not', () => {
  // Field at 100..144 in a 800 px viewport, list wants 300 px: below.
  assert.deepEqual(placement(100, 144, 0, 800, 300), { above: false, maxHeight: 300 });
  // Field near the bottom: more room above, flip.
  assert.deepEqual(placement(600, 644, 0, 800, 300), { above: true, maxHeight: 300 });
  // Not enough room anywhere: the larger side, capped to the room (8 px margin, 6 px gap).
  assert.deepEqual(placement(150, 194, 0, 400, 500), { above: false, maxHeight: 192 });
  assert.deepEqual(placement(250, 294, 0, 400, 500), { above: true, maxHeight: 236 });
});

test('placement keeps clear of a bar stuck to the top or bottom of the viewport', () => {
  // A 100 px tab bar at the bottom (usable area ends at 700): flip above.
  assert.deepEqual(placement(560, 604, 0, 700, 300), { above: true, maxHeight: 300 });
  // Room for a comfortable list (200 px) below: stay below, a little shorter, rather than jump.
  assert.deepEqual(placement(400, 444, 0, 700, 300), { above: false, maxHeight: 242 });
  assert.deepEqual(placement(510, 554, 0, 900, 340), { above: false, maxHeight: 332 });
  // Usable area starts at 250: little room above, stay below.
  assert.deepEqual(placement(300, 344, 250, 800, 600), { above: false, maxHeight: 442 });
});
