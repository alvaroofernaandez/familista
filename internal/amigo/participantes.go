package amigo

import (
	"context"
	"database/sql"
	"net/http"
)

// refusal returns the conflict code that locks a write, or "": the occasion
// drawn (when drawLocks) or the poll of tipo closed (when tipo is set). Call it
// inside the writing transaction so the check and the write are one step.
func refusal(ctx context.Context, tx *sql.Tx, oid int64, tipo string, drawLocks bool) (string, error) {
	if drawLocks {
		if locked, err := drawn(ctx, tx, oid); err != nil || locked {
			return "already_drawn", err
		}
	}
	if tipo == "" {
		return "", nil
	}
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM amigo_cierres WHERE ocasion_id = ? AND tipo = ?`, oid, tipo).Scan(&n); err != nil || n > 0 {
		return "closed", err
	}
	return "", nil
}

// guarded runs write in one transaction unless refusal gives a conflict code,
// which it returns (nothing is written then).
func (s *Service) guarded(ctx context.Context, oid int64, tipo string, drawLocks bool, write func(*sql.Tx) error) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if code, err := refusal(ctx, tx, oid, tipo, drawLocks); err != nil || code != "" {
		return code, err
	}
	if err := write(tx); err != nil {
		return "", err
	}
	return "", tx.Commit()
}

// handleAddParticipant adds a family member to the draw (idempotent).
func (s *Service) handleAddParticipant(w http.ResponseWriter, r *http.Request, a roomAccess) {
	pid, ok := pathID(w, r, "pid")
	if !ok {
		return
	}
	ctx := r.Context()
	member := true
	code, err := s.guarded(ctx, a.oid, "", true, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO amigo_participantes (ocasion_id, perfil_id)
			 SELECT ?, perfil_id FROM miembros WHERE familia_id = ? AND perfil_id = ? ON CONFLICT DO NOTHING`, a.oid, a.familia, pid)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			var count int
			tx.QueryRowContext(ctx, `SELECT count(*) FROM miembros WHERE familia_id = ? AND perfil_id = ?`, a.familia, pid).Scan(&count)
			member = count > 0
		}
		return nil
	})
	switch {
	case err != nil:
		s.fail(w, "add participant", err)
	case code != "":
		writeError(w, http.StatusConflict, code)
	case !member:
		writeError(w, http.StatusNotFound, "not_found")
	default:
		s.notify(a.oid, "participantes")
		w.WriteHeader(http.StatusNoContent)
	}
}

// handleRemoveParticipant removes a participant; their votes go with them.
func (s *Service) handleRemoveParticipant(w http.ResponseWriter, r *http.Request, a roomAccess) {
	pid, ok := pathID(w, r, "pid")
	if !ok {
		return
	}
	ctx := r.Context()
	code, err := s.guarded(ctx, a.oid, "", true, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM amigo_participantes WHERE ocasion_id = ? AND perfil_id = ?`, a.oid, pid)
		return err
	})
	switch {
	case err != nil:
		s.fail(w, "remove participant", err)
	case code != "":
		writeError(w, http.StatusConflict, code)
	default:
		s.notify(a.oid, "participantes")
		w.WriteHeader(http.StatusNoContent)
	}
}
