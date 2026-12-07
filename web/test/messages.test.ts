import assert from 'node:assert/strict';
import { test } from 'node:test';
import { ownMessage } from '../src/lib/messages.ts';

test('only the keys of the table are messages, never Object.prototype members', () => {
  const table = { offline: 'Sin conexión.' };
  assert.equal(ownMessage(table, 'offline'), 'Sin conexión.');
  for (const code of ['constructor', 'toString', 'hasOwnProperty', '__proto__']) {
    assert.equal(ownMessage(table, code), undefined, code);
  }
});
