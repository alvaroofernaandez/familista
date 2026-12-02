package familias_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/alvaroofernaandez/familista/internal/cuentas"
	"github.com/alvaroofernaandez/familista/internal/familias"
)

func withPruebas(c *familias.Config) { c.NewPrueba = cuentas.CreatePrueba }

func TestPruebasRouteIs404WhenOff(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	id := e.createFamily(t, ana, "Familia Ruiz")
	e.mustStatus(t, e.do(t, ana, "POST", famPath(id, "/pruebas"), nil), http.StatusNotFound)
}

func TestPruebasAddsThreeTestMembersAsNonAdmins(t *testing.T) {
	e := newEnv(t, withPruebas)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	id := e.createFamily(t, ana, "Familia Ruiz")

	r := e.mustStatus(t, e.do(t, ana, "POST", famPath(id, "/pruebas"), nil), http.StatusOK)
	if len(r.list("miembros")) != 3 {
		t.Fatalf("response = %s", r.raw)
	}

	d := e.mustStatus(t, e.do(t, ana, "GET", famPath(id, ""), nil), http.StatusOK)
	members := d.list("miembros")
	if len(members) != 4 {
		t.Fatalf("members = %d, want 4: %s", len(members), d.raw)
	}
	tests := 0
	for _, m := range members {
		if m["nombre"] == "Ana" {
			if m["prueba"] == true {
				t.Error("the real admin is badged Prueba")
			}
			continue
		}
		tests++
		if m["rol"] != "miembro" || m["prueba"] != true || m["gestionado"] != false || m["yo"] != false {
			t.Errorf("test member = %v", m)
		}
	}
	if tests != 3 {
		t.Errorf("test members = %d, want 3", tests)
	}

	rows, err := e.db.Query(`SELECT c.email, c.prueba FROM cuentas c JOIN perfiles p ON p.cuenta_id = c.id AND p.propio = 1
		JOIN miembros m ON m.perfil_id = p.id WHERE m.familia_id = ? AND c.id <> ?`, id, ana)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var email string
		var prueba int
		rows.Scan(&email, &prueba)
		n++
		if !strings.HasSuffix(email, "@prueba.invalid") || prueba != 1 {
			t.Errorf("cuenta %q prueba=%d", email, prueba)
		}
	}
	if n != 3 {
		t.Errorf("test cuentas with an own perfil in the family = %d, want 3", n)
	}

	// Asking again adds three more.
	e.mustStatus(t, e.do(t, ana, "POST", famPath(id, "/pruebas"), nil), http.StatusOK)
	d = e.mustStatus(t, e.do(t, ana, "GET", famPath(id, ""), nil), http.StatusOK)
	if len(d.list("miembros")) != 7 {
		t.Errorf("members after second call = %d, want 7", len(d.list("miembros")))
	}
}

func TestPruebasIsForAdminsOnly(t *testing.T) {
	e := newEnv(t, withPruebas)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	cris := e.cuenta(t, "cris@x.es", "Cris")
	id := e.createFamily(t, ana, "Familia Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)

	e.mustStatus(t, e.do(t, bea, "POST", famPath(id, "/pruebas"), nil), http.StatusForbidden)
	e.mustStatus(t, e.do(t, cris, "POST", famPath(id, "/pruebas"), nil), http.StatusNotFound)
	e.mustStatus(t, e.do(t, 0, "POST", famPath(id, "/pruebas"), nil), http.StatusUnauthorized)
	var n int
	e.db.QueryRow(`SELECT count(*) FROM cuentas WHERE prueba = 1`).Scan(&n)
	if n != 0 {
		t.Errorf("a refused call created %d test cuentas", n)
	}
}
