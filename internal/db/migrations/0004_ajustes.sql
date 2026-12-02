-- Personalisation per cuenta and suggestions to the Familista team (A7).
-- Times are Unix seconds.

-- One row per cuenta once it saves a preference; absent means all defaults.
-- Values are validated against an allowlist in Go (cuentas/preferencias.go).
CREATE TABLE preferencias (
  cuenta_id INTEGER PRIMARY KEY REFERENCES cuentas (id) ON DELETE CASCADE,
  theme     TEXT NOT NULL DEFAULT 'system',
  accent    TEXT NOT NULL DEFAULT 'tinta',
  text_size TEXT NOT NULL DEFAULT 'm',
  density   TEXT NOT NULL DEFAULT 'comfortable',
  font      TEXT NOT NULL DEFAULT 'default',
  headings  TEXT NOT NULL DEFAULT 'handwritten',
  motion    TEXT NOT NULL DEFAULT 'system',
  contrast  TEXT NOT NULL DEFAULT 'system'
);

-- A suggestion is personal data of its author: deleting the cuenta deletes it.
CREATE TABLE sugerencias (
  id         INTEGER PRIMARY KEY,
  cuenta_id  INTEGER NOT NULL REFERENCES cuentas (id) ON DELETE CASCADE,
  message    TEXT    NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE INDEX sugerencias_cuenta ON sugerencias (cuenta_id, created_at);
