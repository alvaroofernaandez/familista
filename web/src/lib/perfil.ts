// A person's profile as the API gives and takes it.
import type { Day } from './calendar.ts';
import { fotoId } from './foto.ts';

export type Profile = {
  perfilId: number;
  nombre: string;
  editable: boolean;
  foto: string;
  frase: string;
  cumple: Day | null;
  tallaRopa: string;
  tallaPantalon: string;
  tallaCalzado: string;
  meEncanta: string[];
  noRegalar: string[];
  color: string;
};

/** What one block of the page can change. The name and the photo have their own routes. */
export type ProfilePatch = Partial<Omit<Profile, 'perfilId' | 'nombre' | 'editable' | 'foto'>>;

/** The body of a save: the whole profile with one block changed, because the API replaces every field. */
export function profileBody(p: Profile, patch: ProfilePatch) {
  const { frase, cumple, tallaRopa, tallaPantalon, tallaCalzado, meEncanta, noRegalar, color } = { ...p, ...patch };
  return { fotoId: fotoId(p.foto), frase, cumple, tallaRopa, tallaPantalon, tallaCalzado, meEncanta, noRegalar, color };
}
