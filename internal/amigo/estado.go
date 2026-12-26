package amigo

import (
	"context"
	"net/http"
)

// fotoURL is the SQL expression for a perfil's photo URL, as the other
// features expose it: ” when there is none.
const fotoURL = `coalesce((SELECT '/api/fotos/' || f.id || '?v=' || substr(f.sha256, 1, 16) FROM fotos f WHERE f.id = p.foto_id), '')`

type persona struct {
	PerfilID int64  `json:"perfilId"`
	Nombre   string `json:"nombre"`
	Foto     string `json:"foto"`
	Color    string `json:"color"`  // avatar colour, "" when none
	Prueba   bool   `json:"prueba"` // a test account (preprod only)
}

type resultado struct {
	PerfilID int64   `json:"perfilId"`
	Nombre   string  `json:"nombre"`
	Para     persona `json:"para"`
}

type ocasionView struct {
	ID        int64  `json:"id"`
	FamiliaID int64  `json:"familiaId"`
	Nombre    string `json:"nombre"`
	Fecha     string `json:"fecha"`
}

type estado struct {
	Ocasion       ocasionView          `json:"ocasion"`
	EsAdmin       bool                 `json:"esAdmin"`
	Miembros      []persona            `json:"miembros"`
	Participantes []int64              `json:"participantes"`
	MisPerfiles   []int64              `json:"misPerfiles"`
	Votaciones    map[string]*votacion `json:"votaciones"`
	Sorteado      bool                 `json:"sorteado"`
	SorteadoAt    *int64               `json:"sorteadoAt"`
	Resultados    []resultado          `json:"resultados"`
}

func (s *Service) handleState(w http.ResponseWriter, r *http.Request, a roomAccess) {
	st, err := s.state(r.Context(), a)
	if err != nil {
		s.fail(w, "state", err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Service) state(ctx context.Context, a roomAccess) (estado, error) {
	st := estado{
		Ocasion:  ocasionView{ID: a.oid, FamiliaID: a.familia, Nombre: a.nombre, Fecha: a.fecha},
		EsAdmin:  a.admin,
		Miembros: []persona{}, Participantes: []int64{}, MisPerfiles: []int64{}, Resultados: []resultado{},
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT p.id, p.nombre, `+fotoURL+`, p.color, p.cuenta_id = ?, EXISTS (SELECT 1 FROM amigo_participantes x WHERE x.ocasion_id = ? AND x.perfil_id = p.id),
		        EXISTS (SELECT 1 FROM cuentas c WHERE c.id = p.cuenta_id AND c.prueba = 1)
		 FROM miembros m JOIN perfiles p ON p.id = m.perfil_id WHERE m.familia_id = ? ORDER BY m.joined_at, p.id`, a.cuenta, a.oid, a.familia)
	if err != nil {
		return st, err
	}
	for rows.Next() {
		var m persona
		var mine, in bool
		if err := rows.Scan(&m.PerfilID, &m.Nombre, &m.Foto, &m.Color, &mine, &in, &m.Prueba); err != nil {
			rows.Close()
			return st, err
		}
		st.Miembros = append(st.Miembros, m)
		if in {
			st.Participantes = append(st.Participantes, m.PerfilID)
			if mine {
				st.MisPerfiles = append(st.MisPerfiles, m.PerfilID)
			}
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return st, err
	}
	if st.Votaciones, err = s.votaciones(ctx, a); err != nil {
		return st, err
	}
	var at int64
	switch err := s.db.QueryRowContext(ctx, `SELECT at FROM amigo_sorteos WHERE ocasion_id = ?`, a.oid).Scan(&at); {
	case err == nil:
		st.Sorteado, st.SorteadoAt = true, &at
	case !isNoRows(err):
		return st, err
	}
	// Only the pairs of perfiles the viewer's account owns are ever read (A4).
	rows, err = s.db.QueryContext(ctx,
		`SELECT g.id, g.nombre, p.id, p.nombre, `+fotoURL+`, p.color,
		        EXISTS (SELECT 1 FROM cuentas c WHERE c.id = p.cuenta_id AND c.prueba = 1)
		 FROM amigo_parejas x JOIN perfiles g ON g.id = x.da_perfil_id AND g.cuenta_id = ?
		 JOIN perfiles p ON p.id = x.recibe_perfil_id WHERE x.ocasion_id = ? ORDER BY g.id`, a.cuenta, a.oid)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	for rows.Next() {
		var x resultado
		if err := rows.Scan(&x.PerfilID, &x.Nombre, &x.Para.PerfilID, &x.Para.Nombre, &x.Para.Foto, &x.Para.Color, &x.Para.Prueba); err != nil {
			return st, err
		}
		st.Resultados = append(st.Resultados, x)
	}
	return st, rows.Err()
}
