-- Trouser size, picked from a list (P4). talla_ropa keeps the top size and
-- talla_calzado the shoe size; free text saved before the lists stays as it is.
ALTER TABLE perfiles ADD COLUMN talla_pantalon TEXT NOT NULL DEFAULT '';
