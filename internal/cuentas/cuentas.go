// Package cuentas is the accounts feature: sign-in by magic link or code,
// Google sign-in, sessions and their HTTP handlers.
//
// Sign-in never reveals whether an account exists: any valid email gets the
// same answer and the same email; the account is created on first sign-in.
package cuentas

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	netmail "net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/email"
	"github.com/alvaroofernaandez/familista/internal/mail"
	"github.com/alvaroofernaandez/familista/internal/ratelimit"
)

// Limits. Exported so tests read the same numbers.
const (
	MaxCodeAttempts         = 5  // per sign-in email
	EmailRequestsPerEmail   = 5  // sign-in emails per address and client per hour
	EmailRequestsPerAddress = 20 // sign-in emails per address per hour, from any client
	EmailRequestsPerIP      = 20 // sign-in emails per client IP per hour
	VerifyAttemptsPerIP     = 30 // link or code checks per client IP per 15 min
)

const (
	loginTTL       = 15 * time.Minute
	sessionTTL     = 30 * 24 * time.Hour
	sessionRefresh = 24 * time.Hour // extend a session at most once a day
	maxBody        = 4 << 10
	// LinkPath is the page the magic link opens; it posts the token back.
	LinkPath = "/entrar/enlace"
)

// Config configures the service. Zero values are not usable defaults except
// where noted.
type Config struct {
	PublicURL          string // base of links in emails, no trailing slash
	SecureCookies      bool
	TurnstileSecret    string
	TurnstileSiteKey   string // published to the sign-in page
	TurnstileVerifyURL string // default: Cloudflare siteverify
	Google             GoogleConfig
	// BeforeDelete runs inside the account deletion transaction, before the cuenta row goes.
	BeforeDelete func(ctx context.Context, tx *sql.Tx, cuentaID int64) error
	Now          func() time.Time // default time.Now
	HTTPClient   *http.Client     // default: 10 s timeout
	// Pruebas enables the test sign-in of preprod (POST /api/pruebas/cuenta).
	Pruebas bool
}

// Service holds the accounts feature.
type Service struct {
	cfg    Config
	store  store
	mail   mail.Sender
	log    *slog.Logger
	now    func() time.Time
	client *http.Client
	google *google

	perEmail, perAddress, perIP, verifyPerIP *ratelimit.Limiter
}

// New builds the service. log may be nil.
func New(d *db.DB, sender mail.Sender, cfg Config, log *slog.Logger) *Service {
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.TurnstileVerifyURL == "" {
		cfg.TurnstileVerifyURL = turnstileVerifyURL
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	cfg.PublicURL = strings.TrimRight(cfg.PublicURL, "/")
	s := &Service{
		cfg: cfg, store: store{d}, mail: sender, log: log, now: cfg.Now, client: cfg.HTTPClient,
		perEmail:    ratelimit.New(EmailRequestsPerEmail, time.Hour),
		perAddress:  ratelimit.New(EmailRequestsPerAddress, time.Hour),
		perIP:       ratelimit.New(EmailRequestsPerIP, time.Hour),
		verifyPerIP: ratelimit.New(VerifyAttemptsPerIP, 15*time.Minute),
	}
	s.google = newGoogle(cfg, s)
	return s
}

// SessionCookie is the session cookie name. With Secure cookies it uses the
// __Host- prefix, which pins it to this host, path / and HTTPS.
func SessionCookie(secure bool) string {
	if secure {
		return "__Host-sesion"
	}
	return "sesion"
}

// Routes registers the accounts API on mux.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/auth/config", s.handleConfig)
	mux.HandleFunc("POST /api/auth/email", s.handleEmail)
	mux.HandleFunc("POST /api/auth/link", s.handleLink)
	mux.HandleFunc("POST /api/auth/code", s.handleCode)
	mux.HandleFunc("POST /api/auth/signout", s.handleSignOut)
	mux.HandleFunc("POST /api/auth/signout-all", s.handleSignOutAll)
	mux.HandleFunc("GET /api/me", s.handleMe)
	mux.HandleFunc("DELETE /api/me", s.handleDeleteAccount)
	mux.HandleFunc("GET /api/me/preferences", s.handlePreferences)
	mux.HandleFunc("PUT /api/me/preferences", s.handleSavePreferences)
	s.google.routes(mux)
	if s.cfg.Pruebas {
		mux.HandleFunc("POST /api/pruebas/cuenta", s.handlePruebaCuenta)
	}
}

func (s *Service) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"turnstileSiteKey": s.cfg.TurnstileSiteKey,
		"google":           s.google.enabled(),
		"pruebas":          s.cfg.Pruebas,
	})
}

func (s *Service) handleEmail(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Turnstile string }
	if !readJSON(w, r, &in) {
		return
	}
	addr, ok := normaliseEmail(in.Email)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_email")
		return
	}
	now := s.now()
	// The challenge goes first: a failed one must not spend the limits of the
	// address or IP it names.
	if !s.verifyTurnstile(r.Context(), in.Turnstile, clientIP(r)) {
		writeError(w, http.StatusBadRequest, "turnstile_failed")
		return
	}
	client := rateKey(clientIP(r))
	// A bucket per (address, client) keeps one client from locking a person out;
	// the per-address bucket still caps the mail that reaches a mailbox.
	if !s.limit(w, s.perIP, client, now) || !s.limit(w, s.perEmail, addr+"|"+client, now) || !s.limit(w, s.perAddress, addr, now) {
		return
	}

	token, code := newToken(), newCode()
	th := hash(token)
	if err := s.store.createLogin(r.Context(), addr, th, codeHash(th, code), now); err != nil {
		s.fail(w, "create login", err)
		return
	}
	msg, err := email.Render(email.KindMagicLink, email.MagicLink{
		EntryURL: s.cfg.PublicURL + LinkPath + "?t=" + token,
		Code:     code,
		Minutes:  int(loginTTL / time.Minute),
	})
	if err != nil {
		s.fail(w, "render magic link", err)
		return
	}
	if err := s.mail.Send(r.Context(), mail.Message{To: addr, Subject: msg.Subject, Text: msg.Text, HTML: msg.HTML}); err != nil {
		s.log.Error("send magic link", "err", err)
		writeError(w, http.StatusServiceUnavailable, "mail_failed")
		return
	}
	// Same answer whether or not an account exists for addr.
	writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}

func (s *Service) handleLink(w http.ResponseWriter, r *http.Request) {
	var in struct{ Token string }
	if !readJSON(w, r, &in) || !s.limit(w, s.verifyPerIP, rateKey(clientIP(r)), s.now()) {
		return
	}
	addr, err := s.store.consumeLink(r.Context(), hash(in.Token), s.now())
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusBadRequest, "invalid_link")
		return
	}
	if err != nil {
		s.fail(w, "consume link", err)
		return
	}
	s.signIn(w, r, addr)
}

func (s *Service) handleCode(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Code string }
	if !readJSON(w, r, &in) || !s.limit(w, s.verifyPerIP, rateKey(clientIP(r)), s.now()) {
		return
	}
	addr, ok := normaliseEmail(in.Email)
	code := strings.TrimSpace(in.Code)
	if !ok || len(code) != 6 {
		writeError(w, http.StatusBadRequest, "invalid_code")
		return
	}
	err := s.store.consumeCode(r.Context(), addr, code, s.now())
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusBadRequest, "invalid_code")
		return
	}
	if err != nil {
		s.fail(w, "consume code", err)
		return
	}
	s.signIn(w, r, addr)
}

// signIn opens a session for the account of addr, creating the account.
func (s *Service) signIn(w http.ResponseWriter, r *http.Request, addr string) {
	c, err := s.store.accountByEmail(r.Context(), addr, s.now())
	if err != nil {
		s.fail(w, "account by email", err)
		return
	}
	if err := s.startSession(w, r.Context(), c.ID); err != nil {
		s.fail(w, "create session", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) startSession(w http.ResponseWriter, ctx context.Context, cuentaID int64) error {
	token := newToken()
	if err := s.store.createSession(ctx, cuentaID, hash(token), s.now()); err != nil {
		return err
	}
	s.setSessionCookie(w, token)
	return nil
}

func (s *Service) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookie(s.cfg.SecureCookies), Value: token, Path: "/",
		MaxAge: int(sessionTTL / time.Second), HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Service) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookie(s.cfg.SecureCookies), Value: "", Path: "/",
		MaxAge: -1, HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode,
	})
}

// Authenticate returns the account of the request's session, sliding its
// expiry (and the cookie) forward at most once a day.
func (s *Service) Authenticate(w http.ResponseWriter, r *http.Request) (Cuenta, bool) {
	ck, err := r.Cookie(SessionCookie(s.cfg.SecureCookies))
	if err != nil || ck.Value == "" {
		return Cuenta{}, false
	}
	now := s.now()
	c, exp, err := s.store.session(r.Context(), hash(ck.Value), now)
	if err != nil {
		if !errors.Is(err, errNotFound) {
			s.log.Error("session lookup", "err", err)
		}
		return Cuenta{}, false
	}
	if exp.Sub(now) < sessionTTL-sessionRefresh {
		if err := s.store.extendSession(r.Context(), hash(ck.Value), now.Add(sessionTTL)); err != nil {
			s.log.Error("extend session", "err", err)
		} else {
			s.setSessionCookie(w, ck.Value)
		}
	}
	return c, true
}

// Peek returns the account id of the request's session without touching
// anything: no sliding, no cookie. For observers such as the metrics.
func (s *Service) Peek(r *http.Request) (int64, bool) {
	ck, err := r.Cookie(SessionCookie(s.cfg.SecureCookies))
	if err != nil || ck.Value == "" {
		return 0, false
	}
	c, _, err := s.store.session(r.Context(), hash(ck.Value), s.now())
	if err != nil {
		return 0, false
	}
	return c.ID, true
}

func (s *Service) handleMe(w http.ResponseWriter, r *http.Request) {
	c, ok := s.Authenticate(w, r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"email": c.Email, "name": c.Name})
}

func (s *Service) handleSignOut(w http.ResponseWriter, r *http.Request) {
	if ck, err := r.Cookie(SessionCookie(s.cfg.SecureCookies)); err == nil && ck.Value != "" {
		if err := s.store.deleteSession(r.Context(), hash(ck.Value)); err != nil {
			s.fail(w, "delete session", err)
			return
		}
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleSignOutAll(w http.ResponseWriter, r *http.Request) {
	c, ok := s.Authenticate(w, r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	if err := s.store.deleteSessions(r.Context(), c.ID); err != nil {
		s.fail(w, "delete sessions", err)
		return
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// limit records a hit and, when over the limit, answers 429 and returns false.
func (s *Service) limit(w http.ResponseWriter, l *ratelimit.Limiter, key string, now time.Time) bool {
	ok, wait := l.Allow(key, now)
	if !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait/time.Second)+1))
		writeError(w, http.StatusTooManyRequests, "rate_limited")
	}
	return ok
}

func (s *Service) fail(w http.ResponseWriter, what string, err error) {
	s.log.Error(what, "err", err)
	writeError(w, http.StatusInternalServerError, "internal")
}

// normaliseEmail trims and lower-cases a bare address and validates it.
func normaliseEmail(in string) (string, bool) {
	e := strings.ToLower(strings.TrimSpace(in))
	if e == "" || len(e) > 254 || strings.ContainsAny(e, "\r\n<> ") {
		return "", false
	}
	a, err := netmail.ParseAddress(e)
	if err != nil || a.Address != e || a.Name != "" {
		return "", false
	}
	return e, true
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	if err := dec.Decode(v); err != nil {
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

// writeError answers with a stable error code; the pages map codes to copy.
func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
