import assert from 'node:assert/strict';
import { test } from 'node:test';
import { afterFamilia, afterInicio, afterOcasion, worthIt } from '../src/lib/adelanto.ts';

test('Inicio gets the first families ready, no more', () => {
  const screens = afterInicio([{ id: 7 }, { id: 8 }, { id: 9 }, { id: 10 }]);
  assert.deepEqual(screens, [7, 8, 9].map((id) => [`/api/familias/${id}`, `/api/familias/${id}/ocasiones`]));
});

test('a family gets its people and its next occasions ready, not the past ones', () => {
  const screens = afterFamilia(7, [{ id: 1, pasada: true }, { id: 2, pasada: false }, { id: 3, pasada: false }]);
  assert.deepEqual(screens, [
    ['/api/familias/7/ocasiones/2'],
    ['/api/familias/7/ocasiones/3'],
    ['/api/familias/7', '/api/perfiles'],
  ]);
});

test("an occasion gets only the cartas the person writes ready: nobody else's, they hold secrets", () => {
  const cartas = [{ perfilId: 4, editable: true }, { perfilId: 5, editable: false }, { perfilId: 6, editable: true }];
  assert.deepEqual(afterOcasion(2, cartas), [['/api/ocasiones/2/perfiles/4/carta'], ['/api/ocasiones/2/perfiles/6/carta']]);
});

test('nothing is fetched ahead without a connection or when the person saves data', () => {
  assert.equal(worthIt({ onLine: true }), true);
  assert.equal(worthIt({ onLine: true, connection: { saveData: false } }), true);
  assert.equal(worthIt({ onLine: false }), false);
  assert.equal(worthIt({ onLine: true, connection: { saveData: true } }), false);
});
