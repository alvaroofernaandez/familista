// Which occasion a "Mi carta" link opens: the next upcoming one the perfil takes part in.
// Pure; pages fetch the occasions of every family and pass them in.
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

/** Link to the perfil's carta in the next occasion; the family list when there is none. */
export function cartaHref(occasions: CartaOccasion[], perfil: number): string {
  const next = cartaCandidates(occasions, perfil)[0];
  return next ? `/carta?ocasion=${next.id}&perfil=${perfil}` : '/inicio';
}
