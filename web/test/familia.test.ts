import assert from 'node:assert/strict';
import { test } from 'node:test';
import { aLaFamilia } from '../src/lib/familia.ts';

test('aLaFamilia drops the repeated word when the name starts with "Familia"', () => {
  assert.equal(aLaFamilia('Familia QA'), 'a la familia QA');
  assert.equal(aLaFamilia('familia Ruiz'), 'a la familia Ruiz');
  assert.equal(aLaFamilia('FAMILIA  Ruiz'), 'a la familia Ruiz');
});

test('aLaFamilia keeps names that do not start with "Familia"', () => {
  assert.equal(aLaFamilia('Los Pérez'), 'a Los Pérez');
  assert.equal(aLaFamilia('Familiar'), 'a Familiar');
});
