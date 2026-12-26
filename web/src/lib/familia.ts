/** Phrase that names a family after "a": "Familia Ruiz" reads "a la familia Ruiz", "Los Pérez" stays "a Los Pérez". */
export function aLaFamilia(nombre: string): string {
  const sin = nombre.replace(/^familia\s+/i, '');
  return sin === nombre ? `a ${nombre}` : `a la familia ${sin}`;
}

/** The name that fits under a face: the first one, with the initial of the surname when somebody else shares it. */
export function shortNames(nombres: string[]): string[] {
  const parts = nombres.map((n) => n.trim().split(/\s+/));
  const same = (a: string, b: string) => a.toLocaleLowerCase('es') === b.toLocaleLowerCase('es');
  return parts.map(([first, surname]) =>
    surname && parts.filter(([other]) => same(other, first)).length > 1 ? `${first} ${surname[0].toLocaleUpperCase('es')}.` : first,
  );
}
