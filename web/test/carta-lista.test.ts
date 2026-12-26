import { test } from 'node:test';
import assert from 'node:assert/strict';
import { inOrder, moved, serial, tally } from '../src/lib/carta-lista.ts';

const wishes = [{ id: 1 }, { id: 2 }, { id: 3 }];
const ids = (list: { id: number }[]) => list.map((w) => w.id);

test('a wish moves one place and the list it came from stays as it was', () => {
  assert.deepEqual(ids(moved(wishes, 1, 1)), [2, 1, 3]);
  assert.deepEqual(ids(moved(wishes, 3, -1)), [1, 3, 2]);
  assert.deepEqual(ids(wishes), [1, 2, 3]);
});

test('nothing moves past the ends or without the wish', () => {
  assert.deepEqual(ids(moved(wishes, 1, -1)), [1, 2, 3]);
  assert.deepEqual(ids(moved(wishes, 3, 1)), [1, 2, 3]);
  assert.deepEqual(ids(moved(wishes, 9, 1)), [1, 2, 3]);
});

test('a refused move goes back to the confirmed order, without what was removed since', () => {
  assert.deepEqual(ids(inOrder([{ id: 3 }, { id: 1 }], [1, 2, 3])), [1, 3]);
});

test('a wish the confirmed order does not know goes last', () => {
  assert.deepEqual(ids(inOrder([{ id: 7 }, { id: 2 }, { id: 1 }], [1, 2])), [1, 2, 7]);
});

test('requests go one after another, and a failed one does not stop the next', async () => {
  const run = serial();
  const log: string[] = [];
  const first = run(async () => {
    log.push('a starts');
    await new Promise((r) => setTimeout(r, 5));
    log.push('a ends');
    throw new Error('x');
  });
  const second = run(async () => log.push('b starts'));
  await assert.rejects(first);
  await second;
  assert.deepEqual(log, ['a starts', 'a ends', 'b starts']);
});

test('the numbers of a carta: all, still free, reserved by the viewer, and the ones wanted most', () => {
  const list = [{ id: 1, ilusion: true }, { id: 2, ilusion: false }, { id: 3, ilusion: true }, { id: 4, ilusion: false }];
  assert.deepEqual(tally(list, new Map([[1, true], [2, false], [9, true]])), { todos: 4, libres: 2, mias: 1, ilusion: 2 });
  assert.deepEqual(tally([], new Map()), { todos: 0, libres: 0, mias: 0, ilusion: 0 });
});
