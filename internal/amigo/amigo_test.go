package amigo_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alvaroofernaandez/familista/internal/amigo"
	"github.com/alvaroofernaandez/familista/internal/db"
)

const testCuenta = "X-Test-Cuenta"

type env struct {
	h   http.Handler
	db  *db.DB
	now time.Time
	rnd func(int) int
	svc *amigo.Service
}

func newEnv(t *testing.T) *env {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "t.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if err := db.Migrate(t.Context(), d, db.Migrations()); err != nil {
		t.Fatal(err)
	}
	e := &env{db: d, now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC), rnd: func(n int) int { return 0 }}
	auth := func(_ http.ResponseWriter, r *http.Request) (amigo.Viewer, bool) {
		id, err := strconv.ParseInt(r.Header.Get(testCuenta), 10, 64)
		return amigo.Viewer{CuentaID: id}, err == nil
	}
	e.svc = amigo.New(d, auth, amigo.Config{Now: func() time.Time { return e.now }, Rand: func(n int) int { return e.rnd(n) }})
	mux := http.NewServeMux()
	e.svc.Routes(mux)
	e.h = mux
	return e
}

type person struct{ cuenta, perfil int64 }

func (e *env) exec(t *testing.T, q string, args ...any) int64 {
	t.Helper()
	res, err := e.db.Exec(q, args...)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func (e *env) person(t *testing.T, name string) person {
	t.Helper()
	c := e.exec(t, `INSERT INTO cuentas (email, name, created_at) VALUES (?, ?, 0)`, strings.ToLower(name)+"@example.test", name)
	return person{c, e.exec(t, `INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, ?, 1, 0)`, c, name)}
}

// child adds a perfil managed by p's account.
func (e *env) child(t *testing.T, p person, name string) int64 {
	t.Helper()
	return e.exec(t, `INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, ?, 0, 0)`, p.cuenta, name)
}

// family makes a family whose first person is the admin.
func (e *env) family(t *testing.T, admin person, members ...person) int64 {
	t.Helper()
	id := e.exec(t, `INSERT INTO familias (nombre, created_at) VALUES ('Casa', 0)`)
	e.exec(t, `INSERT INTO miembros (familia_id, perfil_id, rol, joined_at) VALUES (?, ?, 'admin', 0)`, id, admin.perfil)
	for _, m := range members {
		e.join(t, id, m.perfil)
	}
	return id
}

func (e *env) join(t *testing.T, fam, perfil int64) {
	t.Helper()
	e.exec(t, `INSERT INTO miembros (familia_id, perfil_id, rol, joined_at) VALUES (?, ?, 'miembro', 0)`, fam, perfil)
}

// amigo makes an amigo occasion the way the occasions package does: every
// member takes part and the budgets are suggested.
func (e *env) amigo(t *testing.T, fam int64) int64 {
	t.Helper()
	oid := e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (?, 'Amigo invisible', '', 'amigo', 0)`, fam)
	e.exec(t, `INSERT INTO amigo_participantes (ocasion_id, perfil_id) SELECT ?, perfil_id FROM miembros WHERE familia_id = ?`, oid, fam)
	for _, v := range []string{"10", "20", "30", "50"} {
		e.exec(t, `INSERT INTO amigo_opciones (ocasion_id, tipo, valor, created_at) VALUES (?, 'presupuesto', ?, 0)`, oid, v)
	}
	return oid
}

type resp struct {
	status int
	body   map[string]any
	raw    string
}

func (e *env) do(t *testing.T, cuenta int64, method, path string, body any) resp {
	t.Helper()
	var rd io.Reader = strings.NewReader("")
	if body != nil {
		b, _ := json.Marshal(body)
		rd = strings.NewReader(string(b))
	}
	req := httptest.NewRequest(method, path, rd)
	if cuenta != 0 {
		req.Header.Set(testCuenta, strconv.FormatInt(cuenta, 10))
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	out := resp{status: w.Code, raw: w.Body.String()}
	json.Unmarshal(w.Body.Bytes(), &out.body)
	return out
}

func p(oid int64, rest string) string { return fmt.Sprintf("/api/ocasiones/%d/amigo%s", oid, rest) }

func (r resp) list(key string) []map[string]any {
	items, _ := r.body[key].([]any)
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		m, _ := it.(map[string]any)
		out = append(out, m)
	}
	return out
}

func num(v any) int64 { f, _ := v.(float64); return int64(f) }

func TestStateIsForMembersOnlyAndListsParticipantsAndPeople(t *testing.T) {
	e := newEnv(t)
	ana, ben, zoe := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Zoe")
	nico := e.child(t, ben, "Nico")
	fam := e.family(t, ana, ben)
	e.join(t, fam, nico)
	e.family(t, zoe)
	oid := e.amigo(t, fam)
	group := e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (?, 'Navidad', '2026-12-25', 'grupo', 0)`, fam)

	if r := e.do(t, 0, "GET", p(oid, ""), nil); r.status != 401 {
		t.Errorf("anonymous = %d, want 401", r.status)
	}
	if r := e.do(t, zoe.cuenta, "GET", p(oid, ""), nil); r.status != 404 {
		t.Errorf("outsider = %d, want 404", r.status)
	}
	if r := e.do(t, ana.cuenta, "GET", p(group, ""), nil); r.status != 404 {
		t.Errorf("not an amigo occasion = %d, want 404", r.status)
	}
	if r := e.do(t, ana.cuenta, "GET", p(99999, ""), nil); r.status != 404 {
		t.Errorf("missing occasion = %d, want 404", r.status)
	}
	r := e.do(t, ben.cuenta, "GET", p(oid, ""), nil)
	if r.status != 200 {
		t.Fatalf("state = %d %s", r.status, r.raw)
	}
	if r.body["esAdmin"] != false || r.body["sorteado"] != false || r.body["sorteadoAt"] != nil {
		t.Errorf("flags = %v", r.body)
	}
	if oc, _ := r.body["ocasion"].(map[string]any); oc["nombre"] != "Amigo invisible" || oc["fecha"] != "" || num(oc["familiaId"]) != fam || num(oc["id"]) != oid {
		t.Errorf("ocasion = %v", r.body["ocasion"])
	}
	if got := len(r.list("miembros")); got != 3 {
		t.Errorf("miembros = %d, want 3", got)
	}
	if got := len(r.body["participantes"].([]any)); got != 3 {
		t.Errorf("participantes = %d, want 3", got)
	}
	if mine := r.body["misPerfiles"].([]any); len(mine) != 2 {
		t.Errorf("misPerfiles = %v, want Ben and Nico", mine)
	}
	if res := r.body["resultados"].([]any); len(res) != 0 {
		t.Errorf("resultados before the draw = %v", res)
	}
	if a := e.do(t, ana.cuenta, "GET", p(oid, ""), nil); a.body["esAdmin"] != true {
		t.Errorf("admin esAdmin = %v", a.body["esAdmin"])
	}
}

func TestAdminAddsAndRemovesParticipantsUntilTheDraw(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai, dan := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai"), e.person(t, "Dan")
	stranger := e.person(t, "Zoe")
	fam := e.family(t, ana, ben, cai, dan)
	e.family(t, stranger)
	oid := e.amigo(t, fam)
	count := func() int {
		var n int
		e.db.QueryRow(`SELECT count(*) FROM amigo_participantes WHERE ocasion_id = ?`, oid).Scan(&n)
		return n
	}
	pp := func(perfil int64) string { return p(oid, "/participantes/"+strconv.FormatInt(perfil, 10)) }

	if r := e.do(t, ben.cuenta, "DELETE", pp(dan.perfil), nil); r.status != 403 {
		t.Errorf("non-admin remove = %d, want 403", r.status)
	}
	if r := e.do(t, stranger.cuenta, "DELETE", pp(dan.perfil), nil); r.status != 404 {
		t.Errorf("outsider remove = %d, want 404", r.status)
	}
	if r := e.do(t, ana.cuenta, "DELETE", pp(dan.perfil), nil); r.status != 204 || count() != 3 {
		t.Errorf("remove = %d, participants %d", r.status, count())
	}
	if r := e.do(t, ana.cuenta, "PUT", pp(dan.perfil), nil); r.status != 204 || count() != 4 {
		t.Errorf("add back = %d, participants %d", r.status, count())
	}
	if r := e.do(t, ana.cuenta, "PUT", pp(dan.perfil), nil); r.status != 204 || count() != 4 {
		t.Errorf("add twice = %d, participants %d", r.status, count())
	}
	if r := e.do(t, ana.cuenta, "PUT", pp(stranger.perfil), nil); r.status != 404 {
		t.Errorf("add a perfil outside the family = %d, want 404", r.status)
	}
	if r := e.do(t, ana.cuenta, "POST", p(oid, "/sorteo"), map[string]any{}); r.status != 200 {
		t.Fatalf("draw = %d %s", r.status, r.raw)
	}
	if r := e.do(t, ana.cuenta, "DELETE", pp(dan.perfil), nil); r.status != 409 || count() != 4 {
		t.Errorf("remove after the draw = %d, participants %d, want 409", r.status, count())
	}
	e.exec(t, `DELETE FROM amigo_parejas`)
	if r := e.do(t, ana.cuenta, "PUT", pp(dan.perfil), nil); r.status != 409 {
		t.Errorf("add after the draw = %d, want 409", r.status)
	}
}

func TestDrawRulesAndVisibility(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai")
	nico := e.child(t, ana, "Nico")
	fam := e.family(t, ana, ben)
	oid := e.amigo(t, fam)
	draw := func(c int64, body any) resp { return e.do(t, c, "POST", p(oid, "/sorteo"), body) }

	if r := draw(ana.cuenta, map[string]any{}); r.status != 409 {
		t.Errorf("draw with 2 participants = %d, want 409", r.status)
	}
	e.join(t, fam, cai.perfil)
	e.join(t, fam, nico)
	e.exec(t, `INSERT INTO amigo_participantes (ocasion_id, perfil_id) VALUES (?, ?), (?, ?)`, oid, cai.perfil, oid, nico)
	if r := draw(ben.cuenta, map[string]any{}); r.status != 403 {
		t.Errorf("non-admin draw = %d, want 403", r.status)
	}
	if r := draw(e.person(t, "Zoe").cuenta, map[string]any{}); r.status != 404 {
		t.Errorf("outsider draw = %d, want 404", r.status)
	}
	if r := draw(ana.cuenta, map[string]any{}); r.status != 200 {
		t.Fatalf("draw = %d %s", r.status, r.raw)
	}
	if r := draw(ana.cuenta, map[string]any{}); r.status != 409 {
		t.Errorf("second draw without rehacer = %d, want 409", r.status)
	}

	// Together the pairs are a derangement over the four participants...
	gives := map[int64]int64{}
	rows, _ := e.db.Query(`SELECT da_perfil_id, recibe_perfil_id FROM amigo_parejas WHERE ocasion_id = ?`, oid)
	for rows.Next() {
		var a, b int64
		rows.Scan(&a, &b)
		gives[a] = b
	}
	rows.Close()
	if len(gives) != 4 {
		t.Fatalf("pairs = %v", gives)
	}
	for a, b := range gives {
		if a == b {
			t.Errorf("%d draws themselves", a)
		}
	}
	// ...but each account reads only the pairs of the perfiles it owns.
	owned := map[int64][]int64{ana.cuenta: {ana.perfil, nico}, ben.cuenta: {ben.perfil}, cai.cuenta: {cai.perfil}}
	for cuenta, perfiles := range owned {
		r := e.do(t, cuenta, "GET", p(oid, ""), nil)
		if r.body["sorteado"] != true || r.body["sorteadoAt"] == nil || num(r.body["sorteadoAt"]) != e.now.Unix() {
			t.Errorf("sorteado = %v at %v", r.body["sorteado"], r.body["sorteadoAt"])
		}
		res := r.list("resultados")
		if len(res) != len(perfiles) {
			t.Fatalf("account %d resultados = %v, want %d", cuenta, res, len(perfiles))
		}
		for _, x := range res {
			giver := num(x["perfilId"])
			para, _ := x["para"].(map[string]any)
			if want := gives[giver]; num(para["perfilId"]) != want || para["nombre"] == "" {
				t.Errorf("giver %d para = %v, want %d", giver, para, want)
			}
			found := false
			for _, o := range perfiles {
				found = found || o == giver
			}
			if !found {
				t.Errorf("account %d sees the pair of perfil %d", cuenta, giver)
			}
		}
	}

	// Redrawing needs rehacer, and changes the result.
	before := fmt.Sprint(gives)
	e.rnd = func(n int) int { return n - 1 }
	e.now = e.now.Add(time.Minute)
	if r := draw(ana.cuenta, map[string]any{"rehacer": true}); r.status != 200 {
		t.Fatalf("redraw = %d %s", r.status, r.raw)
	}
	again := map[int64]int64{}
	rows, _ = e.db.Query(`SELECT da_perfil_id, recibe_perfil_id FROM amigo_parejas WHERE ocasion_id = ?`, oid)
	for rows.Next() {
		var a, b int64
		rows.Scan(&a, &b)
		again[a] = b
	}
	rows.Close()
	if len(again) != 4 || fmt.Sprint(again) == before {
		t.Errorf("redraw did not replace the pairs: %v vs %s", again, before)
	}
	if r := e.do(t, ben.cuenta, "GET", p(oid, ""), nil); num(r.body["sorteadoAt"]) != e.now.Unix() {
		t.Errorf("sorteadoAt not refreshed: %v", r.body["sorteadoAt"])
	}
}
