package amigo

import (
	"context"
	"encoding/json"
	"net/http"
)

// minParticipants is the smallest draw: with two, each would know the other's pair.
const minParticipants = 3

// derange returns, for each index, the index it gives to: a random cyclic
// permutation (Sattolo), so nobody draws themselves and the loop always ends,
// whatever rnd returns. rnd(n) is uniform in [0, n).
func derange(n int, rnd func(int) int) []int {
	to := make([]int, n)
	for i := range to {
		to[i] = i
	}
	for i := n - 1; i > 0; i-- {
		j := rnd(i)
		to[i], to[j] = to[j], to[i]
	}
	return to
}

// drawBody is the draw request: rehacer confirms redrawing a drawn occasion.
type drawBody struct {
	Rehacer bool `json:"rehacer"`
}

func (s *Service) handleDraw(w http.ResponseWriter, r *http.Request, a roomAccess) {
	var in drawBody
	if r.ContentLength != 0 && !readJSON(w, r, &in) {
		return
	}
	at := s.cfg.Now().Unix()
	code, err := s.draw(r.Context(), a.oid, in.Rehacer, at)
	switch {
	case err != nil:
		s.fail(w, "draw", err)
	case code != "":
		writeError(w, http.StatusConflict, code)
	default:
		data, _ := json.Marshal(map[string]int64{"at": at})
		s.hub.publish(a.oid, "sorteo", data)
		writeJSON(w, http.StatusOK, map[string]int64{"at": at})
	}
}

// draw stores a new set of pairs. The sorteos row is claimed first, so two
// concurrent draws cannot both pass the "already drawn" check. It returns a
// conflict code instead of an error for the expected refusals.
func (s *Service) draw(ctx context.Context, oid int64, redo bool, at int64) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT INTO amigo_sorteos (ocasion_id, at) VALUES (?, ?) ON CONFLICT DO NOTHING`, oid, at)
	if err != nil {
		return "", err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if !redo {
			return "already_drawn", nil
		}
		if _, err := tx.ExecContext(ctx, `UPDATE amigo_sorteos SET at = ? WHERE ocasion_id = ?`, at, oid); err != nil {
			return "", err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM amigo_parejas WHERE ocasion_id = ?`, oid); err != nil {
			return "", err
		}
	}
	// A perfil that left the family keeps its participation in a drawn occasion; a redo must not pair it.
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM amigo_participantes WHERE ocasion_id = ? AND perfil_id NOT IN
		 (SELECT m.perfil_id FROM miembros m JOIN ocasiones o ON o.familia_id = m.familia_id WHERE o.id = ?)`, oid, oid); err != nil {
		return "", err
	}
	rows, err := tx.QueryContext(ctx, `SELECT perfil_id FROM amigo_participantes WHERE ocasion_id = ? ORDER BY perfil_id`, oid)
	if err != nil {
		return "", err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return "", err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	if len(ids) < minParticipants {
		return "not_enough_participants", nil // the deferred rollback also releases the claim
	}
	for from, to := range derange(len(ids), s.cfg.Rand) {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO amigo_parejas (ocasion_id, da_perfil_id, recibe_perfil_id) VALUES (?, ?, ?)`, oid, ids[from], ids[to]); err != nil {
			return "", err
		}
	}
	return "", tx.Commit()
}
