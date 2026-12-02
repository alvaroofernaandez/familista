import assert from 'node:assert/strict';
import { test } from 'node:test';
import { readFileSync } from 'node:fs';
import { runInNewContext } from 'node:vm';
import { occasionTheme, themeFor } from '../src/lib/themes.ts';

const at = (iso: string) => new Date(iso);

test('navidad runs from 1 December to 6 January, by the Europe/Madrid day', () => {
  assert.equal(themeFor(at('2026-12-01T12:00:00+01:00')), 'navidad');
  assert.equal(themeFor(at('2026-12-25T12:00:00+01:00')), 'navidad');
  assert.equal(themeFor(at('2027-01-06T23:59:00+01:00')), 'navidad');
  assert.equal(themeFor(at('2026-11-30T23:59:00+01:00')), null);
  assert.equal(themeFor(at('2027-01-07T00:00:00+01:00')), null);
  assert.equal(themeFor(at('2026-07-15T12:00:00+02:00')), null);
});

test('the day is the Madrid one, not the UTC one', () => {
  // 23:30 UTC on 30 Nov is already 1 December in Madrid (UTC+1).
  assert.equal(themeFor(at('2026-11-30T23:30:00Z')), 'navidad');
  // 23:30 UTC on 6 Jan is already 7 January in Madrid.
  assert.equal(themeFor(at('2027-01-06T23:30:00Z')), null);
});

test('occasion names pick a theme, ignoring accents and case', () => {
  const t = (nombre: string, perfilId: number | null = null) => occasionTheme({ nombre, perfilId });
  assert.equal(t('Cumple de Lucía'), 'cumpleanos');
  assert.equal(t('CUMPLEAÑOS del abuelo'), 'cumpleanos');
  assert.equal(t('Boda de Marta y Pablo'), 'boda');
  assert.equal(t('Llega el bebé'), 'bebe');
  assert.equal(t('NACIMIENTO de Hugo'), 'bebe');
  assert.equal(t('Bautizo'), 'bebe');
  assert.equal(t('Amigo Invisible'), 'amigo-invisible');
  assert.equal(t('amigo   invisible 2026'), 'amigo-invisible');
  assert.equal(t('Navidad'), null);
  assert.equal(t('Cena de empresa'), null);
});

test('a birthday linked to a profile is a birthday whatever its name', () => {
  assert.equal(occasionTheme({ nombre: 'Lucía', perfilId: 7 }), 'cumpleanos');
  assert.equal(occasionTheme({ nombre: 'Lucía', perfilId: 0 }), null);
  assert.equal(occasionTheme({ nombre: 'Boda', perfilId: 7 }), 'boda');
});

test('an occasion theme wins over the season, only within 30 days and not once past', () => {
  const dec = at('2026-12-10T12:00:00+01:00');
  assert.equal(themeFor(dec, { nombre: 'Boda de Ana', dias: 12, pasada: false }), 'boda');
  assert.equal(themeFor(dec, { nombre: 'Boda de Ana', dias: 31, pasada: false }), 'navidad');
  assert.equal(themeFor(dec, { nombre: 'Boda de Ana', dias: 0, pasada: false }), 'boda');
  assert.equal(themeFor(dec, { nombre: 'Boda de Ana', dias: 3, pasada: true }), 'navidad');
  assert.equal(themeFor(at('2026-07-01T12:00:00+02:00'), { nombre: 'Cena', dias: 3, pasada: false }), null);
  assert.equal(themeFor(at('2026-07-01T12:00:00+02:00'), { nombre: 'Bautizo', dias: 3, pasada: false }), 'bebe');
});

// static/js/seasons.js repeats only the date rule, because it must run before the
// first paint without a bundler: keep it identical to themeFor(date).
test('the pre-paint script agrees with themeFor on the season', () => {
  const src = readFileSync(new URL('../static/js/seasons.js', import.meta.url), 'utf8');
  for (const iso of ['2026-11-30T22:59:00Z', '2026-11-30T23:00:00Z', '2026-12-24T10:00:00Z', '2027-01-06T22:59:00Z', '2027-01-06T23:00:00Z', '2026-06-01T10:00:00Z']) {
    const attrs: Record<string, string> = {};
    const RealDate = Date;
    class FakeDate extends RealDate {
      constructor(...a: unknown[]) {
        // @ts-expect-error spread into Date
        super(...(a.length ? a : [iso]));
      }
    }
    runInNewContext(src, {
      Date: FakeDate,
      Intl,
      location: { hostname: 'familista.example', search: '' },
      document: { documentElement: { setAttribute: (k: string, v: string) => (attrs[k] = v) } },
    });
    assert.equal(attrs['data-wp-theme'] ?? null, themeFor(new RealDate(iso)), iso);
  }
});
