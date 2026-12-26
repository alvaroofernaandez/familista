// Pure logic of the amigo invisible room: poll bars, the live events, reconnect
// timing and a few phrases. The page (scripts/amigo.ts) only draws the result.

export type Opcion = { id: number; valor: string; votos: number };
/** `misVotos` is keyed by perfilId as a string, like the API sends it. */
export type Votacion = { opciones: Opcion[]; misVotos: Record<string, number>; cerrada: boolean; ganadora: number | null };
export type Row = Opcion & {
  /** Share of all votes, 0-100 (0 while nobody voted). */
  pct: number;
  /** Most voted so far, alone: an open poll with a clear leader. */
  lider: boolean;
  /** The winner stored when the poll closed. */
  ganadora: boolean;
};

/** Bars of a poll: shares for the live count, the leader while open, the stored winner once closed. */
export function pollRows(v: Votacion): Row[] {
  const total = v.opciones.reduce((n, o) => n + o.votos, 0);
  const top = Math.max(0, ...v.opciones.map((o) => o.votos));
  const alone = top > 0 && v.opciones.filter((o) => o.votos === top).length === 1;
  return v.opciones.map((o) => ({
    ...o,
    pct: total ? Math.round((o.votos / total) * 100) : 0,
    lider: !v.cerrada && alone && o.votos === top,
    ganadora: v.cerrada && o.id === v.ganadora,
  }));
}

/** The poll as it will be once that perfil's vote arrives, to show it without waiting. */
export function castVote(v: Votacion, perfilId: number, opcionId: number): Votacion {
  const old = v.misVotos[String(perfilId)];
  const opciones = v.opciones.map((o) => ({ ...o, votos: o.votos + Number(o.id === opcionId) - Number(o.id === old) }));
  return { ...v, opciones, misVotos: { ...v.misVotos, [perfilId]: opcionId } };
}

/** Calendar days from `today` to a YYYY-MM-DD day (negative once it has passed). */
export function daysUntil(iso: string, today: Date): number {
  const [y, m, d] = iso.split('-').map(Number);
  const utc = (a: number, b: number, c: number) => Date.UTC(a, b, c) / 86_400_000;
  return Math.round(utc(y, m - 1, d) - utc(today.getFullYear(), today.getMonth(), today.getDate()));
}

/** The draw needs three participants (the server's minimum) and has not happened yet. */
export function canDraw(participants: number, drawn: boolean): boolean {
  return participants >= 3 && !drawn;
}

export type RoomEvent =
  | { kind: 'presence'; perfiles: number[] }
  | { kind: 'refresh'; que: string }
  | { kind: 'draw'; at: number };

/** What a live event means for the page; null for an unknown or malformed one. */
export function routeEvent(name: string, raw: string): RoomEvent | null {
  let data: unknown;
  try {
    data = JSON.parse(raw);
  } catch {
    return null;
  }
  if (typeof data !== 'object' || data === null) return null;
  const d = data as Record<string, unknown>;
  if (name === 'presencia' && Array.isArray(d.conectados) && d.conectados.every((n) => typeof n === 'number')) {
    return { kind: 'presence', perfiles: d.conectados as number[] };
  }
  if (name === 'cambio') return { kind: 'refresh', que: typeof d.que === 'string' ? d.que : '' };
  if (name === 'sorteo' && typeof d.at === 'number') return { kind: 'draw', at: d.at };
  return null;
}

/** Milliseconds to wait before reconnecting after `attempt` failures in a row (1 s, doubling, up to 30 s). */
export function reconnectDelay(attempt: number): number {
  return Math.min(30_000, 1000 * 2 ** attempt);
}

/** "Ana y Luis están en la sala." */
export function presenceText(names: string[]): string {
  if (names.length === 0) return 'Todavía no hay nadie en la sala.';
  if (names.length === 1) return `${names[0]} está en la sala.`;
  return `${names.slice(0, -1).join(', ')} y ${names[names.length - 1]} están en la sala.`;
}

/** One sentence about the state of a poll, for the screen-reader live region. */
export function describePoll(label: string, v: Votacion, format: (valor: string) => string): string {
  const rows = pollRows(v);
  const win = rows.find((r) => r.ganadora);
  if (v.cerrada && win) return `${label} cerrado: gana ${format(win.valor)}.`;
  const top = Math.max(0, ...rows.map((r) => r.votos));
  if (top === 0) return `${label}: aún no hay votos.`;
  const lead = rows.find((r) => r.lider);
  if (!lead) return `${label}: hay empate.`;
  return `${label}: ${format(lead.valor)} va ganando con ${lead.votos} ${lead.votos === 1 ? 'voto' : 'votos'}.`;
}

/** Badge of a poll: after the draw an unclosed poll takes no more votes, so it is not "Abierta". */
export function pollBadge(cerrada: boolean, sorteado: boolean): string {
  if (cerrada) return 'Cerrada';
  return sorteado ? 'Votos fijados' : 'Abierta';
}

const hasVotes = (v: Votacion) => v.opciones.some((o) => o.votos > 0);

/** The server refuses to close a poll nobody voted in (409 no_votes). */
export function canClose(v: Votacion, esAdmin: boolean): boolean {
  return esAdmin && !v.cerrada && hasVotes(v);
}

/** The note under a poll; empty when there is nothing to say. */
export function pollNote(v: Votacion, sorteado: boolean, esAdmin: boolean, puedeVotar: boolean): string {
  if (!sorteado) return puedeVotar ? '' : 'Solo quienes participan en el sorteo pueden votar.';
  if (v.cerrada) return 'El sorteo ya está hecho: las votaciones quedan como están.';
  if (!hasVotes(v)) return 'El sorteo ya está hecho y nadie votó: esta votación se queda sin decidir.';
  const base = 'El sorteo ya está hecho: los votos quedan como están.';
  return esAdmin ? `${base} Cierra la votación para decidirla.` : `${base} La votación la cierra quien administra la familia.`;
}

/** The countdown line of the occasion; `format` writes a YYYY-MM-DD day as text. */
export function whenText(fecha: string, today: Date, format: (iso: string) => string): string {
  if (!fecha) return 'Todavía no hay día: se vota en la sala.';
  const days = daysUntil(fecha, today);
  if (days < 0) return `Fue ${format(fecha)}.`;
  if (days === 0) return 'Hoy es el intercambio.';
  if (days === 1) return `Mañana · ${format(fecha)}.`;
  return `Faltan ${days} días · ${format(fecha)}.`;
}
