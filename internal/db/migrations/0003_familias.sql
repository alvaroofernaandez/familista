-- Families, perfiles and invites (A3). Times are Unix seconds.

-- A perfil is someone who can have a carta. Every cuenta has exactly one own
-- perfil (propio = 1) and may manage others (propio = 0): a child, a
-- grandparent without email. cuenta_id is the owner or the manager.
CREATE TABLE perfiles (
  id         INTEGER PRIMARY KEY,
  cuenta_id  INTEGER NOT NULL REFERENCES cuentas (id) ON DELETE CASCADE,
  nombre     TEXT    NOT NULL,
  propio     INTEGER NOT NULL DEFAULT 0 CHECK (propio IN (0, 1)),
  created_at INTEGER NOT NULL
);
CREATE INDEX perfiles_cuenta ON perfiles (cuenta_id);
CREATE UNIQUE INDEX perfiles_propio ON perfiles (cuenta_id) WHERE propio = 1;

CREATE TABLE familias (
  id         INTEGER PRIMARY KEY,
  nombre     TEXT    NOT NULL,
  created_at INTEGER NOT NULL
);

-- Members are perfiles. Only own perfiles can be admin.
CREATE TABLE miembros (
  familia_id INTEGER NOT NULL REFERENCES familias (id) ON DELETE CASCADE,
  perfil_id  INTEGER NOT NULL REFERENCES perfiles (id) ON DELETE CASCADE,
  rol        TEXT    NOT NULL DEFAULT 'miembro' CHECK (rol IN ('admin', 'miembro')),
  joined_at  INTEGER NOT NULL,
  PRIMARY KEY (familia_id, perfil_id)
);
CREATE INDEX miembros_perfil ON miembros (perfil_id);

-- Invite links /i/{code}. The code is a random 128-bit value (base64url);
-- it is kept in clear so admins can copy the link again.
CREATE TABLE invitaciones (
  id         INTEGER PRIMARY KEY,
  familia_id INTEGER NOT NULL REFERENCES familias (id) ON DELETE CASCADE,
  code       TEXT    NOT NULL UNIQUE,
  perfil_id  INTEGER REFERENCES perfiles (id) ON DELETE SET NULL, -- who created it
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL,
  revoked_at INTEGER
);
CREATE INDEX invitaciones_familia ON invitaciones (familia_id);
