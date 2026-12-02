package familias

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Limits of the profile fields.
const (
	maxFrase    = 120
	maxTalla    = 20
	maxItems    = 10 // entries of "me encanta" or "mejor no me regales"
	maxItem     = 60
	maxProfile  = 16 << 10
	minBirthday = 1900
)

// colors are the avatar colours: the brand ramps of web/static/css/tokens.css.
// The UI reads var(--<name>-500) and friends; "" means none chosen.
var colors = []string{"tinta", "corona", "lacre", "acebo", "ciruela", "arena"}

// The size lists of the profile form (P4); web/src/lib/tallas.ts holds the same
// ones. "" is "Prefiero no decirlo". A value outside the list is accepted only
// when it is what the perfil already has, so older free text survives a save.
var (
	tallasRopa     = append(kidSizes(), "XS", "S", "M", "L", "XL", "XXL", "XXXL")
	tallasPantalon = append(kidSizes(), euSizes(32, 56, false)...)
	tallasCalzado  = euSizes(16, 50, true)
)

// kidSizes is "2 años" to "16 años".
func kidSizes() []string {
	out := []string{}
	for n := 2; n <= 16; n++ {
		out = append(out, strconv.Itoa(n)+" años")
	}
	return out
}

// euSizes is "EU from" to "EU to", with the half sizes between when half is set.
func euSizes(from, to int, half bool) []string {
	out := []string{}
	for n := from; n <= to; n++ {
		out = append(out, "EU "+strconv.Itoa(n))
		if half && n < to {
			out = append(out, "EU "+strconv.Itoa(n)+",5")
		}
	}
	return out
}

// allowedTalla reports whether v is empty, in list or the value already stored.
func allowedTalla(v string, list []string, stored string) bool {
	return v == "" || v == stored || slices.Contains(list, v)
}

var (
	errBadProfile = errors.New("familias: invalid profile")
	errBadFoto    = errors.New("familias: invalid photo")
)

// fotoURL is the SQL expression of the URL of the photo whose id is in col,
// or ” when there is none. It mirrors fotos.URL.
func fotoURL(col string) string {
	return `coalesce((SELECT '/api/fotos/' || f.id || '?v=' || substr(f.sha256, 1, 16) FROM fotos f WHERE f.id = ` + col + `), '')`
}

// dropFoto deletes a photo that nothing points at any more.
func dropFoto(ctx context.Context, q querier, id sql.NullInt64) error {
	if !id.Valid {
		return nil
	}
	_, err := q.ExecContext(ctx,
		`DELETE FROM fotos WHERE id = ? AND NOT EXISTS (SELECT 1 FROM perfiles WHERE foto_id = fotos.id)
		   AND NOT EXISTS (SELECT 1 FROM familias WHERE portada_id = fotos.id)`, id.Int64)
	return err
}

// claimFoto checks that photo id was uploaded by cuenta and that nothing uses
// it yet, so taking it cannot strip it from another perfil or family.
func claimFoto(ctx context.Context, q querier, id, cuentaID int64) error {
	var ok bool
	err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM fotos WHERE id = ? AND cuenta_id = ?)
		   AND NOT EXISTS (SELECT 1 FROM perfiles WHERE foto_id = ?)
		   AND NOT EXISTS (SELECT 1 FROM familias WHERE portada_id = ?)`,
		id, cuentaID, id, id).Scan(&ok)
	if err == nil && !ok {
		err = errBadFoto
	}
	return err
}

// --- Profile -----------------------------------------------------------------

// access is what a viewer may do with a perfil.
type access struct {
	Nombre   string
	Editable bool
}

// perfilAccess resolves a perfil for a viewer: errNotFound unless the viewer
// owns or manages it, or shares a family with it (as listas.cartaOf does).
func perfilAccess(ctx context.Context, q querier, perfilID, cuentaID int64) (access, error) {
	var a access
	var owner int64
	var shared bool
	err := q.QueryRowContext(ctx,
		`SELECT p.nombre, p.cuenta_id, EXISTS (
		   SELECT 1 FROM miembros t JOIN miembros m ON m.familia_id = t.familia_id
		   JOIN perfiles me ON me.id = m.perfil_id AND me.propio = 1 AND me.cuenta_id = ?
		   WHERE t.perfil_id = p.id)
		 FROM perfiles p WHERE p.id = ?`, cuentaID, perfilID).Scan(&a.Nombre, &owner, &shared)
	if errors.Is(err, sql.ErrNoRows) {
		return access{}, errNotFound
	}
	if err != nil {
		return access{}, err
	}
	a.Editable = owner == cuentaID
	if !a.Editable && !shared {
		return access{}, errNotFound
	}
	return a, nil
}

type birthday struct {
	Dia  int  `json:"dia"`
	Mes  int  `json:"mes"`
	Anio *int `json:"anio"` // null when unknown
}

type profileView struct {
	PerfilID      int64     `json:"perfilId"`
	Nombre        string    `json:"nombre"`
	Editable      bool      `json:"editable"`
	Foto          string    `json:"foto"`
	Frase         string    `json:"frase"`
	Cumple        *birthday `json:"cumple"`
	TallaRopa     string    `json:"tallaRopa"`
	TallaPantalon string    `json:"tallaPantalon"`
	TallaCalzado  string    `json:"tallaCalzado"`
	MeEncanta     []string  `json:"meEncanta"`
	NoRegalar     []string  `json:"noRegalar"`
	Color         string    `json:"color"`
}

func loadProfile(ctx context.Context, q querier, perfilID int64, a access) (profileView, error) {
	pv := profileView{PerfilID: perfilID, Nombre: a.Nombre, Editable: a.Editable}
	var dia, mes, anio sql.NullInt64
	var encanta, noRegalar string
	err := q.QueryRowContext(ctx,
		`SELECT `+fotoURL("foto_id")+`, frase, cumple_dia, cumple_mes, cumple_anio, talla_ropa, talla_pantalon, talla_calzado, me_encanta, no_regalar, color
		 FROM perfiles WHERE id = ?`, perfilID).
		Scan(&pv.Foto, &pv.Frase, &dia, &mes, &anio, &pv.TallaRopa, &pv.TallaPantalon, &pv.TallaCalzado, &encanta, &noRegalar, &pv.Color)
	if err != nil {
		return pv, err
	}
	if dia.Valid && mes.Valid {
		b := birthday{Dia: int(dia.Int64), Mes: int(mes.Int64)}
		if anio.Valid {
			y := int(anio.Int64)
			b.Anio = &y
		}
		pv.Cumple = &b
	}
	pv.MeEncanta, pv.NoRegalar = []string{}, []string{}
	if err := json.Unmarshal([]byte(encanta), &pv.MeEncanta); err != nil {
		return pv, err
	}
	return pv, json.Unmarshal([]byte(noRegalar), &pv.NoRegalar)
}

func (s *Service) handleGetProfile(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "perfil")
	if !ok {
		return
	}
	ctx := r.Context()
	a, err := perfilAccess(ctx, s.db, id, v.CuentaID)
	if err != nil {
		s.answer(w, "profile access", err)
		return
	}
	pv, err := loadProfile(ctx, s.db, id, a)
	if err != nil {
		s.fail(w, "load profile", err)
		return
	}
	writeJSON(w, http.StatusOK, pv)
}

// profileInput is the body of PUT .../perfil: it replaces the whole profile.
type profileInput struct {
	FotoID        *int64    `json:"fotoId"`
	Frase         string    `json:"frase"`
	Cumple        *birthday `json:"cumple"`
	TallaRopa     string    `json:"tallaRopa"`
	TallaPantalon string    `json:"tallaPantalon"`
	TallaCalzado  string    `json:"tallaCalzado"`
	MeEncanta     []string  `json:"meEncanta"`
	NoRegalar     []string  `json:"noRegalar"`
	Color         string    `json:"color"`
}

func (s *Service) handlePutProfile(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "perfil")
	if !ok {
		return
	}
	var in profileInput
	if !readJSONLimit(w, r, &in, maxProfile) {
		return
	}
	ctx := r.Context()
	var pv profileView
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		// Start the write transaction before reading, so two saves cannot interleave.
		if _, err := tx.ExecContext(ctx, `UPDATE perfiles SET id = id WHERE id = ?`, id); err != nil {
			return err
		}
		a, err := perfilAccess(ctx, tx, id, v.CuentaID)
		if err != nil {
			return err
		}
		if !a.Editable {
			return errNotEditable
		}
		var old sql.NullInt64
		var stored [3]string
		if err := tx.QueryRowContext(ctx, `SELECT foto_id, talla_ropa, talla_pantalon, talla_calzado FROM perfiles WHERE id = ?`, id).
			Scan(&old, &stored[0], &stored[1], &stored[2]); err != nil {
			return err
		}
		clean, err := s.cleanProfile(in, stored)
		if err != nil {
			return err
		}
		if in.FotoID != nil && (!old.Valid || old.Int64 != *in.FotoID) {
			if err := claimFoto(ctx, tx, *in.FotoID, v.CuentaID); err != nil {
				return err
			}
		}
		var dia, mes, anio any
		if c := clean.Cumple; c != nil {
			dia, mes = c.Dia, c.Mes
			if c.Anio != nil {
				anio = *c.Anio
			}
		}
		encanta, _ := json.Marshal(clean.MeEncanta)
		noRegalar, _ := json.Marshal(clean.NoRegalar)
		if _, err := tx.ExecContext(ctx,
			`UPDATE perfiles SET foto_id = ?, frase = ?, cumple_dia = ?, cumple_mes = ?, cumple_anio = ?,
			   talla_ropa = ?, talla_pantalon = ?, talla_calzado = ?, me_encanta = ?, no_regalar = ?, color = ? WHERE id = ?`,
			in.FotoID, clean.Frase, dia, mes, anio, clean.TallaRopa, clean.TallaPantalon, clean.TallaCalzado, string(encanta), string(noRegalar), clean.Color, id); err != nil {
			return err
		}
		if err := dropFoto(ctx, tx, old); err != nil {
			return err
		}
		pv, err = loadProfile(ctx, tx, id, a)
		return err
	})
	if err != nil {
		s.answer(w, "save profile", err)
		return
	}
	writeJSON(w, http.StatusOK, pv)
}

// handlePutProfilePhoto sets or removes only the photo of a perfil, so picking
// one sticks at once without saving the rest of the form.
func (s *Service) handlePutProfilePhoto(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "perfil")
	if !ok {
		return
	}
	var in struct {
		FotoID *int64 `json:"fotoId"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	ctx := r.Context()
	var url string
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		// Start the write transaction before reading, so two saves cannot interleave.
		if _, err := tx.ExecContext(ctx, `UPDATE perfiles SET id = id WHERE id = ?`, id); err != nil {
			return err
		}
		a, err := perfilAccess(ctx, tx, id, v.CuentaID)
		if err != nil {
			return err
		}
		if !a.Editable {
			return errNotEditable
		}
		var old sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT foto_id FROM perfiles WHERE id = ?`, id).Scan(&old); err != nil {
			return err
		}
		if in.FotoID != nil && (!old.Valid || old.Int64 != *in.FotoID) {
			if err := claimFoto(ctx, tx, *in.FotoID, v.CuentaID); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE perfiles SET foto_id = ? WHERE id = ?`, in.FotoID, id); err != nil {
			return err
		}
		if err := dropFoto(ctx, tx, old); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, `SELECT `+fotoURL("foto_id")+` FROM perfiles WHERE id = ?`, id).Scan(&url)
	})
	if err != nil {
		s.answer(w, "save profile photo", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"foto": url})
}

var errNotEditable = errors.New("familias: profile of someone else")

// cleanProfile trims and validates the text fields of in. stored holds the
// sizes the perfil has now (ropa, pantalon, calzado): see allowedTalla.
func (s *Service) cleanProfile(in profileInput, stored [3]string) (profileInput, error) {
	var ok bool
	if in.Frase, ok = cleanText(in.Frase, maxFrase); !ok {
		return in, errBadProfile
	}
	for _, t := range []struct {
		v      *string
		list   []string
		stored string
	}{
		{&in.TallaRopa, tallasRopa, stored[0]},
		{&in.TallaPantalon, tallasPantalon, stored[1]},
		{&in.TallaCalzado, tallasCalzado, stored[2]},
	} {
		if *t.v, ok = cleanText(*t.v, maxTalla); !ok || !allowedTalla(*t.v, t.list, t.stored) {
			return in, errBadProfile
		}
	}
	var err error
	if in.MeEncanta, err = cleanItems(in.MeEncanta); err != nil {
		return in, err
	}
	if in.NoRegalar, err = cleanItems(in.NoRegalar); err != nil {
		return in, err
	}
	if in.Color != "" && !slices.Contains(colors, in.Color) {
		return in, errBadProfile
	}
	if !validBirthday(in.Cumple, s.cfg.Now().Year()) {
		return in, errBadProfile
	}
	return in, nil
}

// cleanText trims in and checks it has at most max printable characters.
func cleanText(in string, max int) (string, bool) {
	t := strings.TrimSpace(in)
	if !utf8.ValidString(t) || utf8.RuneCountInString(t) > max {
		return "", false
	}
	for _, r := range t {
		if unicode.IsControl(r) {
			return "", false
		}
	}
	return t, true
}

// cleanItems trims a list, drops blank entries and checks the limits. It
// never returns nil, so the profile always encodes as an array.
func cleanItems(in []string) ([]string, error) {
	out := []string{}
	for _, it := range in {
		t, ok := cleanText(it, maxItem)
		if !ok {
			return nil, errBadProfile
		}
		if t != "" {
			out = append(out, t)
		}
	}
	if len(out) > maxItems {
		return nil, errBadProfile
	}
	return out, nil
}

// validBirthday accepts no birthday, or a real day and month (29 February
// only with a leap or unknown year) and an optional year from minBirthday to
// thisYear.
func validBirthday(b *birthday, thisYear int) bool {
	if b == nil {
		return true
	}
	year := 2000 // a leap year: 29 February is a birthday too
	if b.Anio != nil {
		year = *b.Anio
		if year < minBirthday || year > thisYear {
			return false
		}
	}
	if b.Mes < 1 || b.Mes > 12 || b.Dia < 1 {
		return false
	}
	d := time.Date(year, time.Month(b.Mes), b.Dia, 0, 0, 0, 0, time.UTC)
	return int(d.Month()) == b.Mes && d.Day() == b.Dia
}

// --- Family cover ------------------------------------------------------------

func (s *Service) handleSetCover(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		FotoID *int64 `json:"fotoId"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	ctx := r.Context()
	var url string
	err := s.inFamilyTx(ctx, id, func(tx *sql.Tx) error {
		if _, err := adminOf(ctx, tx, id, v.CuentaID); err != nil {
			return err
		}
		if in.FotoID == nil {
			return errBadFoto
		}
		var old sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT portada_id FROM familias WHERE id = ?`, id).Scan(&old); err != nil {
			return err
		}
		if !old.Valid || old.Int64 != *in.FotoID {
			if err := claimFoto(ctx, tx, *in.FotoID, v.CuentaID); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE familias SET portada_id = ? WHERE id = ?`, *in.FotoID, id); err != nil {
			return err
		}
		if err := dropFoto(ctx, tx, old); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, `SELECT `+fotoURL("portada_id")+` FROM familias WHERE id = ?`, id).Scan(&url)
	})
	if err != nil {
		s.answer(w, "set cover", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"portada": url})
}

func (s *Service) handleRemoveCover(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	err := s.inFamilyTx(ctx, id, func(tx *sql.Tx) error {
		if _, err := adminOf(ctx, tx, id, v.CuentaID); err != nil {
			return err
		}
		var old sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT portada_id FROM familias WHERE id = ?`, id).Scan(&old); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE familias SET portada_id = NULL WHERE id = ?`, id); err != nil {
			return err
		}
		return dropFoto(ctx, tx, old)
	})
	if err != nil {
		s.answer(w, "remove cover", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
