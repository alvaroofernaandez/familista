-- Reservations (A5). Times are Unix seconds.
--
-- One reservation per deseo: deseo_id is the primary key, so the database
-- rejects a second one even when two requests race. Deleting the deseo or the
-- cuenta of the reserver removes the reservation.
--
-- Privacy: only the reservas feature reads this table, and never for the
-- owner or manager of the carta.
CREATE TABLE reservas (
  deseo_id   INTEGER PRIMARY KEY REFERENCES deseos (id) ON DELETE CASCADE,
  cuenta_id  INTEGER NOT NULL REFERENCES cuentas (id) ON DELETE CASCADE,
  created_at INTEGER NOT NULL
);
CREATE INDEX reservas_cuenta ON reservas (cuenta_id);
