// Repaints a list and lets its items travel from where they were to where they are now, instead of jumping.
// Items are matched by data-key. Web Animations, so a new change starts from wherever the last one had got to.
const EASE = 'cubic-bezier(0.22, 1, 0.36, 1)';

export const reducedMotion = (): boolean =>
  matchMedia('(prefers-reduced-motion: reduce)').matches || document.documentElement.getAttribute('data-motion') === 'reduce';

export function flip(list: HTMLElement, change: () => void): void {
  if (reducedMotion() || list.hidden) return change();
  const items = () => [...list.children].filter((c): c is HTMLElement => c instanceof HTMLElement && c.dataset.key !== undefined);
  const before = new Map(items().map((item) => [item.dataset.key, { item, box: item.getBoundingClientRect() }]));
  change();
  for (const item of items()) {
    const old = before.get(item.dataset.key);
    before.delete(item.dataset.key);
    if (!old) {
      item.animate([{ opacity: 0, transform: 'scale(0.96)' }, {}], { duration: 260, easing: EASE });
      continue;
    }
    const now = item.getBoundingClientRect();
    const [dx, dy] = [old.box.left - now.left, old.box.top - now.top];
    if (Math.abs(dx) > 1 || Math.abs(dy) > 1) item.animate([{ transform: `translate(${dx}px, ${dy}px)` }, {}], { duration: 320, easing: EASE });
  }
  // What left fades out where it was, over the rest closing the gap.
  const frame = list.getBoundingClientRect();
  for (const { item, box } of before.values()) {
    if (list.hidden) break;
    const ghost = item.cloneNode(true) as HTMLElement;
    ghost.inert = true;
    ghost.removeAttribute('data-key');
    Object.assign(ghost.style, { position: 'absolute', top: `${box.top - frame.top}px`, left: `${box.left - frame.left}px`, width: `${box.width}px`, margin: '0', pointerEvents: 'none' });
    list.append(ghost);
    ghost.animate([{ opacity: 1 }, { opacity: 0, transform: 'scale(0.96)' }], { duration: 180, easing: 'ease-out', fill: 'forwards' }).finished.finally(() => ghost.remove());
  }
}
