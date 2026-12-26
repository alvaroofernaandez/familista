// Package familias is the families feature: perfiles, families, members,
// roles and invite links.
//
// Privacy: anything about a family or a perfil answers 404 to whoever is not
// in it, exactly as if it did not exist. Only members learn a family exists;
// only its admins see 403 for admin-only actions.
package familias

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/email"
	"github.com/alvaroofernaandez/familista/internal/mail"
	"github.com/alvaroofernaandez/familista/internal/ratelimit"
	netmail "net/mail"
)

const (
	// InviteTTL is how long an invite link works.
	InviteTTL = 14 * 24 * time.Hour
	// MaxName is the longest family or perfil name, in characters.
	MaxName = 60
	maxBody = 4 << 10
	// EmailInvitesPerHour bounds the invitation emails one cuenta may send.
	EmailInvitesPerHour = 10
	// EmailInvitesPerRecipientPerDay bounds the invitation emails any address
	// may receive, whoever sends them.
	EmailInvitesPerRecipientPerDay = 3
	// MaxFamilias is how many families an account's own perfil may belong to.
	MaxFamilias = 20
	// MaxPerfilesGestionados is how many managed perfiles one account may have.
	MaxPerfilesGestionados = 30
)

// Viewer is the signed-in account, as the composition root resolves it.
type Viewer struct {
	CuentaID int64
	Name     string
	Email    string
}

// Authenticator resolves the signed-in account of a request.
type Authenticator func(http.ResponseWriter, *http.Request) (Viewer, bool)

// Config configures the service.
type Config struct {
	PublicURL string           // base of invite links, no trailing slash
	Site      fs.FS            // built site; holds the join page
	Now       func() time.Time // default time.Now
	Log       *slog.Logger     // default: discard
	Mail      mail.Sender      // sends invitation emails; nil disables them
	// Proxima returns the next occasion of a family for its card, nil when there is none.
	Proxima func(ctx context.Context, familiaID int64) (any, error)
	// NewPrueba creates a test cuenta inside tx. Non-nil only on preprod
	// (PRUEBAS=true); it enables POST /api/familias/{id}/pruebas.
	NewPrueba func(ctx context.Context, tx *sql.Tx, now time.Time) (id int64, email, name string, err error)
}

// Service holds the families feature.
type Service struct {
	db   *db.DB
	auth Authenticator
	cfg  Config
	log  *slog.Logger
	// mailLimit caps invitation emails per cuenta.
	mailLimit *ratelimit.Limiter
	toLimit   *ratelimit.Limiter // per recipient address
}

// New builds the service.
func New(d *db.DB, auth Authenticator, cfg Config) *Service {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Log == nil {
		cfg.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	cfg.PublicURL = strings.TrimRight(cfg.PublicURL, "/")
	return &Service{db: d, auth: auth, cfg: cfg, log: cfg.Log, mailLimit: ratelimit.New(EmailInvitesPerHour, time.Hour),
		toLimit: ratelimit.New(EmailInvitesPerRecipientPerDay, 24*time.Hour)}
}

// Routes registers the families API and the invite page on mux.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/familias", s.signedIn(s.handleList))
	mux.HandleFunc("POST /api/familias", s.signedIn(s.handleCreate))
	mux.HandleFunc("GET /api/familias/{id}", s.signedIn(s.handleGet))
	mux.HandleFunc("PATCH /api/familias/{id}", s.signedIn(s.handleRename))
	mux.HandleFunc("POST /api/familias/{id}/invitacion", s.signedIn(s.handleCreateInvite))
	mux.HandleFunc("DELETE /api/familias/{id}/invitacion", s.signedIn(s.handleRevokeInvite))
	mux.HandleFunc("POST /api/familias/{id}/invitacion/correo", s.signedIn(s.handleEmailInvite))
	mux.HandleFunc("POST /api/familias/{id}/salir", s.signedIn(s.handleLeave))
	mux.HandleFunc("POST /api/familias/{id}/perfiles", s.signedIn(s.handleAddPerfil))
	mux.HandleFunc("PATCH /api/familias/{id}/miembros/{perfil}", s.signedIn(s.handleSetRole))
	mux.HandleFunc("DELETE /api/familias/{id}/miembros/{perfil}", s.signedIn(s.handleRemove))
	mux.HandleFunc("PUT /api/familias/{id}/portada", s.signedIn(s.handleSetCover))
	mux.HandleFunc("DELETE /api/familias/{id}/portada", s.signedIn(s.handleRemoveCover))

	mux.HandleFunc("GET /api/perfiles", s.signedIn(s.handlePerfiles))
	mux.HandleFunc("POST /api/perfiles", s.signedIn(s.handleCreatePerfil))
	mux.HandleFunc("PATCH /api/perfiles/{perfil}", s.signedIn(s.handleRenamePerfil))
	mux.HandleFunc("DELETE /api/perfiles/{perfil}", s.signedIn(s.handleDeletePerfil))
	mux.HandleFunc("GET /api/perfiles/{perfil}/perfil", s.signedIn(s.handleGetProfile))
	mux.HandleFunc("PUT /api/perfiles/{perfil}/perfil", s.signedIn(s.handlePutProfile))
	mux.HandleFunc("PUT /api/perfiles/{perfil}/foto", s.signedIn(s.handlePutProfilePhoto))

	mux.HandleFunc("GET /api/invitaciones/{code}", s.handleInvite)
	mux.HandleFunc("POST /api/invitaciones/{code}/unirse", s.signedIn(s.handleJoin))
	mux.HandleFunc("GET /i/{code}", s.handleInvitePage)
	if s.cfg.NewPrueba != nil {
		mux.HandleFunc("POST /api/familias/{id}/pruebas", s.signedIn(s.handleAddPruebas))
	}
}

type viewerHandler func(http.ResponseWriter, *http.Request, Viewer)

// signedIn answers 401 unless the request has a session.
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

// --- Families ----------------------------------------------------------------

type familySummary struct {
	ID       int64  `json:"id"`
	Nombre   string `json:"nombre"`
	Rol      string `json:"rol"`
	Miembros int    `json:"miembros"`
	Portada  string `json:"portada"` // URL of the cover photo, "" when none
	// Personas are the first members, for the avatar stack on the family card.
	Personas []stackPerson `json:"personas"`
	Proxima  any           `json:"proxima"` // the next occasion (see Config.Proxima), null when none
}

// maxStack is how many members a family card shows as avatars.
const maxStack = 4

type stackPerson struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
	Foto   string `json:"foto"`
	Color  string `json:"color"`
}

// stackOf returns the first members of a family, oldest first.
func (s *Service) stackOf(ctx context.Context, familiaID int64) ([]stackPerson, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT p.id, p.nombre, `+fotoURL("p.foto_id")+`, p.color
		 FROM miembros m JOIN perfiles p ON p.id = m.perfil_id
		 WHERE m.familia_id = ? ORDER BY m.joined_at, p.id LIMIT ?`, familiaID, maxStack)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []stackPerson{}
	for rows.Next() {
		var p stackPerson
		if err := rows.Scan(&p.ID, &p.Nombre, &p.Foto, &p.Color); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Service) handleList(w http.ResponseWriter, r *http.Request, v Viewer) {
	rows, err := s.db.QueryContext(r.Context(),
		`SELECT f.id, f.nombre, m.rol, (SELECT count(*) FROM miembros WHERE familia_id = f.id),
		        `+fotoURL("f.portada_id")+`
		 FROM familias f JOIN miembros m ON m.familia_id = f.id JOIN perfiles p ON p.id = m.perfil_id
		 WHERE p.cuenta_id = ? AND p.propio = 1 ORDER BY f.nombre COLLATE NOCASE, f.id`, v.CuentaID)
	if err != nil {
		s.fail(w, "list families", err)
		return
	}
	defer rows.Close()
	out := []familySummary{}
	for rows.Next() {
		var f familySummary
		if err := rows.Scan(&f.ID, &f.Nombre, &f.Rol, &f.Miembros, &f.Portada); err != nil {
			s.fail(w, "scan family", err)
			return
		}
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		s.fail(w, "list families", err)
		return
	}
	rows.Close() // free the connection before the per-family queries
	for i := range out {
		var err error
		if out[i].Personas, err = s.stackOf(r.Context(), out[i].ID); err != nil {
			s.fail(w, "list family members", err)
			return
		}
		if s.cfg.Proxima == nil {
			continue
		}
		if out[i].Proxima, err = s.cfg.Proxima(r.Context(), out[i].ID); err != nil {
			s.fail(w, "next occasion", err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"familias": out})
}

func (s *Service) handleCreate(w http.ResponseWriter, r *http.Request, v Viewer) {
	var in struct{ Nombre string }
	if !readJSON(w, r, &in) {
		return
	}
	name, ok := cleanName(in.Nombre)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_name")
		return
	}
	var id int64
	err := s.inTx(r.Context(), func(tx *sql.Tx) error {
		now := s.cfg.Now()
		own, err := ownPerfil(r.Context(), tx, v, now)
		if err != nil {
			return err
		}
		if err := checkFamilyCap(r.Context(), tx, own, 0); err != nil {
			return err
		}
		if err := tx.QueryRowContext(r.Context(), `INSERT INTO familias (nombre, created_at) VALUES (?, ?) RETURNING id`,
			name, now.Unix()).Scan(&id); err != nil {
			return err
		}
		_, err = tx.ExecContext(r.Context(), `INSERT INTO miembros (familia_id, perfil_id, rol, joined_at) VALUES (?, ?, 'admin', ?)`,
			id, own, now.Unix())
		return err
	})
	if err != nil {
		s.answer(w, "create family", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

type memberView struct {
	PerfilID   int64  `json:"perfilId"`
	Nombre     string `json:"nombre"`
	Rol        string `json:"rol"`
	Gestionado bool   `json:"gestionado"` // a managed perfil (no account of its own)
	Gestor     string `json:"gestor,omitempty"`
	Tuyo       bool   `json:"tuyo"`   // the viewer's own perfil or one they manage
	Yo         bool   `json:"yo"`     // the viewer's own perfil
	Deseos     int    `json:"deseos"` // wishes in this family's occasions; says nothing about reservations
	Foto       string `json:"foto"`   // URL of the avatar photo, "" when none
	Color      string `json:"color"`  // avatar colour (see colors), "" when none
	Prueba     bool   `json:"prueba"` // a test account (preprod only)
}

type inviteView struct {
	Code      string `json:"code"`
	URL       string `json:"url"`
	ExpiresAt string `json:"expiresAt"`
}

func (s *Service) inviteView(in invite) *inviteView {
	return &inviteView{Code: in.Code, URL: s.cfg.PublicURL + "/i/" + in.Code, ExpiresAt: in.ExpiresAt.UTC().Format(time.RFC3339)}
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	m, err := memberOf(ctx, s.db, id, v.CuentaID)
	if err != nil {
		s.answer(w, "family membership", err)
		return
	}
	var name, portada string
	if err := s.db.QueryRowContext(ctx, `SELECT nombre, `+fotoURL("portada_id")+` FROM familias WHERE id = ?`, id).Scan(&name, &portada); err != nil {
		s.fail(w, "family", err)
		return
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT p.id, p.nombre, m.rol, p.propio, p.cuenta_id, coalesce(g.nombre, ''),
		        (SELECT count(*) FROM deseos d JOIN ocasiones o ON o.id = d.ocasion_id WHERE d.perfil_id = p.id AND o.familia_id = m.familia_id),
		        `+fotoURL("p.foto_id")+`, p.color,
		        EXISTS (SELECT 1 FROM cuentas c WHERE c.id = p.cuenta_id AND c.prueba = 1)
		 FROM miembros m JOIN perfiles p ON p.id = m.perfil_id
		 LEFT JOIN perfiles g ON p.propio = 0 AND g.cuenta_id = p.cuenta_id AND g.propio = 1
		 WHERE m.familia_id = ? ORDER BY m.joined_at, p.id`, id)
	if err != nil {
		s.fail(w, "members", err)
		return
	}
	defer rows.Close()
	members := []memberView{}
	for rows.Next() {
		var mv memberView
		var propio bool
		var cuenta int64
		if err := rows.Scan(&mv.PerfilID, &mv.Nombre, &mv.Rol, &propio, &cuenta, &mv.Gestor, &mv.Deseos, &mv.Foto, &mv.Color, &mv.Prueba); err != nil {
			s.fail(w, "scan member", err)
			return
		}
		mv.Gestionado = !propio
		mv.Tuyo = cuenta == v.CuentaID
		mv.Yo = propio && mv.Tuyo
		members = append(members, mv)
	}
	if err := rows.Err(); err != nil {
		s.fail(w, "members", err)
		return
	}
	var inv *inviteView
	if m.Rol == rolAdmin {
		in, err := familyInvite(ctx, s.db, id, s.cfg.Now())
		switch {
		case err == nil:
			inv = s.inviteView(in)
		case !errors.Is(err, errNotFound):
			s.fail(w, "family invite", err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id": id, "nombre": name, "rol": m.Rol, "miembros": members, "invitacion": inv, "portada": portada,
	})
}

func (s *Service) handleRename(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct{ Nombre string }
	if !readJSON(w, r, &in) {
		return
	}
	if _, err := adminOf(r.Context(), s.db, id, v.CuentaID); err != nil {
		s.answer(w, "rename family", err)
		return
	}
	name, ok := cleanName(in.Nombre)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_name")
		return
	}
	if _, err := s.db.ExecContext(r.Context(), `UPDATE familias SET nombre = ? WHERE id = ?`, name, id); err != nil {
		s.fail(w, "rename family", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"nombre": name})
}

// --- Invites -----------------------------------------------------------------

func (s *Service) handleCreateInvite(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	var in invite
	err := s.inFamilyTx(ctx, id, func(tx *sql.Tx) error {
		m, err := adminOf(ctx, tx, id, v.CuentaID)
		if err != nil {
			return err
		}
		now := s.cfg.Now()
		if err := revokeInvites(ctx, tx, id, now); err != nil {
			return err
		}
		in, err = s.insertInvite(ctx, tx, id, m.PerfilID, now)
		return err
	})
	if err != nil {
		s.answer(w, "create invite", err)
		return
	}
	writeJSON(w, http.StatusOK, s.inviteView(in))
}

// insertInvite stores a fresh invite for a family, made by perfil.
func (s *Service) insertInvite(ctx context.Context, tx *sql.Tx, familiaID, perfilID int64, now time.Time) (invite, error) {
	code := newCode()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO invitaciones (familia_id, code, perfil_id, created_at, expires_at) VALUES (?, ?, ?, ?, ?)`,
		familiaID, code, perfilID, now.Unix(), now.Add(InviteTTL).Unix()); err != nil {
		return invite{}, err
	}
	return activeInvite(ctx, tx, code, now)
}

// handleEmailInvite emails the family's current invite link to an address.
// Any member may do it; the link is the one an admin shares, or a new one
// when none is active.
func (s *Service) handleEmailInvite(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Email string `json:"email"`
	}
	ctx := r.Context()
	m, err := memberOf(ctx, s.db, id, v.CuentaID)
	if err != nil {
		s.answer(w, "email invite", err)
		return
	}
	if !readJSON(w, r, &in) {
		return
	}
	to, ok := cleanEmail(in.Email)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_email")
		return
	}
	if s.cfg.Mail == nil {
		writeError(w, http.StatusServiceUnavailable, "mail_unavailable")
		return
	}
	now := s.cfg.Now()
	for _, l := range []struct {
		l   *ratelimit.Limiter
		key string
	}{{s.mailLimit, strconv.FormatInt(v.CuentaID, 10)}, {s.toLimit, recipientKey(to)}} {
		if allowed, wait := l.l.Allow(l.key, now); !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait/time.Second)+1))
			writeError(w, http.StatusTooManyRequests, "rate_limited")
			return
		}
	}
	var inv invite
	var inviter, family string
	err = s.inFamilyTx(ctx, id, func(tx *sql.Tx) error {
		var err error
		now := s.cfg.Now()
		inv, err = familyInvite(ctx, tx, id, now)
		if errors.Is(err, errNotFound) {
			inv, err = s.insertInvite(ctx, tx, id, m.PerfilID, now)
		}
		if err != nil {
			return err
		}
		family = inv.Familia
		return tx.QueryRowContext(ctx, `SELECT nombre FROM perfiles WHERE id = ?`, m.PerfilID).Scan(&inviter)
	})
	if err != nil {
		s.answer(w, "email invite", err)
		return
	}
	msg, err := email.Render(email.KindFamilyInvite, email.FamilyInvite{
		InviterName: inviter, FamilyName: family, InviteURL: s.inviteView(inv).URL,
	})
	if err == nil {
		err = s.cfg.Mail.Send(ctx, mail.Message{To: to, Subject: msg.Subject, Text: msg.Text, HTML: msg.HTML})
	}
	if err != nil {
		s.log.Error("send invitation email", "err", err)
		writeError(w, http.StatusBadGateway, "mail_failed")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// recipientKey drops a +tag from the local part, so aliases of one mailbox share a limit.
func recipientKey(addr string) string {
	local, domain, _ := strings.Cut(addr, "@")
	local, _, _ = strings.Cut(local, "+")
	return local + "@" + domain
}

// cleanEmail trims and lower-cases a bare address and validates it.
func cleanEmail(in string) (string, bool) {
	e := strings.ToLower(strings.TrimSpace(in))
	if e == "" || len(e) > 254 || strings.ContainsAny(e, "\r\n<> ") {
		return "", false
	}
	a, err := netmail.ParseAddress(e)
	if err != nil || a.Address != e || a.Name != "" {
		return "", false
	}
	// An invitation goes to a person on the internet: the domain needs a dot.
	if _, domain, _ := strings.Cut(e, "@"); !strings.Contains(domain, ".") {
		return "", false
	}
	return e, true
}

func (s *Service) handleRevokeInvite(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if _, err := adminOf(r.Context(), s.db, id, v.CuentaID); err != nil {
		s.answer(w, "revoke invite", err)
		return
	}
	if err := revokeInvites(r.Context(), s.db, id, s.cfg.Now()); err != nil {
		s.fail(w, "revoke invite", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleInvite previews a live invite for the join page. It needs no session:
// whoever holds the link may see the family's name.
func (s *Service) handleInvite(w http.ResponseWriter, r *http.Request) {
	in, err := s.lookupInvite(r)
	if err != nil {
		s.answerInvite(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"familia": in.Familia, "invitadoPor": in.InvitadoPor, "miembros": in.Miembros,
		"expiresAt": in.ExpiresAt.UTC().Format(time.RFC3339),
	})
}

func (s *Service) handleJoin(w http.ResponseWriter, r *http.Request, v Viewer) {
	var body struct{ Nombre string }
	if !readOptionalJSON(w, r, &body) {
		return
	}
	in, err := s.lookupInvite(r)
	if err != nil {
		s.answerInvite(w, err)
		return
	}
	ctx := r.Context()
	err = s.inFamilyTx(ctx, in.FamiliaID, func(tx *sql.Tx) error {
		now := s.cfg.Now()
		if _, err := activeInvite(ctx, tx, in.Code, now); err != nil {
			return err // revoked or expired meanwhile
		}
		own, err := ownPerfil(ctx, tx, v, now)
		if err != nil {
			return err
		}
		if err := checkFamilyCap(ctx, tx, own, in.FamiliaID); err != nil {
			return err
		}
		if name, ok := cleanName(body.Nombre); ok {
			if _, err := tx.ExecContext(ctx, `UPDATE perfiles SET nombre = ? WHERE id = ?`, name, own); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO miembros (familia_id, perfil_id, rol, joined_at) VALUES (?, ?, 'miembro', ?)
			 ON CONFLICT (familia_id, perfil_id) DO NOTHING`, in.FamiliaID, own, now.Unix())
		return err
	})
	if err != nil {
		s.answerInvite(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"familiaId": in.FamiliaID})
}

func (s *Service) lookupInvite(r *http.Request) (invite, error) {
	code := r.PathValue("code")
	if !validCode(code) {
		return invite{}, errNotFound
	}
	return activeInvite(r.Context(), s.db, code, s.cfg.Now())
}

func (s *Service) answerInvite(w http.ResponseWriter, err error) {
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "invite_not_found")
		return
	}
	if errors.Is(err, errTooManyFamilias) {
		writeError(w, http.StatusConflict, "too_many_families")
		return
	}
	s.fail(w, "invite", err)
}

// --- Members -----------------------------------------------------------------

func (s *Service) handleLeave(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	err := s.inFamilyTx(ctx, id, func(tx *sql.Tx) error {
		m, err := memberOf(ctx, tx, id, v.CuentaID)
		if err != nil {
			return err
		}
		return leave(ctx, tx, m, v.CuentaID)
	})
	if err != nil {
		s.answer(w, "leave family", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleRemove takes a perfil out of a family: one's own perfil (leaving), a
// perfil one manages, or, for admins, anyone (with the perfiles they manage).
func (s *Service) handleRemove(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	target, ok := pathID(w, r, "perfil")
	if !ok {
		return
	}
	ctx := r.Context()
	err := s.inFamilyTx(ctx, id, func(tx *sql.Tx) error {
		m, err := memberOf(ctx, tx, id, v.CuentaID)
		if err != nil {
			return err
		}
		p, _, err := familyMember(ctx, tx, id, target)
		if err != nil {
			return err
		}
		switch {
		case p.ID == m.PerfilID:
			return leave(ctx, tx, m, v.CuentaID)
		case !p.Propio && p.CuentaID == v.CuentaID:
			// one's own managed perfil
		case m.Rol != rolAdmin:
			return errForbidden
		case p.Propio:
			return removeAccount(ctx, tx, id, p.CuentaID)
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM ocasiones WHERE familia_id = ? AND tipo = 'cumple' AND perfil_id = ?`, id, p.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM amigo_participantes
			 WHERE perfil_id = ?1
			   AND ocasion_id IN (SELECT id FROM ocasiones WHERE familia_id = ?2)
			   AND ocasion_id NOT IN (SELECT ocasion_id FROM amigo_sorteos)`, p.ID, id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM miembros WHERE familia_id = ? AND perfil_id = ?`, id, p.ID)
		return err
	})
	if err != nil {
		s.answer(w, "remove member", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleSetRole(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	target, ok := pathID(w, r, "perfil")
	if !ok {
		return
	}
	var in struct{ Rol string }
	if !readJSON(w, r, &in) {
		return
	}
	ctx := r.Context()
	err := s.inFamilyTx(ctx, id, func(tx *sql.Tx) error {
		if _, err := adminOf(ctx, tx, id, v.CuentaID); err != nil {
			return err
		}
		p, rol, err := familyMember(ctx, tx, id, target)
		if err != nil {
			return err
		}
		if in.Rol != rolAdmin && in.Rol != rolMiembro {
			return errBadRole
		}
		if !p.Propio && in.Rol == rolAdmin {
			return errManaged
		}
		if rol == rolAdmin && in.Rol == rolMiembro {
			admins, err := countAdmins(ctx, tx, id)
			if err != nil {
				return err
			}
			if admins <= 1 {
				return errLastAdmin
			}
		}
		_, err = tx.ExecContext(ctx, `UPDATE miembros SET rol = ? WHERE familia_id = ? AND perfil_id = ?`, in.Rol, id, p.ID)
		return err
	})
	if err != nil {
		s.answer(w, "set role", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"rol": in.Rol})
}

var (
	errBadRole         = errors.New("familias: unknown role")
	errTooManyFamilias = errors.New("familias: too many families")
	errTooManyPerfiles = errors.New("familias: too many managed perfiles")
)

// checkFamilyCap refuses a perfil that is in MaxFamilias families already,
// unless familiaID is one of them: rejoining is not a new membership.
func checkFamilyCap(ctx context.Context, q querier, perfilID, familiaID int64) error {
	var n, already int
	if err := q.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(familia_id = ?), 0) FROM miembros WHERE perfil_id = ?`,
		familiaID, perfilID).Scan(&n, &already); err != nil {
		return err
	}
	if n >= MaxFamilias && already == 0 {
		return errTooManyFamilias
	}
	return nil
}

// handleAddPerfil adds a perfil the viewer manages to a family they are in.
func (s *Service) handleAddPerfil(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct{ PerfilID int64 }
	if !readJSON(w, r, &in) {
		return
	}
	ctx := r.Context()
	err := s.inFamilyTx(ctx, id, func(tx *sql.Tx) error {
		if _, err := memberOf(ctx, tx, id, v.CuentaID); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM perfiles WHERE id = ? AND cuenta_id = ? AND propio = 0`,
			in.PerfilID, v.CuentaID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return errNotFound
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO miembros (familia_id, perfil_id, rol, joined_at) VALUES (?, ?, 'miembro', ?)
			 ON CONFLICT (familia_id, perfil_id) DO NOTHING`, id, in.PerfilID, s.cfg.Now().Unix())
		return err
	})
	if err != nil {
		s.answer(w, "add perfil", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// --- Perfiles ----------------------------------------------------------------

func (s *Service) handlePerfiles(w http.ResponseWriter, r *http.Request, v Viewer) {
	ctx := r.Context()
	if _, err := ownPerfil(ctx, s.db, v, s.cfg.Now()); err != nil {
		s.fail(w, "own perfil", err)
		return
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, nombre, propio, `+fotoURL("foto_id")+`, color FROM perfiles WHERE cuenta_id = ? ORDER BY propio DESC, nombre COLLATE NOCASE, id`, v.CuentaID)
	if err != nil {
		s.fail(w, "perfiles", err)
		return
	}
	defer rows.Close()
	out := []perfil{}
	for rows.Next() {
		var p perfil
		if err := rows.Scan(&p.ID, &p.Nombre, &p.Propio, &p.Foto, &p.Color); err != nil {
			s.fail(w, "scan perfil", err)
			return
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		s.fail(w, "perfiles", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"perfiles": out})
}

func (s *Service) handleCreatePerfil(w http.ResponseWriter, r *http.Request, v Viewer) {
	var in struct{ Nombre string }
	if !readJSON(w, r, &in) {
		return
	}
	name, ok := cleanName(in.Nombre)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_name")
		return
	}
	var id int64
	err := s.inTx(r.Context(), func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(r.Context(), `SELECT count(*) FROM perfiles WHERE cuenta_id = ? AND propio = 0`, v.CuentaID).Scan(&n); err != nil {
			return err
		}
		if n >= MaxPerfilesGestionados {
			return errTooManyPerfiles
		}
		return tx.QueryRowContext(r.Context(),
			`INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, ?, 0, ?) RETURNING id`,
			v.CuentaID, name, s.cfg.Now().Unix()).Scan(&id)
	})
	if err != nil {
		s.answer(w, "create perfil", err)
		return
	}
	writeJSON(w, http.StatusCreated, perfil{ID: id, Nombre: name})
}

func (s *Service) handleRenamePerfil(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "perfil")
	if !ok {
		return
	}
	var in struct{ Nombre string }
	if !readJSON(w, r, &in) {
		return
	}
	// Not found first: a stranger's perfil is 404 whatever the name.
	if !s.ownsPerfil(r.Context(), id, v.CuentaID) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	name, ok := cleanName(in.Nombre)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_name")
		return
	}
	if _, err := s.db.ExecContext(r.Context(), `UPDATE perfiles SET nombre = ? WHERE id = ? AND cuenta_id = ?`,
		name, id, v.CuentaID); err != nil {
		s.fail(w, "rename perfil", err)
		return
	}
	writeJSON(w, http.StatusOK, perfil{ID: id, Nombre: name})
}

func (s *Service) ownsPerfil(ctx context.Context, id, cuentaID int64) bool {
	var n int
	s.db.QueryRowContext(ctx, `SELECT count(*) FROM perfiles WHERE id = ? AND cuenta_id = ?`, id, cuentaID).Scan(&n)
	return n > 0
}

func (s *Service) handleDeletePerfil(w http.ResponseWriter, r *http.Request, v Viewer) {
	id, ok := pathID(w, r, "perfil")
	if !ok {
		return
	}
	ctx := r.Context()
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var propio bool
		err := tx.QueryRowContext(ctx, `SELECT propio FROM perfiles WHERE id = ? AND cuenta_id = ?`, id, v.CuentaID).Scan(&propio)
		if errors.Is(err, sql.ErrNoRows) {
			return errNotFound
		}
		if err != nil {
			return err
		}
		if propio {
			return errOwnPerfil
		}
		var foto sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT foto_id FROM perfiles WHERE id = ?`, id).Scan(&foto); err != nil {
			return err
		}
		if err := resetDraws(ctx, tx, `SELECT ?`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM perfiles WHERE id = ?`, id); err != nil {
			return err
		}
		return dropFoto(ctx, tx, foto)
	})
	if err != nil {
		s.answer(w, "delete perfil", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Helpers -----------------------------------------------------------------

func (s *Service) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// inFamilyTx runs fn in a transaction that holds the write lock from its
// first statement, so membership and admin checks cannot race.
func (s *Service) inFamilyTx(ctx context.Context, familiaID int64, fn func(*sql.Tx) error) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := lockFamily(ctx, tx, familiaID); err != nil {
			return err
		}
		return fn(tx)
	})
}

// answer maps domain errors to responses; anything else is a 500.
func (s *Service) answer(w http.ResponseWriter, what string, err error) {
	switch {
	case errors.Is(err, errNotFound):
		writeError(w, http.StatusNotFound, "not_found")
	case errors.Is(err, errForbidden):
		writeError(w, http.StatusForbidden, "admins_only")
	case errors.Is(err, errLastAdmin):
		writeError(w, http.StatusConflict, "last_admin")
	case errors.Is(err, errManaged):
		writeError(w, http.StatusBadRequest, "managed_perfil")
	case errors.Is(err, errTooManyFamilias):
		writeError(w, http.StatusConflict, "too_many_families")
	case errors.Is(err, errTooManyPerfiles):
		writeError(w, http.StatusConflict, "too_many_perfiles")
	case errors.Is(err, errBadRole):
		writeError(w, http.StatusBadRequest, "invalid_role")
	case errors.Is(err, errBadProfile):
		writeError(w, http.StatusBadRequest, "invalid_profile")
	case errors.Is(err, errBadFoto):
		writeError(w, http.StatusBadRequest, "invalid_foto")
	case errors.Is(err, errNotEditable):
		writeError(w, http.StatusForbidden, "not_yours")
	case errors.Is(err, errOwnPerfil):
		writeError(w, http.StatusBadRequest, "own_perfil")
	default:
		s.fail(w, what, err)
	}
}

func (s *Service) fail(w http.ResponseWriter, what string, err error) {
	s.log.Error(what, "err", err)
	writeError(w, http.StatusInternalServerError, "internal")
}

// cleanName trims a family or perfil name and checks it is 1..MaxName
// printable characters.
func cleanName(in string) (string, bool) {
	n := strings.TrimSpace(in)
	if n == "" || !utf8.ValidString(n) || utf8.RuneCountInString(n) > MaxName {
		return "", false
	}
	for _, r := range n {
		if unicode.IsControl(r) {
			return "", false
		}
	}
	return n, true
}

// newCode is a random 128-bit invite code, base64url without padding.
func newCode() string {
	b := make([]byte, 16)
	rand.Read(b) // never fails (crypto/rand, Go 1.24+)
	return base64.RawURLEncoding.EncodeToString(b)
}

const codeLen = 22 // base64url of 16 bytes

func validCode(c string) bool {
	if len(c) != codeLen {
		return false
	}
	for _, r := range c {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// pathID parses a positive integer path value; anything else is a 404.
func pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "not_found")
		return 0, false
	}
	return id, true
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	return readJSONLimit(w, r, v, maxBody)
}

func readJSONLimit(w http.ResponseWriter, r *http.Request, v any, limit int64) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request")
		return false
	}
	return true
}

// readOptionalJSON is readJSON that accepts an empty body.
func readOptionalJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(v)
	if err != nil && !errors.Is(err, io.EOF) {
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
