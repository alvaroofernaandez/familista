#!/usr/bin/env node
// Generates src/styles/tokens.css from brand/tokens/tokens.json (W3C DTCG).
// Zero dependencies, Node >= 24, ESM. Run: pnpm tokens
//
// Cascade design (all switches are data-attributes on <html>):
//   - Light + default accent (tinta) live on :root.
//   - Every rule that changes a theme/accent/contrast value is a plain attribute compound, so
//     specificity equals the number of attributes and source order breaks ties. Rules are emitted
//     light -> dark -> system (inside prefers-color-scheme), fewer attributes first, so a rule with
//     more attributes always wins and a dark rule always follows the light rules it must override.

import { readFileSync, writeFileSync, mkdirSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const TOKENS_PATH = resolve(ROOT, 'brand/tokens/tokens.json');
const OUT_PATH = resolve(ROOT, 'src/styles/tokens.css');

export function loadTokens(path = TOKENS_PATH) {
  return JSON.parse(readFileSync(path, 'utf8'));
}

/** Every token leaf (object with $value), with its path and inherited $type. */
export function flattenLeaves(tokens) {
  const out = [];
  const walk = (node, path, type) => {
    for (const [key, child] of Object.entries(node)) {
      if (key.startsWith('$')) continue;
      const t = child.$type ?? type;
      if (child !== null && typeof child === 'object' && '$value' in child) {
        out.push({ path: [...path, key], value: child.$value, type: child.$type ?? type });
      } else if (child !== null && typeof child === 'object') {
        walk(child, [...path, key], t);
      }
    }
  };
  walk(tokens, [], undefined);
  return out;
}

/** CSS custom property name for a token path. */
export function varName(path) {
  const [g, a, b, c] = path;
  switch (g) {
    case 'color': return a === 'white' ? '--white' : `--${a}-${b}`;
    case 'theme': return `--${b}`;
    case 'accent': return `--${c}`;
    case 'space': return `--space-${a}`;
    case 'radius': return `--radius-${a}`;
    case 'borderWidth': return `--border-width-${a}`;
    case 'shadow': return `--shadow-${a}`;
    case 'duration': return `--dur-${a}`;
    case 'easing': return `--ease-${a}`;
    case 'reduced': return `--dur-${a}`;
    case 'z': return `--z-${a}`;
    case 'breakpoint': return `--bp-${a}`;
    case 'focus': return `--focus-ring-${b}`;
    case 'font':
      return { family: `--font-${b}`, size: `--fs-${b}`, lineHeight: `--leading-${b}`, tracking: `--tracking-${b}`, weight: `--weight-${b}`, measure: `--measure-${b}` }[a];
    case 'textSize': return `--${b}-size`;
    case 'density':
    case 'headings':
    case 'readingFont': return `--${b}`;
    case 'component': return `--${a}-${b}`;
    default: throw new Error(`No CSS name rule for token group "${g}"`);
  }
}

const LITERAL_GROUPS = new Set(['color', 'theme', 'accent']);
const QUOTE = (n) => (/\s/.test(n) ? `"${n}"` : n);

function getPath(tokens, path) {
  return path.reduce((n, k) => n?.[k], tokens);
}

function cssValue(tokens, leaf) {
  const literal = LITERAL_GROUPS.has(leaf.path[0]);
  const ref = (s) => {
    const path = s.slice(1, -1).split('.');
    const target = getPath(tokens, path);
    if (!target || !('$value' in target)) throw new Error(`Unresolved reference ${s} in ${leaf.path.join('.')}`);
    return literal ? cssValue(tokens, { path, value: target.$value, type: target.$type }) : `var(${varName(path)})`;
  };
  const scalar = (v) => (typeof v === 'string' && /^\{[^}]+\}$/.test(v) ? ref(v) : String(v));
  const v = leaf.value;
  if (leaf.type === 'cubicBezier') return `cubic-bezier(${v.join(', ')})`;
  if (leaf.type === 'fontFamily') {
    return Array.isArray(v) ? v.map(QUOTE).join(', ') : scalar(v);
  }
  if (leaf.type === 'shadow') {
    if (typeof v === 'string') return scalar(v);
    return `${v.offsetX} ${v.offsetY} ${v.blur} ${v.spread} ${scalar(v.color)}`;
  }
  return scalar(v);
}

const decl = (tokens, leaf) => `  ${varName(leaf.path)}: ${cssValue(tokens, leaf)};`;
const rule = (selector, lines, indent = '') =>
  `${indent}${selector} {\n${lines.map((l) => indent + l).join('\n')}\n${indent}}`;

const FONT_FACES = [
  ['Gluten', 'Gluten.woff2', '100 900', 'normal'],
  ['Schibsted Grotesk', 'SchibstedGrotesk.woff2', '400 900', 'normal'],
  ['Schibsted Grotesk', 'SchibstedGrotesk-Italic.woff2', '400 900', 'italic'],
  ['Atkinson Hyperlegible Next', 'AtkinsonHyperlegibleNext.woff2', '200 800', 'normal'],
  ['Atkinson Hyperlegible Next', 'AtkinsonHyperlegibleNext-Italic.woff2', '200 800', 'italic'],
];

export function buildCss(tokens) {
  const leaves = flattenLeaves(tokens);
  const accents = Object.keys(tokens.accent);
  const defaultAccent = accents[0];
  const q = (pred) => leaves.filter((l) => pred(l.path));
  const D = (list) => list.map((l) => decl(tokens, l));

  const themeLeaves = (mode) => q((p) => p[0] === 'theme' && p[1] === mode);
  const accentLeaves = (a, mode) => q((p) => p[0] === 'accent' && p[1] === a && p[2] === mode);
  const textSizes = q((p) => p[0] === 'textSize');

  const out = [];
  out.push('/* GENERATED by scripts/build-tokens.mjs from brand/tokens/tokens.json. Do not edit by hand. */\n');

  // 1. Fonts
  for (const [family, file, weight, style] of FONT_FACES) {
    out.push(rule('@font-face', [
      `  font-family: "${family}";`,
      `  src: url("/fonts/${file}") format("woff2");`,
      `  font-weight: ${weight};`,
      `  font-style: ${style};`,
      '  font-display: swap;',
    ]));
  }

  // 2. :root = primitives + light theme + default accent + static scales + comfortable defaults
  const staticGroups = new Set(['space', 'radius', 'borderWidth', 'shadow', 'duration', 'easing', 'z', 'breakpoint', 'focus', 'font', 'component']);
  const rootLines = [
    '  color-scheme: light;',
    ...D(q((p) => p[0] === 'color')),
    ...D(themeLeaves('light')),
    ...D(accentLeaves(defaultAccent, 'light')),
    ...D(q((p) => staticGroups.has(p[0]))),
    ...D(textSizes.filter((l) => l.path[1] === 'm')),
    ...D(q((p) => p[0] === 'density' && p[1] === 'comfortable')),
    ...D(q((p) => p[0] === 'headings' && p[1] === 'fancy')),
    ...D(q((p) => p[0] === 'readingFont' && p[1] === 'standard')),
  ];
  out.push(rule(':root', rootLines));

  // 3. Light variants: accents, then high contrast (fewest attributes first)
  const attr = (n, v) => `[data-${n}="${v}"]`;
  for (const a of accents) out.push(rule(attr('accent', a), D(accentLeaves(a, 'light'))));
  out.push(rule(attr('contrast', 'more'), [...D(themeLeaves('light-hc')), ...D(accentLeaves(defaultAccent, 'light-hc'))]));
  for (const a of accents) out.push(rule(attr('accent', a) + attr('contrast', 'more'), D(accentLeaves(a, 'light-hc'))));

  // 4. Dark theme, explicit
  const darkBlock = (themeSel, indent = '') => {
    const blocks = [];
    blocks.push(rule(themeSel, ['  color-scheme: dark;', ...D(themeLeaves('dark')), ...D(accentLeaves(defaultAccent, 'dark'))], indent));
    for (const a of accents) blocks.push(rule(themeSel + attr('accent', a), D(accentLeaves(a, 'dark')), indent));
    blocks.push(rule(themeSel + attr('contrast', 'more'), [...D(themeLeaves('dark-hc')), ...D(accentLeaves(defaultAccent, 'dark-hc'))], indent));
    for (const a of accents) blocks.push(rule(themeSel + attr('accent', a) + attr('contrast', 'more'), D(accentLeaves(a, 'dark-hc')), indent));
    return blocks;
  };
  out.push(...darkBlock(attr('theme', 'dark')));

  // 5. System theme follows the OS
  out.push(`@media (prefers-color-scheme: dark) {\n${darkBlock(attr('theme', 'system'), '  ').join('\n')}\n}`);

  // 6. Personalisation axes
  for (const l of textSizes) out.push(rule(attr('text-size', l.path[1]), [decl(tokens, l)]));
  out.push(rule(attr('density', 'compact'), D(q((p) => p[0] === 'density' && p[1] === 'compact'))));
  out.push(rule(attr('font', 'easy'), D(q((p) => p[0] === 'readingFont' && p[1] === 'easy'))));
  out.push(rule(attr('headings', 'plain'), D(q((p) => p[0] === 'headings' && p[1] === 'plain'))));
  const reduced = D(q((p) => p[0] === 'reduced'));
  out.push(rule(attr('motion', 'reduce'), reduced));
  out.push(`@media (prefers-reduced-motion: reduce) {\n${rule(':root', reduced, '  ')}\n}`);

  // 7. Minimal base so any page that imports the tokens already reads as Familista
  out.push(rule('html', ['  font-size: var(--root-size);', '  -webkit-text-size-adjust: 100%;']));
  out.push(rule('body', [
    '  margin: 0;',
    '  background: var(--bg);',
    '  color: var(--ink);',
    '  font-family: var(--font-body);',
    '  font-size: var(--fs-body);',
    '  line-height: var(--leading-body);',
  ]));
  out.push(rule(':where(h1, h2, h3, h4)', [
    '  font-family: var(--font-heading);',
    '  font-weight: var(--heading-weight);',
    '  letter-spacing: var(--heading-tracking);',
    '  text-wrap: balance;',
  ]));
  out.push(rule(':focus-visible', [
    '  outline: var(--focus-ring-width) solid var(--accent-ring);',
    '  outline-offset: var(--focus-ring-offset);',
  ]));

  // 8. Tailwind v4 mapping
  const colourMap = [
    ...q((p) => p[0] === 'color').map((l) => varName(l.path)),
    ...q((p) => p[0] === 'theme' && p[1] === 'light').map((l) => varName(l.path)),
    ...q((p) => p[0] === 'accent' && p[1] === defaultAccent && p[2] === 'light').map((l) => varName(l.path)),
  ];
  const sizeRole = {
    xs: 'label', small: 'snug', body: 'body', lead: 'relaxed', h4: 'heading', h3: 'heading', h2: 'snug', h1: 'snug', display: 'tight',
  };
  out.push(rule('@theme static', [
    '  --spacing: 4px;',
    ...q((p) => p[0] === 'radius').map((l) => `  --radius-${l.path[1]}: ${cssValue(tokens, l)};`),
    ...q((p) => p[0] === 'shadow').map((l) => `  --shadow-${l.path[1]}: ${cssValue(tokens, l)};`),
    ...q((p) => p[0] === 'easing').map((l) => `  --ease-${l.path[1]}: ${cssValue(tokens, l)};`),
    ...q((p) => p[0] === 'breakpoint').map((l) => `  --breakpoint-${l.path[1]}: ${cssValue(tokens, l)};`),
  ]));
  out.push(rule('@theme inline', [
    '  --color-*: initial;',
    '  --color-transparent: transparent;',
    '  --color-current: currentColor;',
    ...colourMap.map((n) => `  --color-${n.slice(2)}: var(${n});`),
    '  --font-display: var(--font-heading);',
    '  --font-sans: var(--font-body);',
    ...Object.entries(sizeRole).flatMap(([k, lh]) => [
      `  --text-${k}: var(--fs-${k});`,
      `  --text-${k}--line-height: var(--leading-${lh === 'label' ? 'body' : lh});`,
    ]),
  ]));

  return out.join('\n\n') + '\n';
}

export function writeTokens() {
  const css = buildCss(loadTokens());
  mkdirSync(dirname(OUT_PATH), { recursive: true });
  writeFileSync(OUT_PATH, css);
  return { path: OUT_PATH, bytes: css.length };
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const { path, bytes } = writeTokens();
  console.log(`tokens: wrote ${path} (${bytes} bytes)`);
}
