// Package reservas lets the members of a family reserve the deseos of a
// carta they do not own.
//
// A reservation belongs to one occasion: a deseo lives in the carta of one
// perfil in one occasion, so the same wish in two occasions reserves
// independently and nothing carries over to the next occasion.
//
// Privacy (D23): the owner of a carta, and the cuenta that manages it, must
// never learn whether or by whom a deseo is reserved. Every endpoint here
// answers them 403 before touching the reservas table, or leaves their cartas
// out of the query, so no response of theirs can depend on a reservation; no email goes to them either. The one
// reservation per deseo is the primary key of the table, so it holds under
// concurrent requests.
package reservas

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/email"
	"github.com/alvaroofernaandez/familista/internal/mail"
)

// Viewer is the signed-in account, as the composition root resolves it.
type Viewer struct{ CuentaID int64 }

// Authenticator resolves the signed-in account of a request.
type Authenticator func(http.ResponseWriter, *http.Request) (Viewer, bool)

// Config configures the service.
type Config struct {
	PublicURL string
	Now       func() time.Time // default time.Now
	Log       *slog.Logger     // default slog.Default
}

// Service holds the reservas feature.
type Service struct {
	db     *db.DB
	auth   Authenticator
	sender mail.Sender
	cfg    Config
	wg     sync.WaitGroup
}

// New builds the service.
func New(d *db.DB, auth Authenticator, sender mail.Sender, cfg Config) *Service {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	return &Service{db: d, auth: auth, sender: sender, cfg: cfg}
}

// Routes registers the reservas API on mux.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/ocasiones/{ocasion}/perfiles/{perfil}/reservas", s.signedIn(s.handleList))
	mux.HandleFunc("GET /api/ocasiones/{ocasion}/reservas", s.signedIn(s.handleLeft))
	mux.HandleFunc("POST /api/deseos/{id}/reserva", s.signedIn(s.handleReserve))
	mux.HandleFunc("DELETE /api/deseos/{id}/reserva", s.signedIn(s.handleRelease))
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
	errNotFound  = errors.New("reservas: not found")
	errForbidden = errors.New("reservas: the owner or manager cannot reserve")
)

// cartaAccess says what a cuenta may do with the carta of a perfil in an
// occasion. The carta exists when the perfil is a member of the occasion's
// family and, for a birthday, the person it is about. errNotFound unless it
// exists and the cuenta owns or manages the perfil or is in that family, and
// errForbidden for the owner or manager. It is the only gate before any
// reservation is read or written. familia is the occasion's family. Reads
// occasions by SQL: feature packages do not import each other.
func (s *Service) cartaAccess(ctx context.Context, ocasionID, perfilID, cuentaID int64) (nombre string, familia int64, err error) {
	var owner int64
	var member bool
	err = s.db.QueryRowContext(ctx,
		`SELECT p.nombre, p.cuenta_id, o.familia_id, EXISTS (
		   SELECT 1 FROM miembros m JOIN perfiles me ON me.id = m.perfil_id AND me.propio = 1 AND me.cuenta_id = ?
		   WHERE m.familia_id = o.familia_id)
		 FROM ocasiones o JOIN miembros t ON t.familia_id = o.familia_id AND t.perfil_id = ?
		 JOIN perfiles p ON p.id = t.perfil_id
		 WHERE o.id = ? AND (o.tipo = 'grupo' OR o.perfil_id = p.id)`,
		cuentaID, perfilID, ocasionID).Scan(&nombre, &owner, &familia, &member)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "", 0, errNotFound
	case err != nil:
		return "", 0, err
	case owner == cuentaID:
		return "", 0, errForbidden
	case !member:
		return "", 0, errNotFound
	}
	return nombre, familia, nil
}

// deseoAccess is cartaAccess for the carta a deseo belongs to.
func (s *Service) deseoAccess(ctx context.Context, deseoID, cuentaID int64) (d deseo, err error) {
	var ocasion int64
	err = s.db.QueryRowContext(ctx,
		`SELECT perfil_id, ocasion_id, titulo, nota, precio_cents, enlace FROM deseos WHERE id = ?`, deseoID).
		Scan(&d.perfil, &ocasion, &d.titulo, &d.nota, &d.precio, &d.enlace)
	if errors.Is(err, sql.ErrNoRows) {
		return d, errNotFound
	}
	if err != nil {
		return d, err
	}
	d.id = deseoID
	d.holder, d.familia, err = s.cartaAccess(ctx, ocasion, d.perfil, cuentaID)
	return d, err
}

type deseo struct {
	id, perfil, familia int64
	titulo, nota        string
	enlace, holder      string
	precio              sql.NullInt64
}

func (s *Service) handleList(w http.ResponseWriter, r *http.Request, v Viewer) {
	ocasion, ok := pathID(w, r, "ocasion")
	if !ok {
		return
	}
	perfil, ok := pathID(w, r, "perfil")
	if !ok {
		return
	}
	s.list(w, r, v, ocasion, perfil)
}

func (s *Service) list(w http.ResponseWriter, r *http.Request, v Viewer, ocasion, perfil int64) {
	ctx := r.Context()
	if _, _, err := s.cartaAccess(ctx, ocasion, perfil, v.CuentaID); err != nil {
		s.answer(w, "list", err)
		return
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT r.deseo_id, r.cuenta_id = ? FROM reservas r JOIN deseos d ON d.id = r.deseo_id
		 WHERE d.ocasion_id = ? AND d.perfil_id = ? ORDER BY r.deseo_id`, v.CuentaID, ocasion, perfil)
	if err != nil {
		s.fail(w, "list", err)
		return
	}
	defer rows.Close()
	type item struct {
		Deseo int64 `json:"deseo"`
		PorTi bool  `json:"porTi"`
	}
	out := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.Deseo, &it.PorTi); err != nil {
			s.fail(w, "list", err)
			return
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		s.fail(w, "list", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reservas": out})
}

// handleLeft says how many wishes of each carta of an occasion are still free,
// and how many the viewer gives. A carta the viewer owns or manages is left out
// by the query itself: its owner gets the same answer whatever is reserved.
func (s *Service) handleLeft(w http.ResponseWriter, r *http.Request, v Viewer) {
	ocasion, ok := pathID(w, r, "ocasion")
	if !ok {
		return
	}
	ctx := r.Context()
	var member bool
	err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM ocasiones o JOIN miembros m ON m.familia_id = o.familia_id
		   JOIN perfiles me ON me.id = m.perfil_id AND me.propio = 1 AND me.cuenta_id = ?
		 WHERE o.id = ? AND o.tipo <> 'amigo')`, v.CuentaID, ocasion).Scan(&member)
	if err == nil && !member {
		err = errNotFound
	}
	if err != nil {
		s.answer(w, "left", err)
		return
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT p.id, count(*) - count(r.deseo_id), count(CASE WHEN r.cuenta_id = ? THEN 1 END)
		 FROM ocasiones o JOIN miembros m ON m.familia_id = o.familia_id
		 JOIN perfiles p ON p.id = m.perfil_id AND p.cuenta_id <> ?
		 JOIN deseos d ON d.ocasion_id = o.id AND d.perfil_id = p.id
		 LEFT JOIN reservas r ON r.deseo_id = d.id
		 WHERE o.id = ? AND (o.tipo = 'grupo' OR o.perfil_id = p.id)
		 GROUP BY p.id ORDER BY p.id`, v.CuentaID, v.CuentaID, ocasion)
	if err != nil {
		s.fail(w, "left", err)
		return
	}
	defer rows.Close()
	type carta struct {
		Perfil int64 `json:"perfil"`
		Libres int   `json:"libres"`
		PorTi  int   `json:"porTi"`
	}
	out := []carta{}
	for rows.Next() {
		var c carta
		if err := rows.Scan(&c.Perfil, &c.Libres, &c.PorTi); err != nil {
			s.fail(w, "left", err)
			return
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		s.fail(w, "left", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cartas": out})
}

func (s *Service) handleReserve(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	d, err := s.deseoAccess(ctx, id, v.CuentaID)
	if err != nil {
		s.answer(w, "reserve", err)
		return
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO reservas (deseo_id, cuenta_id, created_at) VALUES (?, ?, ?) ON CONFLICT (deseo_id) DO NOTHING`,
		id, v.CuentaID, s.cfg.Now().Unix())
	if err != nil {
		s.fail(w, "reserve", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusConflict, "already_reserved")
		return
	}
	s.confirm(ctx, v.CuentaID, d)
	writeJSON(w, http.StatusCreated, map[string]bool{"porTi": true})
}

func (s *Service) handleRelease(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	if _, err := s.deseoAccess(ctx, id, v.CuentaID); err != nil {
		s.answer(w, "release", err)
		return
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM reservas WHERE deseo_id = ? AND cuenta_id = ?`, id, v.CuentaID)
	if err != nil {
		s.fail(w, "release", err)
		return
	}
	if n, _ := res.RowsAffected(); n > 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	var other int64
	err = s.db.QueryRowContext(ctx, `SELECT 1 FROM reservas WHERE deseo_id = ?`, id).Scan(&other)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeError(w, http.StatusNotFound, "not_found")
	case err != nil:
		s.fail(w, "release", err)
	default:
		writeError(w, http.StatusForbidden, "forbidden")
	}
}

// --- Emails ------------------------------------------------------------------

func (s *Service) wish(d deseo) email.Wish {
	w := email.Wish{Title: d.titulo, Note: d.nota, StoreURL: d.enlace}
	if d.precio.Valid {
		w.Price = fmt.Sprintf("%d,%02d €", d.precio.Int64/100, d.precio.Int64%100)
	}
	return w
}

func (s *Service) familyURL(familia int64) string {
	return fmt.Sprintf("%s/familia?id=%d", s.cfg.PublicURL, familia)
}

// confirm emails the reserver. Sending never fails the request.
func (s *Service) confirm(ctx context.Context, cuentaID int64, d deseo) {
	name, to, err := s.contact(ctx, cuentaID)
	if err != nil {
		s.cfg.Log.Error("reservas: confirmation contact", "err", err)
		return
	}
	s.send(to, email.KindReservationConfirmed, email.ReservationConfirmation{
		ReserverName: name, HolderName: d.holder, Wish: s.wish(d), FamilyURL: s.familyURL(d.familia),
	})
}

func (s *Service) contact(ctx context.Context, cuentaID int64) (name, addr string, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT name, email FROM cuentas WHERE id = ?`, cuentaID).Scan(&name, &addr)
	return
}

// WillDeleteDeseo is listas.Config.WillDelete: when the deseo is reserved, the
// function it returns tells the reserver once the deletion committed. The
// holder is told nothing and the call looks the same either way.
func (s *Service) WillDeleteDeseo(ctx context.Context, deseoID int64) (after func()) {
	none := func() {}
	var cuenta int64
	err := s.db.QueryRowContext(ctx, `SELECT cuenta_id FROM reservas WHERE deseo_id = ?`, deseoID).Scan(&cuenta)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			s.cfg.Log.Error("reservas: look up reservation", "err", err)
		}
		return none
	}
	var d deseo
	d.id = deseoID
	err = s.db.QueryRowContext(ctx,
		`SELECT d.titulo, p.nombre, o.familia_id
		 FROM deseos d JOIN perfiles p ON p.id = d.perfil_id JOIN ocasiones o ON o.id = d.ocasion_id WHERE d.id = ?`, deseoID).Scan(&d.titulo, &d.holder, &d.familia)
	if err != nil {
		s.cfg.Log.Error("reservas: look up deseo", "err", err)
		return none
	}
	name, to, err := s.contact(ctx, cuenta)
	if err != nil {
		s.cfg.Log.Error("reservas: look up reserver", "err", err)
		return none
	}
	return func() {
		s.send(to, email.KindReservedWishRemoved, email.ReservedWishRemoved{
			ReserverName: name, HolderName: d.holder, WishTitle: d.titulo, FamilyURL: s.familyURL(d.familia),
		})
	}
}

// send renders and delivers in the background, so the response time of a
// request never depends on the mail server.
func (s *Service) send(to string, kind email.Kind, data email.Data) {
	msg, err := email.Render(kind, data)
	if err != nil {
		s.cfg.Log.Error("reservas: render email", "kind", kind, "err", err)
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.sender.Send(ctx, mail.Message{To: to, Subject: msg.Subject, Text: msg.Text, HTML: msg.HTML}); err != nil {
			s.cfg.Log.Error("reservas: send email", "kind", kind, "err", err)
		}
	}()
}

// Wait blocks until every email in flight has been handed to the sender.
func (s *Service) Wait() { s.wg.Wait() }

// --- HTTP helpers --------------------------------------------------------------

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
	s.cfg.Log.Error("reservas: "+what, "err", err)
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

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
