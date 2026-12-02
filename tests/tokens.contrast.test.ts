import { describe, expect, it } from 'vitest';
import { buildCss, loadTokens } from '../scripts/build-tokens.mjs';
import { parseRules, resolveVars } from './helpers/css';
import { contrast } from './helpers/wcag';

type Kind = 'text' | 'large' | 'ui';
const tokens = loadTokens();
const css = buildCss(tokens);
const rules = parseRules(css);
const pairs: [string, string, Kind][] = tokens?.$extensions?.familista?.pairs ?? [];

// WCAG 2.2 AA everywhere; in high contrast the bar rises (text AAA, others 4.5).
const THRESHOLD = {
  normal: { text: 4.5, large: 3, ui: 3 },
  more: { text: 7, large: 4.5, ui: 4.5 },
} as const;

const ACCENTS = ['tinta', 'lacre', 'acebo', 'ciruela'];
const THEMES = [
  { name: 'light', theme: 'light', osDark: false },
  { name: 'dark', theme: 'dark', osDark: false },
  { name: 'system (OS light)', theme: 'system', osDark: false },
  { name: 'system (OS dark)', theme: 'system', osDark: true },
] as const;
const CONTRASTS = ['normal', 'more'] as const;

describe('declared pairs', () => {
  it('exist and cover every text/background role', () => {
    expect(pairs.length).toBeGreaterThanOrEqual(40);
    const kinds = new Set(pairs.map((p) => p[2]));
    expect([...kinds].sort()).toEqual(['large', 'text', 'ui']);
  });
});

describe('WCAG contrast for every theme x accent x contrast', () => {
  for (const t of THEMES) {
    for (const accent of ACCENTS) {
      for (const c of CONTRASTS) {
        it(`${t.name} / ${accent} / ${c}`, () => {
          const attrs: Record<string, string> = { 'data-theme': t.theme, 'data-accent': accent };
          if (c === 'more') attrs['data-contrast'] = 'more';
          const vars = resolveVars(rules, { attrs, osDark: t.osDark });
          const failures: string[] = [];
          for (const [fg, bg, kind] of pairs) {
            const a = vars[`--${fg}`];
            const b = vars[`--${bg}`];
            if (!a || !b) {
              failures.push(`${fg} on ${bg}: unresolved (${a}, ${b})`);
              continue;
            }
            const ratio = contrast(a, b);
            const min = THRESHOLD[c][kind];
            if (ratio < min) failures.push(`${fg} ${a} on ${bg} ${b} [${kind}] ${ratio.toFixed(2)} < ${min}`);
          }
          expect(failures).toEqual([]);
        });
      }
    }
  }

  it('default (no data attributes) resolves to light + tinta and passes AA', () => {
    const vars = resolveVars(rules, { attrs: {}, osDark: false });
    expect(vars['--bg']).toBe('#FFFDF6');
    expect(pairs.length).toBeGreaterThan(0);
    for (const [fg, bg, kind] of pairs) {
      expect(contrast(vars[`--${fg}`], vars[`--${bg}`]), `${fg} on ${bg}`).toBeGreaterThanOrEqual(THRESHOLD.normal[kind]);
    }
  });

  it('an OS dark preference does not override an explicit light theme', () => {
    const vars = resolveVars(rules, { attrs: { 'data-theme': 'light' }, osDark: true });
    expect(vars['--bg']).toBe('#FFFDF6');
  });
});
