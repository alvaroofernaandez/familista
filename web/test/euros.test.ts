import assert from 'node:assert/strict';
import { test } from 'node:test';
import { eurosField, parseEuros } from '../src/lib/euros.ts';

test('the edit field of a price round-trips through parseEuros, also from 10.000 €', () => {
  for (const cents of [0, 5, 1299, 999999, 1234500, 1000000]) {
    assert.equal(parseEuros(eurosField(cents)), cents);
  }
  assert.equal(eurosField(1234500), '12345,00');
});
