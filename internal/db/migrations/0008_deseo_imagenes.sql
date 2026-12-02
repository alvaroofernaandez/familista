-- Deseo images (A4 follow-up). The server downloads the preview image of a
-- link and serves it from our own origin, so shops never see viewers' IPs.
--
-- The remote URL is not kept: only the bytes and the type sniffed from them.
-- Deleting the deseo (or, through perfiles, the cuenta) removes the image.
CREATE TABLE deseo_imagenes (
  deseo_id INTEGER PRIMARY KEY REFERENCES deseos (id) ON DELETE CASCADE,
  tipo     TEXT    NOT NULL CHECK (tipo IN ('image/jpeg', 'image/png', 'image/gif', 'image/webp')),
  datos    BLOB    NOT NULL
);
