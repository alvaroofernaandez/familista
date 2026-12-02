import assert from 'node:assert/strict';
import { test } from 'node:test';
import { cartaCandidates, cartaHref } from '../src/lib/cartas-ocasion.ts';

const o = (id: number, dias: number, extra = {}) => ({ id, familiaId: 1, tipo: 'grupo' as const, dias, ...extra });

test('candidates are the upcoming occasions the perfil takes part in, nearest first', () => {
  const list = [
    o(1, 40),
    o(2, 5, { tipo: 'cumple', perfilId: 9 }),
    o(3, 10, { tipo: 'cumple', perfilId: 7 }),
    o(4, 2, { pasada: true }),
    o(5, 20),
  ];
  assert.deepEqual(
    cartaCandidates(list, 7).map((x) => x.id),
    [3, 5, 1],
  );
});

test('a birthday only counts for its honoree', () => {
  assert.deepEqual(cartaCandidates([o(1, 3, { tipo: 'cumple', perfilId: 9 })], 7), []);
});

test('the href points to the carta of that occasion, and falls back to the inicio', () => {
  assert.equal(cartaHref([o(5, 20)], 7), '/carta?ocasion=5&perfil=7');
  assert.equal(cartaHref([], 7), '/inicio');
});
