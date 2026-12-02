// Size lists of the profile form (P4). internal/familias/perfil.go validates the same lists.

const kids = Array.from({ length: 15 }, (_, i) => `${i + 2} años`);

function eu(from: number, to: number, half: boolean): string[] {
  const out: string[] = [];
  for (let n = from; n <= to; n++) {
    out.push(`EU ${n}`);
    if (half && n < to) out.push(`EU ${n}.5`);
  }
  return out;
}

export type SizeKind = 'ropa' | 'pantalon' | 'calzado';

export const SIZE_LISTS: Record<SizeKind, string[]> = {
  ropa: [...kids, 'XS', 'S', 'M', 'L', 'XL', 'XXL', 'XXXL'],
  pantalon: [...kids, ...eu(32, 56, false)],
  calzado: eu(16, 50, true),
};

export const NO_SIZE = 'Prefiero no decirlo';

/** Options of a size select: "no decirlo", the list, and the stored value last when it is old free text. */
export function sizeOptions(kind: SizeKind, stored: string): { value: string; label: string }[] {
  const out = [{ value: '', label: NO_SIZE }, ...SIZE_LISTS[kind].map((v) => ({ value: v, label: v }))];
  if (stored && !SIZE_LISTS[kind].includes(stored)) out.push({ value: stored, label: stored });
  return out;
}
