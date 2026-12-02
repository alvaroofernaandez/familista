-- Photos and profiles (P-1). Times are Unix seconds.

-- A photo is a small image (the browser resizes it to WebP before upload) kept
-- in the database. cuenta_id is the uploader: deleting the cuenta deletes its
-- photos. sha256 is the hex digest of bytes and versions the cache-busting URL.
CREATE TABLE fotos (
  id         INTEGER PRIMARY KEY,
  cuenta_id  INTEGER NOT NULL REFERENCES cuentas (id) ON DELETE CASCADE,
  mime       TEXT    NOT NULL CHECK (mime IN ('image/webp', 'image/jpeg', 'image/png')),
  bytes      BLOB    NOT NULL,
  sha256     TEXT    NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE INDEX fotos_cuenta ON fotos (cuenta_id);

-- The cover of a family. Removing the photo removes the cover.
ALTER TABLE familias ADD COLUMN portada_id INTEGER REFERENCES fotos (id) ON DELETE SET NULL;

-- Profile of a perfil. me_encanta and no_regalar are JSON arrays of strings.
-- color is an avatar colour: one of the brand ramps in tokens.css, or '' for
-- none (the UI then picks one itself).
ALTER TABLE perfiles ADD COLUMN foto_id INTEGER REFERENCES fotos (id) ON DELETE SET NULL;
ALTER TABLE perfiles ADD COLUMN frase TEXT NOT NULL DEFAULT '';
ALTER TABLE perfiles ADD COLUMN cumple_dia INTEGER;
ALTER TABLE perfiles ADD COLUMN cumple_mes INTEGER;
ALTER TABLE perfiles ADD COLUMN cumple_anio INTEGER;
ALTER TABLE perfiles ADD COLUMN talla_ropa TEXT NOT NULL DEFAULT '';
ALTER TABLE perfiles ADD COLUMN talla_calzado TEXT NOT NULL DEFAULT '';
ALTER TABLE perfiles ADD COLUMN me_encanta TEXT NOT NULL DEFAULT '[]';
ALTER TABLE perfiles ADD COLUMN no_regalar TEXT NOT NULL DEFAULT '[]';
ALTER TABLE perfiles ADD COLUMN color TEXT NOT NULL DEFAULT '' CHECK (color IN ('', 'tinta', 'corona', 'lacre', 'acebo', 'ciruela', 'arena'));
