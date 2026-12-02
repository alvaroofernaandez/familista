-- Amigo invisible: a secret one-to-one exchange drawn live, with polls for the
-- budget and the day. Times are Unix seconds.

-- SQLite cannot change a CHECK, so ocasiones is rebuilt to accept tipo 'amigo'.
-- Dropping it cascades to its children, so they are parked first and put back.
CREATE TEMP TABLE _deseos AS SELECT * FROM deseos;
CREATE TEMP TABLE _reservas AS SELECT * FROM reservas;
CREATE TEMP TABLE _imagenes AS SELECT * FROM deseo_imagenes;
CREATE TEMP TABLE _recordatorios AS SELECT * FROM recordatorios_enviados;

CREATE TABLE ocasiones_nueva (
  id         INTEGER PRIMARY KEY,
  familia_id INTEGER NOT NULL REFERENCES familias (id) ON DELETE CASCADE,
  nombre     TEXT    NOT NULL,
  fecha      TEXT    NOT NULL,
  anual      INTEGER NOT NULL DEFAULT 0 CHECK (anual IN (0, 1)),
  perfil_id  INTEGER REFERENCES perfiles (id) ON DELETE CASCADE,
  created_at INTEGER NOT NULL,
  tipo       TEXT    NOT NULL DEFAULT 'grupo' CHECK (tipo IN ('grupo', 'cumple', 'amigo'))
);
INSERT INTO ocasiones_nueva (id, familia_id, nombre, fecha, anual, perfil_id, created_at, tipo)
  SELECT id, familia_id, nombre, fecha, anual, perfil_id, created_at, tipo FROM ocasiones;

DROP TABLE ocasiones;
ALTER TABLE ocasiones_nueva RENAME TO ocasiones;
CREATE INDEX ocasiones_familia ON ocasiones (familia_id);

INSERT INTO deseos SELECT * FROM _deseos;
INSERT INTO reservas SELECT * FROM _reservas;
INSERT INTO deseo_imagenes SELECT * FROM _imagenes;
INSERT INTO recordatorios_enviados SELECT * FROM _recordatorios;
DROP TABLE _deseos;
DROP TABLE _reservas;
DROP TABLE _imagenes;
DROP TABLE _recordatorios;

CREATE TABLE amigo_participantes (
  ocasion_id INTEGER NOT NULL REFERENCES ocasiones (id) ON DELETE CASCADE,
  perfil_id  INTEGER NOT NULL REFERENCES perfiles (id) ON DELETE CASCADE,
  PRIMARY KEY (ocasion_id, perfil_id)
);

-- giver -> receiver; unique both ways, so the pairs form a permutation.
CREATE TABLE amigo_parejas (
  ocasion_id       INTEGER NOT NULL REFERENCES ocasiones (id) ON DELETE CASCADE,
  da_perfil_id     INTEGER NOT NULL REFERENCES perfiles (id) ON DELETE CASCADE,
  recibe_perfil_id INTEGER NOT NULL REFERENCES perfiles (id) ON DELETE CASCADE,
  PRIMARY KEY (ocasion_id, da_perfil_id),
  UNIQUE (ocasion_id, recibe_perfil_id),
  CHECK (da_perfil_id <> recibe_perfil_id)
);

-- valor: whole euros for presupuesto, YYYY-MM-DD for fecha.
CREATE TABLE amigo_opciones (
  id         INTEGER PRIMARY KEY,
  ocasion_id INTEGER NOT NULL REFERENCES ocasiones (id) ON DELETE CASCADE,
  tipo       TEXT    NOT NULL CHECK (tipo IN ('presupuesto', 'fecha')),
  valor      TEXT    NOT NULL,
  created_at INTEGER NOT NULL,
  UNIQUE (ocasion_id, tipo, valor)
);

-- One vote per participant and kind; removing a participant drops their votes.
CREATE TABLE amigo_votos (
  ocasion_id INTEGER NOT NULL,
  tipo       TEXT    NOT NULL CHECK (tipo IN ('presupuesto', 'fecha')),
  perfil_id  INTEGER NOT NULL,
  opcion_id  INTEGER NOT NULL REFERENCES amigo_opciones (id) ON DELETE CASCADE,
  PRIMARY KEY (ocasion_id, tipo, perfil_id),
  FOREIGN KEY (ocasion_id, perfil_id) REFERENCES amigo_participantes (ocasion_id, perfil_id) ON DELETE CASCADE
);

-- A closed poll and its winner.
CREATE TABLE amigo_cierres (
  ocasion_id INTEGER NOT NULL REFERENCES ocasiones (id) ON DELETE CASCADE,
  tipo       TEXT    NOT NULL CHECK (tipo IN ('presupuesto', 'fecha')),
  opcion_id  INTEGER NOT NULL REFERENCES amigo_opciones (id) ON DELETE CASCADE,
  PRIMARY KEY (ocasion_id, tipo)
);

CREATE TABLE amigo_sorteos (
  ocasion_id INTEGER PRIMARY KEY REFERENCES ocasiones (id) ON DELETE CASCADE,
  at         INTEGER NOT NULL
);
