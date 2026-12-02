// Test accounts of preprod (PRUEBAS=true). The switch comes from the public
// GET /api/auth/config, where cuentas publishes `pruebas`.

/** Text of the badge next to test accounts and perfiles. */
export const PRUEBA_LABEL = 'Prueba';

/** True only when the server says test accounts are on. */
export function pruebasOn(config: unknown): boolean {
  return typeof config === 'object' && config !== null && (config as { pruebas?: unknown }).pruebas === true;
}
