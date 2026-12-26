// The brand toast (.toast inside .toast-region): one short sentence.
// Success and info toasts go to the page's #toasts region (the app layout has it,
// above the tab bar on phones) and fade after a few seconds. Errors use role="alert".

export type ToastKind = 'info' | 'success' | 'error';

export interface ToastOptions {
  kind?: ToastKind;
  /** Sprite icon; defaults to enlace (info), exito (success) or peligro (error). */
  icon?: string;
  /** Put the toast in this region instead of #toasts (e.g. an inline region next to a form). */
  region?: HTMLElement;
  /** Milliseconds on screen; 0 keeps it until dismissed. Default 4000, 8000 for errors, 0 for an inline region. */
  ms?: number;
  /** A ghost button inside the toast, e.g. "Deshacer". */
  action?: { label: string; run: () => void };
}

/** Removes a leaving toast when its animation never ends (none with reduced motion). */
const LEAVE_FALLBACK_MS = 400;

const defaultIcon: Record<ToastKind, string> = {
  info: 'enlace',
  success: 'exito',
  error: 'peligro',
};

function sprite(name: string): SVGSVGElement {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('class', 'icon');
  svg.setAttribute('width', '24');
  svg.setAttribute('height', '24');
  svg.setAttribute('aria-hidden', 'true');
  const use = document.createElementNS(ns, 'use');
  use.setAttribute('href', `/icons/sprite.svg#i-${name}`);
  svg.append(use);
  return svg;
}

function globalRegion(): HTMLElement {
  let region = document.querySelector<HTMLElement>('#toasts');
  if (!region) {
    region = document.createElement('div');
    region.className = 'toast-region';
    region.id = 'toasts';
    region.setAttribute('aria-live', 'polite');
    document.body.append(region);
  }
  return region;
}

/** Shows a toast and returns a function that removes it. */
export function showToast(text: string, opts: ToastOptions = {}): () => void {
  const kind = opts.kind ?? 'info';
  const region = opts.region ?? globalRegion();
  const toast = document.createElement('div');
  toast.className = kind === 'info' ? 'toast' : `toast toast--${kind}`;
  toast.setAttribute('role', kind === 'error' ? 'alert' : 'status');
  const message = document.createElement('span');
  message.className = 'toast__text';
  message.textContent = text;
  toast.append(sprite(opts.icon ?? defaultIcon[kind]), message);
  const drop = () => {
    toast.remove();
    if (opts.region && !opts.region.children.length) opts.region.hidden = true;
  };
  const remove = () => {
    if (toast.hasAttribute('data-leaving')) return;
    toast.setAttribute('data-leaving', '');
    toast.addEventListener('animationend', drop);
    setTimeout(drop, LEAVE_FALLBACK_MS);
  };
  if (opts.action) {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'btn btn--ghost';
    button.textContent = opts.action.label;
    button.addEventListener('click', () => {
      opts.action!.run();
      remove();
    });
    toast.append(button);
  }
  region.hidden = false;
  region.append(toast);
  const ms = opts.ms ?? (opts.region ? 0 : kind === 'error' ? 8000 : 4000);
  if (ms > 0) setTimeout(remove, ms);
  return remove;
}
