-- Test accounts for preprod (PRUEBAS=true): flagged so they can be listed,
-- badged in the UI and deleted later. Real accounts keep 0.
ALTER TABLE cuentas ADD COLUMN prueba INTEGER NOT NULL DEFAULT 0 CHECK (prueba IN (0, 1));
