import assert from 'node:assert/strict';
import { beforeEach, test } from 'node:test';
import { forgetData, forgetPerson, recall, remember } from '../src/lib/recuerdo.ts';

class FakeStorage {
  map = new Map<string, string>();
  get length() { return this.map.size; }
  key(i: number) { return [...this.map.keys()][i] ?? null; }
  getItem(k: string) { return this.map.get(k) ?? null; }
  setItem(k: string, v: string) { this.map.set(k, v); }
  removeItem(k: string) { this.map.delete(k); }
}
let tab: FakeStorage;
let browser: FakeStorage;

beforeEach(() => {
  tab = new FakeStorage();
  browser = new FakeStorage();
  Object.assign(globalThis, { sessionStorage: tab, localStorage: browser });
});

test('a tab shows again what it saw', () => {
  assert.equal(recall('data:/api/familias'), null);
  remember('data:/api/familias', { familias: [{ id: 1 }] });
  assert.deepEqual(recall('data:/api/familias'), { familias: [{ id: 1 }] });
});

test('after a change the lists are asked again, names and the own avatar stay', () => {
  remember('data:/api/familias', [1]);
  remember('title:/familia?id=1', 'Familia Ruiz');
  forgetData();
  assert.equal(recall('data:/api/familias'), null);
  assert.equal(recall('title:/familia?id=1'), 'Familia Ruiz');
});

test('the next person of this browser sees nothing, not even in a tab left open', () => {
  remember('yo', { nombre: 'Pablo' });
  tab.setItem('familista.install.dismissed', '1');
  const leftOpen = new FakeStorage();
  leftOpen.map = new Map(tab.map);
  forgetPerson();
  assert.equal(recall('yo'), null);
  assert.equal(tab.getItem('familista.install.dismissed'), '1');
  Object.assign(globalThis, { sessionStorage: leftOpen });
  assert.equal(recall('yo'), null);
});

test('blocked or full storage is not an error', () => {
  const broken = { get length(): number { throw new Error('denied'); }, getItem() { throw new Error('denied'); }, setItem() { throw new Error('denied'); } };
  Object.assign(globalThis, { sessionStorage: broken, localStorage: broken });
  remember('yo', 1);
  forgetData();
  forgetPerson();
  assert.equal(recall('yo'), null);
});
