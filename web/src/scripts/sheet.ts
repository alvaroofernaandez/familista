// What every bottom sheet (.sheet) does the same way: its [data-close] button, a tap outside and dragging
// [data-drag] down all close it. Listeners are on the document, so a sheet needs no wiring; the page listens
// for `close` when it has something to do. The way in and out is CSS (components.css).

/** Dragging further than this closes the sheet… */
const CLOSE_DRAG_PX = 96;
/** …and so does a quick flick, in px per ms. */
const CLOSE_FLICK = 0.6;

const sheetOf = (e: Event) => (e.target as Element).closest<HTMLDialogElement>('dialog.sheet[open]');

document.addEventListener('click', (e) => {
  const sheet = sheetOf(e);
  if (!sheet) return;
  if ((e.target as Element).closest('[data-close]')) return sheet.close();
  // A click on the backdrop lands on the dialog itself, outside its box. A click made with the keyboard is at 0,0.
  if (e.target !== sheet || e.detail === 0) return;
  const r = sheet.getBoundingClientRect();
  if (e.clientY < r.top || e.clientY > r.bottom || e.clientX < r.left || e.clientX > r.right) sheet.close();
});

document.addEventListener('pointerdown', (e) => {
  const sheet = sheetOf(e);
  const handle = (e.target as Element).closest<HTMLElement>('[data-drag]');
  if (!sheet || !handle || (e.target as Element).closest('button')) return;
  const startY = e.clientY;
  const startedAt = e.timeStamp;
  const ac = new AbortController();
  let dy = 0;
  handle.setPointerCapture(e.pointerId);
  sheet.toggleAttribute('data-dragging', true);
  handle.addEventListener('pointermove', (m) => {
    dy = Math.max(0, m.clientY - startY);
    sheet.style.setProperty('--drag', `${dy}px`);
  }, { signal: ac.signal });
  const release = (up: PointerEvent) => {
    ac.abort();
    sheet.removeAttribute('data-dragging');
    if (dy > CLOSE_DRAG_PX || dy / Math.max(1, up.timeStamp - startedAt) > CLOSE_FLICK) sheet.close();
    sheet.style.removeProperty('--drag');
  };
  handle.addEventListener('pointerup', release, { signal: ac.signal });
  handle.addEventListener('pointercancel', release, { signal: ac.signal });
});
