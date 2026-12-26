import { test } from 'node:test';
import assert from 'node:assert/strict';
import { versionSprite } from '../src/lib/assets.js';

// A CDN keeps the sprite for a week: under its old address a deploy with new icons shows empty buttons.
test('every link to the sprite carries the hash of its content', () => {
  const out = versionSprite('<use href="/icons/sprite.svg#i-mas"></use> `/icons/sprite.svg#i-${name}`');
  assert.match(out, /^<use href="\/icons\/sprite\.svg\?v=[0-9a-f]{10}#i-mas"><\/use> `\/icons\/sprite\.svg\?v=[0-9a-f]{10}#i-\$\{name\}`$/);
});
