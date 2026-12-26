// Which themed wallpaper to show: Christmas by date, and an occasion theme by the
// occasion's name, or its tipo (`cumple` is a birthday). Pure functions; pages only
// apply the result (see static/js/seasons.js for the pre-paint season check).
export type WpTheme = 'navidad' | 'cumpleanos' | 'boda' | 'bebe' | 'amigo-invisible';

export interface ThemedOccasion {
  nombre: string;
  /** `cumple` is a birthday of one person, `grupo` an occasion for everyone. */
  tipo?: 'grupo' | 'cumple' | 'amigo';
  /** Profile of a birthday; only used when `tipo` is not given. */
  perfilId?: number | null;
  /** Days until it happens (0 = today). */
  dias?: number;
  pasada?: boolean;
}

/** How far ahead an occasion still dresses the wallpaper. */
export const OCCASION_WINDOW_DAYS = 30;

/** Month (1-12) and day of the Europe/Madrid calendar day of `date`. */
function madridDay(date: Date): { month: number; day: number } {
  const parts = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid', month: 'numeric', day: 'numeric' }).formatToParts(date);
  const get = (type: string) => Number(parts.find((p) => p.type === type)?.value);
  return { month: get('month'), day: get('day') };
}

/** Christmas season: 1 December to 6 January, Europe/Madrid day. */
function isNavidad(date: Date): boolean {
  const { month, day } = madridDay(date);
  return month === 12 || (month === 1 && day <= 6);
}

function plain(s: string): string {
  return s.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase();
}

const keywords: [RegExp, WpTheme][] = [
  [/\bboda/, 'boda'],
  [/\b(bebe|nacimiento|bautizo)/, 'bebe'],
  [/\bamigo\s+(invisible|secreto)/, 'amigo-invisible'],
  [/\bcumple/, 'cumpleanos'],
];

/** Theme of an occasion from its name, or from its tipo (`cumple` is a birthday). */
export function occasionTheme(o: ThemedOccasion): WpTheme | null {
  const name = plain(o.nombre);
  for (const [re, theme] of keywords) if (re.test(name)) return theme;
  if (o.tipo === 'amigo') return 'amigo-invisible';
  const birthday = o.tipo ? o.tipo === 'cumple' : !!o.perfilId;
  return birthday ? 'cumpleanos' : null;
}

/**
 * Theme for a moment and, on the screen where one occasion is the subject, that
 * occasion. The occasion wins while it is upcoming within 30 days; otherwise
 * Christmas by date; otherwise none (the normal wallpaper of the screen).
 */
export function themeFor(date: Date, occasion?: ThemedOccasion): WpTheme | null {
  if (occasion && !occasion.pasada && (occasion.dias === undefined || (occasion.dias >= 0 && occasion.dias <= OCCASION_WINDOW_DAYS))) {
    const theme = occasionTheme(occasion);
    if (theme) return theme;
  }
  return isNavidad(date) ? 'navidad' : null;
}

const looks: Record<WpTheme, { hue: string; icon: string }> = {
  cumpleanos: { hue: 'ciruela', icon: 'tarta' },
  'amigo-invisible': { hue: 'acebo', icon: 'sorpresa' },
  boda: { hue: 'lacre', icon: 'corazon' },
  bebe: { hue: 'arena', icon: 'corazon' },
  navidad: { hue: 'lacre', icon: 'regalo' },
};

/** The colour (data-hue) and the sprite icon that stand for an occasion in every card. */
export function occasionLook(o: ThemedOccasion): { hue: string; icon: string } {
  const theme = occasionTheme(o);
  if (theme) return looks[theme];
  const name = plain(o.nombre);
  if (/\breyes\b/.test(name)) return { hue: 'corona', icon: 'corona' };
  if (/\bnavidad/.test(name)) return looks.navidad;
  return { hue: 'tinta', icon: 'ocasion' };
}
