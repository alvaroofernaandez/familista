// The cartas of an occasion or of a person: what the API answers, and how what is left to give is told. Pure.
export interface CartaOccasion {
  id: number;
  familiaId: number;
  tipo: 'grupo' | 'cumple';
  perfilId?: number | null;
}

/** One of the next cartas of a person (GET /api/perfiles/{id}/cartas). */
export interface NextCarta extends CartaOccasion {
  nombre: string;
  proxima: string;
  dias: number;
  familia: string;
  deseos: number;
}

/** What is left in somebody else's carta. Never known for one the viewer writes. */
export interface Left {
  libres: number;
  porTi: number;
}

export function leftText({ libres, porTi }: Left): string {
  if (!libres) return porTi ? `Le regalas ${porTi} · todo reservado` : 'Todo reservado';
  const quedan = `${libres === 1 ? 'ueda' : 'uedan'}\u00a0${libres}`;
  return porTi ? `Le regalas ${porTi} · q${quedan}` : `Q${quedan} por regalar`;
}
