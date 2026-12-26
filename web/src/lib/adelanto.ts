// What a screen gets ready while the person looks at it: the answers of the API that the screens one tap away
// will ask for, each entry being the paths of one screen (see warm() in scripts/load.ts).
// Somebody else's carta is never here: its wishes and reservations are not kept in the browser.

/** The paths are the key of what is remembered, so the screens build them here too. */
export const familiaPaths = (id: number): [string, string] => [`/api/familias/${id}`, `/api/familias/${id}/ocasiones`];
export const personasPaths = (id: number): [string, string] => [`/api/familias/${id}`, '/api/perfiles'];
export const ocasionPaths = (familia: number, ocasion: number): [string] => [`/api/familias/${familia}/ocasiones/${ocasion}`];
export const cartaPaths = (ocasion: number, perfil: number): [string] => [`/api/ocasiones/${ocasion}/perfiles/${perfil}/carta`];

/** Enough for the next tap without asking for the whole app. */
const MAX = 3;

export const afterInicio = (familias: { id: number }[]): string[][] => familias.slice(0, MAX).map((f) => familiaPaths(f.id));

export const afterFamilia = (familia: number, ocasiones: { id: number; pasada?: boolean }[]): string[][] => [
  ...ocasiones.filter((o) => !o.pasada).slice(0, MAX).map((o) => ocasionPaths(familia, o.id)),
  personasPaths(familia),
];

export const afterOcasion = (ocasion: number, cartas: { perfilId: number; editable: boolean }[]): string[][] =>
  cartas.filter((c) => c.editable).slice(0, MAX).map((c) => cartaPaths(ocasion, c.perfilId));

/** Not on a phone that saves data, nor without a connection. */
export const worthIt = (n: { onLine: boolean; connection?: { saveData?: boolean } }): boolean => n.onLine && !n.connection?.saveData;
