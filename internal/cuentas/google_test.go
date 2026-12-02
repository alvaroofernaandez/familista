package cuentas_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"

	"github.com/alvaroofernaandez/familista/internal/cuentas"
)

const googleClientID = "client-id.apps.test"

// fakeGoogle is a minimal OIDC provider: discovery, JWKS and a token endpoint
// that enforces PKCE and returns an RS256 id_token.
type fakeGoogle struct {
	t     *testing.T
	srv   *httptest.Server
	key   *rsa.PrivateKey
	clock *clock

	mu    sync.Mutex
	codes map[string]grant
}

type grant struct {
	challenge string
	claims    map[string]any
}

func newFakeGoogle(t *testing.T, c *clock) *fakeGoogle {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	g := &fakeGoogle{t: t, key: key, clock: c, codes: map[string]grant{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                g.srv.URL,
			"authorization_endpoint":                g.srv.URL + "/auth",
			"token_endpoint":                        g.srv.URL + "/token",
			"jwks_uri":                              g.srv.URL + "/jwks",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		g.mu.Lock()
		gr, ok := g.codes[r.PostForm.Get("code")]
		delete(g.codes, r.PostForm.Get("code"))
		g.mu.Unlock()
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if !ok || base64.RawURLEncoding.EncodeToString(sum[:]) != gr.challenge {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"access_token": "at", "token_type": "Bearer", "expires_in": 3600, "id_token": g.sign(gr.claims),
		})
	})
	g.srv = httptest.NewServer(mux)
	t.Cleanup(g.srv.Close)
	return g
}

func (g *fakeGoogle) sign(claims map[string]any) string {
	g.t.Helper()
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: g.key},
		(&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", "k1"))
	if err != nil {
		g.t.Fatal(err)
	}
	payload, _ := json.Marshal(claims)
	jws, err := signer.Sign(payload)
	if err != nil {
		g.t.Fatal(err)
	}
	out, err := jws.CompactSerialize()
	if err != nil {
		g.t.Fatal(err)
	}
	return out
}

// approve plays the person consenting at Google: it reads the authorization
// URL and registers a code whose id_token carries claims (plus the nonce).
func (g *fakeGoogle) approve(authURL *url.URL, claims map[string]any) (state, code string) {
	q := authURL.Query()
	now := g.clock.Now()
	full := map[string]any{
		"iss": g.srv.URL, "aud": googleClientID, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
		"nonce": q.Get("nonce"),
	}
	for k, v := range claims {
		full[k] = v
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	code = "code-" + q.Get("state")[:8]
	g.codes[code] = grant{challenge: q.Get("code_challenge"), claims: full}
	return q.Get("state"), code
}

func withGoogle(g *fakeGoogle) func(*cuentas.Config) {
	return func(c *cuentas.Config) {
		c.Google = cuentas.GoogleConfig{ClientID: googleClientID, ClientSecret: "secret", IssuerURL: g.srv.URL}
	}
}

func (e *env) get(t *testing.T, path string, cookies ...*http.Cookie) *http.Response {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, path, nil)
	for _, c := range cookies {
		r.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, r)
	return rec.Result()
}

// startGoogle begins the flow and returns the authorization URL and the
// browser's flow cookie.
func (e *env) startGoogle(t *testing.T) (*url.URL, *http.Cookie) {
	t.Helper()
	res := e.get(t, "/api/auth/google/start")
	if res.StatusCode != http.StatusFound && res.StatusCode != http.StatusSeeOther {
		t.Fatalf("start: status %d", res.StatusCode)
	}
	u, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	var flow *http.Cookie
	for _, c := range res.Cookies() {
		if strings.Contains(c.Name, "google") {
			flow = c
		}
	}
	if flow == nil || !flow.HttpOnly || !flow.Secure || flow.SameSite != http.SameSiteLaxMode {
		t.Fatalf("flow cookie: %+v", flow)
	}
	return u, flow
}

func (e *env) callback(t *testing.T, flow *http.Cookie, state, code string) *http.Response {
	t.Helper()
	return e.get(t, "/api/auth/google/callback?"+url.Values{"state": {state}, "code": {code}}.Encode(), flow)
}

func countAccounts(t *testing.T, e *env) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM cuentas`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestGoogleSignInCreatesAccount(t *testing.T) {
	e0 := &clock{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	g := newFakeGoogle(t, e0)
	e := newEnv(t, withGoogle(g), func(c *cuentas.Config) { c.Now = e0.Now })

	authURL, flow := e.startGoogle(t)
	q := authURL.Query()
	if authURL.Path != "/auth" || q.Get("client_id") != googleClientID {
		t.Fatalf("authorization URL: %s", authURL)
	}
	if q.Get("redirect_uri") != publicURL+"/api/auth/google/callback" {
		t.Errorf("redirect_uri = %q", q.Get("redirect_uri"))
	}
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("state") == "" || q.Get("nonce") == "" {
		t.Errorf("missing PKCE, state or nonce: %v", q)
	}
	if scopes := strings.Fields(q.Get("scope")); strings.Join(scopes, " ") != "openid email profile" {
		t.Errorf("scope = %q", q.Get("scope"))
	}

	state, code := g.approve(authURL, map[string]any{"sub": "g-1", "email": "Lucia@Gmail.com", "email_verified": true, "name": "Lucía"})
	res := e.callback(t, flow, state, code)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != cuentas.AfterSignInPath {
		t.Fatalf("callback: %d -> %q", res.StatusCode, res.Header.Get("Location"))
	}
	if status, email := e.me(t, sessionCookie(t, res)); status != 200 || email != "lucia@gmail.com" {
		t.Fatalf("/api/me = %d %q", status, email)
	}
}

func TestGoogleLinksByVerifiedEmail(t *testing.T) {
	c := &clock{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	g := newFakeGoogle(t, c)
	e := newEnv(t, withGoogle(g), func(cfg *cuentas.Config) { cfg.Now = c.Now })
	e.signIn(t, "lucia@gmail.com")

	for i := 0; i < 2; i++ { // second time: found by subject
		authURL, flow := e.startGoogle(t)
		state, code := g.approve(authURL, map[string]any{"sub": "g-1", "email": "lucia@gmail.com", "email_verified": true})
		if res := e.callback(t, flow, state, code); res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != cuentas.AfterSignInPath {
			t.Fatalf("callback %d: %d %q", i, res.StatusCode, res.Header.Get("Location"))
		}
	}
	if n := countAccounts(t, e); n != 1 {
		t.Fatalf("accounts = %d, want the magic-link account linked", n)
	}
	var sub string
	e.db.QueryRow(`SELECT google_sub FROM cuentas WHERE email = 'lucia@gmail.com'`).Scan(&sub)
	if sub != "g-1" {
		t.Fatalf("google_sub = %q", sub)
	}
}

func assertRejected(t *testing.T, e *env, res *http.Response) {
	t.Helper()
	if res.StatusCode != http.StatusSeeOther || !strings.HasPrefix(res.Header.Get("Location"), "/entrar?error=") {
		t.Fatalf("not rejected: %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	for _, c := range res.Cookies() {
		if c.Name == cuentas.SessionCookie(true) && c.Value != "" {
			t.Fatal("a session was opened")
		}
	}
}

func TestGoogleRejectsUnverifiedEmail(t *testing.T) {
	c := &clock{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	g := newFakeGoogle(t, c)
	e := newEnv(t, withGoogle(g), func(cfg *cuentas.Config) { cfg.Now = c.Now })
	e.signIn(t, "lucia@ejemplo.es")

	authURL, flow := e.startGoogle(t)
	state, code := g.approve(authURL, map[string]any{"sub": "g-evil", "email": "lucia@ejemplo.es", "email_verified": false})
	assertRejected(t, e, e.callback(t, flow, state, code))
	var linked int
	e.db.QueryRow(`SELECT COUNT(*) FROM cuentas WHERE google_sub IS NOT NULL`).Scan(&linked)
	if linked != 0 || countAccounts(t, e) != 1 {
		t.Fatal("an unverified email was linked or created")
	}
}

func TestGoogleRejectsStateMismatch(t *testing.T) {
	c := &clock{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	g := newFakeGoogle(t, c)
	e := newEnv(t, withGoogle(g), func(cfg *cuentas.Config) { cfg.Now = c.Now })

	authURL, flow := e.startGoogle(t)
	_, code := g.approve(authURL, map[string]any{"sub": "g-1", "email": "a@gmail.com", "email_verified": true})
	assertRejected(t, e, e.callback(t, flow, "forged-state", code))

	authURL, _ = e.startGoogle(t)
	state, code := g.approve(authURL, map[string]any{"sub": "g-1", "email": "a@gmail.com", "email_verified": true})
	assertRejected(t, e, e.get(t, "/api/auth/google/callback?"+url.Values{"state": {state}, "code": {code}}.Encode())) // no flow cookie
	if countAccounts(t, e) != 0 {
		t.Fatal("account created")
	}
}

func TestGoogleRejectsNonceMismatch(t *testing.T) {
	c := &clock{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	g := newFakeGoogle(t, c)
	e := newEnv(t, withGoogle(g), func(cfg *cuentas.Config) { cfg.Now = c.Now })

	authURL, flow := e.startGoogle(t)
	state, code := g.approve(authURL, map[string]any{"sub": "g-1", "email": "a@gmail.com", "email_verified": true, "nonce": "replayed"})
	assertRejected(t, e, e.callback(t, flow, state, code))
}

func TestGoogleHiddenWithoutClientID(t *testing.T) {
	e := newEnv(t)
	if res := e.get(t, "/api/auth/google/start"); res.StatusCode != http.StatusNotFound {
		t.Fatalf("start without client id: %d", res.StatusCode)
	}
	c := &clock{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	withG := newEnv(t, withGoogle(newFakeGoogle(t, c)))
	var out struct {
		Google bool `json:"google"`
	}
	json.NewDecoder(withG.get(t, "/api/auth/config").Body).Decode(&out)
	if !out.Google {
		t.Fatal("config does not announce Google when configured")
	}
}
