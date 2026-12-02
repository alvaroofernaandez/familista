package listas

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"
)

// legacy adapts a cartaHandler to the old /api/perfiles/{perfil}/… routes: it
// answers for the perfil's legacyOcasion once the viewer is known to see the
// perfil.
// Legacy: removed in O-6 with its frontend callers.
func (s *Service) legacy(h cartaHandler) func(http.ResponseWriter, *http.Request, Viewer) {
	return func(w http.ResponseWriter, r *http.Request, v Viewer) {
		perfil, ok := pathID(w, r, "perfil")
		if !ok {
			return
		}
		ctx := r.Context()
		oc, err := legacyOcasion(ctx, s.db, perfil, v.CuentaID, s.cfg.Now())
		if err != nil {
			s.answer(w, "resolve occasion", err)
			return
		}
		h(w, r, v, oc, perfil)
	}
}

// legacyOcasion is the occasion the old perfil-scoped routes stand for: the
// "Lista general" of the perfil's first family or, if there is none, the
// earliest occasion of that family that admits the perfil's carta. When the
// family has no such occasion yet, "Lista general" is created.
// Legacy: removed in O-6 with its frontend callers.
func legacyOcasion(ctx context.Context, q querier, perfilID, cuentaID int64, now time.Time) (int64, error) {
	// Only a viewer who may see the perfil can have anything created for it.
	var visible bool
	if err := q.QueryRowContext(ctx,
		`SELECT p.cuenta_id = ? OR EXISTS (
		   SELECT 1 FROM miembros t JOIN miembros m ON m.familia_id = t.familia_id
		   JOIN perfiles me ON me.id = m.perfil_id AND me.propio = 1 AND me.cuenta_id = ?
		   WHERE t.perfil_id = p.id) FROM perfiles p WHERE p.id = ?`, cuentaID, cuentaID, perfilID).Scan(&visible); errors.Is(err, sql.ErrNoRows) || (err == nil && !visible) {
		return 0, errNotFound
	} else if err != nil {
		return 0, err
	}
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
