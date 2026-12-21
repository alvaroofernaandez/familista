-- When a suggestion was triaged; NULL means it is still in the queue. A
-- discarded one keeps estado 'recibida', which is what its author sees.
ALTER TABLE sugerencias ADD COLUMN revisada_at INTEGER;
