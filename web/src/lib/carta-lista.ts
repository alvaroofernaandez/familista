// The order of a carta while its changes travel: shown at once, undone if the server refuses.
type Item = { id: number };

/** A copy with that wish `by` places away; the same order when it cannot go there. */
export function moved<T extends Item>(list: T[], id: number, by: number): T[] {
  const from = list.findIndex((w) => w.id === id);
  if (from < 0 || !list[from + by]) return list;
  const next = [...list];
  next.splice(from + by, 0, ...next.splice(from, 1));
  return next;
}

/** The wishes in the order the server last confirmed; one it does not know goes last. */
export function inOrder<T extends Item>(list: T[], ids: number[]): T[] {
  const place = (w: T) => (ids.includes(w.id) ? ids.indexOf(w.id) : ids.length);
  return [...list].sort((a, b) => place(a) - place(b));
}

/** Runs jobs strictly one after another, so two quick taps never cross on their way to the server. */
export function serial() {
  let last: Promise<unknown> = Promise.resolve();
  return <T>(job: () => Promise<T>): Promise<T> => {
    const mine = last.then(job, job);
    last = mine.catch(() => {});
    return mine;
  };
}

/** How many wishes there are, still free, reserved by the viewer (true in `reservas`), and wanted most. */
export function tally(list: (Item & { ilusion: boolean })[], reservas: Map<number, boolean>) {
  return {
    todos: list.length,
    libres: list.filter((d) => !reservas.has(d.id)).length,
    mias: list.filter((d) => reservas.get(d.id) === true).length,
    ilusion: list.filter((d) => d.ilusion).length,
  };
}
