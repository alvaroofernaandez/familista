import assert from 'node:assert/strict';
import { test } from 'node:test';
import { castVote, canClose, canDraw, daysUntil, describePoll, pollBadge, pollNote, pollRows, presenceText, reconnectDelay, routeEvent, whenText, type Votacion } from '../src/lib/amigo.ts';

const poll = (votos: number[], over: Partial<Votacion> = {}): Votacion => ({
  opciones: votos.map((n, i) => ({ id: i + 1, valor: String((i + 1) * 10), votos: n })),
  misVotos: {},
  cerrada: false,
  ganadora: null,
  ...over,
});

test('pollRows gives each option its share of the votes and marks the leader', () => {
  const rows = pollRows(poll([1, 3, 0]));
  assert.deepEqual(rows.map((r) => r.pct), [25, 75, 0]);
  assert.deepEqual(rows.map((r) => r.lider), [false, true, false]);
});

test('pollRows has no leader and no share while nobody voted, and no leader on a tie', () => {
  assert.deepEqual(pollRows(poll([0, 0])).map((r) => [r.pct, r.lider]), [[0, false], [0, false]]);
  assert.deepEqual(pollRows(poll([2, 2])).map((r) => r.lider), [false, false]);
});

test('pollRows marks the stored winner of a closed poll, whatever the live count says', () => {
  const rows = pollRows(poll([2, 2], { cerrada: true, ganadora: 1 }));
  assert.deepEqual(rows.map((r) => r.ganadora), [true, false]);
  assert.deepEqual(rows.map((r) => r.lider), [false, false]);
});

test('daysUntil counts calendar days and never goes by clock time', () => {
  assert.equal(daysUntil('2026-12-25', new Date(2026, 11, 2, 23, 59)), 23);
  assert.equal(daysUntil('2026-12-02', new Date(2026, 11, 2, 0, 1)), 0);
  assert.equal(daysUntil('2026-12-01', new Date(2026, 11, 2)), -1);
  assert.equal(daysUntil('2027-01-06', new Date(2026, 11, 2)), 35);
});

test('a draw needs three participants and no earlier draw', () => {
  assert.equal(canDraw(2, false), false);
  assert.equal(canDraw(3, false), true);
  assert.equal(canDraw(5, true), false);
});

test('routeEvent understands the three room events and ignores the rest', () => {
  assert.deepEqual(routeEvent('presencia', '{"conectados":[3,1]}'), { kind: 'presence', perfiles: [3, 1] });
  assert.deepEqual(routeEvent('cambio', '{"que":"votos"}'), { kind: 'refresh', que: 'votos' });
  assert.deepEqual(routeEvent('sorteo', '{"at":1780000000}'), { kind: 'draw', at: 1780000000 });
  assert.equal(routeEvent('otro', '{}'), null);
  assert.equal(routeEvent('cambio', 'no json'), null);
  assert.equal(routeEvent('presencia', '{"conectados":"x"}'), null);
});

test('a cambio without a reason still refreshes', () => {
  assert.deepEqual(routeEvent('cambio', '{}'), { kind: 'refresh', que: '' });
});

test('reconnectDelay backs off and stops growing', () => {
  assert.deepEqual([0, 1, 2, 3].map(reconnectDelay), [1000, 2000, 4000, 8000]);
  assert.equal(reconnectDelay(20), 30000);
});

test('presenceText names who is here', () => {
  assert.equal(presenceText([]), 'Todavía no hay nadie en la sala.');
  assert.equal(presenceText(['Ana']), 'Ana está en la sala.');
  assert.equal(presenceText(['Ana', 'Luis']), 'Ana y Luis están en la sala.');
  assert.equal(presenceText(['Ana', 'Luis', 'Marta']), 'Ana, Luis y Marta están en la sala.');
});

const euros = (v: string) => `${v} €`;

test('describePoll says who leads, a tie, no votes, or the closing result', () => {
  assert.equal(describePoll('Presupuesto', poll([1, 3]), euros), 'Presupuesto: 20 € va ganando con 3 votos.');
  assert.equal(describePoll('Presupuesto', poll([1, 1, 0]), euros), 'Presupuesto: hay empate.');
  assert.equal(describePoll('Presupuesto', poll([0, 0]), euros), 'Presupuesto: aún no hay votos.');
  assert.equal(describePoll('Presupuesto', poll([0, 1]), euros), 'Presupuesto: 20 € va ganando con 1 voto.');
  assert.equal(describePoll('Presupuesto', poll([2, 3], { cerrada: true, ganadora: 2 }), euros), 'Presupuesto cerrado: gana 20 €.');
});

test('whenText counts down to a chosen day and asks for the vote while there is none', () => {
  const day = (iso: string) => `el ${iso}`;
  const today = new Date(2026, 11, 2);
  assert.equal(whenText('', today, day), 'Todavía no hay día: se vota en la sala.');
  assert.equal(whenText('2026-12-02', today, day), 'Hoy es el intercambio.');
  assert.equal(whenText('2026-12-03', today, day), 'Mañana · el 2026-12-03.');
  assert.equal(whenText('2026-12-25', today, day), 'Faltan 23 días · el 2026-12-25.');
  assert.equal(whenText('2026-11-30', today, day), 'Fue el 2026-11-30.');
});

test('pollBadge never says "Abierta" once the draw froze the votes', () => {
  assert.equal(pollBadge(false, false), 'Abierta');
  assert.equal(pollBadge(true, false), 'Cerrada');
  assert.equal(pollBadge(true, true), 'Cerrada');
  assert.equal(pollBadge(false, true), 'Votos fijados');
});

test('pollNote explains a frozen poll and what is left to do', () => {
  assert.equal(pollNote(poll([1]), false, true, true), '');
  assert.equal(pollNote(poll([1]), false, false, false), 'Solo quienes participan en el sorteo pueden votar.');
  assert.equal(
    pollNote(poll([1]), true, true, true),
    'El sorteo ya está hecho: los votos quedan como están. Cierra la votación para decidirla.',
  );
  assert.equal(
    pollNote(poll([1]), true, false, true),
    'El sorteo ya está hecho: los votos quedan como están. La votación la cierra quien administra la familia.',
  );
  assert.equal(pollNote(poll([1], { cerrada: true, ganadora: 1 }), true, true, true), 'El sorteo ya está hecho: las votaciones quedan como están.');
});

test('pollNote never asks to close a frozen poll nobody voted in', () => {
  const nobody = 'El sorteo ya está hecho y nadie votó: esta votación se queda sin decidir.';
  assert.equal(pollNote(poll([]), true, true, true), nobody);
  assert.equal(pollNote(poll([0, 0]), true, false, true), nobody);
});

test('canClose follows the server: an admin closes an open poll only once someone voted', () => {
  assert.equal(canClose(poll([0, 1]), true), true);
  assert.equal(canClose(poll([]), true), false);
  assert.equal(canClose(poll([0, 0]), true), false);
  assert.equal(canClose(poll([2]), false), false);
  assert.equal(canClose(poll([2], { cerrada: true, ganadora: 1 }), true), false);
});

test('a vote counts at once and moves from the option it was on', () => {
  const v = { opciones: [{ id: 1, valor: '20', votos: 2 }, { id: 2, valor: '30', votos: 0 }], misVotos: { '7': 1 }, cerrada: false, ganadora: null };
  const after = castVote(v, 7, 2);
  assert.deepEqual(after.opciones.map((o) => o.votos), [1, 1]);
  assert.equal(after.misVotos['7'], 2);
  assert.deepEqual(v.opciones.map((o) => o.votos), [2, 0]); // what a refused vote goes back to
  assert.deepEqual(castVote(v, 8, 1).opciones.map((o) => o.votos), [3, 0]);
  assert.deepEqual(castVote(v, 7, 1), v);
});
