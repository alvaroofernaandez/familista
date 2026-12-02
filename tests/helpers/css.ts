// Minimal CSS cascade simulator for the generated tokens.css.
// Supports: `:root`, `[attr="value"]` compounds, comma lists, and one level of
// `@media (prefers-color-scheme: dark)`. Enough to resolve custom properties for a
// given set of <html> data-attributes, honouring specificity and source order.

export type Rule = { selector: string; specificity: number; order: number; decls: Record<string, string>; dark: boolean };

function parseDecls(body: string): Record<string, string> {
  const out: Record<string, string> = {};
  for (const m of body.matchAll(/(--[\w-]+)\s*:\s*([^;]+);/g)) out[m[1]] = m[2].trim();
  return out;
}

export function parseRules(css: string): Rule[] {
  const src = css.replace(/\/\*[\s\S]*?\*\//g, '');
  const rules: Rule[] = [];
  let order = 0;
  const walk = (text: string, dark: boolean) => {
    let i = 0;
    while (i < text.length) {
      const open = text.indexOf('{', i);
      if (open < 0) break;
      const head = text.slice(i, open).trim();
      let depth = 1;
      let j = open + 1;
      while (j < text.length && depth) {
        if (text[j] === '{') depth++;
        else if (text[j] === '}') depth--;
        j++;
      }
      const body = text.slice(open + 1, j - 1);
      if (head.startsWith('@media')) {
        walk(body, /prefers-color-scheme:\s*dark/.test(head));
      } else if (!head.startsWith('@')) {
        for (const sel of head.split(',').map((s) => s.trim())) {
          const attrs = (sel.match(/\[[^\]]+\]/g) ?? []).length + (sel.includes(':root') ? 1 : 0);
          rules.push({ selector: sel, specificity: attrs, order: order++, decls: parseDecls(body), dark });
        }
      }
      i = j;
    }
  };
  walk(src, false);
  return rules;
}

export type State = { attrs: Record<string, string>; osDark: boolean };

function matches(rule: Rule, state: State): boolean {
  if (rule.dark && !state.osDark) return false;
  const sel = rule.selector;
  if (!sel.startsWith(':root') && !sel.startsWith('[')) return false;
  for (const m of sel.matchAll(/\[([\w-]+)(?:="([^"]*)")?\]/g)) {
    const [, name, value] = m;
    if (!(name in state.attrs)) return false;
    if (value !== undefined && state.attrs[name] !== value) return false;
  }
  return true;
}

export function resolveVars(rules: Rule[], state: State): Record<string, string> {
  const hit = rules
    .filter((r) => matches(r, state))
    .sort((a, b) => a.specificity - b.specificity || a.order - b.order);
  const out: Record<string, string> = {};
  for (const r of hit) Object.assign(out, r.decls);
  return out;
}
