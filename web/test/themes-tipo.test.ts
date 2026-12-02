import assert from 'node:assert/strict';
import { test } from 'node:test';
import { occasionTheme, themeFor } from '../src/lib/themes.ts';

test('the occasion tipo picks the theme: cumple is a birthday whatever its name', () => {
  assert.equal(occasionTheme({ nombre: 'Lucía 2026', tipo: 'cumple' }), 'cumpleanos');
  assert.equal(occasionTheme({ nombre: 'Navidad 2026', tipo: 'grupo' }), null);
  assert.equal(occasionTheme({ nombre: 'Cena', tipo: 'grupo', perfilId: 7 }), null);
});

test('a name keyword still wins over the tipo, and no tipo falls back to the perfil', () => {
  assert.equal(occasionTheme({ nombre: 'Boda de Ana', tipo: 'grupo' }), 'boda');
  assert.equal(occasionTheme({ nombre: 'Lucía', perfilId: 7 }), 'cumpleanos');
});

test('a cumple occasion dresses the wallpaper while it is upcoming', () => {
  const jul = new Date('2026-07-01T12:00:00+02:00');
  assert.equal(themeFor(jul, { nombre: 'Lucía 2026', tipo: 'cumple', dias: 5, pasada: false }), 'cumpleanos');
  assert.equal(themeFor(jul, { nombre: 'Lucía 2026', tipo: 'cumple', dias: 5, pasada: true }), null);
});

test('an amigo occasion is dressed as amigo invisible whatever its name', () => {
  assert.equal(occasionTheme({ nombre: 'Navidad en casa', tipo: 'amigo' }), 'amigo-invisible');
});
