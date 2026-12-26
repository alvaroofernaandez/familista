import assert from 'node:assert/strict';
import { test } from 'node:test';
import { aLaFamilia, shortNames } from '../src/lib/familia.ts';

test('aLaFamilia drops the repeated word when the name starts with "Familia"', () => {
  assert.equal(aLaFamilia('Familia QA'), 'a la familia QA');
  assert.equal(aLaFamilia('familia Ruiz'), 'a la familia Ruiz');
  assert.equal(aLaFamilia('FAMILIA  Ruiz'), 'a la familia Ruiz');
});

test('aLaFamilia keeps names that do not start with "Familia"', () => {
  assert.equal(aLaFamilia('Los Pérez'), 'a Los Pérez');
  assert.equal(aLaFamilia('Familiar'), 'a Familiar');
});

test('the name under a face is the first one, and tells two people apart when it repeats', () => {
  assert.deepEqual(shortNames(['Andrés García', 'Rosa Ramos', 'Rosa Pérez', 'Bea']), ['Andrés', 'Rosa R.', 'Rosa P.', 'Bea']);
  assert.deepEqual(shortNames(['  Ana  ', 'Ana']), ['Ana', 'Ana']);
  assert.deepEqual(shortNames(['rosa ruiz', 'Rosa']), ['rosa R.', 'Rosa']);
});
