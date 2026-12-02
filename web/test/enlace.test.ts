import assert from 'node:assert/strict';
import { test } from 'node:test';
import { normalizeLink } from '../src/lib/enlace.ts';

test('an empty link is allowed and stays empty', () => {
  assert.equal(normalizeLink(''), '');
  assert.equal(normalizeLink('   '), '');
});

test('a link without a scheme gets https://', () => {
  assert.equal(normalizeLink('amazon.es/dp/123'), 'https://amazon.es/dp/123');
  assert.equal(normalizeLink('www.tienda.com'), 'https://www.tienda.com');
});

test('http and https links are kept as they are', () => {
  assert.equal(normalizeLink('http://tienda.com/a'), 'http://tienda.com/a');
  assert.equal(normalizeLink(' https://tienda.com/a '), 'https://tienda.com/a');
});

test('anything that is not a web address is rejected', () => {
  assert.equal(normalizeLink('hola'), undefined);
  assert.equal(normalizeLink('javascript:alert(1)'), undefined);
  assert.equal(normalizeLink('ftp://tienda.com'), undefined);
  assert.equal(normalizeLink('https://'), undefined);
  assert.equal(normalizeLink('dos palabras.com'), undefined);
});
