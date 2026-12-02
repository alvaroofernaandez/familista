package cuentas

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
)

// Cuenta is a person who signs in.
type Cuenta struct {
	ID    int64
	Email string
	Name  string
}

var errNotFound = errors.New("cuentas: not found")

type store struct{ db *db.DB }

// createLogin stores a new sign-in row (hashes only) and drops stale rows.
func (s store) createLogin(ctx context.Context, email string, tokenHash, codeHash []byte, now time.Time) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM login_tokens WHERE expires_at <= ?`, now.Unix()); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO login_tokens (email, token_hash, code_hash, created_at, expires_at) VALUES (?, ?, ?, ?, ?)`,
		email, tokenHash, codeHash, now.Unix(), now.Add(loginTTL).Unix())
	return err
}

// consumeLink spends a valid link token atomically and returns its email.
func (s store) consumeLink(ctx context.Context, tokenHash []byte, now time.Time) (string, error) {
	var email string
	err := s.db.QueryRowContext(ctx,
		`UPDATE login_tokens SET used_at = ? WHERE token_hash = ? AND used_at IS NULL AND expires_at > ? RETURNING email`,
		now.Unix(), tokenHash, now.Unix()).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", errNotFound
	}
	return email, err
}

// consumeCode checks code against the newest pending row of email. Every
// check spends one attempt; a match spends the row.
func (s store) consumeCode(ctx context.Context, email, code string, now time.Time) error {
	var id int64
	var tokenHash, want []byte
	err := s.db.QueryRowContext(ctx,
		`UPDATE login_tokens SET attempts = attempts + 1
		 WHERE id = (SELECT id FROM login_tokens WHERE email = ? AND used_at IS NULL AND expires_at > ?
		             ORDER BY created_at DESC, id DESC LIMIT 1)
		   AND attempts < ?
		 RETURNING id, token_hash, code_hash`,
		email, now.Unix(), MaxCodeAttempts).Scan(&id, &tokenHash, &want)
	if errors.Is(err, sql.ErrNoRows) {
		return errNotFound
	}
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(codeHash(tokenHash, code), want) != 1 {
		return errNotFound
	}
	res, err := s.db.ExecContext(ctx, `UPDATE login_tokens SET used_at = ? WHERE id = ? AND used_at IS NULL`, now.Unix(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errNotFound
	}
	return nil
}

// accountByEmail returns the account of email, creating it on first sign-in.
func (s store) accountByEmail(ctx context.Context, email string, now time.Time) (Cuenta, error) {
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO cuentas (email, created_at) VALUES (?, ?) ON CONFLICT (email) DO NOTHING`, email, now.Unix()); err != nil {
		return Cuenta{}, err
	}
	var c Cuenta
	err := s.db.QueryRowContext(ctx, `SELECT id, email, name FROM cuentas WHERE email = ?`, email).Scan(&c.ID, &c.Email, &c.Name)
	return c, err
}

// accountForGoogle resolves a Google identity: by subject first, then by the
// (verified) email, linking it; otherwise it creates the account.
func (s store) accountForGoogle(ctx context.Context, sub, email, name string, now time.Time) (Cuenta, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Cuenta{}, err
	}
	defer tx.Rollback()
	var c Cuenta
	err = tx.QueryRowContext(ctx, `SELECT id, email, name FROM cuentas WHERE google_sub = ?`, sub).Scan(&c.ID, &c.Email, &c.Name)
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx,
			`INSERT INTO cuentas (email, name, google_sub, created_at) VALUES (?, ?, ?, ?)
			 ON CONFLICT (email) DO UPDATE SET google_sub = excluded.google_sub,
			   name = CASE WHEN cuentas.name = '' THEN excluded.name ELSE cuentas.name END
			 RETURNING id, email, name`,
			email, name, sub, now.Unix()).Scan(&c.ID, &c.Email, &c.Name)
	}
	if err != nil {
		return Cuenta{}, err
	}
	return c, tx.Commit()
}

func (s store) createSession(ctx context.Context, cuentaID int64, tokenHash []byte, now time.Time) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sesiones WHERE expires_at <= ?`, now.Unix()); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sesiones (token_hash, cuenta_id, created_at, expires_at) VALUES (?, ?, ?, ?)`,
		tokenHash, cuentaID, now.Unix(), now.Add(sessionTTL).Unix())
	return err
}

// session returns the account of a live session and its expiry.
func (s store) session(ctx context.Context, tokenHash []byte, now time.Time) (Cuenta, time.Time, error) {
	var c Cuenta
	var exp int64
	err := s.db.QueryRowContext(ctx,
		`SELECT c.id, c.email, c.name, s.expires_at FROM sesiones s JOIN cuentas c ON c.id = s.cuenta_id
		 WHERE s.token_hash = ? AND s.expires_at > ?`, tokenHash, now.Unix()).Scan(&c.ID, &c.Email, &c.Name, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return Cuenta{}, time.Time{}, errNotFound
	}
	return c, time.Unix(exp, 0), err
}

func (s store) extendSession(ctx context.Context, tokenHash []byte, until time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sesiones SET expires_at = ? WHERE token_hash = ?`, until.Unix(), tokenHash)
	return err
}

func (s store) deleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sesiones WHERE token_hash = ?`, tokenHash)
	return err
}

func (s store) deleteSessions(ctx context.Context, cuentaID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sesiones WHERE cuenta_id = ?`, cuentaID)
	return err
}
