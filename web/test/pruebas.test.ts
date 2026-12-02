import assert from 'node:assert/strict';
import { test } from 'node:test';
import { PRUEBA_LABEL, pruebasOn } from '../src/lib/pruebas.ts';

test('pruebasOn is true only for an explicit true in the public config', () => {
  assert.equal(pruebasOn({ turnstileSiteKey: 'k', google: false, pruebas: true }), true);
  assert.equal(pruebasOn({ turnstileSiteKey: 'k', google: false, pruebas: false }), false);
  assert.equal(pruebasOn({ turnstileSiteKey: 'k', google: false }), false);
  assert.equal(pruebasOn({ pruebas: 'true' }), false);
  assert.equal(pruebasOn(null), false);
  assert.equal(pruebasOn(undefined), false);
});

test('the badge copy is Prueba', () => {
  assert.equal(PRUEBA_LABEL, 'Prueba');
});
