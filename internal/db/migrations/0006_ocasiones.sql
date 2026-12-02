-- Occasions of a family and the reminders already sent (A6). Times are Unix
-- seconds; dates are calendar days as YYYY-MM-DD.

-- An occasion is a name and a day. anual = 1 repeats it every year on the same
-- month and day (birthdays, Christmas); fecha then holds the first year. A
-- birthday points at the perfil it is about; deleting the perfil deletes it.
CREATE TABLE ocasiones (
  id         INTEGER PRIMARY KEY,
  familia_id INTEGER NOT NULL REFERENCES familias (id) ON DELETE CASCADE,
  nombre     TEXT    NOT NULL,
  fecha      TEXT    NOT NULL,
  anual      INTEGER NOT NULL DEFAULT 0 CHECK (anual IN (0, 1)),
  perfil_id  INTEGER REFERENCES perfiles (id) ON DELETE CASCADE,
  created_at INTEGER NOT NULL
);
CREATE INDEX ocasiones_familia ON ocasiones (familia_id);

-- One row per reminder email: the unique key makes the scheduler idempotent.
-- fecha is the day of the occurrence the reminder is about, dias the offset.
CREATE TABLE recordatorios_enviados (
  ocasion_id INTEGER NOT NULL REFERENCES ocasiones (id) ON DELETE CASCADE,
  fecha      TEXT    NOT NULL,
  dias       INTEGER NOT NULL,
  cuenta_id  INTEGER NOT NULL REFERENCES cuentas (id) ON DELETE CASCADE,
  sent_at    INTEGER NOT NULL,
  PRIMARY KEY (ocasion_id, fecha, dias, cuenta_id)
);
