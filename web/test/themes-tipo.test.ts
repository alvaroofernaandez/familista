import assert from 'node:assert/strict';
import { test } from 'node:test';
import { occasionLook, occasionTheme, themeFor } from '../src/lib/themes.ts';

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

test('every kind of occasion has its own colour and drawing', () => {
  const look = (nombre: string, tipo: 'grupo' | 'cumple' | 'amigo' = 'grupo') => occasionLook({ nombre, tipo });
  assert.deepEqual(look('Lucía 2026', 'cumple'), { hue: 'ciruela', icon: 'tarta' });
  assert.deepEqual(look('Sorteo', 'amigo'), { hue: 'acebo', icon: 'sorpresa' });
  assert.deepEqual(look('Reyes Magos 2027'), { hue: 'corona', icon: 'corona' });
  assert.deepEqual(look('NAVIDAD 2026'), { hue: 'lacre', icon: 'regalo' });
  assert.deepEqual(look('Boda de Ana'), { hue: 'lacre', icon: 'corazon' });
  assert.deepEqual(look('Cena de verano'), { hue: 'tinta', icon: 'ocasion' });
});
