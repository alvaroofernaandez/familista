package listas

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// legacyOcasion is the occasion the old perfil-scoped routes stand for: the
// "Lista general" of the perfil's first family or, if there is none, the
// earliest occasion of that family that admits the perfil's carta. When the
// family has no such occasion yet, "Lista general" is created.
// Legacy: removed in O-6 with its frontend callers.
func legacyOcasion(ctx context.Context, q querier, perfilID int64, now time.Time) (int64, error) {
	var familia sql.NullInt64
	if err := q.QueryRowContext(ctx, `SELECT min(familia_id) FROM miembros WHERE perfil_id = ?`, perfilID).Scan(&familia); err != nil {
		return 0, err
	}
	if !familia.Valid {
		return 0, errNotFound
	}
	var id int64
	err := q.QueryRowContext(ctx,
		`SELECT id FROM ocasiones WHERE familia_id = ? AND (tipo = 'grupo' OR perfil_id = ?)
		 ORDER BY (nombre = 'Lista general' AND tipo = 'grupo') DESC, created_at, id LIMIT 1`,
		familia.Int64, perfilID).Scan(&id)
	if !errors.Is(err, sql.ErrNoRows) {
		return id, err
	}
	err = q.QueryRowContext(ctx,
		`INSERT INTO ocasiones (familia_id, nombre, fecha, anual, tipo, created_at) VALUES (?, 'Lista general', ?, 0, 'grupo', ?) RETURNING id`,
		familia.Int64, now.Format("2006-01-02"), now.Unix()).Scan(&id)
	return id, err
}
