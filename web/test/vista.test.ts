import assert from 'node:assert/strict';
import { test } from 'node:test';
import { fillFrom, type Vista } from '../src/lib/vista.ts';

const vista = (v: Partial<Vista> = {}): Vista => ({ titulo: 'Taza azul', sitio: 'Tienda', precioCents: 1299, imagen: '', ...v });
const nothing = { titulo: '', precio: '' };

test('empty fields take what the shop says', () => {
  assert.deepEqual(fillFrom(vista(), nothing, nothing), { titulo: 'Taza azul', precio: '12,99' });
});

test('what the person wrote stays', () => {
  assert.deepEqual(fillFrom(vista(), { titulo: 'La taza', precio: '10' }, nothing), { titulo: 'La taza', precio: '10' });
});

test('another link replaces what the last one filled in, and only that', () => {
  const filled = { titulo: 'Taza azul', precio: '12,99' };
  assert.deepEqual(fillFrom(vista({ titulo: 'Plato', precioCents: 500 }), filled, filled), { titulo: 'Plato', precio: '5,00' });
  assert.deepEqual(fillFrom(vista({ titulo: 'Plato', precioCents: 500 }), { titulo: 'Taza para Bea', precio: '12,99' }, filled), { titulo: 'Taza para Bea', precio: '5,00' });
  // The price of the last shop says nothing about this one.
  assert.deepEqual(fillFrom(vista({ precioCents: null }), filled, filled), { titulo: 'Taza azul', precio: '' });
});

test('a long name is cut to what a wish can hold, by whole characters', () => {
  const { titulo } = fillFrom(vista({ titulo: '🎁'.repeat(200) }), nothing, nothing);
  assert.equal(titulo, '🎁'.repeat(120));
});
