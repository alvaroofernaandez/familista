import assert from 'node:assert/strict';
import { test } from 'node:test';
import { profileBody } from '../src/lib/perfil.ts';

const stored = {
  perfilId: 7, nombre: 'Bea', editable: true, foto: '/api/fotos/42?v=1', frase: 'Hola', cumple: { dia: 24, mes: 2, anio: 1993 },
  tallaRopa: 'S', tallaPantalon: 'EU 38', tallaCalzado: 'EU 38', meEncanta: ['Cerámica'], noRegalar: ['Velas'], color: 'acebo',
};

test('editing one block sends the whole profile: the API replaces every field', () => {
  assert.deepEqual(profileBody(stored, { tallaRopa: 'M' }), {
    fotoId: 42, frase: 'Hola', cumple: { dia: 24, mes: 2, anio: 1993 }, tallaRopa: 'M', tallaPantalon: 'EU 38', tallaCalzado: 'EU 38',
    meEncanta: ['Cerámica'], noRegalar: ['Velas'], color: 'acebo',
  });
});

test('a block can be emptied', () => {
  const body = profileBody(stored, { cumple: null, frase: '', meEncanta: [], color: '' });
  assert.equal(body.cumple, null);
  assert.equal(body.frase, '');
  assert.deepEqual(body.meEncanta, []);
  assert.equal(body.color, '');
  assert.deepEqual(body.noRegalar, ['Velas']);
});

test('no photo stays no photo', () => {
  assert.equal(profileBody({ ...stored, foto: '' }, {}).fotoId, null);
});
