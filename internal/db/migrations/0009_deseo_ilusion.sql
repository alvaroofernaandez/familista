-- Deseo extras (UI match): the deseo that matters most to its owner, and the
-- occasion it is wished for ("Reyes Magos", "Cumpleaños"). Empty means none.
ALTER TABLE deseos ADD COLUMN ilusion INTEGER NOT NULL DEFAULT 0 CHECK (ilusion IN (0, 1));
ALTER TABLE deseos ADD COLUMN ocasion TEXT NOT NULL DEFAULT '';
