// static/js/nav.js tells the page transition which way the person is going. It is a plain blocking script,
// so it runs here in a bare context with the few globals it touches.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import vm from 'node:vm';

const source = readFileSync(new URL('../static/js/nav.js', import.meta.url), 'utf8');

function typesFor(from: string | null, to: string): string[] {
  const types = new Set<string>();
  const listeners: Record<string, (e: unknown) => void> = {};
  const context = {
    URL,
    location: new URL(`https://familista.test${to}`),
    navigation: { activation: { from: from && { url: `https://familista.test${from}` } } },
    addEventListener: (name: string, fn: (e: unknown) => void) => (listeners[name] = fn),
    document: { addEventListener() {} },
  };
  vm.runInNewContext(source, Object.assign(context, { window: context }));
  listeners.pagereveal({ viewTransition: { types, ready: Promise.resolve() } });
  return [...types];
}

test('going into a screen moves forward, coming out moves back', () => {
  assert.deepEqual(typesFor('/inicio', '/familia?id=1'), ['forward']);
  assert.deepEqual(typesFor('/familia?id=1', '/familia/personas?id=1'), ['forward']);
  assert.deepEqual(typesFor('/carta?perfil=1', '/carta/deseo?perfil=1'), ['forward']);
  assert.deepEqual(typesFor('/familia/personas?id=1', '/familia?id=1'), ['back']);
  assert.deepEqual(typesFor('/familia/', '/inicio'), ['back']);
  assert.deepEqual(typesFor('/carta?perfil=1', '/perfil?perfil=1'), ['forward']);
  assert.deepEqual(typesFor('/perfil?perfil=5', '/familia/personas?id=1'), ['back']);
});

test('tabs and screens of the same level only cross-fade', () => {
  assert.deepEqual(typesFor('/inicio', '/ajustes'), []);
  assert.deepEqual(typesFor('/familia?id=1', '/familia?id=2'), []);
});

test('no previous page, or one outside the app, gives no direction', () => {
  assert.deepEqual(typesFor(null, '/inicio'), []);
  assert.deepEqual(typesFor('/entrar', '/inicio'), []);
});
