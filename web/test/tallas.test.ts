import assert from 'node:assert/strict';
import { test } from 'node:test';
import { SIZE_LISTS, sizeOptions } from '../src/lib/tallas.ts';

test('top sizes: kids 2-16 años then XS-XXXL', () => {
  const v = SIZE_LISTS.ropa;
  assert.equal(v[0], '2 años');
  assert.equal(v[14], '16 años');
  assert.deepEqual(v.slice(15), ['XS', 'S', 'M', 'L', 'XL', 'XXL', 'XXXL']);
});

test('trousers: kids then EU 32-56', () => {
  const v = SIZE_LISTS.pantalon;
  assert.equal(v.length, 15 + 25);
  assert.equal(v[15], 'EU 32');
  assert.equal(v.at(-1), 'EU 56');
});

test('shoes: EU 16 to EU 50 with half sizes', () => {
  const v = SIZE_LISTS.calzado;
  assert.deepEqual(v.slice(0, 3), ['EU 16', 'EU 16.5', 'EU 17']);
  assert.equal(v.at(-1), 'EU 50');
  assert.equal(v.length, 35 + 34);
});

test('sizeOptions starts with "no decirlo" and appends an old free-text value as extra', () => {
  const o = sizeOptions('calzado', '41 ancho');
  assert.deepEqual(o[0], { value: '', label: 'Prefiero no decirlo' });
  assert.deepEqual(o.at(-1), { value: '41 ancho', label: '41 ancho' });
  assert.equal(sizeOptions('calzado', 'EU 41').length, SIZE_LISTS.calzado.length + 1);
  assert.equal(sizeOptions('ropa', '').length, SIZE_LISTS.ropa.length + 1);
});
