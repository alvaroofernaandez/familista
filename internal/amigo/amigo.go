// Package amigo is the amigo invisible feature: a secret one-to-one gift
// exchange drawn on the server, with live polls for the spending limit and the
// day, and a live room (see directo.go).
//
// Who may do what: members of the occasion's family read it and vote; only
// admins manage participants, close polls and draw. Anyone outside the family
// gets 404, as if the occasion did not exist. Nobody can read another
// account's pair: the API only ever returns the viewer's own results.
package amigo

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"strconv"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
)

const maxBody = 4 << 10

// Viewer is the signed-in account, as the composition root resolves it.
type Viewer struct{ CuentaID int64 }

// Authenticator resolves the signed-in account of a request.
type Authenticator func(http.ResponseWriter, *http.Request) (Viewer, bool)

// Config configures the service.
type Config struct {
	Now  func() time.Time // default time.Now
	Rand func(n int) int  // uniform in [0, n); default crypto/rand
	// Heartbeat is how often an idle live stream sends a comment so proxies keep it open; default 25 s.
	Heartbeat time.Duration
	Log       *slog.Logger // default: discard
}

// Service holds the amigo feature.
type Service struct {
	db   *db.DB
	auth Authenticator
	cfg  Config
	log  *slog.Logger
	hub  *hub
}

// New builds the service.
func New(d *db.DB, auth Authenticator, cfg Config) *Service {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Rand == nil {
		cfg.Rand = cryptoRand
	}
	if cfg.Heartbeat <= 0 {
		cfg.Heartbeat = defaultHeartbeat
	}
	if cfg.Log == nil {
		cfg.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Service{db: d, auth: auth, cfg: cfg, log: cfg.Log, hub: newHub()}
}

func cryptoRand(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic(err) // the system entropy source failed: nothing safe to do
	}
	return int(v.Int64())
}

// Routes registers the amigo API on mux.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/ocasiones/{oid}/amigo", s.room(false, s.handleState))
	mux.HandleFunc("PUT /api/ocasiones/{oid}/amigo/participantes/{pid}", s.room(true, s.handleAddParticipant))
	mux.HandleFunc("DELETE /api/ocasiones/{oid}/amigo/participantes/{pid}", s.room(true, s.handleRemoveParticipant))
	mux.HandleFunc("POST /api/ocasiones/{oid}/amigo/opciones", s.room(false, s.handleAddOption))
	mux.HandleFunc("PUT /api/ocasiones/{oid}/amigo/votos", s.room(false, s.handleVote))
	mux.HandleFunc("POST /api/ocasiones/{oid}/amigo/cerrar", s.room(true, s.handleClose))
	mux.HandleFunc("GET /api/ocasiones/{oid}/directo", s.room(false, s.handleLive))
	mux.HandleFunc("POST /api/ocasiones/{oid}/amigo/sorteo", s.room(true, s.handleDraw))
}

// roomAccess is what a viewer may do in an amigo occasion.
type roomAccess struct {
	oid, familia int64
	nombre       string
	fecha        string
	admin        bool
	cuenta       int64
}

type roomHandler func(http.ResponseWriter, *http.Request, roomAccess)

// room authenticates, resolves the occasion and the viewer's standing in its
// family, and answers 404 (not an amigo occasion, or not a member) or 403
// (adminOnly and not an admin) before calling h.
func (s *Service) room(adminOnly bool, h roomHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, ok := s.auth(w, r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		oid, ok := pathID(w, r, "oid")
		if !ok {
			return
		}
		a, err := s.access(r.Context(), oid, v.CuentaID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			writeError(w, http.StatusNotFound, "not_found")
		case err != nil:
			s.fail(w, "read room", err)
		case adminOnly && !a.admin:
			writeError(w, http.StatusForbidden, "admins_only")
		default:
			h(w, r, a)
		}
	}
}

// access reads the occasion and the account's standing in its family; it
// returns sql.ErrNoRows when it is not an amigo occasion or the account is no member.
func (s *Service) access(ctx context.Context, oid, cuenta int64) (roomAccess, error) {
	a := roomAccess{oid: oid, cuenta: cuenta}
	err := s.db.QueryRowContext(ctx,
		`SELECT o.familia_id, o.nombre, o.fecha, coalesce(max(m.rol = 'admin'), 0)
		 FROM ocasiones o
		 JOIN miembros m ON m.familia_id = o.familia_id
		 JOIN perfiles p ON p.id = m.perfil_id AND p.cuenta_id = ?
		 WHERE o.id = ? AND o.tipo = 'amigo' GROUP BY o.id`, cuenta, oid).Scan(&a.familia, &a.nombre, &a.fecha, &a.admin)
	return a, err
}

func (s *Service) fail(w http.ResponseWriter, what string, err error) {
	s.log.Error(what, "err", err)
	writeError(w, http.StatusInternalServerError, "internal")
}

// drawn reports whether the occasion has been drawn (and so is locked).
func drawn(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, oid int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM amigo_sorteos WHERE ocasion_id = ?`, oid).Scan(&n)
	return n > 0, err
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

func isNoRows(err error) bool { return errors.Is(err, sql.ErrNoRows) }
