// Wallpaper per screen: the position from brand/wallpapers/README.md and the
// safe-zone offset (--top) the reference frames use (brand/components/index.src.html).
export type Wallpaper = 'acceso' | 'inicio' | 'carta' | 'invitacion' | 'ajustes' | 'vacio'
  | 'familia'
  | 'perfil'
  | 'sugerencias'
  | 'ocasiones';

const table: Record<Wallpaper, { pos: string; top: string }> = {
  acceso: { pos: 'center center', top: '22%' },
  inicio: { pos: 'center top', top: '19%' },
  carta: { pos: 'left top', top: '15%' },
  invitacion: { pos: 'center bottom', top: '20%' },
  ajustes: { pos: 'right bottom', top: 'var(--space-4)' },
  vacio: { pos: 'center bottom', top: '22%' },
  familia: { pos: 'center bottom', top: '14%' },
  perfil: { pos: 'center top', top: '16%' },
  sugerencias: { pos: 'center top', top: '15%' },
  ocasiones: { pos: 'center top', top: '15%' },
};

/** Inline style for an element with class "wallpaper". */
export function wallpaperStyle(name: Wallpaper, top?: string): string {
  const w = table[name];
  return `--wallpaper:var(--wp-${name});--wallpaper-pos:${w.pos};--top:${top ?? w.top}`;
}
