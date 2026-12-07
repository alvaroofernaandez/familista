/** Phrase that names a family after "a": "Familia Ruiz" reads "a la familia Ruiz", "Los Pérez" stays "a Los Pérez". */
export function aLaFamilia(nombre: string): string {
  const sin = nombre.replace(/^familia\s+/i, '');
  return sin === nombre ? `a ${nombre}` : `a la familia ${sin}`;
}
