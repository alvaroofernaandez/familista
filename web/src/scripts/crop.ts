// Frames a picked photo in the <dialog id="crop"> (components/PhotoCrop.astro),
// resizes it to WebP and uploads it. The result of the upload is the photo id
// the profile or family endpoints take.
import { AVATAR, COVER, cropRect, decodeFirst, encodeUnder, MAX_BYTES, outputType } from '../lib/foto';
import type { Result } from './api';

export type Spec = { width: number; height: number; title: string; round?: boolean };
export const AVATAR_SPEC: Spec = { ...AVATAR, title: 'Encuadra tu foto', round: true };
export const COVER_SPEC: Spec = { ...COVER, title: 'Encuadra la portada' };

const STEP = 0.04; // arrow key move, as a share of the image

function draw(ctx: CanvasRenderingContext2D, img: ImageBitmap, spec: Spec, zoom: number, cx: number, cy: number) {
  const r = cropRect(img.width, img.height, spec.width / spec.height, zoom, cx, cy);
  ctx.drawImage(img, r.sx, r.sy, r.sw, r.sh, 0, 0, ctx.canvas.width, ctx.canvas.height);
}

function toBlob(canvas: HTMLCanvasElement, type: string, quality: number): Promise<Blob | null> {
  return new Promise((resolve) => canvas.toBlob(resolve, type, quality));
}

/** The framed photo as a WebP (JPEG where the browser cannot encode WebP) under the server cap, or null. */
async function render(img: ImageBitmap, spec: Spec, zoom: number, cx: number, cy: number): Promise<Blob | null> {
  const canvas = document.createElement('canvas');
  canvas.width = spec.width;
  canvas.height = spec.height;
  draw(canvas.getContext('2d')!, img, spec, zoom, cx, cy);
  const first = await toBlob(canvas, 'image/webp', 0.86);
  const type = outputType(first);
  return encodeUnder((q) => toBlob(canvas, type, q), MAX_BYTES);
}

/** Source of a drawable that is not an ImageBitmap (older Safari): the file in an <img>. */
function loadImage(file: File): Promise<ImageBitmap> {
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file);
    const el = new Image();
    el.onload = async () => {
      URL.revokeObjectURL(url);
      try {
        resolve(await createImageBitmap(el));
      } catch (e) {
        reject(e);
      }
    };
    el.onerror = () => {
      URL.revokeObjectURL(url);
      reject(new Error('decode'));
    };
    el.src = url;
  });
}

/** Opens the cropper for a file; resolves with the encoded photo, null when cancelled, or throws when unreadable. */
export async function cropPhoto(file: File, spec: Spec): Promise<Blob | null> {
  // Safari rejects the 'from-image' option, so fall back to a plain decode and then to an <img>.
  const img = await decodeFirst<ImageBitmap>([
    () => createImageBitmap(file, { imageOrientation: 'from-image' }),
    () => createImageBitmap(file),
    () => loadImage(file),
  ]);
  const dialog = document.querySelector<HTMLDialogElement>('#crop')!;
  const frame = dialog.querySelector<HTMLElement>('#crop-frame')!;
  const canvas = dialog.querySelector<HTMLCanvasElement>('#crop-canvas')!;
  const zoomInput = dialog.querySelector<HTMLInputElement>('#crop-zoom')!;
  dialog.querySelector<HTMLElement>('#crop-title')!.textContent = spec.title;
  frame.classList.toggle('crop__frame--cover', !spec.round);
  frame.classList.toggle('crop__frame--round', Boolean(spec.round));
  // The preview is a small copy of the final canvas.
  canvas.width = Math.round(spec.width / 2);
  canvas.height = Math.round(spec.height / 2);
  const ctx = canvas.getContext('2d')!;

  let zoom = 1;
  let cx = 0.5;
  let cy = 0.5;
  zoomInput.value = '1';
  // --fill paints the zoom track up to the thumb (components.css, .crop__range).
  const paint = () => {
    zoomInput.style.setProperty('--fill', `${((zoom - Number(zoomInput.min)) / (Number(zoomInput.max) - Number(zoomInput.min))) * 100}%`);
    draw(ctx, img, spec, zoom, cx, cy);
  };
  paint();

  const move = (dx: number, dy: number) => {
    cx = Math.min(1, Math.max(0, cx + dx));
    cy = Math.min(1, Math.max(0, cy + dy));
    paint();
  };
  const ac = new AbortController();
  const on = { signal: ac.signal };
  zoomInput.addEventListener('input', () => { zoom = Number(zoomInput.value); paint(); }, on);
  frame.addEventListener('keydown', (e) => {
    const d = { ArrowLeft: [-STEP, 0], ArrowRight: [STEP, 0], ArrowUp: [0, -STEP], ArrowDown: [0, STEP] }[e.key];
    if (!d) return;
    e.preventDefault();
    move(d[0], d[1]);
  }, on);
  let last: { x: number; y: number } | null = null;
  frame.addEventListener('pointerdown', (e) => { last = { x: e.clientX, y: e.clientY }; frame.setPointerCapture(e.pointerId); }, on);
  frame.addEventListener('pointerup', () => (last = null), on);
  frame.addEventListener('pointercancel', () => (last = null), on);
  frame.addEventListener('pointermove', (e) => {
    if (!last) return;
    // Dragging moves the photo, so the window moves the other way; the window spans 1/zoom of the visible side.
    const r = cropRect(img.width, img.height, spec.width / spec.height, zoom, cx, cy);
    const box = frame.getBoundingClientRect();
    move((-(e.clientX - last.x) / box.width) * (r.sw / img.width), (-(e.clientY - last.y) / box.height) * (r.sh / img.height));
    last = { x: e.clientX, y: e.clientY };
  }, on);

  dialog.returnValue = '';
  dialog.showModal();
  await new Promise<void>((resolve) => dialog.addEventListener('close', () => resolve(), { once: true }));
  ac.abort();
  const ok = dialog.returnValue === 'ok';
  const blob = ok ? await render(img, spec, zoom, cx, cy) : null;
  img.close();
  if (ok && !blob) throw new Error('too_large');
  return blob;
}

/** Uploads an encoded photo; the answer carries the id to attach and the URL to show. */
export async function uploadPhoto(blob: Blob): Promise<Result<{ id: number; url: string }>> {
  let res: Response;
  try {
    res = await fetch('/api/fotos', { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': blob.type }, body: blob });
  } catch {
    return { ok: false, status: 0, code: 'offline' };
  }
  if (res.status === 401) location.replace('/entrar');
  const data = await res.json().catch(() => null);
  if (res.ok) return { ok: true, status: res.status, data };
  return { ok: false, status: res.status, code: typeof data?.error === 'string' ? data.error : 'internal' };
}
