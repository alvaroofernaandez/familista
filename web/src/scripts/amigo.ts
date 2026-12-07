// The amigo invisible room: who is here, the budget and date polls with live
// bars, the participants and the draw. State comes from GET .../amigo and is
// refetched whenever the live stream (EventSource) says something changed.
// Every piece of user content goes in through textContent, never innerHTML.
import { api, busy } from './api';
import { pickBirthday } from './birthday';
import { avatar, badge, confirmAction, el, icon, longDate, message } from './familias';
import { showToast } from './toast';
import { PRUEBA_LABEL } from '../lib/pruebas';
import { canDraw, describePoll, pollRows, presenceText, reconnectDelay, routeEvent, type Votacion } from '../lib/amigo';

export type Persona = { perfilId: number; nombre: string; foto: string; prueba?: boolean };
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
}

const POLLS: { tipo: Tipo; title: string; label: string; hint: string; format: (valor: string) => string }[] = [
  { tipo: 'presupuesto', title: 'Presupuesto máximo', label: 'Presupuesto', hint: 'Cuánto se puede gastar como máximo en el regalo.', format: (v) => `${v} €` },
  { tipo: 'fecha', title: 'Día del intercambio', label: 'Día del intercambio', hint: 'El día que se entregan los regalos.', format: (v) => longDate(v) },
];

const $ = <T extends HTMLElement = HTMLElement>(sel: string) => document.querySelector<T>(sel)!;

export function startRoom(hooks: RoomHooks): void {
  const base = `/api/ocasiones/${hooks.ocasion}`;
  let st: Estado | null = null;
  let connected = new Set<number>();
  let playedAt = 0;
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
    const here = st.miembros.filter((m) => connected.has(m.perfilId)).map((m) => m.nombre);
    $('#room-presence').textContent = presenceText(here);
  }

  function renderPeople() {
    if (!st) return;
    const s = st;
    const rows = s.miembros
      .filter((m) => s.esAdmin || s.participantes.includes(m.perfilId))
      .map((m) => {
        const takes = s.participantes.includes(m.perfilId);
        const li = el('li', 'row-item');
        const body = el('span', 'row-item__body');
        body.append(el('span', 'row-item__title', m.nombre));
        if (!takes) body.append(el('span', 'row-item__sub', 'No participa'));
        li.append(avatar(m.nombre, m.perfilId, false, '', m), body);
        if (m.prueba) li.append(badge(PRUEBA_LABEL, undefined, 'warning'));
        if (connected.has(m.perfilId)) li.append(badge('Aquí', 'exito', 'success'));
        if (s.esAdmin && !s.sorteado) {
          const toggle = el('label', 'switch');
          const input = el('input');
          input.type = 'checkbox';
          input.setAttribute('role', 'switch');
          input.checked = takes;
          input.dataset.focus = `part-${m.perfilId}`;
          input.setAttribute('aria-label', `${m.nombre} participa en el sorteo`);
          input.addEventListener('change', () => setParticipant(m.perfilId, input.checked));
          toggle.append(input);
          li.append(toggle);
        }
        return li;
      });
    $('#room-people').replaceChildren(...rows);
    renderPresence();
  }

  async function setParticipant(id: number, on: boolean) {
    const r = await api(on ? 'PUT' : 'DELETE', `${base}/amigo/participantes/${id}`);
    if (!r.ok) fail(r.code);
    await refresh(false);
  }

  // ---- polls ----

  type Card = { options: HTMLElement; head: HTMLElement; voters: HTMLElement; add: HTMLElement; close: HTMLButtonElement; note: HTMLElement };
  const cards = {} as Record<Tipo, Card>;

  function buildCard(p: (typeof POLLS)[number]): Card {
    const section = $(`#room-${p.tipo}`);
    const head = el('div', 'row row--between');
    const title = el('h2', 'card__title', p.title);
    title.id = `room-${p.tipo}-title`;
    head.append(title);
    const voters = el('div');
    const options = el('ul', 'list');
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

  async function vote(tipo: Tipo, perfilId: number, opcionId: number) {
    const r = await api('PUT', `${base}/amigo/votos`, { tipo, perfilId, opcionId });
    if (!r.ok) fail(r.code);
    await refresh(false);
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
  }

  function renderPoll(p: (typeof POLLS)[number]) {
    if (!st) return;
    const s = st;
    const v = s.votaciones[p.tipo];
    const card = cards[p.tipo];
    const locked = v.cerrada || s.sorteado;
    const voters = s.misPerfiles;
    if (!voters.includes(voter[p.tipo])) voter[p.tipo] = voters[0] ?? 0;
    const active = voter[p.tipo];

    card.head.replaceChildren(card.head.firstElementChild!, v.cerrada ? badge('Cerrada', 'exito', 'success') : badge('Abierta', undefined, 'info'));

    // With several perfiles to vote for (a child you manage), pick whose vote you are casting.
    if (voters.length > 1) {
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
    card.options.replaceChildren(
      ...pollRows(v).map((row) => {
        const li = el('li');
        const label = el('label', 'check amigo-opt');
        if (row.lider) label.dataset.lider = '';
        if (row.ganadora) label.dataset.ganadora = '';
        const input = el('input');
        input.type = 'radio';
        input.name = `voto-${p.tipo}`;
        input.disabled = locked || active === 0;
        input.checked = own === row.id;
        input.dataset.focus = `opt-${p.tipo}-${row.id}`;
        input.addEventListener('change', () => vote(p.tipo, active, row.id));
        const body = el('span', 'amigo-opt__body');
        const line = el('span', 'amigo-opt__line');
        line.append(el('span', 'amigo-opt__value', p.format(row.valor)));
        if (row.ganadora) line.append(badge('Ganadora', 'corona', 'highlight'));
        line.append(el('span', 'amigo-opt__count', row.votos === 1 ? '1 voto' : `${row.votos} votos`));
        const bar = el('span', 'amigo-opt__bar');
        bar.setAttribute('aria-hidden', 'true');
        const fill = el('span', 'amigo-opt__fill');
        fill.style.setProperty('--pct', `${row.pct}%`);
        bar.append(fill);
        body.append(line, bar);
        label.append(input, body);
        li.append(label);
        return li;
      }),
    );
    card.note.textContent = s.sorteado
      ? 'El sorteo ya está hecho: las votaciones quedan como están.'
      : voters.length === 0
        ? 'Solo quienes participan en el sorteo pueden votar.'
        : '';
    card.note.hidden = card.note.textContent === '';
    const editable = !locked && voters.length > 0;
    card.add.hidden = !editable;
    // After the draw the admin can still close an open poll (votes and new options stay locked).
    card.close.hidden = !(s.esAdmin && !v.cerrada);
  }

  // ---- the draw ----

  function renderDraw() {
    if (!st) return;
    const s = st;
    const section = $('#room-draw');
    const title = el('h2', 'card__title', s.sorteado ? 'Tu amigo invisible' : 'El sorteo');
    title.id = 'room-draw-title';
    const nodes: HTMLElement[] = [title];
    if (!s.sorteado) {
      const n = s.participantes.length;
      const ready = canDraw(n, s.sorteado);
      nodes.push(el('p', 'text-muted', `${n === 1 ? '1 persona participa' : `${n} personas participan`}. Hacen falta 3 como mínimo.`));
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
      const list = el('ul', 'list');
      for (const r of s.resultados) {
        const li = el('li', 'row-item amigo-result');
        const body = el('span', 'row-item__body');
        body.append(
          el('span', 'row-item__sub', s.resultados.length > 1 ? `${r.nombre} regala a` : 'Regalas a'),
          el('span', 'row-item__title', r.para.nombre),
        );
        const again = el('button', 'btn btn--ghost');
        again.type = 'button';
        again.append(icon('ojo'), ' Volver a ver');
        again.setAttribute('aria-label', `Volver a ver el resultado de ${r.nombre}`);
        again.addEventListener('click', () => hooks.onDraw?.({ ...s, resultados: [r] }, 0));
        li.append(avatar(r.para.nombre, r.para.perfilId, false, '', r.para), body, again);
        list.append(li);
      }
      nodes.push(list);
      if (s.esAdmin) {
        const redo = el('button', 'btn btn--secondary');
        redo.type = 'button';
        redo.append(icon('sorpresa'), ' Repetir el sorteo');
        redo.addEventListener('click', () => draw(true, redo));
        nodes.push(redo);
      }
    }
    section.replaceChildren(...nodes);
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
        const r = await api<Estado>('GET', `${base}/amigo`);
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
      connected = new Set();
      if (st) renderPresence();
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
          renderPresence();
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
