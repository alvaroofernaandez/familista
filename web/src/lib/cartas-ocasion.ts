// The occasions where a perfil has a carta. Pure; pages fetch the occasions and pass them in.
export interface CartaOccasion {
  id: number;
  familiaId: number;
  tipo: 'grupo' | 'cumple';
  perfilId?: number | null;
  dias: number;
  pasada?: boolean;
}

/** Upcoming occasions where `perfil` has a carta (a group one, or its own birthday), nearest first. */
export function cartaCandidates<T extends CartaOccasion>(occasions: T[], perfil: number): T[] {
  return occasions
    .filter((o) => !o.pasada && (o.tipo === 'grupo' || o.perfilId === perfil))
    .sort((a, b) => a.dias - b.dias);
}
