// The draw reveal: a name shuffle that slows down and lands on the result.
// Pure, so the timing and the landing are tested; scripts/reveal.ts plays it.

export type Frame = { name: string; delay: number };

const STEPS = 24;
const FIRST_MS = 60;
const LAST_MS = 420;

/**
 * Frames of the shuffle: each shows a name for `delay` ms, the pauses grow
 * quadratically from fast to slow, no name repeats back to back, and the last
 * frame is `target`. With `reduced` motion (or nobody else to shuffle) it is
 * just the result, shown at once.
 */
export function shufflePlan(names: string[], target: string, rnd: () => number, reduced = false): Frame[] {
  const others = names.filter((n) => n !== target);
  if (reduced || others.length === 0) return [{ name: target, delay: 0 }];
  const frames: Frame[] = [];
  let previous = '';
  for (let i = 0; i < STEPS; i++) {
    const delay = Math.round(FIRST_MS + (LAST_MS - FIRST_MS) * (i / (STEPS - 1)) ** 2);
    let name = target;
    if (i < STEPS - 1) {
      // The step before the landing must not be the target, or it would show twice in a row.
      const pool = names.filter((n) => n !== previous && (i < STEPS - 2 || n !== target));
      const from = pool.length ? pool : others; // two names only: a repeat beats landing on the target early
      name = from[Math.floor(rnd() * from.length)];
    }
    frames.push({ name, delay });
    previous = name;
  }
  return frames;
}
