package familias

import (
	"database/sql"
	"net/http"
)

// pruebasPerCall is how many test members one call adds.
const pruebasPerCall = 3

// handleAddPruebas fills a family with test members (preprod only): each is a
// fresh test cuenta with its own perfil, joined as a normal member the same way
// an invite join does it. Admins only.
func (s *Service) handleAddPruebas(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	names := []string{}
	err := s.inFamilyTx(ctx, id, func(tx *sql.Tx) error {
		if _, err := adminOf(ctx, tx, id, v.CuentaID); err != nil {
			return err
		}
		now := s.cfg.Now()
		for range pruebasPerCall {
			cuenta, email, name, err := s.cfg.NewPrueba(ctx, tx, now)
			if err != nil {
				return err
			}
			own, err := ownPerfil(ctx, tx, Viewer{CuentaID: cuenta, Name: name, Email: email}, now)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO miembros (familia_id, perfil_id, rol, joined_at) VALUES (?, ?, 'miembro', ?)`,
				id, own, now.Unix()); err != nil {
				return err
			}
			names = append(names, name)
		}
		return nil
	})
	if err != nil {
		s.answer(w, "add test members", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"miembros": names})
}
