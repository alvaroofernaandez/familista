// Package listas is the cartas feature: a perfil has one carta (wish list) of
// deseos per occasion of its families, that the members of that family can
// read. A group occasion gives every member a carta; a birthday only the
// person it is about.
//
// Privacy: a carta answers 404 to whoever is outside the occasion's family,
// exactly as if it did not exist. Members of a shared family can read it;
// only the perfil's cuenta (the owner, or the manager of a managed perfil)
// can change it, anyone else who can see it gets 403.
package listas

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/ratelimit"
)

const (
	maxTitle   = 120
	maxNote    = 1000
	maxOcasion = 40
	maxLink    = 2048
	maxJSON    = 8 << 10
	// maxDeseos bounds one carta (one perfil in one occasion).
	maxDeseos = 30
	// VistasPerHour bounds the links one account can have read before saving.
	VistasPerHour = 60
)

// Viewer is the signed-in account, as the composition root resolves it.
type Viewer struct{ CuentaID int64 }

// Authenticator resolves the signed-in account of a request.
type Authenticator func(http.ResponseWriter, *http.Request) (Viewer, bool)

// Previewer fetches the preview of a link.
type Previewer func(ctx context.Context, rawURL string) (Preview, error)

// Imager downloads the image of a preview: its bytes and sniffed type.
type Imager func(ctx context.Context, rawURL string) (Image, error)

// Config configures the service.
type Config struct {
	Preview Previewer        // default FetchPreview
	Image   Imager           // default FetchImage
	Now     func() time.Time // default time.Now
	Log     *slog.Logger     // default slog.Default
	// WillDelete runs before a deseo is deleted; the function it returns runs
	// once the deletion has committed. The composition root uses it to tell
	// whoever reserved the deseo, which this package knows nothing about.
	WillDelete func(ctx context.Context, deseoID int64) (after func())
}

// Service holds the cartas feature.
type Service struct {
	db   *db.DB
	auth Authenticator
	cfg  Config

	vistas     vistas
	vistaLimit *ratelimit.Limiter
}

// New builds the service.
func New(d *db.DB, auth Authenticator, cfg Config) *Service {
	if cfg.Preview == nil {
		cfg.Preview = FetchPreview
	}
	if cfg.Image == nil {
		cfg.Image = FetchImage
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	return &Service{db: d, auth: auth, cfg: cfg, vistaLimit: ratelimit.New(VistasPerHour, time.Hour)}
}

// Routes registers the cartas API on mux.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/ocasiones/{ocasion}/perfiles/{perfil}/carta", s.signedIn(s.scoped(s.handleCarta)))
	mux.HandleFunc("POST /api/ocasiones/{ocasion}/perfiles/{perfil}/deseos", s.signedIn(s.scoped(s.handleCreate)))
	mux.HandleFunc("PUT /api/ocasiones/{ocasion}/perfiles/{perfil}/deseos/orden", s.signedIn(s.scoped(s.handleReorder)))
	mux.HandleFunc("POST /api/ocasiones/{ocasion}/perfiles/{perfil}/deseos/copiar", s.signedIn(s.scoped(s.handleCopy)))
	mux.HandleFunc("POST /api/enlaces/vista", s.signedIn(s.handleVista))
	mux.HandleFunc("PATCH /api/deseos/{id}", s.signedIn(s.handleUpdate))
	mux.HandleFunc("DELETE /api/deseos/{id}", s.signedIn(s.handleDelete))
	mux.HandleFunc("GET /api/deseos/{id}/imagen", s.signedIn(s.handleImage))
}

func (s *Service) signedIn(h func(http.ResponseWriter, *http.Request, Viewer)) http.HandlerFunc {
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
	errNotFound  = errors.New("listas: not found")
	errForbidden = errors.New("listas: only the owner or manager edits")
)

type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// carta is what a viewer may do with one perfil's carta in one occasion.
type carta struct {
	OcasionID     int64
	OcasionNombre string
	OcasionTipo   string
	FamiliaID     int64
	PerfilID      int64
	Nombre        string
	Foto          string // URL of the avatar photo, "" when none
	Color         string // avatar colour, "" when none
	Editable      bool
	Propio        bool // the viewer's own perfil, not one they manage
}

// cartaOf resolves a carta for a viewer. A carta exists when the perfil is a
// member of the occasion's family and, for a birthday, is the person it is
// about. errNotFound unless it exists and the viewer owns or manages the
// perfil or is a member of that family (so an outsider cannot tell a missing
// occasion from a private one). Reads occasions by SQL: feature packages do
// not import each other.
func cartaOf(ctx context.Context, q querier, ocasionID, perfilID, cuentaID int64) (carta, error) {
	c := carta{OcasionID: ocasionID, PerfilID: perfilID}
	var owner int64
	var shared, propio bool
	err := q.QueryRowContext(ctx,
		`SELECT o.nombre, o.tipo, o.familia_id, p.nombre, p.cuenta_id, p.propio,
		   coalesce((SELECT '/api/fotos/' || f.id || '?v=' || substr(f.sha256, 1, 16) FROM fotos f WHERE f.id = p.foto_id), ''), p.color, EXISTS (
		   SELECT 1 FROM miembros m JOIN perfiles me ON me.id = m.perfil_id AND me.propio = 1 AND me.cuenta_id = ?
		   WHERE m.familia_id = o.familia_id)
		 FROM ocasiones o JOIN miembros t ON t.familia_id = o.familia_id AND t.perfil_id = ?
		 JOIN perfiles p ON p.id = t.perfil_id
		 WHERE o.id = ? AND (o.tipo = 'grupo' OR o.perfil_id = p.id)`,
		cuentaID, perfilID, ocasionID).Scan(&c.OcasionNombre, &c.OcasionTipo, &c.FamiliaID, &c.Nombre, &owner, &propio, &c.Foto, &c.Color, &shared)
	if errors.Is(err, sql.ErrNoRows) {
		return carta{}, errNotFound
	}
	if err != nil {
		return carta{}, err
	}
	c.Editable = owner == cuentaID
	c.Propio = propio && c.Editable
	if !c.Editable && !shared {
		return carta{}, errNotFound
	}
	return c, nil
}

// editableCarta is cartaOf that also requires edit rights.
func editableCarta(ctx context.Context, q querier, ocasionID, perfilID, cuentaID int64) error {
	c, err := cartaOf(ctx, q, ocasionID, perfilID, cuentaID)
	if err == nil && !c.Editable {
		err = errForbidden
	}
	return err
}

// --- Views -------------------------------------------------------------------

type previewView struct {
	Titulo string `json:"titulo"`
	Imagen string `json:"imagen"`
	Sitio  string `json:"sitio"`
}

type deseoView struct {
	ID          int64        `json:"id"`
	Titulo      string       `json:"titulo"`
	Enlace      string       `json:"enlace"`
	Nota        string       `json:"nota"`
	PrecioCents *int64       `json:"precioCents"`
	Ilusion     bool         `json:"ilusion"`
	Ocasion     string       `json:"ocasion"`
	Preview     *previewView `json:"preview"`
}

// imagePath is where a deseo's stored image is served; the remote URL is
// never exposed.
func imagePath(id int64) string { return "/api/deseos/" + strconv.FormatInt(id, 10) + "/imagen" }

func scanDeseo(row interface{ Scan(...any) error }) (deseoView, error) {
	var d deseoView
	var pv previewView
	var hasImage bool
	if err := row.Scan(&d.ID, &d.Titulo, &d.Enlace, &d.Nota, &d.PrecioCents, &d.Ilusion, &d.Ocasion, &pv.Titulo, &pv.Sitio, &hasImage); err != nil {
		return d, err
	}
	if hasImage {
		pv.Imagen = imagePath(d.ID)
	}
	if pv != (previewView{}) {
		d.Preview = &pv
	}
	return d, nil
}

const deseoColumns = `id, titulo, enlace, nota, precio_cents, ilusion, ocasion, prev_titulo, prev_sitio,
  EXISTS (SELECT 1 FROM deseo_imagenes i WHERE i.deseo_id = deseos.id)`

// cartaHandler serves one carta: the perfil's wishes in one occasion.
type cartaHandler func(w http.ResponseWriter, r *http.Request, v Viewer, ocasion, perfil int64)

// scoped adapts a cartaHandler to /api/ocasiones/{ocasion}/perfiles/{perfil}/….
func (s *Service) scoped(h cartaHandler) func(http.ResponseWriter, *http.Request, Viewer) {
	return func(w http.ResponseWriter, r *http.Request, v Viewer) {
		oc, ok := pathID(w, r, "ocasion")
		if !ok {
			return
		}
		perfil, ok := pathID(w, r, "perfil")
		if !ok {
			return
		}
		h(w, r, v, oc, perfil)
	}
}

func (s *Service) handleCarta(w http.ResponseWriter, r *http.Request, v Viewer, ocasion, id int64) {
	ctx := r.Context()
	c, err := cartaOf(ctx, s.db, ocasion, id, v.CuentaID)
	if err != nil {
		s.answer(w, "carta", err)
		return
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+deseoColumns+` FROM deseos WHERE ocasion_id = ? AND perfil_id = ? ORDER BY posicion, id`, ocasion, id)
	if err != nil {
		s.fail(w, "list deseos", err)
		return
	}
	defer rows.Close()
	out := []deseoView{}
	for rows.Next() {
		d, err := scanDeseo(rows)
		if err != nil {
			s.fail(w, "scan deseo", err)
			return
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		s.fail(w, "list deseos", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ocasion": map[string]any{"id": c.OcasionID, "nombre": c.OcasionNombre, "tipo": c.OcasionTipo, "familiaId": c.FamiliaID},
		"perfil":  map[string]any{"id": c.PerfilID, "nombre": c.Nombre, "editable": c.Editable, "propio": c.Propio, "foto": c.Foto, "color": c.Color},
		"deseos":  out,
	})
}

// --- Writes ------------------------------------------------------------------

type deseoInput struct {
	Titulo      string `json:"titulo"`
	Enlace      string `json:"enlace"`
	Nota        string `json:"nota"`
	PrecioCents *int64 `json:"precioCents"`
	// Nil means "not sent": unchanged on PATCH, the default on POST.
	Ilusion *bool   `json:"ilusion"`
	Ocasion *string `json:"ocasion"`
}

// clean validates and normalises the input; ok is false when it is invalid.
func (in deseoInput) clean() (deseoInput, bool) {
	in.Titulo = strings.TrimSpace(in.Titulo)
	in.Enlace = strings.TrimSpace(in.Enlace)
	in.Nota = strings.TrimSpace(in.Nota)
	if in.Ocasion != nil {
		o := strings.TrimSpace(*in.Ocasion)
		in.Ocasion = &o
		if utf8.RuneCountInString(o) > maxOcasion || hasControl(o, false) {
			return in, false
		}
	}
	switch {
	case in.Titulo == "", utf8.RuneCountInString(in.Titulo) > maxTitle, hasControl(in.Titulo, false):
		return in, false
	case utf8.RuneCountInString(in.Nota) > maxNote, hasControl(in.Nota, true):
		return in, false
	case in.PrecioCents != nil && (*in.PrecioCents < 0 || *in.PrecioCents > 1_000_000_000):
		return in, false
	case in.Enlace != "" && !validLink(in.Enlace):
		return in, false
	}
	return in, true
}

// hasControl reports control characters (and invalid UTF-8); newlines and
// tabs are fine in a note.
func hasControl(s string, allowNewline bool) bool {
	if !utf8.ValidString(s) {
		return true
	}
	for _, r := range s {
		if unicode.IsControl(r) && !(allowNewline && (r == '\n' || r == '\t')) {
			return true
		}
	}
	return false
}

func validLink(raw string) bool {
	if len(raw) > maxLink || hasControl(raw, false) {
		return false
	}
	u, err := url.Parse(raw)
	return err == nil && checkURL(u) == nil
}

// fetchPreview never fails: a link without a preview is still a link, and a
// preview without a usable image still has its title. The image is nil when
// there is none.
func (s *Service) fetchPreview(ctx context.Context, link string) (Preview, *Image) {
	if link == "" {
		return Preview{}, nil
	}
	p, err := s.cfg.Preview(ctx, link)
	if err != nil {
		s.cfg.Log.Info("link preview failed", "err", err)
		return Preview{}, nil
	}
	remote := p.Image
	p.Image = "" // the remote URL stays on the server
	if remote == "" {
		return p, nil
	}
	img, err := s.cfg.Image(ctx, remote)
	if err != nil {
		s.cfg.Log.Info("preview image failed", "err", err)
		return p, nil
	}
	return p, &img
}

// storeImage replaces (or, when img is nil, drops) the image of a deseo.
func storeImage(ctx context.Context, q querier, id int64, img *Image) error {
	if _, err := q.ExecContext(ctx, `DELETE FROM deseo_imagenes WHERE deseo_id = ?`, id); err != nil {
		return err
	}
	if img == nil {
		return nil
	}
	_, err := q.ExecContext(ctx, `INSERT INTO deseo_imagenes (deseo_id, tipo, datos) VALUES (?, ?, ?)`, id, img.Type, img.Data)
	return err
}

func (s *Service) handleCreate(w http.ResponseWriter, r *http.Request, v Viewer, ocasion, perfil int64) {
	ctx := r.Context()
	if err := editableCarta(ctx, s.db, ocasion, perfil, v.CuentaID); err != nil {
		s.answer(w, "create deseo", err)
		return
	}
	var raw deseoInput
	if !readJSON(w, r, &raw) {
		return
	}
	in, ok := raw.clean()
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_deseo")
		return
	}
	pv, img := s.readLink(r, v, in.Enlace)
	now := s.cfg.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.fail(w, "create deseo", err)
		return
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx,
		`INSERT INTO deseos (perfil_id, ocasion_id, titulo, enlace, nota, precio_cents, ilusion, ocasion, posicion, prev_titulo, prev_sitio, created_at, updated_at)
		 SELECT ?, ?, ?, ?, ?, ?, ?, ?, coalesce(max(posicion) + 1, 0), ?, ?, ?, ? FROM deseos WHERE ocasion_id = ? AND perfil_id = ?
		 HAVING count(*) < ? RETURNING id`,
		perfil, ocasion, in.Titulo, in.Enlace, in.Nota, in.PrecioCents, in.Ilusion != nil && *in.Ilusion, deref(in.Ocasion), pv.Title, pv.SiteName, now, now, ocasion, perfil, maxDeseos).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusConflict, "carta_full")
		return
	}
	if err == nil && img != nil {
		err = storeImage(ctx, tx, id, img)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		s.fail(w, "create deseo", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (s *Service) handleUpdate(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	ocasion, perfil, oldLink, err := deseoOwner(ctx, s.db, id)
	if err == nil {
		err = editableCarta(ctx, s.db, ocasion, perfil, v.CuentaID)
	}
	if err != nil {
		s.answer(w, "update deseo", err)
		return
	}
	var raw deseoInput
	if !readJSON(w, r, &raw) {
		return
	}
	in, ok := raw.clean()
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_deseo")
		return
	}
	now := s.cfg.Now().Unix()
	if in.Enlace == oldLink {
		_, err = s.db.ExecContext(ctx,
			`UPDATE deseos SET titulo = ?, nota = ?, precio_cents = ?,
			   ilusion = coalesce(?, ilusion), ocasion = coalesce(?, ocasion), updated_at = ? WHERE id = ?`,
			in.Titulo, in.Nota, in.PrecioCents, in.Ilusion, in.Ocasion, now, id)
	} else {
		pv, img := s.readLink(r, v, in.Enlace)
		err = s.replaceLink(ctx, id, in, pv, img, now)
	}
	if err != nil {
		s.fail(w, "update deseo", err)
		return
	}
	d, err := scanDeseo(s.db.QueryRowContext(ctx, `SELECT `+deseoColumns+` FROM deseos WHERE id = ?`, id))
	if err != nil {
		s.fail(w, "read deseo", err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// replaceLink saves a changed link with its preview and image in one
// transaction, so a deseo never shows the image of its previous link.
func (s *Service) replaceLink(ctx context.Context, id int64, in deseoInput, pv Preview, img *Image, now int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		`UPDATE deseos SET titulo = ?, enlace = ?, nota = ?, precio_cents = ?,
		   ilusion = coalesce(?, ilusion), ocasion = coalesce(?, ocasion),
		   prev_titulo = ?, prev_sitio = ?, updated_at = ? WHERE id = ?`,
		in.Titulo, in.Enlace, in.Nota, in.PrecioCents, in.Ilusion, in.Ocasion, pv.Title, pv.SiteName, now, id); err != nil {
		return err
	}
	if err := storeImage(ctx, tx, id, img); err != nil {
		return err
	}
	return tx.Commit()
}

// handleImage serves the stored image of a deseo to whoever may read its
// carta. It never fetches anything. Stored bytes are sniffed-type images, but
// the response is still locked down: nosniff and a sandboxing CSP.
func (s *Service) handleImage(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	ocasion, perfil, _, err := deseoOwner(ctx, s.db, id)
	if err == nil {
		_, err = cartaOf(ctx, s.db, ocasion, perfil, v.CuentaID)
	}
	if err != nil {
		s.answer(w, "read image", err)
		return
	}
	var tipo string
	var data []byte
	err = s.db.QueryRowContext(ctx, `SELECT tipo, datos FROM deseo_imagenes WHERE deseo_id = ?`, id).Scan(&tipo, &data)
	if errors.Is(err, sql.ErrNoRows) {
		err = errNotFound
	}
	if err != nil {
		s.answer(w, "read image", err)
		return
	}
	sum := sha256.Sum256(data)
	h := w.Header()
	h.Set("Content-Type", tipo)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Cache-Control", "private, max-age=86400")
	h.Set("ETag", `"`+hex.EncodeToString(sum[:16])+`"`)
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
}

func (s *Service) handleDelete(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	ocasion, perfil, _, err := deseoOwner(ctx, s.db, id)
	if err == nil {
		err = editableCarta(ctx, s.db, ocasion, perfil, v.CuentaID)
	}
	if err != nil {
		s.answer(w, "delete deseo", err)
		return
	}
	after := func() {}
	if s.cfg.WillDelete != nil {
		after = s.cfg.WillDelete(ctx, id)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM deseos WHERE id = ?`, id); err != nil {
		s.fail(w, "delete deseo", err)
		return
	}
	after()
	w.WriteHeader(http.StatusNoContent)
}

// deseoOwner returns the carta a deseo belongs to (occasion and perfil) and
// its current link.
func deseoOwner(ctx context.Context, q querier, id int64) (ocasion, perfil int64, link string, err error) {
	err = q.QueryRowContext(ctx, `SELECT ocasion_id, perfil_id, enlace FROM deseos WHERE id = ?`, id).Scan(&ocasion, &perfil, &link)
	if errors.Is(err, sql.ErrNoRows) {
		err = errNotFound
	}
	return
}

// handleReorder sets the order of a carta: ids must be exactly its deseos.
func (s *Service) handleReorder(w http.ResponseWriter, r *http.Request, v Viewer, ocasion, perfil int64) {
	ctx := r.Context()
	if err := editableCarta(ctx, s.db, ocasion, perfil, v.CuentaID); err != nil {
		s.answer(w, "reorder", err)
		return
	}
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.fail(w, "reorder", err)
		return
	}
	defer tx.Rollback()
	// Writing first takes the write lock, so the set check below cannot race.
	if _, err := tx.ExecContext(ctx, `UPDATE perfiles SET id = id WHERE id = ?`, perfil); err != nil {
		s.fail(w, "reorder", err)
		return
	}
	have, err := deseoIDs(ctx, tx, ocasion, perfil)
	if err != nil {
		s.fail(w, "reorder", err)
		return
	}
	if !sameSet(have, in.IDs) {
		writeError(w, http.StatusBadRequest, "invalid_order")
		return
	}
	for pos, id := range in.IDs {
		if _, err := tx.ExecContext(ctx, `UPDATE deseos SET posicion = ? WHERE id = ? AND ocasion_id = ? AND perfil_id = ?`, pos, id, ocasion, perfil); err != nil {
			s.fail(w, "reorder", err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		s.fail(w, "reorder", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func deseoIDs(ctx context.Context, q querier, ocasion, perfil int64) (map[int64]bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT id FROM deseos WHERE ocasion_id = ? AND perfil_id = ?`, ocasion, perfil)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func sameSet(have map[int64]bool, ids []int64) bool {
	if len(have) != len(ids) {
		return false
	}
	seen := map[int64]bool{}
	for _, id := range ids {
		if !have[id] || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

// --- HTTP helpers --------------------------------------------------------------

// answer maps a store error to a response.
func (s *Service) answer(w http.ResponseWriter, what string, err error) {
	switch {
	case errors.Is(err, errNotFound):
		writeError(w, http.StatusNotFound, "not_found")
	case errors.Is(err, errForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	default:
		s.fail(w, what, err)
	}
}

func (s *Service) fail(w http.ResponseWriter, what string, err error) {
	s.cfg.Log.Error("listas: "+what, "err", err)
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
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSON)).Decode(v); err != nil {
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

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
