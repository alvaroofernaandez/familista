-- One carta per perfil per occasion (O1-O4). Times are Unix seconds.
--
-- Nothing is deleted. Every existing deseo moves to a group occasion
-- "Lista general" of the perfil's first family (lowest familia_id); its
-- reservations ride along because they are keyed by deseo. A deseo whose
-- perfil is in no family has no occasion to live in, so it is kept untouched
-- in deseos_sin_familia (with its reservations and images in
-- reservas_sin_familia and deseo_imagenes_sin_familia). The free-text deseos.ocasion label stays (O8).

-- tipo: grupo gives every member a carta, cumple only the perfil it is about.
-- The anual column stays: legacy rows keep repeating (reminders); new ones
-- are one-offs.
ALTER TABLE ocasiones ADD COLUMN tipo TEXT NOT NULL DEFAULT 'grupo' CHECK (tipo IN ('grupo', 'cumple'));
UPDATE ocasiones SET tipo = 'cumple' WHERE perfil_id IS NOT NULL;

CREATE TEMP TABLE _before AS SELECT coalesce(max(id), 0) AS maxid FROM ocasiones;

CREATE TEMP TABLE _primera AS
  SELECT d.perfil_id, (SELECT min(m.familia_id) FROM miembros m WHERE m.perfil_id = d.perfil_id) AS familia_id
  FROM deseos d GROUP BY d.perfil_id;

INSERT INTO ocasiones (familia_id, nombre, fecha, anual, perfil_id, created_at, tipo)
  SELECT DISTINCT familia_id, 'Lista general', date('now'), 0, NULL, CAST(strftime('%s', 'now') AS INTEGER), 'grupo'
  FROM _primera WHERE familia_id IS NOT NULL ORDER BY familia_id;

CREATE TEMP TABLE _general AS
  SELECT id AS ocasion_id, familia_id FROM ocasiones WHERE id > (SELECT maxid FROM _before);

CREATE TABLE deseos_nuevo (
  id            INTEGER PRIMARY KEY,
  perfil_id     INTEGER NOT NULL REFERENCES perfiles (id) ON DELETE CASCADE,
  ocasion_id    INTEGER NOT NULL REFERENCES ocasiones (id) ON DELETE CASCADE,
  titulo        TEXT    NOT NULL,
  enlace        TEXT    NOT NULL DEFAULT '',
  nota          TEXT    NOT NULL DEFAULT '',
  precio_cents  INTEGER CHECK (precio_cents IS NULL OR precio_cents >= 0),
  posicion      INTEGER NOT NULL,
  prev_titulo   TEXT    NOT NULL DEFAULT '',
  prev_imagen   TEXT    NOT NULL DEFAULT '',
  prev_sitio    TEXT    NOT NULL DEFAULT '',
  created_at    INTEGER NOT NULL,
  updated_at    INTEGER NOT NULL,
  ilusion       INTEGER NOT NULL DEFAULT 0 CHECK (ilusion IN (0, 1)),
  ocasion       TEXT    NOT NULL DEFAULT ''
);

INSERT INTO deseos_nuevo (id, perfil_id, ocasion_id, titulo, enlace, nota, precio_cents, posicion,
                          prev_titulo, prev_imagen, prev_sitio, created_at, updated_at, ilusion, ocasion)
  SELECT d.id, d.perfil_id, g.ocasion_id, d.titulo, d.enlace, d.nota, d.precio_cents, d.posicion,
         d.prev_titulo, d.prev_imagen, d.prev_sitio, d.created_at, d.updated_at, d.ilusion, d.ocasion
  FROM deseos d JOIN _primera p ON p.perfil_id = d.perfil_id JOIN _general g ON g.familia_id = p.familia_id;

CREATE TABLE deseos_sin_familia AS
  SELECT d.* FROM deseos d JOIN _primera p ON p.perfil_id = d.perfil_id WHERE p.familia_id IS NULL;

-- Dropping deseos cascades to the tables keyed by it, so park them first.
CREATE TEMP TABLE _reservas AS SELECT * FROM reservas;
CREATE TEMP TABLE _imagenes AS SELECT * FROM deseo_imagenes;

DROP TABLE deseos;
ALTER TABLE deseos_nuevo RENAME TO deseos;
CREATE INDEX deseos_carta ON deseos (ocasion_id, perfil_id, posicion);
CREATE INDEX deseos_perfil ON deseos (perfil_id);

INSERT INTO reservas SELECT * FROM _reservas WHERE deseo_id IN (SELECT id FROM deseos);
INSERT INTO deseo_imagenes SELECT * FROM _imagenes WHERE deseo_id IN (SELECT id FROM deseos);
CREATE TABLE reservas_sin_familia AS SELECT * FROM _reservas WHERE deseo_id IN (SELECT id FROM deseos_sin_familia);
CREATE TABLE deseo_imagenes_sin_familia AS SELECT * FROM _imagenes WHERE deseo_id IN (SELECT id FROM deseos_sin_familia);

DROP TABLE _reservas;
DROP TABLE _imagenes;
DROP TABLE _general;
DROP TABLE _primera;
DROP TABLE _before;
