package cuentas_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/alvaroofernaandez/familista/internal/cuentas"
)

func (e *env) prefs(t *testing.T, c *http.Cookie) (int, map[string]string) {
	t.Helper()
	res := e.do(t, req{method: "GET", path: "/api/me/preferences", cookie: c})
	var out map[string]string
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func TestPreferencesNeedASession(t *testing.T) {
	e := newEnv(t)
	for _, method := range []string{"GET", "PUT"} {
		res := e.do(t, req{method: method, path: "/api/me/preferences", body: map[string]string{"theme": "dark"}})
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s without session: %d", method, res.StatusCode)
		}
	}
}

func TestPreferencesDefaultsPersistAndMerge(t *testing.T) {
	e := newEnv(t)
	c := e.signIn(t, "lucia@ejemplo.es")
	status, p := e.prefs(t, c)
	if status != 200 || p["theme"] != "system" || p["accent"] != "tinta" || p["textSize"] != "m" ||
		p["density"] != "comfortable" || p["font"] != "default" || p["headings"] != "handwritten" ||
		p["motion"] != "system" || p["contrast"] != "system" {
		t.Fatalf("defaults = %d %v", status, p)
	}
	res := e.do(t, req{method: "PUT", path: "/api/me/preferences", cookie: c, body: map[string]string{"theme": "dark", "textSize": "xl"}})
	if res.StatusCode != 200 {
		t.Fatalf("PUT: %d %s", res.StatusCode, errorCode(t, res))
	}
	res = e.do(t, req{method: "PUT", path: "/api/me/preferences", cookie: c, body: map[string]string{"accent": "lacre"}})
	if res.StatusCode != 200 {
		t.Fatalf("second PUT: %d", res.StatusCode)
	}
	if _, p = e.prefs(t, c); p["theme"] != "dark" || p["textSize"] != "xl" || p["accent"] != "lacre" {
		t.Fatalf("after merge = %v", p)
	}
	// A new session of the same cuenta sees the same preferences; another cuenta does not.
	if _, p = e.prefs(t, e.signIn(t, "lucia@ejemplo.es")); p["theme"] != "dark" {
		t.Errorf("second session = %v", p)
	}
	if _, p = e.prefs(t, e.signIn(t, "pablo@ejemplo.es")); p["theme"] != "system" {
		t.Errorf("other cuenta = %v", p)
	}
}

func TestPreferencesRejectValuesOutsideTheAllowlist(t *testing.T) {
	e := newEnv(t)
	c := e.signIn(t, "lucia@ejemplo.es")
	for name, body := range map[string]any{
		"bad value":   map[string]string{"theme": "neon"},
		"unknown key": map[string]string{"colour": "red"},
		"empty":       map[string]string{"accent": ""},
		"valid+bad":   map[string]string{"theme": "dark", "textSize": "huge"},
		"not an obj":  []string{"dark"},
	} {
		res := e.do(t, req{method: "PUT", path: "/api/me/preferences", cookie: c, body: body})
		if res.StatusCode != 400 || errorCode(t, res) != "invalid_preferences" {
			t.Errorf("%s: %d", name, res.StatusCode)
		}
	}
	if _, p := e.prefs(t, c); p["theme"] != "system" {
		t.Errorf("a rejected request changed preferences: %v", p)
	}
}

func (e *env) deleteAccount(t *testing.T, c *http.Cookie, confirm string, hdr map[string]string) *http.Response {
	t.Helper()
	return e.do(t, req{method: "DELETE", path: "/api/me", cookie: c, body: map[string]string{"confirm": confirm}, header: hdr})
}

func (e *env) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.db.QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestDeleteAccountKillsEverySession(t *testing.T) {
	e := newEnv(t)
	c1 := e.signIn(t, "lucia@ejemplo.es")
	c2 := e.signIn(t, "lucia@ejemplo.es")
	other := e.signIn(t, "pablo@ejemplo.es")
	e.do(t, req{method: "PUT", path: "/api/me/preferences", cookie: c1, body: map[string]string{"theme": "dark"}})

	res := e.deleteAccount(t, c1, "borrar", nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: %d %s", res.StatusCode, errorCode(t, res))
	}
	for i, c := range []*http.Cookie{c1, c2} {
		if status, _ := e.me(t, c); status != http.StatusUnauthorized {
			t.Errorf("session %d still works after deletion: %d", i+1, status)
		}
	}
	if status, _ := e.me(t, other); status != 200 {
		t.Errorf("another cuenta lost its session: %d", status)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM cuentas WHERE email = ?`, "lucia@ejemplo.es"); n != 0 {
		t.Errorf("cuenta rows left: %d", n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM preferencias`); n != 0 {
		t.Errorf("preferencias rows left: %d", n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM login_tokens WHERE email = ?`, "lucia@ejemplo.es"); n != 0 {
		t.Errorf("login_tokens rows left: %d", n)
	}
	cleared := false
	for _, ck := range res.Cookies() {
		cleared = cleared || (ck.Name == cuentas.SessionCookie(true) && ck.MaxAge < 0)
	}
	if !cleared {
		t.Error("session cookie not cleared")
	}
}

func TestDeleteAccountSaysGoodbye(t *testing.T) {
	e := newEnv(t)
	c := e.signIn(t, "lucia@ejemplo.es")
	before := e.mail.count()
	if res := e.deleteAccount(t, c, "BORRAR", nil); res.StatusCode != 204 {
		t.Fatalf("delete: %d", res.StatusCode)
	}
	if e.mail.count() != before+1 {
		t.Fatal("no goodbye email")
	}
	if m := e.mail.last(t); m.To != "lucia@ejemplo.es" || !strings.Contains(m.Subject, "borrado") {
		t.Errorf("goodbye = %+v", m)
	}
	// Signing in again starts from scratch.
	c2 := e.signIn(t, "lucia@ejemplo.es")
	if _, p := e.prefs(t, c2); p["theme"] != "system" {
		t.Errorf("new cuenta inherited preferences: %v", p)
	}
}

func TestDeleteAccountNeedsSessionConfirmationAndSameOrigin(t *testing.T) {
	e := newEnv(t)
	c := e.signIn(t, "lucia@ejemplo.es")
	if res := e.deleteAccount(t, nil, "borrar", nil); res.StatusCode != 401 {
		t.Errorf("no session: %d", res.StatusCode)
	}
	for _, typed := range []string{"", "no", "borrar mi cuenta"} {
		if res := e.deleteAccount(t, c, typed, nil); res.StatusCode != 400 || errorCode(t, res) != "confirmation_required" {
			t.Errorf("confirm %q: %d", typed, res.StatusCode)
		}
	}
	res := e.deleteAccount(t, c, "borrar", map[string]string{"Sec-Fetch-Site": "cross-site"})
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("cross-site: %d", res.StatusCode)
	}
	if status, _ := e.me(t, c); status != 200 {
		t.Fatalf("a refused deletion killed the session: %d", status)
	}
}

func TestDeleteAccountRunsBeforeDeleteInTheSameTransaction(t *testing.T) {
	var called int
	e := newEnv(t, func(c *cuentas.Config) {
		c.BeforeDelete = func(ctx context.Context, tx *sql.Tx, cuentaID int64) error {
			called++
			return errors.New("boom")
		}
	})
	c := e.signIn(t, "lucia@ejemplo.es")
	if res := e.deleteAccount(t, c, "borrar", nil); res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("delete with failing hook: %d", res.StatusCode)
	}
	if called != 1 {
		t.Fatalf("BeforeDelete called %d times, want 1", called)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM cuentas WHERE email = ?`, "lucia@ejemplo.es"); n != 1 {
		t.Fatalf("cuenta deleted despite failing hook: %d rows", n)
	}
}
