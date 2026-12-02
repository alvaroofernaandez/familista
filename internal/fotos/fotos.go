// Package fotos stores and serves the small photos of avatars and family
// covers. The browser resizes them to WebP before upload; they live as BLOBs in
// the database.
//
// Privacy: a photo answers 404 to whoever is neither its uploader nor in a
// family with the uploader, exactly as if it did not exist.
package fotos

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
)

const (
	// MaxBytes is the biggest photo accepted.
	MaxBytes = 400 << 10
	// MaxPerCuenta bounds the photos one account keeps.
	MaxPerCuenta = 30
	// orphanTTL is how long an unused photo is kept before the next upload of
	// its account removes it.
	orphanTTL = time.Hour
)

// Viewer is the signed-in account, as the composition root resolves it.
type Viewer struct{ CuentaID int64 }

// Authenticator resolves the signed-in account of a request.
type Authenticator func(http.ResponseWriter, *http.Request) (Viewer, bool)

// Config configures the service.
type Config struct {
	Now func() time.Time // default time.Now
	Log *slog.Logger     // default: discard
}

// Service holds the photos feature.
type Service struct {
	db   *db.DB
	auth Authenticator
	cfg  Config
}

// New builds the service.
func New(d *db.DB, auth Authenticator, cfg Config) *Service {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Log == nil {
		cfg.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Service{db: d, auth: auth, cfg: cfg}
}

// Routes registers the photos API on mux.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/fotos", s.signedIn(s.handleUpload))
	mux.HandleFunc("GET /api/fotos/{id}", s.signedIn(s.handleGet))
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

// allowed are the image types accepted, as http.DetectContentType names them.
var allowed = map[string]bool{"image/webp": true, "image/jpeg": true, "image/png": true}

// unused is the condition of a photo that nothing points at.
const unused = `NOT EXISTS (SELECT 1 FROM perfiles WHERE foto_id = fotos.id)
  AND NOT EXISTS (SELECT 1 FROM familias WHERE portada_id = fotos.id)`

func (s *Service) handleUpload(w http.ResponseWriter, r *http.Request, v Viewer) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBytes))
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		writeError(w, http.StatusRequestEntityTooLarge, "too_large")
		return
	case err != nil:
		writeError(w, http.StatusBadRequest, "bad_request")
		return
	case len(body) == 0:
		writeError(w, http.StatusBadRequest, "empty")
		return
	}
	mime := http.DetectContentType(body)
	if !allowed[mime] {
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_type")
		return
	}
	sum := sha256.Sum256(body)
	hash := hex.EncodeToString(sum[:])
	ctx := r.Context()
	now := s.cfg.Now()

	var id int64
	var count int
	err = func() error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM fotos WHERE cuenta_id = ? AND created_at < ? AND `+unused,
			v.CuentaID, now.Add(-orphanTTL).Unix()); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM fotos WHERE cuenta_id = ?`, v.CuentaID).Scan(&count); err != nil {
			return err
		}
		if count >= MaxPerCuenta {
			return nil
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO fotos (cuenta_id, mime, bytes, sha256, created_at) VALUES (?, ?, ?, ?, ?) RETURNING id`,
			v.CuentaID, mime, body, hash, now.Unix()).Scan(&id); err != nil {
			return err
		}
		return tx.Commit()
	}()
	if err != nil {
		s.cfg.Log.Error("upload photo", "err", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	if count >= MaxPerCuenta {
		writeError(w, http.StatusTooManyRequests, "too_many")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "url": URL(id, hash)})
}

// URL is where a photo is served; the version changes with its bytes.
func URL(id int64, sha string) string {
	return "/api/fotos/" + strconv.FormatInt(id, 10) + "?v=" + sha[:16]
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	var mime string
	var data []byte
	err = s.db.QueryRowContext(r.Context(),
		`SELECT f.mime, f.bytes FROM fotos f WHERE f.id = ? AND (f.cuenta_id = ? OR EXISTS (
		   SELECT 1 FROM miembros mine JOIN perfiles me ON me.id = mine.perfil_id AND me.propio = 1 AND me.cuenta_id = ?
		   JOIN miembros theirs ON theirs.familia_id = mine.familia_id
		   JOIN perfiles owner ON owner.id = theirs.perfil_id AND owner.cuenta_id = f.cuenta_id)
		 OR EXISTS (
		   SELECT 1 FROM familias fam JOIN miembros mine ON mine.familia_id = fam.id
		   JOIN perfiles me ON me.id = mine.perfil_id AND me.propio = 1 AND me.cuenta_id = ?
		   WHERE fam.portada_id = f.id))`,
		id, v.CuentaID, v.CuentaID, v.CuentaID).Scan(&mime, &data)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		s.cfg.Log.Error("get photo", "err", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	h := w.Header()
	h.Set("Content-Type", mime)
	h.Set("Cache-Control", "private, max-age=31536000, immutable")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Length", strconv.Itoa(len(data)))
	w.Write(data)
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
