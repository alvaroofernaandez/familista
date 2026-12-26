import assert from 'node:assert/strict';
import { test } from 'node:test';
import { leftText } from '../src/lib/cartas-ocasion.ts';

test('a carta of somebody else says what is left to give', () => {
  assert.equal(leftText({ libres: 3, porTi: 0 }), 'Quedan\u00a03 por regalar');
  assert.equal(leftText({ libres: 1, porTi: 0 }), 'Queda\u00a01 por regalar');
  assert.equal(leftText({ libres: 0, porTi: 0 }), 'Todo reservado');
});

test('and what the viewer already gives', () => {
  assert.equal(leftText({ libres: 2, porTi: 1 }), 'Le regalas 1 · quedan\u00a02');
  assert.equal(leftText({ libres: 1, porTi: 3 }), 'Le regalas 3 · queda\u00a01');
  assert.equal(leftText({ libres: 0, porTi: 1 }), 'Le regalas 1 · todo reservado');
});
