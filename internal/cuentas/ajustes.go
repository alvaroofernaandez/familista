package cuentas

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/alvaroofernaandez/familista/internal/email"
	"github.com/alvaroofernaandez/familista/internal/mail"
)

// preferenceOptions is the allowlist of personalisation (D6): the JSON key,
// the column it lives in and the values accepted. The first value is the
// default and must match the column default of migration 0004.
var preferenceOptions = []struct {
	key, column string
	values      []string
}{
	{"theme", "theme", []string{"system", "light", "dark"}},
	{"accent", "accent", []string{"tinta", "lacre", "acebo", "ciruela"}},
	{"textSize", "text_size", []string{"m", "s", "l", "xl"}},
	{"density", "density", []string{"comfortable", "compact"}},
	{"font", "font", []string{"default", "easy"}},
	{"headings", "headings", []string{"handwritten", "plain"}},
	{"motion", "motion", []string{"system", "reduce"}},
	{"contrast", "contrast", []string{"system", "more"}},
}

// deleteConfirmation is the word the person types to delete the account.
const deleteConfirmation = "borrar"

func defaultPreferences() map[string]string {
	out := make(map[string]string, len(preferenceOptions))
	for _, o := range preferenceOptions {
		out[o.key] = o.values[0]
	}
	return out
}

func (s *Service) handlePreferences(w http.ResponseWriter, r *http.Request) {
	c, ok := s.Authenticate(w, r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	p, err := s.store.preferences(r.Context(), c.ID)
	if err != nil {
		s.fail(w, "preferences", err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Service) handleSavePreferences(w http.ResponseWriter, r *http.Request) {
	c, ok := s.Authenticate(w, r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	var raw json.RawMessage
	if !readJSON(w, r, &raw) {
		return
	}
	var in map[string]string
	if err := json.Unmarshal(raw, &in); err != nil || !validPreferences(in) {
		writeError(w, http.StatusBadRequest, "invalid_preferences")
		return
	}
	p, err := s.store.savePreferences(r.Context(), c.ID, in)
	if err != nil {
		s.fail(w, "save preferences", err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// validPreferences reports whether every key and value is in the allowlist.
func validPreferences(in map[string]string) bool {
	if len(in) == 0 {
		return false
	}
	for k, v := range in {
		known := false
		for _, o := range preferenceOptions {
			if o.key == k {
				known = true
				if !contains(o.values, v) {
					return false
				}
			}
		}
		if !known {
			return false
		}
	}
	return true
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// crossOrigin refuses unsafe requests that a browser marks as cross-site. The
// app handler applies it to every route; account deletion checks it again
// because nothing here must depend on how the service is mounted.
var crossOrigin = http.NewCrossOriginProtection()

func (s *Service) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	if err := crossOrigin.Check(r); err != nil {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	c, ok := s.Authenticate(w, r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	var in struct{ Confirm string }
	if !readJSON(w, r, &in) {
		return
	}
	if strings.ToLower(strings.TrimSpace(in.Confirm)) != deleteConfirmation {
		writeError(w, http.StatusBadRequest, "confirmation_required")
		return
	}
	if err := s.store.deleteAccount(r.Context(), c, s.cfg.BeforeDelete); err != nil {
		s.fail(w, "delete account", err)
		return
	}
	s.clearSessionCookie(w)
	s.sayGoodbye(r.Context(), c)
	w.WriteHeader(http.StatusNoContent)
}

// sayGoodbye is best effort: the account is already gone.
func (s *Service) sayGoodbye(ctx context.Context, c Cuenta) {
	name := c.Name
	if name == "" {
		name, _, _ = strings.Cut(c.Email, "@")
	}
	msg, err := email.Render(email.KindAccountDeleted, email.AccountDeleted{Name: name})
	if err == nil {
		err = s.mail.Send(ctx, mail.Message{To: c.Email, Subject: msg.Subject, Text: msg.Text, HTML: msg.HTML})
	}
	if err != nil {
		s.log.Error("send goodbye", "err", err)
	}
}

func (s store) preferences(ctx context.Context, cuentaID int64) (map[string]string, error) {
	p := defaultPreferences()
	vals := make([]string, len(preferenceOptions))
	dest := make([]any, len(vals))
	cols := make([]string, len(vals))
	for i, o := range preferenceOptions {
		dest[i], cols[i] = &vals[i], o.column
	}
	err := s.db.QueryRowContext(ctx,
		`SELECT `+strings.Join(cols, ", ")+` FROM preferencias WHERE cuenta_id = ?`, cuentaID).Scan(dest...)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	for i, o := range preferenceOptions {
		p[o.key] = vals[i]
	}
	return p, nil
}

// savePreferences merges the (already validated) changes into the stored
// preferences and returns the result.
func (s store) savePreferences(ctx context.Context, cuentaID int64, changes map[string]string) (map[string]string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO preferencias (cuenta_id) VALUES (?) ON CONFLICT DO NOTHING`, cuentaID); err != nil {
		return nil, err
	}
	for _, o := range preferenceOptions {
		v, ok := changes[o.key]
		if !ok {
			continue
		}
		// o.column comes from the allowlist above, never from the request.
		if _, err := tx.ExecContext(ctx, `UPDATE preferencias SET `+o.column+` = ? WHERE cuenta_id = ?`, v, cuentaID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.preferences(ctx, cuentaID)
}

// deleteAccount removes the cuenta; its sessions, preferences and suggestions
// go with it through ON DELETE CASCADE, and its pending sign-in rows (which
// reference the email, not the cuenta) are deleted here.
//
// before lets other features (families) clean up in the same transaction.
func (s store) deleteAccount(ctx context.Context, c Cuenta, before func(context.Context, *sql.Tx, int64) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if before != nil {
		if err := before(ctx, tx, c.ID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM login_tokens WHERE email = ?`, c.Email); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM cuentas WHERE id = ?`, c.ID); err != nil {
		return err
	}
	return tx.Commit()
}
