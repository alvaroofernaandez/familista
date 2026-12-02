package listas

import (
	"context"
	"net/http"
)

// handleCopy copies wishes from the perfil's carta in another occasion into
// this one (O5). The copies are new deseos: they carry the content and the
// stored image but never a reservation. All or nothing, and never past the
// cap of a carta.
func (s *Service) handleCopy(w http.ResponseWriter, r *http.Request, v Viewer, ocasion, perfil int64) {
	ctx := r.Context()
	if err := editableCarta(ctx, s.db, ocasion, perfil, v.CuentaID); err != nil {
		s.answer(w, "copy deseos", err)
		return
	}
	var in struct {
		Desde int64   `json:"desde"`
		IDs   []int64 `json:"ids"` // absent: the whole carta
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Desde <= 0 || in.Desde == ocasion || (in.IDs != nil && len(in.IDs) == 0) {
		writeError(w, http.StatusBadRequest, "invalid_copy")
		return
	}
	if _, err := cartaOf(ctx, s.db, in.Desde, perfil, v.CuentaID); err != nil {
		s.answer(w, "copy deseos", err)
		return
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.fail(w, "copy deseos", err)
		return
	}
	defer tx.Rollback()
	// Writing first takes the write lock, so the cap check cannot race.
	if _, err := tx.ExecContext(ctx, `UPDATE perfiles SET id = id WHERE id = ?`, perfil); err != nil {
		s.fail(w, "copy deseos", err)
		return
	}
	source, err := orderedIDs(ctx, tx, in.Desde, perfil)
	if err != nil {
		s.fail(w, "copy deseos", err)
		return
	}
	pick := source
	if in.IDs != nil {
		have := map[int64]bool{}
		for _, id := range source {
			have[id] = true
		}
		seen := map[int64]bool{}
		for _, id := range in.IDs {
			if !have[id] || seen[id] {
				writeError(w, http.StatusBadRequest, "invalid_copy")
				return
			}
			seen[id] = true
		}
		pick = in.IDs
	}
	var count, next int64
	if err := tx.QueryRowContext(ctx, `SELECT count(*), coalesce(max(posicion) + 1, 0) FROM deseos WHERE ocasion_id = ? AND perfil_id = ?`, ocasion, perfil).Scan(&count, &next); err != nil {
		s.fail(w, "copy deseos", err)
		return
	}
	if count+int64(len(pick)) > maxDeseos {
		writeError(w, http.StatusConflict, "carta_full")
		return
	}
	now := s.cfg.Now().Unix()
	for i, id := range pick {
		var copyID int64
		err := tx.QueryRowContext(ctx,
			`INSERT INTO deseos (perfil_id, ocasion_id, titulo, enlace, nota, precio_cents, ilusion, ocasion, posicion,
			                     prev_titulo, prev_imagen, prev_sitio, created_at, updated_at)
			 SELECT perfil_id, ?, titulo, enlace, nota, precio_cents, ilusion, ocasion, ?, prev_titulo, prev_imagen, prev_sitio, ?, ?
			 FROM deseos WHERE id = ? RETURNING id`, ocasion, next+int64(i), now, now, id).Scan(&copyID)
		if err == nil {
			_, err = tx.ExecContext(ctx,
				`INSERT INTO deseo_imagenes (deseo_id, tipo, datos) SELECT ?, tipo, datos FROM deseo_imagenes WHERE deseo_id = ?`, copyID, id)
		}
		if err != nil {
			s.fail(w, "copy deseos", err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		s.fail(w, "copy deseos", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int{"copiados": len(pick)})
}

// orderedIDs are the deseo ids of a carta in display order.
func orderedIDs(ctx context.Context, q querier, ocasion, perfil int64) ([]int64, error) {
	rows, err := q.QueryContext(ctx, `SELECT id FROM deseos WHERE ocasion_id = ? AND perfil_id = ? ORDER BY posicion, id`, ocasion, perfil)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
