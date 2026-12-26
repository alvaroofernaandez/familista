// Build-time only. Stylesheets and blocking scripts live in static/ and keep their name between builds; linking
// them with a hash of their content makes a deploy visible at once and lets the server mark them immutable.
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

/** @param {string} path @returns {string} */
export const versioned = (path) =>
  `${path}?v=${createHash('sha256').update(readFileSync(join(process.cwd(), 'static', path))).digest('hex').slice(0, 10)}`;

/**
 * Links to the icon sprite (`/icons/sprite.svg#…`) with its hash: a CDN keeps the bare address for a week, and
 * new icons would be missing until then.
 * @param {string} code @returns {string}
 */
export const versionSprite = (code) =>
  code.includes('/icons/sprite.svg#') ? code.replaceAll('/icons/sprite.svg#', `${versioned('/icons/sprite.svg')}#`) : code;
