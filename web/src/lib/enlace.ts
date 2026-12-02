/**
 * The wish link as the API takes it: "" when empty, the address with https:// added when the
 * scheme is missing, or undefined when it is not a web address.
 */
export function normalizeLink(text: string): string | undefined {
  const t = text.trim();
  if (t === '') return '';
  const full = /^[a-z][a-z0-9+.-]*:/i.test(t) ? t : `https://${t}`;
  try {
    const u = new URL(full);
    const web = u.protocol === 'http:' || u.protocol === 'https:';
    return web && u.hostname.includes('.') && !/\s/.test(t) ? full : undefined;
  } catch {
    return undefined;
  }
}
