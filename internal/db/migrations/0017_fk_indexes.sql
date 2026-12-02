-- Indexes for the ON DELETE SET NULL foreign keys to fotos: deleting a photo
-- (or its cuenta) no longer scans perfiles and familias.
CREATE INDEX perfiles_foto ON perfiles (foto_id);
CREATE INDEX familias_portada ON familias (portada_id);
