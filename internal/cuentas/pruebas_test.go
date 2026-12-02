package cuentas_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/alvaroofernaandez/familista/internal/cuentas"
)

func withPruebas(c *cuentas.Config) { c.Pruebas = true }

func TestPruebasRoutesAre404WhenOff(t *testing.T) {
	e := newEnv(t)
	if res := e.do(t, req{method: "POST", path: "/api/pruebas/cuenta"}); res.StatusCode != http.StatusNotFound {
		t.Errorf("POST /api/pruebas/cuenta off = %d, want 404", res.StatusCode)
	}
	res := e.do(t, req{method: "GET", path: "/api/auth/config"})
	var cfg map[string]any
	json.NewDecoder(res.Body).Decode(&cfg)
	if cfg["pruebas"] != false {
		t.Errorf("config pruebas = %v, want false", cfg["pruebas"])
	}
}

func TestPruebasSignInStartsASessionOfATestCuenta(t *testing.T) {
	e := newEnv(t, withPruebas)
	res := e.do(t, req{method: "POST", path: "/api/pruebas/cuenta"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}
	ck := sessionCookie(t, res)
	if e.mail.count() != 0 {
		t.Error("test sign-in sent mail")
	}

	me := e.do(t, req{method: "GET", path: "/api/me", cookie: ck})
	var got struct{ Email, Name string }
	json.NewDecoder(me.Body).Decode(&got)
	if !strings.HasPrefix(got.Email, "prueba-") || !strings.HasSuffix(got.Email, "@prueba.invalid") {
		t.Errorf("email = %q", got.Email)
	}
	if strings.TrimSpace(got.Name) == "" {
		t.Error("test cuenta has no invented name")
	}
	var flag int
	e.db.QueryRow(`SELECT prueba FROM cuentas WHERE email = ?`, got.Email).Scan(&flag)
	if flag != 1 {
		t.Errorf("prueba flag = %d, want 1", flag)
	}

	// Each call is a new cuenta.
	other := e.do(t, req{method: "POST", path: "/api/pruebas/cuenta"})
	if sessionCookie(t, other).Value == ck.Value {
		t.Error("two test sign-ins share a session")
	}
	var n int
	e.db.QueryRow(`SELECT count(*) FROM cuentas WHERE prueba = 1`).Scan(&n)
	if n != 2 {
		t.Errorf("test cuentas = %d, want 2", n)
	}
}

func TestPruebasSignInIsRateLimitedPerIP(t *testing.T) {
	e := newEnv(t, withPruebas)
	for i := 0; i < cuentas.EmailRequestsPerIP; i++ {
		if res := e.do(t, req{method: "POST", path: "/api/pruebas/cuenta", ip: "198.51.100.7"}); res.StatusCode != http.StatusOK {
			t.Fatalf("call %d = %d", i, res.StatusCode)
		}
	}
	res := e.do(t, req{method: "POST", path: "/api/pruebas/cuenta", ip: "198.51.100.7"})
	if res.StatusCode != http.StatusTooManyRequests {
		t.Errorf("over the limit = %d, want 429", res.StatusCode)
	}
	if res := e.do(t, req{method: "POST", path: "/api/pruebas/cuenta", ip: "198.51.100.8"}); res.StatusCode != http.StatusOK {
		t.Errorf("other IP = %d, want 200", res.StatusCode)
	}
}
