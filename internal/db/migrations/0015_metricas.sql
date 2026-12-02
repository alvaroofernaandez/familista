-- Panel metrics: one row per recorded app event and the per-install key that
-- hashes account and family ids before they are stored. Times are Unix seconds.

-- cuenta and familia are 12 hex chars of an HMAC, never the raw id ('' = none).
CREATE TABLE eventos (
  id      INTEGER PRIMARY KEY,
  at      INTEGER NOT NULL,
  evento  TEXT    NOT NULL,
  estado  INTEGER NOT NULL,
  ms      INTEGER NOT NULL,
  cuenta  TEXT    NOT NULL DEFAULT '',
  familia TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX eventos_at ON eventos (at);

-- Exactly one row: the HMAC key, random per install.
CREATE TABLE metricas_clave (
  id    INTEGER PRIMARY KEY CHECK (id = 1),
  clave BLOB    NOT NULL
);
INSERT INTO metricas_clave (id, clave) VALUES (1, randomblob(32));
