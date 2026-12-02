-- Accounts, sign-in tokens and sessions (A2). Times are Unix seconds.
-- Secrets are never stored: only SHA-256 hashes of tokens and codes.

CREATE TABLE cuentas (
  id         INTEGER PRIMARY KEY,
  email      TEXT    NOT NULL UNIQUE,  -- normalised: trimmed, lower case
  name       TEXT    NOT NULL DEFAULT '',
  google_sub TEXT    UNIQUE,           -- set once linked by a verified Google email
  created_at INTEGER NOT NULL
);

-- One row per sign-in email: a magic link token and a 6-digit code fallback.
CREATE TABLE login_tokens (
  id         INTEGER PRIMARY KEY,
  email      TEXT    NOT NULL,
  token_hash BLOB    NOT NULL UNIQUE,
  code_hash  BLOB    NOT NULL,
  attempts   INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL,
  used_at    INTEGER
);
CREATE INDEX login_tokens_email ON login_tokens (email, created_at);

CREATE TABLE sesiones (
  token_hash BLOB    PRIMARY KEY,
  cuenta_id  INTEGER NOT NULL REFERENCES cuentas (id) ON DELETE CASCADE,
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL
);
CREATE INDEX sesiones_cuenta ON sesiones (cuenta_id);
