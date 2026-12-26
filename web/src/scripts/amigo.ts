// The amigo invisible room: who is here, the budget and date polls with live
// bars, the participants and the draw. State comes from GET .../amigo and is
// refetched whenever the live stream (EventSource) says something changed.
// Every piece of user content goes in through textContent, never innerHTML.
import { api, busy, type Result } from './api';
import { pickBirthday } from './birthday';
import { avatar, badge, confirmAction, el, icon, longDate, message } from './familias';
import { showToast } from './toast';
import { serial } from '../lib/carta-lista';
import { flip, reducedMotion } from './flip';
import { PRUEBA_LABEL } from '../lib/pruebas';
import { recall } from '../lib/recuerdo';
import { shortNames } from '../lib/familia';
import { leaf } from '../lib/cuenta';
import { agreed, canClose, castVote, canDraw, describePoll, pollBadge, pollNote, pollRows, presenceText, reconnectDelay, routeEvent, type Votacion } from '../lib/amigo';

export type Persona = { perfilId: number; nombre: string; foto: string; color: string; prueba?: boolean };
export type Resultado = { perfilId: number; nombre: string; para: Persona };
export type Estado = {
  ocasion: { id: number; familiaId: number; nombre: string; fecha: string };
  esAdmin: boolean;
  miembros: Persona[];
  participantes: number[];
  misPerfiles: number[];
  votaciones: { presupuesto: Votacion; fecha: Votacion };
  sorteado: boolean;
  sorteadoAt: number | null;
  resultados: Resultado[];
};
type Tipo = 'presupuesto' | 'fecha';

export interface RoomHooks {
  ocasion: number;
  /** Called with every fresh state (the page updates its header). */
  onState: (st: Estado) => void;
  /** The occasion does not exist (or is not an amigo invisible for this person). */
  onGone: () => void;
  onError: (text: string) => void;
  /** A draw to play, in every connected browser (wired by the reveal, see scripts/reveal.ts). */
  onDraw?: (st: Estado, at: number) => void;
  /** The first state, asked for while this code was still on its way. */
  first?: Promise<Result<Estado>>;
}

const POLLS: { tipo: Tipo; title: string; label: string; hint: string; icon: string; format: (valor: string) => string; short: (valor: string) => string }[] = [
  { tipo: 'presupuesto', title: 'Presupuesto máximo', label: 'Presupuesto', hint: 'Cuánto se puede gastar como máximo en el regalo.', icon: 'regalo', format: (v) => `${v} €`, short: (v) => `${v} €` },
  { tipo: 'fecha', title: 'Día del intercambio', label: 'Día del intercambio', hint: 'El día que se entregan los regalos.', icon: 'ocasion', format: (v) => longDate(v), short: (v) => `${leaf(v).dia} ${leaf(v).mes}` },
];

const $ = <T extends HTMLElement = HTMLElement>(sel: string) => document.querySelector<T>(sel)!;

export function startRoom(hooks: RoomHooks): void {
  const base = `/api/ocasiones/${hooks.ocasion}`;
  let st: Estado | null = null;
  /** Who has the room open; null while the stream is not there to say it. */
  let connected: Set<number> | null = null;
  // Votes and participants show at once and travel in order. A state asked for before the last of them
  // arrived is already old: it would take the change back for a moment.
  const send = serial();
  let pending = 0;
  let changes = 0;
  async function change(shown: Estado, job: () => ReturnType<typeof api>) {
    st = shown;
    pending++;
    changes++;
    renderKeepingFocus();
    const r = await send(job);
    pending--;
    if (!r.ok) fail(r.code);
    await refresh(false);
  }
  let playedAt = 0;
  const me = recall<{ id: number }>('yo')?.id;
  /** Which of the viewer's own perfiles is voting, per poll (only matters with more than one). */
  const voter: Record<Tipo, number> = { presupuesto: 0, fecha: 0 };

  const live = $('#room-live');
  const announce = (text: string) => {
    // Clearing first makes a repeated sentence be read again.
    live.textContent = '';
    requestAnimationFrame(() => (live.textContent = text));
  };
  const fail = (code: string) => {
    if (code === 'offline') return hooks.onError(message(code));
    showToast(message(code), { kind: 'error' });
  };
  const name = (id: number) => st?.miembros.find((m) => m.perfilId === id)?.nombre ?? '';

  // ---- people and presence ----

  function renderPresence() {
    if (!st) return;
    const here = connected;
    const present = here && st.miembros.filter((m) => here.has(m.perfilId)).map((m) => m.nombre);
    // The rows of whoever manages the draw already say who is here, one by one.
    $('#room-presence').textContent = !present ? 'Conectando con la sala…' : st.esAdmin && !st.sorteado ? `Participan ${st.participantes.length} · ${present.length} en la sala` : presenceText(present);
  }

  type Person = { li: HTMLElement; sub: HTMLElement; here: HTMLElement; input: HTMLInputElement };
  // Rows stay in place from one state to the next, so switches slide and bars grow instead of being drawn again.
  const people = new Map<number, Person>();

  function person(m: Persona): Person {
    const li = el('li', 'row-item');
    li.dataset.key = String(m.perfilId);
    const body = el('span', 'row-item__body');
    const sub = el('span', 'row-item__sub');
    const line = el('span', 'row-item__line');
    const here = badge('Aquí', 'exito', 'success');
    line.append(el('span', 'row-item__title', m.nombre), here);
    if (m.prueba) line.append(badge(PRUEBA_LABEL, undefined, 'warning'));
    body.append(line, sub);
    const toggle = el('label', 'switch');
    const input = el('input');
    input.type = 'checkbox';
    input.setAttribute('role', 'switch');
    input.dataset.focus = `part-${m.perfilId}`;
    input.setAttribute('aria-label', `${m.nombre} participa en el sorteo`);
    input.addEventListener('change', () => setParticipant(m.perfilId, input.checked));
    toggle.append(input);
    li.append(avatar(m.nombre, m.perfilId, false, '', m), body, toggle);
    return { li, sub, here, input };
  }

  type Face = { li: HTMLElement; name: HTMLElement; here: HTMLElement };
  const faces = new Map<number, Face>();

  /** Who takes part, for whoever cannot change it: a face that opens the profile, where the sizes and tastes are. */
  function face(m: Persona): Face {
    const li = el('li');
    li.dataset.key = String(m.perfilId);
    const link = el('a', 'face');
    link.href = `/perfil?perfil=${m.perfilId}&id=${st!.ocasion.familiaId}`;
    link.dataset.focus = `face-${m.perfilId}`;
    link.dataset.title = m.perfilId === me ? 'Mi perfil' : `Perfil de ${m.nombre}`;
    link.title = m.nombre;
    const name = el('span', 'face__name');
    const here = el('span', 'face__sub');
    link.append(avatar(m.nombre, m.perfilId, false, 'lg', m), name, here);
    li.append(link);
    return { li, name, here };
  }

  function renderPeople() {
    if (!st) return;
    const s = st;
    const editable = s.esAdmin && !s.sorteado;
    $('#room-people').hidden = !editable;
    $('#room-faces').hidden = editable;
    if (editable) renderRows(s);
    else renderFaces(s);
    renderPresence();
  }

  function renderFaces(s: Estado) {
    const who = s.miembros.filter((m) => s.participantes.includes(m.perfilId)).sort((a, b) => Number(b.perfilId === me) - Number(a.perfilId === me));
    const names = shortNames(who.map((m) => m.nombre));
    place(
      $('#room-faces'),
      who.map((m, i) => {
        const f = faces.get(m.perfilId) ?? face(m);
        faces.set(m.perfilId, f);
        f.name.textContent = m.perfilId === me ? 'Tú' : names[i];
        f.here.textContent = connected?.has(m.perfilId) ? 'Aquí' : '';
        return f.li;
      }),
    );
  }

  function renderRows(s: Estado) {
    const rows = s.miembros.map((m) => {
      const row = people.get(m.perfilId) ?? person(m);
      people.set(m.perfilId, row);
      const takes = s.participantes.includes(m.perfilId);
      row.sub.textContent = takes ? '' : 'No participa';
      row.here.hidden = !connected?.has(m.perfilId);
      row.input.checked = takes;
      return row.li;
    });
    place($('#room-people'), rows);
  }

  /** Puts the rows in the list only when they are not the ones already there: moving a node drops its focus. */
  function place(list: HTMLElement, rows: HTMLElement[]) {
    if (rows.length === list.children.length && rows.every((r, i) => list.children[i] === r)) return;
    if (list.children.length === 0) return list.replaceChildren(...rows);
    flip(list, () => list.replaceChildren(...rows));
  }

  function setParticipant(id: number, on: boolean) {
    const others = st!.participantes.filter((p) => p !== id);
    return change({ ...st!, participantes: on ? [...others, id] : others }, () => api(on ? 'PUT' : 'DELETE', `${base}/amigo/participantes/${id}`));
  }

  // ---- polls ----

  type Card = { options: HTMLElement; head: HTMLElement; voters: HTMLElement; add: HTMLElement; close: HTMLButtonElement; note: HTMLElement };
  const cards = {} as Record<Tipo, Card>;

  function buildCard(p: (typeof POLLS)[number]): Card {
    const section = $(`#room-${p.tipo}`);
    const head = el('div', 'row row--between row--wrap');
    const title = el('h2', 'card__title', p.title);
    title.id = `room-${p.tipo}-title`;
    head.append(title);
    const voters = el('div');
    const options = el('ul', p.tipo === 'presupuesto' ? 'list list--grid' : 'list');
    const note = el('p', 'text-small text-muted');
    const add = el('div');
    const close = el('button', 'btn btn--secondary');
    close.type = 'button';
    close.append(icon('exito'), ' Cerrar votación');
    close.addEventListener('click', () => closePoll(p, close));
    if (p.tipo === 'presupuesto') add.append(budgetForm(p));
    else add.append(dateButton(p));
    section.replaceChildren(head, el('p', 'text-small text-muted', p.hint), voters, options, note, add, close);
    return { options, head, voters, add, close, note };
  }

  function budgetForm(p: (typeof POLLS)[number]): HTMLElement {
    const form = el('form', 'field');
    form.noValidate = true;
    const id = 'new-presupuesto';
    const label = el('label', 'field__label', 'Proponer otro importe (€)');
    label.htmlFor = id;
    const row = el('div', 'row');
    const input = el('input', 'input grow');
    input.id = id;
    input.inputMode = 'numeric';
    input.maxLength = 5;
    input.autocomplete = 'off';
    input.placeholder = '40';
    input.setAttribute('aria-describedby', `${id}-error`);
    const submit = el('button', 'btn btn--secondary', 'Proponer');
    submit.type = 'submit';
    const error = el('span', 'field__error', 'Escribe un importe en euros, de 1 a 10000.');
    error.id = `${id}-error`;
    error.hidden = true;
    input.addEventListener('input', () => {
      input.removeAttribute('aria-invalid');
      error.hidden = true;
    });
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      const valor = input.value.trim();
      if (!/^\d{1,5}$/.test(valor) || Number(valor) < 1 || Number(valor) > 10000) {
        input.setAttribute('aria-invalid', 'true');
        error.hidden = false;
        return input.focus();
      }
      const done = busy(submit, 'Proponiendo…');
      const ok = await propose(p.tipo, valor);
      done();
      if (ok) input.value = '';
    });
    row.append(input, submit);
    form.append(label, row, error);
    return form;
  }

  function dateButton(p: (typeof POLLS)[number]): HTMLElement {
    const button = el('button', 'btn btn--secondary');
    button.type = 'button';
    button.append(icon('anadir'), ' Proponer otro día');
    button.addEventListener('click', async () => {
      const year = new Date().getFullYear();
      const picked = await pickBirthday(null, button, { title: 'Proponer un día', yearRequired: true, minYear: year, maxYear: year + 2 });
      if (picked?.anio) await propose(p.tipo, `${picked.anio}-${String(picked.mes).padStart(2, '0')}-${String(picked.dia).padStart(2, '0')}`);
    });
    return button;
  }

  async function propose(tipo: Tipo, valor: string): Promise<boolean> {
    const r = await api('POST', `${base}/amigo/opciones`, { tipo, valor });
    if (!r.ok) {
      fail(r.code);
      await refresh(false);
      return false;
    }
    showToast('Opción propuesta.', { kind: 'success' });
    await refresh(false);
    return true;
  }

  function vote(tipo: Tipo, perfilId: number, opcionId: number) {
    const votaciones = { ...st!.votaciones, [tipo]: castVote(st!.votaciones[tipo], perfilId, opcionId) };
    return change({ ...st!, votaciones }, () => api('PUT', `${base}/amigo/votos`, { tipo, perfilId, opcionId }));
  }

  async function closePoll(p: (typeof POLLS)[number], button: HTMLButtonElement) {
    const extra = p.tipo === 'fecha' ? ' El día ganador pasa a ser el de la ocasión.' : '';
    const ok = await confirmAction('¿Cerrar la votación?', `Gana la opción con más votos y ya no se podrá votar.${extra}`, 'Cerrar votación', 'exito');
    if (!ok) return;
    const done = busy(button, 'Cerrando…');
    const r = await api('POST', `${base}/amigo/cerrar`, { tipo: p.tipo });
    done();
    if (!r.ok) fail(r.code);
    await refresh(false);
    // The card of the poll is gone: the focus goes to where its result is now.
    if (r.ok) $('#room-agreed-title').focus();
  }

  type Option = { li: HTMLElement; label: HTMLElement; input: HTMLInputElement; count: HTMLElement; fill: HTMLElement };
  const options = new Map<number, Option>();

  function option(p: (typeof POLLS)[number], o: { id: number; valor: string }): Option {
    const li = el('li');
    li.dataset.key = String(o.id);
    const label = el('label', 'check option');
    const input = el('input');
    input.type = 'radio';
    input.name = `voto-${p.tipo}`;
    input.dataset.focus = `opt-${p.tipo}-${o.id}`;
    input.addEventListener('change', () => vote(p.tipo, voter[p.tipo], o.id));
    const body = el('span', 'option__body');
    const line = el('span', 'option__line');
    const count = el('span', 'option__count');
    line.append(el('span', 'option__value', p.format(o.valor)), count);
    const bar = el('span', 'option__bar');
    bar.setAttribute('aria-hidden', 'true');
    const fill = el('span', 'option__fill');
    bar.append(fill);
    body.append(line, bar);
    label.append(input, body);
    li.append(label);
    return { li, label, input, count, fill };
  }

  function renderPoll(p: (typeof POLLS)[number]) {
    if (!st) return;
    const s = st;
    const v = s.votaciones[p.tipo];
    const card = cards[p.tipo];
    const section = $(`#room-${p.tipo}`);
    section.hidden = agreed(v, s.sorteado) !== null;
    if (section.hidden) return;
    const locked = s.sorteado;
    const voters = s.misPerfiles;
    if (!voters.includes(voter[p.tipo])) voter[p.tipo] = voters[0] ?? 0;
    const active = voter[p.tipo];

    card.head.replaceChildren(card.head.firstElementChild!, badge(pollBadge(s.sorteado), undefined, 'info'));

    // With several perfiles to vote for (a child you manage), pick whose vote you are casting.
    if (voters.length > 1 && !locked) {
      const seg = el('div', 'segmented');
      seg.setAttribute('role', 'radiogroup');
      seg.setAttribute('aria-label', `Quién vota en ${p.label.toLowerCase()}`);
      for (const id of voters) {
        const label = el('label');
        const input = el('input');
        input.type = 'radio';
        input.name = `voter-${p.tipo}`;
        input.checked = id === active;
        input.dataset.focus = `voter-${p.tipo}-${id}`;
        input.addEventListener('change', () => {
          voter[p.tipo] = id;
          renderPoll(p);
        });
        label.append(input, el('span', '', name(id)));
        seg.append(label);
      }
      card.voters.replaceChildren(el('p', 'field__label', 'Votando como'), seg);
    } else {
      card.voters.replaceChildren();
    }

    const own = v.misVotos[String(active)];
    card.options.hidden = v.opciones.length === 0;
    place(
      card.options,
      pollRows(v).map((row) => {
        const o = options.get(row.id) ?? option(p, row);
        options.set(row.id, o);
        o.label.toggleAttribute('data-lider', row.lider);
        o.input.disabled = locked || active === 0;
        o.input.checked = own === row.id;
        const count = row.votos === 1 ? '1 voto' : `${row.votos} votos`;
        if (o.count.textContent && o.count.textContent !== count && !reducedMotion()) o.count.animate([{ transform: 'scale(1.3)' }, {}], { duration: 320, easing: 'ease-out' });
        o.count.textContent = count;
        o.fill.style.setProperty('--pct', `${row.pct}%`);
        return o.li;
      }),
    );
    card.note.textContent = pollNote(s.sorteado, s.esAdmin, voters.length > 0);
    card.note.hidden = card.note.textContent === '';
    const editable = !locked && voters.length > 0;
    card.add.hidden = !editable;
    // After the draw the admin can still close an open poll (votes and new options stay locked).
    card.close.hidden = !canClose(v, s.esAdmin);
  }

  /** What the polls decided: one box each, all of one size. */
  function renderAgreed() {
    if (!st) return;
    const s = st;
    const boxes = POLLS.flatMap((p) => {
      const a = agreed(s.votaciones[p.tipo], s.sorteado);
      if (!a) return [];
      const box = el('div', 'size');
      const label = el('dt', 'size__label');
      label.append(icon(p.icon), p.label);
      const value = el('dd', a.valor ? 'size__value' : 'size__value size__value--long', a.valor ? p.short(a.valor) : 'Sin decidir');
      value.toggleAttribute('data-empty', !a.valor);
      box.append(label, value);
      return [box];
    });
    $('#room-agreed').hidden = boxes.length === 0;
    $('#agreed-list').replaceChildren(...boxes);
  }

  // ---- the draw ----

  let drawn = '';
  function renderDraw() {
    if (!st) return;
    const s = st;
    const now = JSON.stringify([s.sorteado, s.sorteadoAt, s.esAdmin, s.participantes.length, s.resultados]);
    if (now === drawn) return;
    drawn = now;
    $('#draw-art').hidden = s.sorteado;
    $('#draw-body').classList.toggle('stack--center', !s.sorteado);
    const title = el('h2', 'card__title', s.sorteado ? 'Tu amigo invisible' : 'El sorteo');
    title.id = 'room-draw-title';
    const nodes: HTMLElement[] = [title];
    if (!s.sorteado) {
      const n = s.participantes.length;
      const ready = canDraw(n, s.sorteado);
      nodes.push(el('p', 'text-muted', ready ? `Participan ${n} personas.` : `${n === 2 ? 'Falta 1 persona' : `Faltan ${3 - n} personas`} para poder sortear.`));
      if (s.esAdmin) {
        const go = el('button', 'btn btn--block');
        go.type = 'button';
        go.id = 'draw-go';
        go.disabled = !ready;
        go.append(icon('regalo'), ' Sortear');
        go.addEventListener('click', () => draw(false, go));
        nodes.push(go);
      } else {
        nodes.push(el('p', 'text-muted', 'El sorteo lo hace quien administra la familia. Cuando empiece lo verás aquí, en directo.'));
      }
    } else {
      nodes.push(el('p', 'text-small text-muted', `Sorteo hecho el ${longDate(dayOf(s.sorteadoAt))}.`));
      if (s.resultados.length === 0) {
        nodes.push(el('p', 'notice', 'No participas en este sorteo.'));
      }
      const list = el('ul', 'tiles');
      for (const r of s.resultados) {
        const li = el('li', 'tile tile--mine tile--wrap');
        const link = el('a', 'tile__link');
        link.href = `/perfil?perfil=${r.para.perfilId}&id=${s.ocasion.familiaId}`;
        link.dataset.title = `Perfil de ${r.para.nombre}`;
        const body = el('span', 'tile__body');
        body.append(
          el('span', 'tile__sub', s.resultados.length > 1 ? `${r.nombre} regala a` : 'Regalas a'),
          el('span', 'tile__title tile__title--big', r.para.nombre),
          el('span', 'tile__sub', 'Mira sus tallas y lo que le gusta'),
        );
        link.append(avatar(r.para.nombre, r.para.perfilId, false, 'xl', r.para), body);
        const again = el('button', 'btn btn--ghost');
        again.type = 'button';
        again.append(icon('ojo'), ' Volver a ver');
        again.setAttribute('aria-label', `Volver a ver el resultado de ${r.nombre}`);
        again.addEventListener('click', () => hooks.onDraw?.({ ...st!, resultados: [r] }, 0));
        li.append(link, again);
        list.append(li);
      }
      nodes.push(list);
      // Whom to give to is now what people come for: it goes first.
      $('#room-live').after($('#room-draw'));
      $('#room').append($('#room-people-card'));
      if (s.esAdmin) {
        const redo = el('button', 'btn btn--secondary');
        redo.type = 'button';
        redo.append(icon('sorpresa'), ' Repetir el sorteo');
        redo.addEventListener('click', () => draw(true, redo));
        nodes.push(redo);
      }
    }
    $('#draw-body').replaceChildren(...nodes);
  }

  function dayOf(unix: number | null): string {
    const d = new Date((unix ?? 0) * 1000);
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
  }

  async function draw(redo: boolean, button: HTMLButtonElement) {
    const ok = redo
      ? await confirmAction('¿Repetir el sorteo?', 'Cambiarán todos los resultados y todo el mundo volverá a verlo en directo.', 'Repetir sorteo', 'sorpresa')
      : await confirmAction('¿Hacer el sorteo?', 'Cada persona verá a quién regala. Después ya no se podrán cambiar participantes ni votaciones.', 'Sortear', 'regalo');
    if (!ok) return;
    const done = busy(button, 'Sorteando…');
    const r = await api<{ at: number }>('POST', `${base}/amigo/sorteo`, redo ? { rehacer: true } : {});
    done();
    if (!r.ok) {
      fail(r.code);
      return refresh(false);
    }
    // The stream tells every browser, this one included; if it is down, play here.
    play(r.data.at);
  }

  /** Plays the draw once per `at`, whichever of the stream and the POST reply gets here first. */
  async function play(at: number) {
    if (at === playedAt) return;
    playedAt = at;
    await refresh(false);
    if (!st) return;
    if (st.resultados.length === 0) announce('Se ha hecho el sorteo.');
    hooks.onDraw?.(st, at);
  }

  // ---- state and stream ----

  function render() {
    if (!st) return;
    renderPeople();
    for (const p of POLLS) renderPoll(p);
    renderAgreed();
    renderDraw();
    hooks.onState(st);
  }

  /** Re-renders keeping the keyboard focus on the same control (the state changes under it). */
  function renderKeepingFocus() {
    const key = (document.activeElement as HTMLElement | null)?.dataset?.focus;
    render();
    if (key) document.querySelector<HTMLElement>(`#room [data-focus="${key}"]`)?.focus({ preventScroll: true });
  }

  let loading: Promise<void> | null = null;
  let again = false;
  let first = hooks.first;
  /** Fetches the state; `speak` announces what changed in the polls (remote changes only). */
  function refresh(speak: boolean): Promise<void> {
    if (loading) {
      again = true;
      return loading;
    }
    loading = (async () => {
      do {
        again = false;
        const before = st;
        const asked = changes;
        const r = await (first ?? api<Estado>('GET', `${base}/amigo`));
        first = undefined;
        if (r.ok && (pending > 0 || asked !== changes)) continue; // the change on its way asks again when it lands
        if (!r.ok) {
          if (r.status === 401 || r.status === 404) stopped = true;
          if (r.status === 401) return location.replace('/entrar');
          if (r.status === 404) return hooks.onGone();
          return hooks.onError(message(r.code));
        }
        st = r.data;
        if (before && speak) {
          const said = POLLS.filter((p) => describe(before, p) !== describe(st!, p)).map((p) => describe(st!, p));
          if (said.length) announce(said.join(' '));
        }
        renderKeepingFocus();
      } while (again);
    })().finally(() => (loading = null));
    return loading;
  }
  const describe = (s: Estado, p: (typeof POLLS)[number]) => describePoll(p.label, s.votaciones[p.tipo], p.format);

  for (const p of POLLS) cards[p.tipo] = buildCard(p);

  let attempt = 0;
  let opened = false;
  let source: EventSource | null = null;
  let timer = 0;
  // The room is gone or the session expired: no more reconnecting.
  let stopped = false;
  function connect() {
    clearTimeout(timer);
    source?.close();
    const es = new EventSource(`${base}/directo`);
    source = es;
    es.addEventListener('open', () => {
      attempt = 0;
      // Events missed while the stream was down: fetch the truth again.
      if (opened) refresh(true);
      opened = true;
    });
    es.addEventListener('error', () => {
      connected = null;
      renderPeople();
      if (es.readyState !== EventSource.CLOSED) return; // the browser retries by itself
      es.close();
      timer = window.setTimeout(async () => {
        // EventSource cannot read the status: ask the state endpoint first (401 signs in again, 404 ends the room).
        await refresh(false);
        if (!stopped) connect();
      }, reconnectDelay(attempt++));
    });
    for (const event of ['presencia', 'cambio', 'sorteo']) {
      es.addEventListener(event, (e) => {
        const action = routeEvent(event, (e as MessageEvent<string>).data);
        if (!action) return;
        if (action.kind === 'presence') {
          connected = new Set(action.perfiles);
          renderPeople();
        } else if (action.kind === 'refresh') refresh(true);
        else play(action.at);
      });
    }
  }

  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible' && st) refresh(true);
  });
  addEventListener('pagehide', () => {
    clearTimeout(timer);
    source?.close();
  });
  // Back/forward cache restores the page with the stream closed.
  addEventListener('pageshow', (e) => {
    if (e.persisted && st && !stopped && (!source || source.readyState === EventSource.CLOSED)) {
      refresh(true);
      connect();
    }
  });

  refresh(false).then(() => {
    if (st) {
      playedAt = st.sorteadoAt ?? 0; // a draw that happened before we came is shown as a result, not replayed
      connect();
    }
  });
}
