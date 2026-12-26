// Plays the draw in the reveal dialog (#reveal): the names shuffle and slow
// down, then the person you give to appears. Everyone who has the room open
// plays it when the server says `sorteo`; "Volver a ver" plays it again.
// Reduced motion (the OS setting or the app's own) skips the shuffle.
import { avatar } from './familias';
import { reducedMotion } from './flip';
import { shufflePlan } from '../lib/reveal';
import type { Estado, Resultado } from './amigo';

const $ = <T extends HTMLElement = HTMLElement>(sel: string) => document.querySelector<T>(`#reveal ${sel}`)!;

let stop: (() => void) | null = null;

/** Shows the reveal of each result in turn; resolves when the dialog closes. */
export function playReveal(st: Estado, results: Resultado[]): Promise<void> {
  const dialog = document.querySelector<HTMLDialogElement>('#reveal')!;
  stop?.();
  if (results.length === 0) return Promise.resolve();
  const names = st.participantes.map((id) => st.miembros.find((m) => m.perfilId === id)?.nombre ?? '').filter(Boolean);
  const title = $('.dialog__title');
  const who = $('#reveal-who');
  const name = $('#reveal-name');
  const photo = $('#reveal-photo');
  const calm = reducedMotion();
  const live = $('#reveal-live');
  const skip = $<HTMLButtonElement>('#reveal-skip');
  const next = $<HTMLButtonElement>('#reveal-next');
  let timer = 0;
  let index = 0;
  let land: (() => void) | null = null;

  function show(i: number) {
    const r = results[i];
    const last = i === results.length - 1;
    const frames = shufflePlan(names.filter((n) => n !== r.nombre), r.para.nombre, Math.random, calm);
    title.textContent = 'Sorteando…';
    who.textContent = results.length > 1 ? `Para ${r.nombre}` : '';
    who.hidden = results.length === 1;
    who.style.visibility = '';
    photo.replaceChildren();
    dialog.removeAttribute('data-landed');
    skip.hidden = frames.length === 1;
    next.hidden = true;
    live.textContent = '';
    let step = 0;
    const tick = () => {
      const f = frames[step];
      name.textContent = f.name;
      if (step === frames.length - 1) return land?.();
      if (!calm) name.animate([{ transform: 'translateY(-0.45em)', opacity: 0 }, {}], { duration: Math.min(f.delay, 200), easing: 'ease-out' });
      step++;
      timer = window.setTimeout(tick, f.delay);
    };
    land = () => {
      clearTimeout(timer);
      land = null;
      name.textContent = r.para.nombre;
      dialog.setAttribute('data-landed', '');
      photo.replaceChildren(avatar(r.para.nombre, r.para.perfilId, false, 'xl', r.para));
      title.textContent = results.length > 1 ? `${r.nombre} regala a` : 'Tu amigo invisible es';
      who.style.visibility = 'hidden'; // keeps its line, so nothing moves under the result
      skip.hidden = true;
      next.hidden = false;
      next.textContent = last ? 'Listo' : 'Siguiente';
      next.focus();
      live.textContent = `${results.length > 1 ? `${r.nombre} regala a` : 'Tu amigo invisible es'} ${r.para.nombre}.`;
    };
    tick();
  }

  skip.onclick = () => land?.();
  next.onclick = () => {
    if (index < results.length - 1) show(++index);
    else dialog.close();
  };
  dialog.showModal();
  show(0);
  return new Promise((resolve) => {
    const finish = () => {
      clearTimeout(timer);
      dialog.removeEventListener('close', onClose);
      if (stop === halt) stop = null;
      resolve();
    };
    // The `close` of a previous run arrives asynchronously, after this run reopened the dialog: ignore it.
    const onClose = () => {
      if (!dialog.open) finish();
    };
    const halt = () => {
      finish();
      if (dialog.open) dialog.close();
    };
    stop = halt;
    dialog.addEventListener('close', onClose);
  });
}
