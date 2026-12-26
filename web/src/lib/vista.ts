import { eurosField } from './euros.ts';

/** What the server read of a shop link (POST /api/enlaces/vista). `imagen` is a data: address or "". */
export interface Vista {
  titulo: string;
  sitio: string;
  precioCents: number | null;
  imagen: string;
}

export interface Fields {
  titulo: string;
  precio: string;
}

/** A wish holds 120 characters of name, counted like the server does. */
const MAX_TITLE = 120;

/**
 * The name and price of the form once a link has been read. A field changes only while it is empty
 * or still says what the last link filled in: what the person wrote is theirs.
 */
export function fillFrom(vista: Vista, now: Fields, filled: Fields): Fields {
  const pick = (written: string, last: string, read: string) => (written.trim() === '' || written === last ? read : written);
  return {
    titulo: pick(now.titulo, filled.titulo, [...vista.titulo].slice(0, MAX_TITLE).join('')),
    precio: pick(now.precio, filled.precio, vista.precioCents === null ? '' : eurosField(vista.precioCents)),
  };
}
