import assert from 'node:assert/strict';
import { test } from 'node:test';
import { shufflePlan } from '../src/lib/reveal.ts';

const names = ['Ana', 'Luis', 'Marta', 'Pablo'];
const seeded = (seed: number) => () => ((seed = (seed * 1664525 + 1013904223) % 4294967296) / 4294967296);

test('the shuffle always ends on the real result', () => {
  for (let seed = 1; seed < 200; seed++) {
    const plan = shufflePlan(names, 'Marta', seeded(seed));
    assert.equal(plan.at(-1)!.name, 'Marta');
  }
});

test('the shuffle slows down: every pause is at least as long as the last', () => {
  const delays = shufflePlan(names, 'Luis', seeded(7)).map((f) => f.delay);
  for (let i = 1; i < delays.length; i++) assert.ok(delays[i] >= delays[i - 1], `step ${i}`);
  assert.ok(delays[0] <= 80);
  assert.ok(delays.at(-1)! >= 400);
});

test('no name shows twice in a row, and every shown name is a candidate', () => {
  for (let seed = 1; seed < 100; seed++) {
    const plan = shufflePlan(names, 'Ana', seeded(seed));
    plan.forEach((f, i) => {
      assert.ok(names.includes(f.name));
      if (i > 0) assert.notEqual(f.name, plan[i - 1].name);
    });
  }
});

test('the whole shuffle lasts about four seconds', () => {
  const total = shufflePlan(names, 'Ana', seeded(3)).reduce((n, f) => n + f.delay, 0);
  assert.ok(total >= 2500 && total <= 5000, String(total));
});

test('reduced motion is a single frame with the result and no wait', () => {
  assert.deepEqual(shufflePlan(names, 'Pablo', seeded(1), true), [{ name: 'Pablo', delay: 0 }]);
});

test('with only the result to show there is nothing to shuffle', () => {
  assert.deepEqual(shufflePlan(['Ana'], 'Ana', seeded(1)), [{ name: 'Ana', delay: 0 }]);
});

test('with just two people the shuffle still lands on the result', () => {
  for (let seed = 1; seed < 50; seed++) {
    const plan = shufflePlan(['Ana', 'Luis'], 'Luis', seeded(seed));
    assert.equal(plan.at(-1)!.name, 'Luis');
    assert.notEqual(plan.at(-2)!.name, 'Luis');
  }
});
