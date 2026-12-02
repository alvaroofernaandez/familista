-- Where a suggestion stands, shown to its author: recibida (default),
-- mirando (the team is looking at it), hecha (shipped).
ALTER TABLE sugerencias ADD COLUMN estado TEXT NOT NULL DEFAULT 'recibida' CHECK (estado IN ('recibida', 'mirando', 'hecha'));
