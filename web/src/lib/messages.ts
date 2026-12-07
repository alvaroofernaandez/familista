/** The message of an error code, only when the table itself has it (`constructor` and friends are not codes). */
export function ownMessage(table: Record<string, string>, code: string): string | undefined {
  return Object.hasOwn(table, code) ? table[code] : undefined;
}
