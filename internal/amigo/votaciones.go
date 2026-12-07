package amigo

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

const (
	tipoPresupuesto = "presupuesto"
	tipoFecha       = "fecha"
	maxEuros        = 10000
	maxYear         = 2200
	dateFmt         = "2006-01-02"
)

func validTipo(t string) bool { return t == tipoPresupuesto || t == tipoFecha }

// cleanValor validates and normalises an option: whole euros ("020" -> "20")
// for a budget, a calendar day from today on for a date.
func (s *Service) cleanValor(tipo, valor string) (string, bool) {
	if tipo == tipoPresupuesto {
		if len(valor) == 0 || len(valor) > 5 {
			return "", false
		}
		for _, c := range valor {
			if c < '0' || c > '9' {
				return "", false
			}
		}
		n, err := strconv.Atoi(valor)
		if err != nil || n < 1 || n > maxEuros {
			return "", false
		}
		return strconv.Itoa(n), true
	}
	d, err := time.Parse(dateFmt, valor)
	now := s.cfg.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if err != nil || d.Before(today) || d.Year() > maxYear {
		return "", false
	}
	return valor, true
}

// participant tells whether the account owns perfil, as a participant.
func (s *Service) participant(ctx context.Context, oid, cuenta, perfil int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT count(*) FROM amigo_participantes x JOIN perfiles p ON p.id = x.perfil_id
		 WHERE x.ocasion_id = ? AND p.cuenta_id = ? AND (? = 0 OR p.id = ?)`, oid, cuenta, perfil, perfil).Scan(&n)
	return n > 0, err
}

// open answers 409 and returns false when the occasion is drawn or the poll closed.
func (s *Service) open(w http.ResponseWriter, r *http.Request, oid int64, tipo string) bool {
	if !s.editable(w, r, oid) {
		return false
	}
	return s.pollOpen(w, r, oid, tipo)
}

// pollOpen answers 409 and returns false when the poll is closed.
func (s *Service) pollOpen(w http.ResponseWriter, r *http.Request, oid int64, tipo string) bool {
	var n int
	if err := s.db.QueryRowContext(r.Context(), `SELECT count(*) FROM amigo_cierres WHERE ocasion_id = ? AND tipo = ?`, oid, tipo).Scan(&n); err != nil {
		s.fail(w, "poll state", err)
		return false
	}
	if n > 0 {
		writeError(w, http.StatusConflict, "closed")
	}
	return n == 0
}

type opcionBody struct {
	Tipo  string `json:"tipo"`
	Valor string `json:"valor"`
}

func (s *Service) handleAddOption(w http.ResponseWriter, r *http.Request, a roomAccess) {
	var in opcionBody
	if !readJSON(w, r, &in) {
		return
	}
	if !validTipo(in.Tipo) {
		writeError(w, http.StatusBadRequest, "invalid_tipo")
		return
	}
	ctx := r.Context()
	if ok, err := s.participant(ctx, a.oid, a.cuenta, 0); err != nil {
		s.fail(w, "add option", err)
		return
	} else if !ok {
		writeError(w, http.StatusForbidden, "not_participant")
		return
	}
	valor, ok := s.cleanValor(in.Tipo, in.Valor)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_valor")
		return
	}
	if !s.open(w, r, a.oid, in.Tipo) {
		return
	}
	var id int64
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO amigo_opciones (ocasion_id, tipo, valor, created_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING RETURNING id`,
		a.oid, in.Tipo, valor, s.cfg.Now().Unix()).Scan(&id)
	switch {
	case isNoRows(err):
		writeError(w, http.StatusConflict, "duplicate")
	case err != nil:
		s.fail(w, "add option", err)
	default:
		s.notify(a.oid, "opciones")
		writeJSON(w, http.StatusCreated, opcion{ID: id, Valor: valor})
	}
}

type votoBody struct {
	Tipo     string `json:"tipo"`
	OpcionID int64  `json:"opcionId"`
	PerfilID int64  `json:"perfilId"`
}

func (s *Service) handleVote(w http.ResponseWriter, r *http.Request, a roomAccess) {
	var in votoBody
	if !readJSON(w, r, &in) {
		return
	}
	if !validTipo(in.Tipo) || in.PerfilID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_vote")
		return
	}
	ctx := r.Context()
	if ok, err := s.participant(ctx, a.oid, a.cuenta, in.PerfilID); err != nil {
		s.fail(w, "vote", err)
		return
	} else if !ok {
		writeError(w, http.StatusForbidden, "not_participant")
		return
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM amigo_opciones WHERE id = ? AND ocasion_id = ? AND tipo = ?`,
		in.OpcionID, a.oid, in.Tipo).Scan(&n); err != nil {
		s.fail(w, "vote", err)
		return
	} else if n == 0 {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if !s.open(w, r, a.oid, in.Tipo) {
		return
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO amigo_votos (ocasion_id, tipo, perfil_id, opcion_id) VALUES (?, ?, ?, ?)
		 ON CONFLICT (ocasion_id, tipo, perfil_id) DO UPDATE SET opcion_id = excluded.opcion_id`,
		a.oid, in.Tipo, in.PerfilID, in.OpcionID); err != nil {
		s.fail(w, "vote", err)
		return
	}
	s.notify(a.oid, "votos")
	w.WriteHeader(http.StatusNoContent)
}

type cerrarBody struct {
	Tipo string `json:"tipo"`
}

func (s *Service) handleClose(w http.ResponseWriter, r *http.Request, a roomAccess) {
	var in cerrarBody
	if !readJSON(w, r, &in) {
		return
	}
	if !validTipo(in.Tipo) {
		writeError(w, http.StatusBadRequest, "invalid_tipo")
		return
	}
	if !s.pollOpen(w, r, a.oid, in.Tipo) { // closing stays allowed after the draw
		return
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.fail(w, "close poll", err)
		return
	}
	defer tx.Rollback()
	// Most votes; a tie goes to the lower amount or the earlier day.
	var win int64
	var valor string
	err = tx.QueryRowContext(ctx,
		`SELECT o.id, o.valor FROM amigo_opciones o JOIN amigo_votos v ON v.opcion_id = o.id
		 WHERE o.ocasion_id = ? AND o.tipo = ? GROUP BY o.id
		 ORDER BY count(*) DESC, CASE WHEN o.tipo = 'presupuesto' THEN CAST(o.valor AS INTEGER) END, o.valor LIMIT 1`,
		a.oid, in.Tipo).Scan(&win, &valor)
	if isNoRows(err) {
		writeError(w, http.StatusConflict, "no_votes")
		return
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO amigo_cierres (ocasion_id, tipo, opcion_id) VALUES (?, ?, ?)`, a.oid, in.Tipo, win)
	}
	if err == nil && in.Tipo == tipoFecha {
		_, err = tx.ExecContext(ctx, `UPDATE ocasiones SET fecha = ? WHERE id = ?`, valor, a.oid)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		s.fail(w, "close poll", err)
		return
	}
	s.notify(a.oid, "cerrada")
	writeJSON(w, http.StatusOK, map[string]int64{"ganadora": win})
}

type opcion struct {
	ID    int64  `json:"id"`
	Valor string `json:"valor"`
	Votos int    `json:"votos"`
}

type votacion struct {
	Opciones []opcion         `json:"opciones"`
	MisVotos map[string]int64 `json:"misVotos"` // perfilId -> opcionId, for the viewer's own perfiles
	Cerrada  bool             `json:"cerrada"`
	Ganadora *int64           `json:"ganadora"`
}

func (s *Service) votaciones(ctx context.Context, a roomAccess) (map[string]*votacion, error) {
	out := map[string]*votacion{}
	for _, t := range []string{tipoPresupuesto, tipoFecha} {
		out[t] = &votacion{Opciones: []opcion{}, MisVotos: map[string]int64{}}
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT o.tipo, o.id, o.valor, (SELECT count(*) FROM amigo_votos v WHERE v.opcion_id = o.id)
		 FROM amigo_opciones o WHERE o.ocasion_id = ?
		 ORDER BY CASE WHEN o.tipo = 'presupuesto' THEN CAST(o.valor AS INTEGER) END, o.valor, o.id`, a.oid)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var t string
		var o opcion
		if err := rows.Scan(&t, &o.ID, &o.Valor, &o.Votos); err != nil {
			rows.Close()
			return nil, err
		}
		out[t].Opciones = append(out[t].Opciones, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = s.db.QueryContext(ctx,
		`SELECT v.tipo, v.perfil_id, v.opcion_id FROM amigo_votos v JOIN perfiles p ON p.id = v.perfil_id
		 WHERE v.ocasion_id = ? AND p.cuenta_id = ?`, a.oid, a.cuenta)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var t string
		var perfil, opt int64
		if err := rows.Scan(&t, &perfil, &opt); err != nil {
			rows.Close()
			return nil, err
		}
		out[t].MisVotos[strconv.FormatInt(perfil, 10)] = opt
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = s.db.QueryContext(ctx, `SELECT tipo, opcion_id FROM amigo_cierres WHERE ocasion_id = ?`, a.oid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var t string
		var win int64
		if err := rows.Scan(&t, &win); err != nil {
			return nil, err
		}
		out[t].Cerrada, out[t].Ganadora = true, &win
	}
	return out, rows.Err()
}
