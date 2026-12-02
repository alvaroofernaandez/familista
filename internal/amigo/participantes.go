package amigo

import "net/http"

// editable answers 409 and returns false once the occasion has been drawn:
// participants and polls are locked from then on.
func (s *Service) editable(w http.ResponseWriter, r *http.Request, oid int64) bool {
	locked, err := drawn(r.Context(), s.db, oid)
	if err != nil {
		s.fail(w, "lock check", err)
		return false
	}
	if locked {
		writeError(w, http.StatusConflict, "already_drawn")
	}
	return !locked
}

// handleAddParticipant adds a family member to the draw (idempotent).
func (s *Service) handleAddParticipant(w http.ResponseWriter, r *http.Request, a roomAccess) {
	pid, ok := pathID(w, r, "pid")
	if !ok || !s.editable(w, r, a.oid) {
		return
	}
	res, err := s.db.ExecContext(r.Context(),
		`INSERT INTO amigo_participantes (ocasion_id, perfil_id)
		 SELECT ?, perfil_id FROM miembros WHERE familia_id = ? AND perfil_id = ? ON CONFLICT DO NOTHING`, a.oid, a.familia, pid)
	if err != nil {
		s.fail(w, "add participant", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var member int
		s.db.QueryRowContext(r.Context(), `SELECT count(*) FROM miembros WHERE familia_id = ? AND perfil_id = ?`, a.familia, pid).Scan(&member)
		if member == 0 {
			writeError(w, http.StatusNotFound, "not_found")
			return
		}
	}
	s.notify(a.oid, "participantes")
	w.WriteHeader(http.StatusNoContent)
}

// handleRemoveParticipant removes a participant; their votes go with them.
func (s *Service) handleRemoveParticipant(w http.ResponseWriter, r *http.Request, a roomAccess) {
	pid, ok := pathID(w, r, "pid")
	if !ok || !s.editable(w, r, a.oid) {
		return
	}
	if _, err := s.db.ExecContext(r.Context(), `DELETE FROM amigo_participantes WHERE ocasion_id = ? AND perfil_id = ?`, a.oid, pid); err != nil {
		s.fail(w, "remove participant", err)
		return
	}
	s.notify(a.oid, "participantes")
	w.WriteHeader(http.StatusNoContent)
}
