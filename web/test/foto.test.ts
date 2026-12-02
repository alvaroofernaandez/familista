import assert from 'node:assert/strict';
import { test } from 'node:test';
import { addItems, fotoId, canSetCover, cropRect, encodeUnder, joinItems, maxDay, splitItems, MAX_BYTES } from '../src/lib/foto.ts';

test('cropRect fills the target aspect from the largest centred rectangle', () => {
  // 4000x3000 photo, 1600x600 cover (aspect 8/3): full width, height 1500.
  assert.deepEqual(cropRect(4000, 3000, 1600 / 600, 1, 0.5, 0.5), { sx: 0, sy: 750, sw: 4000, sh: 1500 });
  // Square avatar from a landscape photo: full height.
  assert.deepEqual(cropRect(4000, 3000, 1, 1, 0.5, 0.5), { sx: 500, sy: 0, sw: 3000, sh: 3000 });
  // Portrait photo, square: full width.
  assert.deepEqual(cropRect(1000, 2000, 1, 1, 0.5, 0.5), { sx: 0, sy: 500, sw: 1000, sh: 1000 });
});

test('cropRect zooms in and never leaves the image', () => {
  const z = cropRect(3000, 3000, 1, 2, 0.5, 0.5);
  assert.deepEqual(z, { sx: 750, sy: 750, sw: 1500, sh: 1500 });
  // A centre pushed past the edges is clamped.
  assert.deepEqual(cropRect(3000, 3000, 1, 2, 0, 0), { sx: 0, sy: 0, sw: 1500, sh: 1500 });
  assert.deepEqual(cropRect(3000, 3000, 1, 2, 1, 1), { sx: 1500, sy: 1500, sw: 1500, sh: 1500 });
  // Zoom below 1 behaves as 1.
  assert.deepEqual(cropRect(3000, 3000, 1, 0.2, 0.5, 0.5), { sx: 0, sy: 0, sw: 3000, sh: 3000 });
});

test('encodeUnder lowers the quality until the blob fits the server cap', async () => {
  const tried: number[] = [];
  const encode = async (q: number) => {
    tried.push(q);
    return { size: Math.round(q * 1_000_000) };
  };
  const out = await encodeUnder(encode, MAX_BYTES);
  assert.ok(out && out.size <= MAX_BYTES);
  assert.ok(tried.length > 1 && tried[0] > tried[tried.length - 1]);
});

test('encodeUnder gives up with null when nothing fits', async () => {
  assert.equal(await encodeUnder(async () => ({ size: MAX_BYTES + 1 }), MAX_BYTES), null);
  assert.equal(await encodeUnder(async () => null, MAX_BYTES), null);
});

test('only admins set the family cover', () => {
  assert.equal(canSetCover('admin'), true);
  assert.equal(canSetCover('miembro'), false);
  assert.equal(canSetCover(undefined), false);
});

test('splitItems turns lines and commas into a clean list', () => {
  assert.deepEqual(splitItems('libros, café\n\n  puzzles  ,'), ['libros', 'café', 'puzzles']);
  assert.deepEqual(splitItems(''), []);
  assert.deepEqual(joinItems(['a', 'b']), 'a\nb');
});

test('maxDay is the longest the month can be (leap day allowed without a year)', () => {
  assert.equal(maxDay(2), 29);
  assert.equal(maxDay(4), 30);
  assert.equal(maxDay(12), 31);
  assert.equal(maxDay(2, 2027), 28);
  assert.equal(maxDay(2, 2028), 29);
});

test('fotoId reads the photo id out of its versioned URL', () => {
  assert.equal(fotoId('/api/fotos/42?v=0123456789abcdef'), 42);
  assert.equal(fotoId('/api/fotos/7'), 7);
  assert.equal(fotoId(''), null);
  assert.equal(fotoId('/otra/cosa'), null);
});

test('addItems adds trimmed entries, skips repeats and stops at the cap', () => {
  assert.deepEqual(addItems(['Libros'], '  Café , libros,\nTé '), ['Libros', 'Café', 'Té']);
  assert.deepEqual(addItems([], '   '), []);
  const nine = Array.from({ length: 9 }, (_, i) => `x${i}`);
  assert.deepEqual(addItems(nine, 'a, b'), [...nine, 'a']);
});
