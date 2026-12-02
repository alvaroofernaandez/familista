-- Cartas and deseos (A4). Times are Unix seconds.
--
-- A carta is the set of deseos of one perfil; there is no separate table.
-- Deleting a perfil (or its cuenta, which cascades through perfiles) deletes
-- its deseos. Reservations (A5) will reference deseos.id from their own table.
CREATE TABLE deseos (
  id            INTEGER PRIMARY KEY,
  perfil_id     INTEGER NOT NULL REFERENCES perfiles (id) ON DELETE CASCADE,
  titulo        TEXT    NOT NULL,
  enlace        TEXT    NOT NULL DEFAULT '',
  nota          TEXT    NOT NULL DEFAULT '',
  precio_cents  INTEGER CHECK (precio_cents IS NULL OR precio_cents >= 0),
  posicion      INTEGER NOT NULL,
  -- Link preview, fetched on the server when the link is saved.
  prev_titulo   TEXT    NOT NULL DEFAULT '',
  prev_imagen   TEXT    NOT NULL DEFAULT '',
  prev_sitio    TEXT    NOT NULL DEFAULT '',
  created_at    INTEGER NOT NULL,
  updated_at    INTEGER NOT NULL
);
CREATE INDEX deseos_perfil ON deseos (perfil_id, posicion);
