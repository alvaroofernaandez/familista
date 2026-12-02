import { describe, expect, it } from 'vitest';
import { buildCss, flattenLeaves, loadTokens, varName } from '../scripts/build-tokens.mjs';

const tokens = loadTokens();
const css: string = buildCss(tokens);

describe('tokens.css selectors', () => {
  const selectors = [
    ':root',
    '[data-theme="dark"]',
    '[data-theme="system"]',
    '@media (prefers-color-scheme: dark)',
    '@media (prefers-reduced-motion: reduce)',
    '[data-density="compact"]',
    '[data-font="easy"]',
    '[data-headings="plain"]',
    '[data-motion="reduce"]',
    '[data-contrast="more"]',
    '@theme inline',
    '@theme static',
    ...['s', 'm', 'l', 'xl'].map((s) => `[data-text-size="${s}"]`),
    ...['tinta', 'lacre', 'acebo', 'ciruela'].map((a) => `[data-accent="${a}"]`),
  ];
  it.each(selectors)('emits %s', (sel) => {
    expect(css).toContain(sel);
  });

  it('combines dark theme with every accent', () => {
    for (const a of ['tinta', 'lacre', 'acebo', 'ciruela']) {
      expect(css).toContain(`[data-theme="dark"][data-accent="${a}"]`);
      expect(css).toContain(`[data-theme="system"][data-accent="${a}"]`);
    }
  });
});

describe('tokens.css fonts', () => {
  it('declares @font-face for the three families, swap, variable weight ranges', () => {
    for (const fam of ['Gluten', 'Schibsted Grotesk', 'Atkinson Hyperlegible Next']) {
      expect(css).toContain(`font-family: "${fam}"`);
    }
    expect((css.match(/@font-face/g) ?? []).length).toBe(5);
    expect((css.match(/font-display: swap/g) ?? []).length).toBe(5);
    expect(css).toContain('format("woff2")');
    expect(css).toContain('/fonts/Gluten.woff2');
    expect(css).toMatch(/font-weight: 400 900/);
    expect(css).toMatch(/font-weight: 200 800/);
  });
});

describe('every token is emitted', () => {
  const leaves: { path: string[] }[] = flattenLeaves(tokens);
  it('has a sensible number of tokens', () => {
    expect(leaves.length).toBeGreaterThan(300);
  });
  it('declares one CSS variable per token', () => {
    const missing = leaves.map((l) => varName(l.path)).filter((n) => !css.includes(`${n}:`));
    expect(missing).toEqual([]);
  });
  it.each([
    '--ink', '--bg', '--surface', '--accent', '--accent-fg', '--success-bg', '--danger-border',
    '--tinta-500', '--corona-400', '--lacre-500', '--arena-50', '--focus-ring-width',
    '--space-4', '--radius-md', '--shadow-md', '--dur-base', '--ease-out', '--z-dialog',
    '--font-display', '--font-body', '--fs-body', '--fs-display', '--button-height', '--input-height',
    '--card-radius', '--chip-radius', '--toast-radius', '--dialog-radius', '--root-size',
  ])('defines %s', (name) => {
    expect(css).toMatch(new RegExp(`${name}:`));
  });
});

describe('Tailwind v4 @theme mapping', () => {
  it.each([
    '--color-surface: var(--surface)',
    '--color-ink: var(--ink)',
    '--color-accent: var(--accent)',
    '--color-tinta-500: var(--tinta-500)',
    '--font-display: var(--font-heading)',
    '--font-sans: var(--font-body)',
    '--text-body: var(--fs-body)',
    '--radius-md: 12px',
    '--breakpoint-md:',
    '--spacing: 4px',
  ])('maps %s', (line) => {
    expect(css).toContain(line);
  });
});

describe('brand anchors and generated file', () => {
  it('keeps the four logo colours pinned in the scales', () => {
    expect(tokens.color.tinta['700'].$value).toBe('#2D4E9C');
    expect(tokens.color.corona['400'].$value).toBe('#F7C843');
    expect(tokens.color.lacre['500'].$value).toBe('#E94B3C');
    expect(tokens.color.arena['50'].$value).toBe('#FFFDF6');
  });
  it('src/styles/tokens.css is up to date with the generator', async () => {
    const { readFileSync } = await import('node:fs');
    const onDisk = readFileSync(new URL('../src/styles/tokens.css', import.meta.url), 'utf8');
    expect(onDisk).toBe(css);
  });
});
