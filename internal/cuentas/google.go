package cuentas

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// GoogleConfig enables Google sign-in when ClientID is set.
type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	IssuerURL    string // default https://accounts.google.com (tests use a fake)
}

const (
	googleIssuer = "https://accounts.google.com"
	// GoogleCallbackPath is registered in Google Cloud Console: keep it exact.
	GoogleCallbackPath = "/api/auth/google/callback"
	// AfterSignInPath is where the browser lands once signed in.
	AfterSignInPath = "/ajustes/sesion"

	googleFlowPath   = "/api/auth/google"
	googleFlowMaxAge = 600 // seconds to finish the consent screen
)

// google runs the OpenID Connect code flow with PKCE, state and nonce.
type google struct {
	s   *Service
	cfg GoogleConfig

	mu       sync.Mutex
	provider *oidc.Provider // discovered on first use, then cached
}

func newGoogle(cfg Config, s *Service) *google {
	g := &google{s: s, cfg: cfg.Google}
	if g.cfg.IssuerURL == "" {
		g.cfg.IssuerURL = googleIssuer
	}
	return g
}

func (g *google) enabled() bool { return g.cfg.ClientID != "" }

// routes registers the flow only when Google is configured, so the pages
// can hide the button and the endpoints do not exist otherwise.
func (g *google) routes(mux *http.ServeMux) {
	if !g.enabled() {
		return
	}
	mux.HandleFunc("GET "+googleFlowPath+"/start", g.start)
	mux.HandleFunc("GET "+GoogleCallbackPath, g.callback)
}

func (g *google) flowCookie() string {
	if g.s.cfg.SecureCookies {
		return "__Secure-google"
	}
	return "google"
}

// discover returns the cached provider. Discovery and key fetches use a
// background context: the provider outlives the request that created it.
func (g *google) discover() (*oidc.Provider, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.provider != nil {
		return g.provider, nil
	}
	p, err := oidc.NewProvider(oidc.ClientContext(context.Background(), g.s.client), g.cfg.IssuerURL)
	if err != nil {
		return nil, err
	}
	g.provider = p
	return p, nil
}

func (g *google) oauth(p *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     g.cfg.ClientID,
		ClientSecret: g.cfg.ClientSecret,
		Endpoint:     p.Endpoint(),
		RedirectURL:  g.s.cfg.PublicURL + GoogleCallbackPath,
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
	}
}

func (g *google) start(w http.ResponseWriter, r *http.Request) {
	p, err := g.discover()
	if err != nil {
		g.s.log.Error("google discovery", "err", err)
		http.Redirect(w, r, "/entrar?error=google", http.StatusSeeOther)
		return
	}
	state, nonce, verifier := newToken(), newToken(), oauth2.GenerateVerifier()
	http.SetCookie(w, &http.Cookie{
		Name: g.flowCookie(), Value: state + "." + nonce + "." + verifier, Path: googleFlowPath,
		MaxAge: googleFlowMaxAge, HttpOnly: true, Secure: g.s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode,
	})
	url := g.oauth(p).AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("prompt", "select_account"))
	http.Redirect(w, r, url, http.StatusFound)
}

func (g *google) callback(w http.ResponseWriter, r *http.Request) {
	ck, err := r.Cookie(g.flowCookie())
	http.SetCookie(w, &http.Cookie{
		Name: g.flowCookie(), Value: "", Path: googleFlowPath, MaxAge: -1,
		HttpOnly: true, Secure: g.s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode,
	})
	if err != nil {
		g.reject(w, r, errors.New("no flow cookie"))
		return
	}
	cuenta, err := g.identify(r, ck.Value)
	if err != nil {
		g.reject(w, r, err)
		return
	}
	if err := g.s.startSession(w, r.Context(), cuenta.ID); err != nil {
		g.reject(w, r, err)
		return
	}
	http.Redirect(w, r, AfterSignInPath, http.StatusSeeOther)
}

// identify checks state, exchanges the code with the PKCE verifier, verifies
// the id_token and its nonce, and resolves the account by subject or by
// verified email.
func (g *google) identify(r *http.Request, flow string) (Cuenta, error) {
	parts := strings.Split(flow, ".")
	if len(parts) != 3 {
		return Cuenta{}, errors.New("malformed flow cookie")
	}
	state, nonce, verifier := parts[0], parts[1], parts[2]
	q := r.URL.Query()
	if e := q.Get("error"); e != "" {
		return Cuenta{}, fmt.Errorf("google says %q", e)
	}
	if subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(state)) != 1 {
		return Cuenta{}, errors.New("state mismatch")
	}
	p, err := g.discover()
	if err != nil {
		return Cuenta{}, err
	}
	ctx := oidc.ClientContext(r.Context(), g.s.client)
	tok, err := g.oauth(p).Exchange(ctx, q.Get("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		return Cuenta{}, fmt.Errorf("exchange: %w", err)
	}
	raw, _ := tok.Extra("id_token").(string)
	idt, err := p.Verifier(&oidc.Config{ClientID: g.cfg.ClientID, Now: g.s.now}).Verify(ctx, raw)
	if err != nil {
		return Cuenta{}, fmt.Errorf("id token: %w", err)
	}
	if subtle.ConstantTimeCompare([]byte(idt.Nonce), []byte(nonce)) != 1 {
		return Cuenta{}, errors.New("nonce mismatch")
	}
	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
	}
	if err := idt.Claims(&claims); err != nil {
		return Cuenta{}, err
	}
	addr, ok := normaliseEmail(claims.Email)
	if !ok || !claims.EmailVerified {
		return Cuenta{}, errors.New("email missing or not verified")
	}
	return g.s.store.accountForGoogle(r.Context(), idt.Subject, addr, claims.Name, g.s.now())
}

func (g *google) reject(w http.ResponseWriter, r *http.Request, err error) {
	g.s.log.Warn("google sign-in rejected", "err", err)
	http.Redirect(w, r, "/entrar?error=google", http.StatusSeeOther)
}
