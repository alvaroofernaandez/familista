package familias

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// Roles of a member.
const (
	rolAdmin   = "admin"
	rolMiembro = "miembro"
)

var (
	errNotFound  = errors.New("familias: not found")
	errForbidden = errors.New("familias: admins only")
	errLastAdmin = errors.New("familias: a family keeps at least one admin")
	errManaged   = errors.New("familias: a managed perfil cannot be admin")
	errOwnPerfil = errors.New("familias: the own perfil cannot be deleted")
)

// querier is what *sql.DB and *sql.Tx share.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// perfil is a row of perfiles.
type perfil struct {
	ID       int64  `json:"id"`
	Nombre   string `json:"nombre"`
	Propio   bool   `json:"propio"`
	Foto     string `json:"foto"`  // URL of the avatar photo, "" when none
	Color    string `json:"color"` // avatar colour, "" when none
	CuentaID int64  `json:"-"`
}

// membership is the viewer's own perfil in a family.
type membership struct {
	FamiliaID int64
	PerfilID  int64
	Rol       string
}

// ownPerfil returns the viewer's own perfil id, creating it on first use.
func ownPerfil(ctx context.Context, q querier, v Viewer, now time.Time) (int64, error) {
	if _, err := q.ExecContext(ctx,
		`INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, ?, 1, ?)
		 ON CONFLICT (cuenta_id) WHERE propio = 1 DO NOTHING`,
		v.CuentaID, defaultName(v), now.Unix()); err != nil {
		return 0, err
	}
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM perfiles WHERE cuenta_id = ? AND propio = 1`, v.CuentaID).Scan(&id)
	return id, err
}

// defaultName is the account's name, else the local part of its email.
func defaultName(v Viewer) string {
	if n, ok := cleanName(v.Name); ok {
		return n
	}
	local, _, _ := strings.Cut(v.Email, "@")
	if n, ok := cleanName(local); ok {
		return n
	}
	return "Yo"
}

// memberOf returns the viewer's membership of a family, or errNotFound.
func memberOf(ctx context.Context, q querier, familiaID, cuentaID int64) (membership, error) {
	m := membership{FamiliaID: familiaID}
	err := q.QueryRowContext(ctx,
		`SELECT p.id, m.rol FROM miembros m JOIN perfiles p ON p.id = m.perfil_id
		 WHERE m.familia_id = ? AND p.cuenta_id = ? AND p.propio = 1`,
		familiaID, cuentaID).Scan(&m.PerfilID, &m.Rol)
	if errors.Is(err, sql.ErrNoRows) {
		return membership{}, errNotFound
	}
	return m, err
}

// adminOf is memberOf that also requires the admin role.
func adminOf(ctx context.Context, q querier, familiaID, cuentaID int64) (membership, error) {
	m, err := memberOf(ctx, q, familiaID, cuentaID)
	if err == nil && m.Rol != rolAdmin {
		err = errForbidden
	}
	return m, err
}

// lockFamily starts the write transaction of tx on the family row, so the
// checks that follow (admin counts) cannot race another writer.
func lockFamily(ctx context.Context, tx *sql.Tx, familiaID int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE familias SET id = id WHERE id = ?`, familiaID)
	return err
}

func countAdmins(ctx context.Context, q querier, familiaID int64) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM miembros WHERE familia_id = ? AND rol = 'admin'`, familiaID).Scan(&n)
	return n, err
}

// countAccounts counts the accounts with their own perfil in a family.
func countAccounts(ctx context.Context, q querier, familiaID int64) (int, error) {
	var n int
	err := q.QueryRowContext(ctx,
		`SELECT count(*) FROM miembros m JOIN perfiles p ON p.id = m.perfil_id WHERE m.familia_id = ? AND p.propio = 1`,
		familiaID).Scan(&n)
	return n, err
}

// leave takes the account and every perfil it manages out of a family. The
// last admin cannot leave while other accounts remain; the last account
// leaving deletes the family.
func leave(ctx context.Context, tx *sql.Tx, m membership, cuentaID int64) error {
	accounts, err := countAccounts(ctx, tx, m.FamiliaID)
	if err != nil {
		return err
	}
	if accounts <= 1 {
		_, err := tx.ExecContext(ctx, `DELETE FROM familias WHERE id = ?`, m.FamiliaID)
		return err
	}
	if m.Rol == rolAdmin {
		admins, err := countAdmins(ctx, tx, m.FamiliaID)
		if err != nil {
			return err
		}
		if admins <= 1 {
			return errLastAdmin
		}
	}
	return removeAccount(ctx, tx, m.FamiliaID, cuentaID)
}

// removeAccount deletes from a family every perfil the account owns or manages,
// plus what ties them to its occasions: their birthday occasions, participation
// in amigo draws not yet made and the account's reservations on the family's wishes.
func removeAccount(ctx context.Context, tx *sql.Tx, familiaID, cuentaID int64) error {
	for _, q := range []string{
		`DELETE FROM ocasiones
		 WHERE familia_id = ?2 AND tipo = 'cumple' AND perfil_id IN (SELECT id FROM perfiles WHERE cuenta_id = ?1)`,
		`DELETE FROM amigo_participantes
		 WHERE perfil_id IN (SELECT id FROM perfiles WHERE cuenta_id = ?1)
		   AND ocasion_id IN (SELECT id FROM ocasiones WHERE familia_id = ?2)
		   AND ocasion_id NOT IN (SELECT ocasion_id FROM amigo_sorteos)`,
		`DELETE FROM reservas
		 WHERE cuenta_id = ?1
		   AND deseo_id IN (SELECT d.id FROM deseos d JOIN ocasiones o ON o.id = d.ocasion_id WHERE o.familia_id = ?2)`,
		`DELETE FROM miembros WHERE familia_id = ?2 AND perfil_id IN (SELECT id FROM perfiles WHERE cuenta_id = ?1)`,
	} {
		if _, err := tx.ExecContext(ctx, q, cuentaID, familiaID); err != nil {
			return err
		}
	}
	return nil
}

// resetDraws undoes every amigo draw that involves the perfiles selected by
// the subquery (one placeholder, bound to arg), so the admin can draw again.
// It must run before those perfiles are deleted, as that would leave a broken chain.
func resetDraws(ctx context.Context, tx *sql.Tx, perfiles string, arg int64) error {
	for _, t := range []string{"amigo_parejas", "amigo_sorteos"} {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM `+t+` WHERE ocasion_id IN (SELECT ocasion_id FROM amigo_participantes WHERE perfil_id IN (`+perfiles+`))`, arg); err != nil {
			return err
		}
	}
	return nil
}

// familyMember returns the perfil of a family member, or errNotFound.
func familyMember(ctx context.Context, q querier, familiaID, perfilID int64) (perfil, string, error) {
	var p perfil
	var rol string
	err := q.QueryRowContext(ctx,
		`SELECT p.id, p.nombre, p.propio, p.cuenta_id, m.rol FROM miembros m JOIN perfiles p ON p.id = m.perfil_id
		 WHERE m.familia_id = ? AND m.perfil_id = ?`, familiaID, perfilID).Scan(&p.ID, &p.Nombre, &p.Propio, &p.CuentaID, &rol)
	if errors.Is(err, sql.ErrNoRows) {
		return perfil{}, "", errNotFound
	}
	return p, rol, err
}

// invite is an active invite and what the join page shows of it.
type invite struct {
	ID          int64
	FamiliaID   int64
	Code        string
	Familia     string
	InvitadoPor string
	Miembros    int
	ExpiresAt   time.Time
}

// activeInvite resolves a live (not expired, not revoked) invite by code.
func activeInvite(ctx context.Context, q querier, code string, now time.Time) (invite, error) {
	var in invite
	var exp int64
	err := q.QueryRowContext(ctx,
		`SELECT i.id, i.familia_id, i.code, f.nombre, coalesce(p.nombre, ''), i.expires_at,
		        (SELECT count(*) FROM miembros WHERE familia_id = f.id)
		 FROM invitaciones i JOIN familias f ON f.id = i.familia_id LEFT JOIN perfiles p ON p.id = i.perfil_id
		 WHERE i.code = ? AND i.revoked_at IS NULL AND i.expires_at > ?`,
		code, now.Unix()).Scan(&in.ID, &in.FamiliaID, &in.Code, &in.Familia, &in.InvitadoPor, &exp, &in.Miembros)
	if errors.Is(err, sql.ErrNoRows) {
		return invite{}, errNotFound
	}
	in.ExpiresAt = time.Unix(exp, 0)
	return in, err
}

// familyInvite returns the live invite of a family, or errNotFound.
func familyInvite(ctx context.Context, q querier, familiaID int64, now time.Time) (invite, error) {
	var code string
	err := q.QueryRowContext(ctx,
		`SELECT code FROM invitaciones WHERE familia_id = ? AND revoked_at IS NULL AND expires_at > ?
		 ORDER BY id DESC LIMIT 1`, familiaID, now.Unix()).Scan(&code)
	if errors.Is(err, sql.ErrNoRows) {
		return invite{}, errNotFound
	}
	if err != nil {
		return invite{}, err
	}
	return activeInvite(ctx, q, code, now)
}

func revokeInvites(ctx context.Context, q querier, familiaID int64, now time.Time) error {
	_, err := q.ExecContext(ctx, `UPDATE invitaciones SET revoked_at = ? WHERE familia_id = ? AND revoked_at IS NULL`, now.Unix(), familiaID)
	return err
}

// ForgetAccount takes a cuenta about to be deleted out of every family, inside
// the deleting transaction: the oldest remaining account becomes admin if none
// is left, and a family with no accounts left is deleted.
func ForgetAccount(ctx context.Context, tx *sql.Tx, cuentaID int64) error {
	if err := resetDraws(ctx, tx, `SELECT id FROM perfiles WHERE cuenta_id = ?`, cuentaID); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx,
		`SELECT DISTINCT m.familia_id FROM miembros m JOIN perfiles p ON p.id = m.perfil_id WHERE p.cuenta_id = ?`, cuentaID)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if err := removeAccount(ctx, tx, id, cuentaID); err != nil {
			return err
		}
		accounts, err := countAccounts(ctx, tx, id)
		if err != nil {
			return err
		}
		if accounts == 0 {
			if _, err := tx.ExecContext(ctx, `DELETE FROM familias WHERE id = ?`, id); err != nil {
				return err
			}
			continue
		}
		admins, err := countAdmins(ctx, tx, id)
		if err != nil {
			return err
		}
		if admins > 0 {
			continue
		}
		// Admins are own perfiles only; the oldest by join time (then id) wins.
		if _, err := tx.ExecContext(ctx,
			`UPDATE miembros SET rol = 'admin' WHERE familia_id = ? AND perfil_id = (
			   SELECT m.perfil_id FROM miembros m JOIN perfiles p ON p.id = m.perfil_id
			   WHERE m.familia_id = ? AND p.propio = 1 ORDER BY m.joined_at, m.perfil_id LIMIT 1)`, id, id); err != nil {
			return err
		}
	}
	return nil
}
