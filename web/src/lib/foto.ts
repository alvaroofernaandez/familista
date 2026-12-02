// Photo and profile helpers shared by the profile and family screens. The pure
// parts live here so they run under `node --test` (web/test); the canvas work is
// in scripts/crop.ts.

/** Server cap of one photo (internal/fotos.MaxBytes). */
export const MAX_BYTES = 400 << 10;
export const AVATAR = { width: 512, height: 512 } as const;
export const COVER = { width: 1600, height: 900 } as const;

export type Rect = { sx: number; sy: number; sw: number; sh: number };

/**
 * The source rectangle that fills a frame of the given aspect ratio: the largest
 * one that fits the image, shrunk by `zoom` (>= 1) and centred on (cx, cy), both
 * 0..1 across the image, then kept inside it.
 */
export function cropRect(srcW: number, srcH: number, aspect: number, zoom: number, cx: number, cy: number): Rect {
  let sw = Math.min(srcW, srcH * aspect);
  let sh = sw / aspect;
  const z = Math.max(1, zoom);
  sw /= z;
  sh /= z;
  const sx = Math.min(Math.max(cx * srcW - sw / 2, 0), srcW - sw);
  const sy = Math.min(Math.max(cy * srcH - sh / 2, 0), srcH - sh);
  return { sx: Math.round(sx), sy: Math.round(sy), sw: Math.round(sw), sh: Math.round(sh) };
}

const QUALITIES = [0.86, 0.74, 0.62, 0.5, 0.4, 0.3];

/** Encodes at falling quality until the result fits `max` bytes; null when none does. */
export async function encodeUnder<T extends { size: number }>(
  encode: (quality: number) => Promise<T | null>,
  max: number,
): Promise<T | null> {
  for (const q of QUALITIES) {
    const out = await encode(q);
    if (out && out.size <= max) return out;
  }
  return null;
}

/** Only family admins set or remove the cover (the API answers 403 to the rest). */
export function canSetCover(rol: string | undefined): boolean {
  return rol === 'admin';
}

/** "Me encanta" text box to list: one entry per line or comma. */
export function splitItems(text: string): string[] {
  return text
    .split(/[\n,]/)
    .map((s) => s.trim())
    .filter(Boolean);
}

export function joinItems(items: string[]): string {
  return items.join('\n');
}

/** Typed or pasted text added to a list: trimmed, no repeats (any case), at most `max` entries. */
export function addItems(items: string[], text: string, max = 10): string[] {
  const out = [...items];
  for (const item of splitItems(text)) {
    if (out.length >= max) break;
    if (!out.some((o) => o.toLowerCase() === item.toLowerCase())) out.push(item);
  }
  return out;
}

/** Longest day of a month; 29 for February when the year is unknown or leap. */
export function maxDay(month: number, year?: number): number {
  if (month === 2) {
    const leap = year === undefined || (year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0));
    return leap ? 29 : 28;
  }
  return [4, 6, 9, 11].includes(month) ? 30 : 31;
}

/** The id inside a photo URL (`/api/fotos/42?v=…`), or null when there is no photo. */
export function fotoId(url: string): number | null {
  const m = /^\/api\/fotos\/(\d+)(?:\?|$)/.exec(url);
  return m ? Number(m[1]) : null;
}

/**
 * Runs the decoders in order and returns the first result. Browsers differ in
 * what they decode (Safari rejects `imageOrientation: 'from-image'`), so each
 * failure just moves on; `unreadable` means none of them could open the file.
 */
export async function decodeFirst<T>(decoders: (() => Promise<T>)[]): Promise<T> {
  for (const decode of decoders) {
    try {
      return await decode();
    } catch {
      // try the next one
    }
  }
  throw new Error('unreadable');
}

/** WebP when the browser really produced one; Safari answers a WebP request with a PNG (or null), so JPEG then. */
export function outputType(first: { type: string } | null): 'image/webp' | 'image/jpeg' {
  return first?.type === 'image/webp' ? 'image/webp' : 'image/jpeg';
}
