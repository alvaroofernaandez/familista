package cuentas_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alvaroofernaandez/familista/internal/cuentas"
	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/mail"
)

// fakeMail records messages instead of sending them.
type fakeMail struct {
	mu   sync.Mutex
	sent []mail.Message
}

func (f *fakeMail) Send(_ context.Context, m mail.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, m)
	return nil
}

func (f *fakeMail) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sent)
}

func (f *fakeMail) last(t *testing.T) mail.Message {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sent) == 0 {
		t.Fatal("no mail sent")
	}
	return f.sent[len(f.sent)-1]
}

type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type env struct {
	h     http.Handler
	mail  *fakeMail
	clock *clock
	db    *db.DB
	svc   *cuentas.Service
}

const publicURL = "https://familista.test"

// fakeTurnstile accepts exactly the response "pass".
func fakeTurnstile(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		ok := r.PostForm.Get("secret") == "turnstile-secret" && r.PostForm.Get("response") == "pass"
		json.NewEncoder(w).Encode(map[string]any{"success": ok})
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func newEnv(t *testing.T, opts ...func(*cuentas.Config)) *env {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "t.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if err := db.Migrate(context.Background(), d, db.Migrations()); err != nil {
		t.Fatal(err)
	}
	e := &env{mail: &fakeMail{}, clock: &clock{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}, db: d}
	cfg := cuentas.Config{
		PublicURL:          publicURL,
		SecureCookies:      true,
		TurnstileSecret:    "turnstile-secret",
		TurnstileVerifyURL: fakeTurnstile(t),
		Now:                e.clock.Now,
	}
	for _, o := range opts {
		o(&cfg)
	}
	svc := cuentas.New(d, e.mail, cfg, nil)
	e.svc = svc
	mux := http.NewServeMux()
	svc.Routes(mux)
	e.h = mux
	return e
}

type req struct {
	method, path string
	body         any
	cookie       *http.Cookie
	ip           string
	header       map[string]string
}

func (e *env) do(t *testing.T, r req) *http.Response {
	t.Helper()
	var body *strings.Reader
	if r.body != nil {
		b, _ := json.Marshal(r.body)
		body = strings.NewReader(string(b))
	} else {
		body = strings.NewReader("")
	}
	hr := httptest.NewRequest(r.method, r.path, body)
	hr.Header.Set("Content-Type", "application/json")
	hr.RemoteAddr = "192.0.2.1:5555"
	if r.ip != "" {
		hr.RemoteAddr = r.ip + ":5555"
	}
	for k, v := range r.header {
		hr.Header.Set(k, v)
	}
	if r.cookie != nil {
		hr.AddCookie(r.cookie)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, hr)
	return rec.Result()
}

func errorCode(t *testing.T, res *http.Response) string {
	t.Helper()
	var out struct {
		Error string `json:"error"`
	}
	json.NewDecoder(res.Body).Decode(&out)
	return out.Error
}

var (
	tokenRe = regexp.MustCompile(`/entrar/enlace\?t=([A-Za-z0-9_-]+)`)
	codeRe  = regexp.MustCompile(`(?m)^\s+(\d{6})\s*$`)
)

// requestLink asks for a sign-in email and returns the link token and code.
func (e *env) requestLink(t *testing.T, email string) (token, code string) {
	t.Helper()
	res := e.do(t, req{method: "POST", path: "/api/auth/email", body: map[string]string{"email": email, "turnstile": "pass"}})
	if res.StatusCode != http.StatusAccepted {
		t.Fatalf("request link for %s: status %d (%s)", email, res.StatusCode, errorCode(t, res))
	}
	m := e.mail.last(t)
	if m.To != strings.ToLower(strings.TrimSpace(email)) {
		t.Fatalf("mail to %q, want %q", m.To, email)
	}
	tm, cm := tokenRe.FindStringSubmatch(m.Text), codeRe.FindStringSubmatch(m.Text)
	if tm == nil || cm == nil {
		t.Fatalf("mail lacks link or code:\n%s", m.Text)
	}
	if !strings.Contains(m.Text, publicURL+"/entrar/enlace?t=") {
		t.Fatalf("link not under PUBLIC_URL:\n%s", m.Text)
	}
	return tm[1], cm[1]
}

func sessionCookie(t *testing.T, res *http.Response) *http.Cookie {
	t.Helper()
	for _, c := range res.Cookies() {
		if c.Name == cuentas.SessionCookie(true) && c.Value != "" {
			return c
		}
	}
	t.Fatalf("no session cookie in %v", res.Header["Set-Cookie"])
	return nil
}

func (e *env) signIn(t *testing.T, email string) *http.Cookie {
	t.Helper()
	token, _ := e.requestLink(t, email)
	res := e.do(t, req{method: "POST", path: "/api/auth/link", body: map[string]string{"token": token}})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("link sign-in: %d (%s)", res.StatusCode, errorCode(t, res))
	}
	return sessionCookie(t, res)
}

func (e *env) me(t *testing.T, c *http.Cookie) (int, string) {
	t.Helper()
	res := e.do(t, req{method: "GET", path: "/api/me", cookie: c})
	var out struct {
		Email string `json:"email"`
	}
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out.Email
}

func TestMagicLinkSignsIn(t *testing.T) {
	e := newEnv(t)
	c := e.signIn(t, "  Lucia@Ejemplo.es ")
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Errorf("cookie attributes: %+v", c)
	}
	if c.MaxAge != int((30 * 24 * time.Hour).Seconds()) {
		t.Errorf("cookie MaxAge = %d", c.MaxAge)
	}
	if status, email := e.me(t, c); status != 200 || email != "lucia@ejemplo.es" {
		t.Fatalf("/api/me = %d %q", status, email)
	}
}

func TestMagicLinkIsSingleUse(t *testing.T) {
	e := newEnv(t)
	token, code := e.requestLink(t, "lucia@ejemplo.es")
	first := e.do(t, req{method: "POST", path: "/api/auth/link", body: map[string]string{"token": token}})
	if first.StatusCode != 200 {
		t.Fatalf("first use: %d", first.StatusCode)
	}
	second := e.do(t, req{method: "POST", path: "/api/auth/link", body: map[string]string{"token": token}})
	if second.StatusCode != 400 || errorCode(t, second) != "invalid_link" {
		t.Fatalf("second use: %d", second.StatusCode)
	}
	// The code of the same email is spent with the link.
	res := e.do(t, req{method: "POST", path: "/api/auth/code", body: map[string]string{"email": "lucia@ejemplo.es", "code": code}})
	if res.StatusCode != 400 || errorCode(t, res) != "invalid_code" {
		t.Fatalf("code after link: %d", res.StatusCode)
	}
}

func TestMagicLinkExpires(t *testing.T) {
	e := newEnv(t)
	token, _ := e.requestLink(t, "lucia@ejemplo.es")
	e.clock.Advance(15*time.Minute + time.Second)
	res := e.do(t, req{method: "POST", path: "/api/auth/link", body: map[string]string{"token": token}})
	if res.StatusCode != 400 || errorCode(t, res) != "invalid_link" {
		t.Fatalf("expired link: %d", res.StatusCode)
	}
}

func TestUnknownLinkIsRejected(t *testing.T) {
	e := newEnv(t)
	for _, tok := range []string{"", "nope", strings.Repeat("A", 43)} {
		res := e.do(t, req{method: "POST", path: "/api/auth/link", body: map[string]string{"token": tok}})
		if res.StatusCode != 400 || errorCode(t, res) != "invalid_link" {
			t.Errorf("token %q: %d", tok, res.StatusCode)
		}
	}
}

func TestTokensAreStoredHashed(t *testing.T) {
	e := newEnv(t)
	token, code := e.requestLink(t, "lucia@ejemplo.es")
	c := e.signIn(t, "pablo@ejemplo.es")
	for _, secret := range []string{token, code, c.Value} {
		var n int
		err := e.db.QueryRow(`SELECT
			(SELECT COUNT(*) FROM login_tokens WHERE instr(token_hash, ?) OR instr(code_hash, ?) OR instr(hex(token_hash), ?)) +
			(SELECT COUNT(*) FROM sesiones WHERE instr(token_hash, ?))`, secret, secret, secret, secret).Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("secret %q found in the database", secret)
		}
	}
}

func TestCodeSignsIn(t *testing.T) {
	e := newEnv(t)
	_, code := e.requestLink(t, "lucia@ejemplo.es")
	res := e.do(t, req{method: "POST", path: "/api/auth/code", body: map[string]string{"email": "LUCIA@ejemplo.es", "code": code}})
	if res.StatusCode != 200 {
		t.Fatalf("code sign-in: %d (%s)", res.StatusCode, errorCode(t, res))
	}
	if status, email := e.me(t, sessionCookie(t, res)); status != 200 || email != "lucia@ejemplo.es" {
		t.Fatalf("/api/me = %d %q", status, email)
	}
	again := e.do(t, req{method: "POST", path: "/api/auth/code", body: map[string]string{"email": "lucia@ejemplo.es", "code": code}})
	if again.StatusCode != 400 {
		t.Fatalf("code reused: %d", again.StatusCode)
	}
}

func TestCodeExpires(t *testing.T) {
	e := newEnv(t)
	_, code := e.requestLink(t, "lucia@ejemplo.es")
	e.clock.Advance(16 * time.Minute)
	res := e.do(t, req{method: "POST", path: "/api/auth/code", body: map[string]string{"email": "lucia@ejemplo.es", "code": code}})
	if res.StatusCode != 400 || errorCode(t, res) != "invalid_code" {
		t.Fatalf("expired code: %d", res.StatusCode)
	}
}

func TestCodeAttemptsAreLimited(t *testing.T) {
	e := newEnv(t)
	_, code := e.requestLink(t, "lucia@ejemplo.es")
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for i := 0; i < cuentas.MaxCodeAttempts; i++ {
		res := e.do(t, req{method: "POST", path: "/api/auth/code", body: map[string]string{"email": "lucia@ejemplo.es", "code": wrong}})
		if res.StatusCode != 400 || errorCode(t, res) != "invalid_code" {
			t.Fatalf("wrong attempt %d: %d", i, res.StatusCode)
		}
	}
	res := e.do(t, req{method: "POST", path: "/api/auth/code", body: map[string]string{"email": "lucia@ejemplo.es", "code": code}})
	if res.StatusCode != 400 || errorCode(t, res) != "invalid_code" {
		t.Fatalf("right code after %d wrong attempts: %d", cuentas.MaxCodeAttempts, res.StatusCode)
	}
}

func TestNoAccountEnumeration(t *testing.T) {
	e := newEnv(t)
	e.signIn(t, "existe@ejemplo.es")
	answer := func(email string) (int, string) {
		res := e.do(t, req{method: "POST", path: "/api/auth/email", body: map[string]string{"email": email, "turnstile": "pass"}})
		return res.StatusCode, readAll(t, res)
	}
	before := e.mail.count()
	s1, b1 := answer("existe@ejemplo.es")
	s2, b2 := answer("nadie@ejemplo.es")
	if s1 != s2 || b1 != b2 {
		t.Fatalf("answers differ: existing %d %q, new %d %q", s1, b1, s2, b2)
	}
	if e.mail.count() != before+2 {
		t.Fatalf("mails sent = %d, want both", e.mail.count()-before)
	}
}

func readAll(t *testing.T, res *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTurnstileIsRequired(t *testing.T) {
	e := newEnv(t)
	for _, tok := range []string{"", "fail"} {
		res := e.do(t, req{method: "POST", path: "/api/auth/email", body: map[string]string{"email": "lucia@ejemplo.es", "turnstile": tok}})
		if res.StatusCode != 400 || errorCode(t, res) != "turnstile_failed" {
			t.Errorf("turnstile %q: %d", tok, res.StatusCode)
		}
	}
	if e.mail.count() != 0 {
		t.Fatal("mail sent without a passed challenge")
	}
}

func TestFailedChallengesDoNotSpendTheVictimsLimits(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < cuentas.EmailRequestsPerEmail+cuentas.EmailRequestsPerIP; i++ {
		res := e.do(t, req{method: "POST", path: "/api/auth/email", body: map[string]string{"email": "lucia@ejemplo.es", "turnstile": "fail"}})
		if res.StatusCode != 400 || errorCode(t, res) != "turnstile_failed" {
			t.Fatalf("failed challenge %d: %d", i, res.StatusCode)
		}
	}
	res := e.do(t, req{method: "POST", path: "/api/auth/email", body: map[string]string{"email": "lucia@ejemplo.es", "turnstile": "pass"}})
	if res.StatusCode != 202 {
		t.Fatalf("the real owner is locked out: %d", res.StatusCode)
	}
}

func TestInvalidEmailIsRejected(t *testing.T) {
	e := newEnv(t)
	for _, em := range []string{"", "lucia", "Lucía <lucia@ejemplo.es>", "a@b.es\r\nBcc: x@y.es", strings.Repeat("a", 250) + "@b.es"} {
		res := e.do(t, req{method: "POST", path: "/api/auth/email", body: map[string]string{"email": em, "turnstile": "pass"}})
		if res.StatusCode != 400 || errorCode(t, res) != "invalid_email" {
			t.Errorf("email %q: %d", em, res.StatusCode)
		}
	}
}

func TestRateLimitPerEmailIsPerClient(t *testing.T) {
	e := newEnv(t)
	send := func(ip string) *http.Response {
		return e.do(t, req{method: "POST", path: "/api/auth/email", ip: ip, body: map[string]string{"email": "lucia@ejemplo.es", "turnstile": "pass"}})
	}
	for i := 0; i < cuentas.EmailRequestsPerEmail; i++ {
		if res := send("198.51.100.1"); res.StatusCode != 202 {
			t.Fatalf("request %d: %d", i, res.StatusCode)
		}
	}
	res := send("198.51.100.1")
	if res.StatusCode != 429 || errorCode(t, res) != "rate_limited" || res.Header.Get("Retry-After") == "" {
		t.Fatalf("over the per-client limit: %d %v", res.StatusCode, res.Header)
	}
	if res := send("203.0.113.9"); res.StatusCode != 202 {
		t.Fatalf("another client is locked out by the first: %d", res.StatusCode)
	}
	e.clock.Advance(time.Hour + time.Second)
	if res := send("198.51.100.1"); res.StatusCode != 202 {
		t.Fatalf("after the window: %d", res.StatusCode)
	}
}

func TestRateLimitPerAddressOverall(t *testing.T) {
	e := newEnv(t)
	send := func(i int) *http.Response {
		return e.do(t, req{method: "POST", path: "/api/auth/email", ip: "198.51.100." + strconv.Itoa(i+1), body: map[string]string{"email": "lucia@ejemplo.es", "turnstile": "pass"}})
	}
	for i := 0; i < cuentas.EmailRequestsPerAddress; i++ {
		if res := send(i); res.StatusCode != 202 {
			t.Fatalf("request %d: %d", i, res.StatusCode)
		}
	}
	res := send(cuentas.EmailRequestsPerAddress)
	if res.StatusCode != 429 || errorCode(t, res) != "rate_limited" {
		t.Fatalf("over the per-address limit: %d", res.StatusCode)
	}
	if e.mail.count() != cuentas.EmailRequestsPerAddress {
		t.Fatalf("mails = %d", e.mail.count())
	}
}

func TestRateLimitPerIP(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < cuentas.EmailRequestsPerIP; i++ {
		res := e.do(t, req{method: "POST", path: "/api/auth/email", body: map[string]string{"email": "p" + strings.Repeat("x", i) + "@ejemplo.es", "turnstile": "pass"}})
		if res.StatusCode != 202 {
			t.Fatalf("request %d: %d", i, res.StatusCode)
		}
	}
	res := e.do(t, req{method: "POST", path: "/api/auth/email", body: map[string]string{"email": "otra@ejemplo.es", "turnstile": "pass"}})
	if res.StatusCode != 429 || errorCode(t, res) != "rate_limited" {
		t.Fatalf("over the per-IP limit: %d", res.StatusCode)
	}
	other := e.do(t, req{method: "POST", path: "/api/auth/email", ip: "203.0.113.7", body: map[string]string{"email": "otra@ejemplo.es", "turnstile": "pass"}})
	if other.StatusCode != 202 {
		t.Fatalf("another IP is limited too: %d", other.StatusCode)
	}
}

func TestVerifyAttemptsArePerIPLimited(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < cuentas.VerifyAttemptsPerIP; i++ {
		e.do(t, req{method: "POST", path: "/api/auth/link", body: map[string]string{"token": "nope"}})
	}
	res := e.do(t, req{method: "POST", path: "/api/auth/code", body: map[string]string{"email": "a@b.es", "code": "123456"}})
	if res.StatusCode != 429 {
		t.Fatalf("verify over the per-IP limit: %d", res.StatusCode)
	}
}

func TestMeWithoutSession(t *testing.T) {
	e := newEnv(t)
	for _, c := range []*http.Cookie{nil, {Name: cuentas.SessionCookie(true), Value: "forged"}} {
		if status, _ := e.me(t, c); status != 401 {
			t.Errorf("cookie %v: %d", c, status)
		}
	}
}

func TestSessionSlidesAndExpires(t *testing.T) {
	e := newEnv(t)
	c := e.signIn(t, "lucia@ejemplo.es")
	e.clock.Advance(20 * 24 * time.Hour)
	if s, _ := e.me(t, c); s != 200 {
		t.Fatalf("day 20: %d", s)
	}
	e.clock.Advance(20 * 24 * time.Hour) // day 40, 20 days after the last use
	if s, _ := e.me(t, c); s != 200 {
		t.Fatalf("day 40 (sliding): %d", s)
	}
	e.clock.Advance(30*24*time.Hour + time.Minute)
	if s, _ := e.me(t, c); s != 401 {
		t.Fatalf("30 idle days: %d", s)
	}
}

func TestSignOut(t *testing.T) {
	e := newEnv(t)
	c := e.signIn(t, "lucia@ejemplo.es")
	other := e.signIn(t, "lucia@ejemplo.es")
	res := e.do(t, req{method: "POST", path: "/api/auth/signout", cookie: c})
	if res.StatusCode != 204 {
		t.Fatalf("signout: %d", res.StatusCode)
	}
	cleared := false
	for _, k := range res.Cookies() {
		cleared = cleared || (k.Name == c.Name && k.MaxAge < 0)
	}
	if !cleared {
		t.Error("signout does not clear the cookie")
	}
	if s, _ := e.me(t, c); s != 401 {
		t.Fatalf("signed-out session still valid: %d", s)
	}
	if s, _ := e.me(t, other); s != 200 {
		t.Fatalf("signout ended another device: %d", s)
	}
}

func TestSignOutEverywhere(t *testing.T) {
	e := newEnv(t)
	a := e.signIn(t, "lucia@ejemplo.es")
	b := e.signIn(t, "lucia@ejemplo.es")
	someoneElse := e.signIn(t, "pablo@ejemplo.es")
	if res := e.do(t, req{method: "POST", path: "/api/auth/signout-all", cookie: a}); res.StatusCode != 204 {
		t.Fatalf("signout-all: %d", res.StatusCode)
	}
	for name, c := range map[string]*http.Cookie{"a": a, "b": b} {
		if s, _ := e.me(t, c); s != 401 {
			t.Errorf("session %s survived: %d", name, s)
		}
	}
	if s, _ := e.me(t, someoneElse); s != 200 {
		t.Errorf("another account was signed out: %d", s)
	}
	if res := e.do(t, req{method: "POST", path: "/api/auth/signout-all"}); res.StatusCode != 401 {
		t.Errorf("signout-all without session: %d", res.StatusCode)
	}
}

func TestPublicConfig(t *testing.T) {
	e := newEnv(t)
	res := e.do(t, req{method: "GET", path: "/api/auth/config"})
	var out struct {
		Google bool `json:"google"`
	}
	json.NewDecoder(res.Body).Decode(&out)
	if res.StatusCode != 200 || out.Google {
		t.Fatalf("config: %d google=%v", res.StatusCode, out.Google)
	}
}

func TestRateLimitIPHonoursProxyHeaderOnlyFromPrivatePeers(t *testing.T) {
	send := func(e *env, peer, xff, email string) int {
		hr := httptest.NewRequest("POST", "/api/auth/email", strings.NewReader(`{"email":"`+email+`","turnstile":"pass"}`))
		hr.RemoteAddr = peer + ":1234"
		hr.Header.Set("X-Forwarded-For", xff)
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, hr)
		return rec.Code
	}
	t.Run("public peer cannot spoof", func(t *testing.T) {
		e := newEnv(t)
		for i := 0; i < cuentas.EmailRequestsPerIP; i++ {
			send(e, "192.0.2.50", "198.51.100."+strconv.Itoa(i), "a"+strconv.Itoa(i)+"@ejemplo.es")
		}
		if got := send(e, "192.0.2.50", "198.51.100.200", "z@ejemplo.es"); got != 429 {
			t.Fatalf("spoofed header bypassed the limit: %d", got)
		}
	})
	t.Run("private proxy forwards the client", func(t *testing.T) {
		e := newEnv(t)
		for i := 0; i < cuentas.EmailRequestsPerIP; i++ {
			send(e, "172.18.0.2", "10.9.9.9, 198.51.100.7", "a"+strconv.Itoa(i)+"@ejemplo.es")
		}
		if got := send(e, "172.18.0.2", "198.51.100.7", "z@ejemplo.es"); got != 429 {
			t.Fatalf("same client through the proxy not limited: %d", got)
		}
		if got := send(e, "172.18.0.2", "198.51.100.8", "z@ejemplo.es"); got != 202 {
			t.Fatalf("other client through the proxy limited: %d", got)
		}
	})
}

func TestPeekReadsTheSessionWithoutSlidingIt(t *testing.T) {
	e := newEnv(t)
	c := e.signIn(t, "lucia@ejemplo.es")
	hr := httptest.NewRequest("GET", "/api/me", nil)
	hr.AddCookie(c)
	id, ok := e.svc.Peek(hr)
	if !ok || id == 0 {
		t.Fatalf("Peek = %d, %v; want the account", id, ok)
	}
	var want int64
	if err := e.db.QueryRow(`SELECT id FROM cuentas WHERE email = 'lucia@ejemplo.es'`).Scan(&want); err != nil || id != want {
		t.Fatalf("Peek id = %d, want %d (%v)", id, want, err)
	}
	e.clock.Advance(20 * 24 * time.Hour)
	if _, ok := e.svc.Peek(hr); !ok {
		t.Fatal("day 20: Peek lost the session")
	}
	e.clock.Advance(11 * 24 * time.Hour) // day 31: expired unless Peek had slid it
	if _, ok := e.svc.Peek(hr); ok {
		t.Error("Peek slid the session")
	}
	if _, ok := e.svc.Peek(httptest.NewRequest("GET", "/api/me", nil)); ok {
		t.Error("Peek without a cookie succeeded")
	}
}
