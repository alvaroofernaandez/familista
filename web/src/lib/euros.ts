/** 1299 -> "12,99 €". */
export function euros(cents: number): string {
  return (cents / 100).toLocaleString('es-ES', { style: 'currency', currency: 'EUR' });
}

/** "12,99" or "12.5" -> cents; "" -> null; unusable -> undefined. */
export function parseEuros(text: string): number | null | undefined {
  const t = text.trim().replace(/\s|€/g, '');
  if (t === '') return null;
  if (!/^\d{1,7}([.,]\d{1,2})?$/.test(t)) return undefined;
  return Math.round(Number(t.replace(',', '.')) * 100);
}

/** 1234500 -> "12345,00": a plain decimal that parseEuros reads back (no thousands grouping, no symbol). */
export function eurosField(cents: number): string {
  return (cents / 100).toFixed(2).replace('.', ',');
}
