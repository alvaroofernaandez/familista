// Package ocasiones is the occasions feature: dated events of a family
// (birthdays, Christmas) and the reminder emails sent ahead of them.
//
// Who may do what: every member of a family sees its occasions; only admins
// create, edit or delete them (403 for other members). Anyone outside the
// family gets 404 on every route, as if the family did not exist.
package ocasiones

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/mail"
)

const (
	maxName = 60
	maxBody = 4 << 10
	minYear = 1900
	maxYear = 2200
	dateFmt = "2006-01-02"
	// MaxOcasionesProximas is how many upcoming occasions one family may hold.
	MaxOcasionesProximas = 100
)

// Viewer is the signed-in account, as the composition root resolves it.
type Viewer struct{ CuentaID int64 }

// Authenticator resolves the signed-in account of a request.
type Authenticator func(http.ResponseWriter, *http.Request) (Viewer, bool)

// Config configures the service.
type Config struct {
	PublicURL string           // base of the links in emails, no trailing slash
	Now       func() time.Time // default time.Now
	Location  *time.Location   // calendar of "today"; default UTC
	SendHour  int              // reminders go out from this local hour on
	Log       *slog.Logger     // default: discard
}

// Service holds the occasions feature.
type Service struct {
	db     *db.DB
	auth   Authenticator
	sender mail.Sender
	cfg    Config
	log    *slog.Logger
}

// New builds the service.
func New(d *db.DB, auth Authenticator, sender mail.Sender, cfg Config) *Service {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Location == nil {
		cfg.Location = time.UTC
	}
	if cfg.Log == nil {
		cfg.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	cfg.PublicURL = strings.TrimRight(cfg.PublicURL, "/")
	return &Service{db: d, auth: auth, sender: sender, cfg: cfg, log: cfg.Log}
}

// Routes registers the occasions API on mux.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/familias/{id}/ocasiones", s.signedIn(s.handleList))
	mux.HandleFunc("GET /api/familias/{id}/ocasiones/{oid}", s.signedIn(s.handleDetail))
	mux.HandleFunc("GET /api/perfiles/{perfil}/cartas", s.signedIn(s.handleCartas))
	mux.HandleFunc("POST /api/familias/{id}/ocasiones", s.signedIn(s.handleCreate))
	mux.HandleFunc("PATCH /api/familias/{id}/ocasiones/{oid}", s.signedIn(s.handleUpdate))
	mux.HandleFunc("DELETE /api/familias/{id}/ocasiones/{oid}", s.signedIn(s.handleDelete))
}

type viewerHandler func(http.ResponseWriter, *http.Request, Viewer)

func (s *Service) signedIn(h viewerHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, ok := s.auth(w, r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		h(w, r, v)
	}
}

var (
	errNotFound  = errors.New("ocasiones: not found")
	errForbidden = errors.New("ocasiones: admins only")
	errInvalid   = errors.New("ocasiones: invalid input")
	errHasWishes = errors.New("ocasiones: wishes of other perfiles")
	errTooMany   = errors.New("ocasiones: too many upcoming occasions")
)

// queryer is what a *db.DB and a *sql.Tx share, so the checks run on either.
type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// role returns the viewer's role in the family, or errNotFound.
func (s *Service) role(ctx context.Context, q queryer, familiaID, cuentaID int64) (string, error) {
	var rol string
	err := q.QueryRowContext(ctx,
		`SELECT m.rol FROM miembros m JOIN perfiles p ON p.id = m.perfil_id
		 WHERE m.familia_id = ? AND p.cuenta_id = ? AND p.propio = 1`, familiaID, cuentaID).Scan(&rol)
	if errors.Is(err, sql.ErrNoRows) {
		return "", errNotFound
	}
	return rol, err
}

func (s *Service) adminRole(ctx context.Context, q queryer, familiaID, cuentaID int64) error {
	rol, err := s.role(ctx, q, familiaID, cuentaID)
	if err == nil && rol != "admin" {
		err = errForbidden
	}
	return err
}

type input struct {
	Nombre   string `json:"nombre"`
	Fecha    string `json:"fecha"`
	Anual    bool   `json:"anual"` // ignored: occasions are one-offs (O3), legacy rows keep their value
	PerfilID int64  `json:"perfilId"`
	Tipo     string `json:"tipo"` // "grupo", "cumple" or "amigo"; inferred from perfilId when empty
}

const (
	tipoGrupo  = "grupo"
	tipoCumple = "cumple"
	tipoAmigo  = "amigo"
)

// tipo is the validated occasion type: a cumple needs the perfil it is about,
// a grupo or an amigo has none. An empty tipo is inferred from perfilId.
func (in input) tipo() (string, error) {
	t := in.Tipo
	if t == "" {
		t = tipoGrupo
		if in.PerfilID != 0 {
			t = tipoCumple
		}
	}
	switch {
	case t == tipoCumple && in.PerfilID != 0, (t == tipoGrupo || t == tipoAmigo) && in.PerfilID == 0:
		return t, nil
	}
	return "", errInvalid
}

// clean validates the input and returns the trimmed name.
func (in input) clean() (string, error) {
	n := strings.TrimSpace(in.Nombre)
	if n == "" || !utf8.ValidString(n) || utf8.RuneCountInString(n) > maxName {
		return "", errInvalid
	}
	for _, r := range n {
		if unicode.IsControl(r) {
			return "", errInvalid
		}
	}
	if in.Tipo == tipoAmigo && in.Fecha == "" {
		return n, nil // the day of an amigo invisible is chosen by vote
	}
	d, err := time.Parse(dateFmt, in.Fecha)
	if err != nil || d.Year() < minYear || d.Year() > maxYear {
		return "", errInvalid
	}
	return n, nil
}

// perfilArg is the perfil column value: NULL when the occasion is about nobody.
func (in input) perfilArg() any {
	if in.PerfilID == 0 {
		return nil
	}
	return in.PerfilID
}

// checkPerfil requires the perfil, when given, to be a member of the family.
func (s *Service) checkPerfil(ctx context.Context, q queryer, familiaID int64, in input) error {
	if in.PerfilID == 0 {
		return nil
	}
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM miembros WHERE familia_id = ? AND perfil_id = ?`,
		familiaID, in.PerfilID).Scan(&n)
	if err == nil && n == 0 {
		err = errInvalid
	}
	return err
}

// checkCap refuses an upcoming date when the family already holds
// MaxOcasionesProximas upcoming occasions, not counting exceptID (the one being
// edited). Past dates and undated amigos never count.
func (s *Service) checkCap(ctx context.Context, q queryer, familiaID, exceptID int64, fecha string) error {
	today := s.today().Format(dateFmt)
	if fecha == "" || fecha < today {
		return nil
	}
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM ocasiones WHERE familia_id = ? AND fecha >= ? AND id != ?`,
		familiaID, today, exceptID).Scan(&n)
	if err == nil && n >= MaxOcasionesProximas {
		err = errTooMany
	}
	return err
}

type view struct {
	ID       int64  `json:"id"`
	Nombre   string `json:"nombre"`
	Fecha    string `json:"fecha"`
	Anual    bool   `json:"anual"`
	Tipo     string `json:"tipo"`
	PerfilID int64  `json:"perfilId,omitempty"`
	Proxima  string `json:"proxima"`          // next day it happens; the date itself when past
	Dias     int    `json:"dias"`             // days from today to Proxima
	Pasada   bool   `json:"pasada,omitempty"` // a one-off that already happened
}

func (o occasion) view(today time.Time) view {
	next, upcoming := o.next(today)
	if o.Fecha.IsZero() {
		return view{ID: o.ID, Nombre: o.Nombre, Tipo: o.Tipo}
	}
	return view{
		ID: o.ID, Nombre: o.Nombre, Fecha: o.Fecha.Format(dateFmt), Anual: o.Anual, Tipo: o.Tipo, PerfilID: o.PerfilID,
		Proxima: next.Format(dateFmt), Dias: int(next.Sub(today).Hours() / 24), Pasada: !upcoming,
	}
}

func (s *Service) handleList(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	rol, err := s.role(ctx, s.db, id, v.CuentaID)
	if err != nil {
		s.answer(w, "membership", err)
		return
	}
	occs, err := s.load(ctx, id)
	if err != nil {
		s.fail(w, "list occasions", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ocasiones": views(occs, s.today()), "puedeEditar": rol == "admin"})
}

// views are the occasions in screen order: upcoming by date, then past ones from the latest, then undated.
func views(occs []occasion, today time.Time) []view {
	out := make([]view, 0, len(occs))
	for _, o := range occs {
		out = append(out, o.view(today))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if undated := out[i].Fecha == ""; undated != (out[j].Fecha == "") {
			return !undated
		}
		if out[i].Pasada != out[j].Pasada {
			return !out[i].Pasada
		}
		if out[i].Pasada {
			return out[i].Proxima > out[j].Proxima
		}
		return out[i].Proxima < out[j].Proxima
	})
	return out
}

// Proxima is the family's nearest upcoming occasion as its screens show it, or nil. It checks no
// membership: the composition root gives it to the family list, which already did.
func (s *Service) Proxima(ctx context.Context, familiaID int64) (any, error) {
	occs, err := s.load(ctx, familiaID)
	if err != nil {
		return nil, err
	}
	if out := views(occs, s.today()); len(out) > 0 && out[0].Fecha != "" && !out[0].Pasada {
		return out[0], nil
	}
	return nil, nil
}

// cartaView is one perfil's carta in an occasion, as the family sees it: who,
// and how many wishes. Never anything about reservations.
type cartaView struct {
	PerfilID int64  `json:"perfilId"`
	Nombre   string `json:"nombre"`
	Foto     string `json:"foto"`
	Color    string `json:"color"`
	Deseos   int    `json:"deseos"`
	Editable bool   `json:"editable"` // the viewer owns or manages this perfil
	Propia   bool   `json:"propia"`   // it is the viewer's own carta
}

// handleDetail returns an occasion with the cartas the viewer can open: every
// member's for a group occasion, only the honoree's for a birthday. The viewer's
// own carta comes first, then the perfiles they manage, then those with wishes, then the
// empty ones, each by join order.
func (s *Service) handleDetail(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	oid, ok := pathID(w, r, "oid")
	if !ok {
		return
	}
	ctx := r.Context()
	rol, err := s.role(ctx, s.db, id, v.CuentaID)
	if err != nil {
		s.answer(w, "membership", err)
		return
	}
	occs, err := s.query(ctx, `SELECT `+occasionCols+` FROM ocasiones WHERE id = ? AND familia_id = ?`, oid, id)
	if err != nil {
		s.fail(w, "read occasion", err)
		return
	}
	if len(occs) == 0 {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	o := occs[0]
	rows, err := s.db.QueryContext(ctx,
		`SELECT p.id, p.nombre,
		   coalesce((SELECT '/api/fotos/' || f.id || '?v=' || substr(f.sha256, 1, 16) FROM fotos f WHERE f.id = p.foto_id), ''), p.color,
		   (SELECT count(*) FROM deseos d WHERE d.ocasion_id = ? AND d.perfil_id = p.id), p.cuenta_id = ?, p.cuenta_id = ? AND p.propio = 1
		 FROM miembros m JOIN perfiles p ON p.id = m.perfil_id
		 WHERE m.familia_id = ? AND ? <> 'amigo' AND (? = 0 OR p.id = ?)
		 ORDER BY (p.cuenta_id = ? AND p.propio = 1) DESC, (p.cuenta_id = ?) DESC,
		   EXISTS (SELECT 1 FROM deseos d WHERE d.ocasion_id = ? AND d.perfil_id = p.id) DESC, m.joined_at, p.id`,
		o.ID, v.CuentaID, v.CuentaID, id, o.Tipo, o.PerfilID, o.PerfilID, v.CuentaID, v.CuentaID, o.ID)
	if err != nil {
		s.fail(w, "list cartas", err)
		return
	}
	defer rows.Close()
	cartas := []cartaView{}
	for rows.Next() {
		var c cartaView
		if err := rows.Scan(&c.PerfilID, &c.Nombre, &c.Foto, &c.Color, &c.Deseos, &c.Editable, &c.Propia); err != nil {
			s.fail(w, "scan carta", err)
			return
		}
		cartas = append(cartas, c)
	}
	if err := rows.Err(); err != nil {
		s.fail(w, "list cartas", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ocasion": o.view(s.today()), "cartas": cartas, "puedeEditar": rol == "admin"})
}

// maxCartasPerfil is how many cartas the page of a person shows.
const maxCartasPerfil = 3

// handleCartas lists the next cartas of a perfil in the families it shares with
// the viewer (all of its families for whoever owns or manages it), with how many
// wishes each one has. Never anything about reservations.
func (s *Service) handleCartas(w http.ResponseWriter, r *http.Request, v Viewer) {
	perfil, ok := pathID(w, r, "perfil")
	if !ok {
		return
	}
	ctx := r.Context()
	const shared = ` FROM miembros m JOIN perfiles p ON p.id = m.perfil_id
		 WHERE p.id = ? AND (p.cuenta_id = ? OR EXISTS (
		   SELECT 1 FROM miembros me JOIN perfiles y ON y.id = me.perfil_id AND y.propio = 1
		   WHERE me.familia_id = m.familia_id AND y.cuenta_id = ?))`
	var visible bool
	if err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM perfiles WHERE id = ? AND cuenta_id = ?) OR EXISTS (SELECT 1`+shared+`)`,
		perfil, v.CuentaID, perfil, v.CuentaID, v.CuentaID).Scan(&visible); err != nil {
		s.fail(w, "read perfil", err)
		return
	}
	if !visible {
		s.answer(w, "list cartas", errNotFound)
		return
	}
	occs, err := s.query(ctx, `SELECT `+occasionCols+` FROM ocasiones
		 WHERE fecha <> '' AND (tipo = 'grupo' OR (tipo = 'cumple' AND perfil_id = ?)) AND familia_id IN (SELECT m.familia_id`+shared+`)`,
		perfil, perfil, v.CuentaID, v.CuentaID)
	if err != nil {
		s.fail(w, "list cartas", err)
		return
	}
	familias := map[int64]int64{}
	for _, o := range occs {
		familias[o.ID] = o.FamiliaID
	}
	type carta struct {
		view
		FamiliaID int64  `json:"familiaId"`
		Familia   string `json:"familia"`
		Deseos    int    `json:"deseos"`
	}
	out := []carta{}
	for _, o := range views(occs, s.today()) {
		if o.Pasada || len(out) == maxCartasPerfil {
			break
		}
		c := carta{view: o, FamiliaID: familias[o.ID]}
		if err := s.db.QueryRowContext(ctx,
			`SELECT nombre, (SELECT count(*) FROM deseos WHERE ocasion_id = ? AND perfil_id = ?) FROM familias WHERE id = ?`,
			o.ID, perfil, c.FamiliaID).Scan(&c.Familia, &c.Deseos); err != nil {
			s.fail(w, "count wishes", err)
			return
		}
		out = append(out, c)
	}
	writeJSON(w, http.StatusOK, map[string]any{"cartas": out})
}

func (s *Service) handleCreate(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in input
	if !readJSON(w, r, &in) {
		return
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.fail(w, "create occasion", err)
		return
	}
	defer tx.Rollback()
	if err := s.adminRole(ctx, tx, id, v.CuentaID); err != nil {
		s.answer(w, "create occasion", err)
		return
	}
	name, err := in.clean()
	tipo := ""
	if err == nil {
		tipo, err = in.tipo()
	}
	if err == nil {
		err = s.checkPerfil(ctx, tx, id, in)
	}
	if err == nil {
		err = s.checkCap(ctx, tx, id, 0, in.Fecha)
	}
	if err != nil {
		s.answer(w, "create occasion", err)
		return
	}
	oid, err := s.insert(ctx, tx, id, name, tipo, in)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		s.fail(w, "create occasion", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": oid})
}

// insert stores the occasion; an amigo also gets every family member as a
// participant and the suggested budgets, in the caller's transaction.
func (s *Service) insert(ctx context.Context, tx *sql.Tx, familiaID int64, name, tipo string, in input) (int64, error) {
	now := s.cfg.Now().Unix()
	var oid int64
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO ocasiones (familia_id, nombre, fecha, anual, perfil_id, tipo, created_at) VALUES (?, ?, ?, 0, ?, ?, ?) RETURNING id`,
		familiaID, name, in.Fecha, in.perfilArg(), tipo, now).Scan(&oid); err != nil {
		return 0, err
	}
	if tipo == tipoAmigo {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO amigo_participantes (ocasion_id, perfil_id) SELECT ?, perfil_id FROM miembros WHERE familia_id = ?`, oid, familiaID); err != nil {
			return 0, err
		}
		for _, euros := range []string{"10", "20", "30", "50"} {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO amigo_opciones (ocasion_id, tipo, valor, created_at) VALUES (?, 'presupuesto', ?, ?)`, oid, euros, now); err != nil {
				return 0, err
			}
		}
	}
	return oid, nil
}

func (s *Service) handleUpdate(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	oid, ok := pathID(w, r, "oid")
	if !ok {
		return
	}
	var in input
	if !readJSON(w, r, &in) {
		return
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.fail(w, "update occasion", err)
		return
	}
	defer tx.Rollback()
	if err := s.adminRole(ctx, tx, id, v.CuentaID); err != nil {
		s.answer(w, "update occasion", err)
		return
	}
	var current string
	if err := tx.QueryRowContext(ctx, `SELECT tipo FROM ocasiones WHERE id = ? AND familia_id = ?`, oid, id).Scan(&current); err != nil {
		s.answer(w, "update occasion", notFound(err))
		return
	}
	name, err := in.clean()
	tipo := ""
	if err == nil {
		tipo, err = in.tipo()
	}
	if err == nil && (tipo == tipoAmigo) != (current == tipoAmigo) {
		err = errInvalid // an amigo has participants and polls: it cannot change kind
	}
	if err == nil {
		err = s.checkPerfil(ctx, tx, id, in)
	}
	if err == nil {
		err = s.checkCap(ctx, tx, id, oid, in.Fecha)
	}
	if err == nil && tipo == tipoCumple {
		// A cumple shows only its perfil's wishes: those of anyone else would be stranded.
		var others int
		err = tx.QueryRowContext(ctx, `SELECT count(*) FROM deseos WHERE ocasion_id = ? AND perfil_id != ?`, oid, in.PerfilID).Scan(&others)
		if err == nil && others > 0 {
			err = errHasWishes
		}
	}
	if err != nil {
		s.answer(w, "update occasion", err)
		return
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE ocasiones SET nombre = ?, fecha = ?, perfil_id = ?, tipo = ? WHERE id = ? AND familia_id = ?`,
		name, in.Fecha, in.perfilArg(), tipo, oid, id); err != nil {
		s.fail(w, "update occasion", err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.fail(w, "update occasion", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"id": oid})
}

func (s *Service) handleDelete(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	oid, ok := pathID(w, r, "oid")
	if !ok {
		return
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.fail(w, "delete occasion", err)
		return
	}
	defer tx.Rollback()
	if err := s.adminRole(ctx, tx, id, v.CuentaID); err != nil {
		s.answer(w, "delete occasion", err)
		return
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM ocasiones WHERE id = ? AND familia_id = ?`, oid, id)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		s.fail(w, "delete occasion", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return errNotFound
	}
	return err
}

// today is the calendar day in the configured location, as UTC midnight so
// that day differences are exact multiples of 24 hours.
func (s *Service) today() time.Time {
	y, m, d := s.cfg.Now().In(s.cfg.Location).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Service) answer(w http.ResponseWriter, what string, err error) {
	switch {
	case errors.Is(err, errNotFound):
		writeError(w, http.StatusNotFound, "not_found")
	case errors.Is(err, errForbidden):
		writeError(w, http.StatusForbidden, "admins_only")
	case errors.Is(err, errInvalid):
		writeError(w, http.StatusBadRequest, "invalid_occasion")
	case errors.Is(err, errHasWishes):
		writeError(w, http.StatusConflict, "has_wishes")
	case errors.Is(err, errTooMany):
		writeError(w, http.StatusConflict, "too_many_occasions")
	default:
		s.fail(w, what, err)
	}
}

func (s *Service) fail(w http.ResponseWriter, what string, err error) {
	s.log.Error(what, "err", err)
	writeError(w, http.StatusInternalServerError, "internal")
}

func pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "not_found")
		return 0, false
	}
	return id, true
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
