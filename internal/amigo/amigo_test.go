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

func TestPeopleCarryTheColourTheyChoseInTheRoomAndInTheResult(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai")
	fam := e.family(t, ana, ben, cai)
	oid := e.amigo(t, fam)
	chosen := map[int64]string{ana.perfil: "lacre", ben.perfil: "acebo", cai.perfil: ""}
	for id, color := range chosen {
		e.exec(t, `UPDATE perfiles SET color = ? WHERE id = ?`, color, id)
	}
	if r := e.do(t, ana.cuenta, "POST", p(oid, "/sorteo"), map[string]any{}); r.status != 200 {
		t.Fatalf("draw = %d %s", r.status, r.raw)
	}
	r := e.do(t, ana.cuenta, "GET", p(oid, ""), nil)
	for _, m := range r.list("miembros") {
		if id := num(m["perfilId"]); m["color"] != chosen[id] {
			t.Errorf("color of %v = %v, want %q", m["nombre"], m["color"], chosen[id])
		}
	}
	res := r.list("resultados")
	if len(res) != 1 {
		t.Fatalf("resultados = %v, want one", res)
	}
	para, _ := res[0]["para"].(map[string]any)
	if want := chosen[num(para["perfilId"])]; para["color"] != want {
		t.Errorf("color of the result = %v, want %q", para["color"], want)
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

func (e *env) options(t *testing.T, oid int64, tipo string) map[string]int64 {
	t.Helper()
	out := map[string]int64{}
	rows, err := e.db.Query(`SELECT valor, id FROM amigo_opciones WHERE ocasion_id = ? AND tipo = ?`, oid, tipo)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var v string
		var id int64
		rows.Scan(&v, &id)
		out[v] = id
	}
	return out
}

func vote(oid int64) string { return p(oid, "/votos") }

func TestStateShowsPollsWithVotesAndTheViewersOwnVotes(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai")
	fam := e.family(t, ana, ben, cai)
	oid := e.amigo(t, fam)
	b := e.options(t, oid, "presupuesto")
	e.do(t, ana.cuenta, "PUT", vote(oid), map[string]any{"tipo": "presupuesto", "opcionId": b["20"], "perfilId": ana.perfil})
	e.do(t, ben.cuenta, "PUT", vote(oid), map[string]any{"tipo": "presupuesto", "opcionId": b["20"], "perfilId": ben.perfil})

	r := e.do(t, ana.cuenta, "GET", p(oid, ""), nil)
	vs, _ := r.body["votaciones"].(map[string]any)
	pre, _ := vs["presupuesto"].(map[string]any)
	if pre == nil || vs["fecha"] == nil {
		t.Fatalf("votaciones = %v", r.body["votaciones"])
	}
	var values []string
	for _, o := range pre["opciones"].([]any) {
		m := o.(map[string]any)
		values = append(values, m["valor"].(string))
		if m["valor"] == "20" && num(m["votos"]) != 2 {
			t.Errorf("votes for 20 = %v, want 2", m["votos"])
		}
	}
	if fmt.Sprint(values) != "[10 20 30 50]" {
		t.Errorf("options = %v, want numeric order", values)
	}
	mis := pre["misVotos"].(map[string]any)
	if len(mis) != 1 || num(mis[strconv.FormatInt(ana.perfil, 10)]) != b["20"] {
		t.Errorf("misVotos = %v", mis)
	}
	if pre["cerrada"] != false || pre["ganadora"] != nil {
		t.Errorf("open poll = %v", pre)
	}
	if fe := vs["fecha"].(map[string]any); len(fe["opciones"].([]any)) != 0 || fe["cerrada"] != false {
		t.Errorf("empty fecha poll = %v", fe)
	}
}

func TestAddOptionValidatesAndAnyParticipantMayAdd(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai")
	fam := e.family(t, ana, ben)
	oid := e.amigo(t, fam)
	e.join(t, fam, cai.perfil) // a member who is not a participant
	add := func(c int64, tipo, valor string) resp {
		return e.do(t, c, "POST", p(oid, "/opciones"), map[string]any{"tipo": tipo, "valor": valor})
	}

	r := add(ben.cuenta, "presupuesto", "25")
	if r.status != 201 || r.body["valor"] != "25" || num(r.body["votos"]) != 0 || num(r.body["id"]) == 0 {
		t.Fatalf("add budget = %d %s", r.status, r.raw)
	}
	if r := add(ben.cuenta, "presupuesto", "25"); r.status != 409 {
		t.Errorf("duplicate = %d, want 409", r.status)
	}
	if r := add(ben.cuenta, "presupuesto", "025"); r.status != 409 {
		t.Errorf("same amount written differently = %d, want 409", r.status)
	}
	for _, bad := range []string{"0", "-5", "10001", "abc", "1.5", "", "2e1"} {
		if r := add(ben.cuenta, "presupuesto", bad); r.status != 400 {
			t.Errorf("budget %q = %d, want 400", bad, r.status)
		}
	}
	for _, bad := range []string{"2026-12-01", "2026-02-30", "mañana", "", "2201-01-01"} {
		if r := add(ben.cuenta, "fecha", bad); r.status != 400 {
			t.Errorf("fecha %q = %d, want 400", bad, r.status)
		}
	}
	if r := add(ben.cuenta, "fecha", "2026-12-02"); r.status != 201 {
		t.Errorf("today is allowed: %d %s", r.status, r.raw)
	}
	if r := add(ben.cuenta, "fecha", "2026-12-26"); r.status != 201 {
		t.Errorf("add fecha = %d %s", r.status, r.raw)
	}
	if r := add(ben.cuenta, "otro", "1"); r.status != 400 {
		t.Errorf("unknown tipo = %d, want 400", r.status)
	}
	if r := add(cai.cuenta, "presupuesto", "40"); r.status != 403 {
		t.Errorf("non-participant = %d, want 403", r.status)
	}
	if r := add(e.person(t, "Zoe").cuenta, "presupuesto", "40"); r.status != 404 {
		t.Errorf("outsider = %d, want 404", r.status)
	}
}

func TestVoteRulesChangeVoteAndOnBehalfOfOwnedPerfiles(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai")
	nico := e.child(t, ben, "Nico")
	fam := e.family(t, ana, ben)
	e.join(t, fam, nico)
	oid := e.amigo(t, fam)
	e.join(t, fam, cai.perfil)
	other := e.amigo(t, fam)
	b := e.options(t, oid, "presupuesto")
	ob := e.options(t, other, "presupuesto")
	put := func(c int64, tipo string, opt, perfil int64) resp {
		return e.do(t, c, "PUT", vote(oid), map[string]any{"tipo": tipo, "opcionId": opt, "perfilId": perfil})
	}
	tally := func(opt int64) int {
		var n int
		e.db.QueryRow(`SELECT count(*) FROM amigo_votos WHERE opcion_id = ?`, opt).Scan(&n)
		return n
	}

	if r := put(ben.cuenta, "presupuesto", b["10"], ben.perfil); r.status != 204 {
		t.Fatalf("vote = %d %s", r.status, r.raw)
	}
	if r := put(ben.cuenta, "presupuesto", b["30"], ben.perfil); r.status != 204 || tally(b["10"]) != 0 || tally(b["30"]) != 1 {
		t.Errorf("changing the vote: %d, 10:%d 30:%d", r.status, tally(b["10"]), tally(b["30"]))
	}
	if r := put(ben.cuenta, "presupuesto", b["30"], nico); r.status != 204 || tally(b["30"]) != 2 {
		t.Errorf("vote for a child perfil = %d, tally %d", r.status, tally(b["30"]))
	}
	if r := put(ben.cuenta, "presupuesto", b["30"], ana.perfil); r.status != 403 {
		t.Errorf("vote for someone else's perfil = %d, want 403", r.status)
	}
	if r := put(cai.cuenta, "presupuesto", b["30"], cai.perfil); r.status != 403 {
		t.Errorf("non-participant vote = %d, want 403", r.status)
	}
	if r := put(ben.cuenta, "presupuesto", ob["10"], ben.perfil); r.status != 404 {
		t.Errorf("option of another occasion = %d, want 404", r.status)
	}
	if r := put(ben.cuenta, "fecha", b["10"], ben.perfil); r.status != 404 {
		t.Errorf("option of the other poll = %d, want 404", r.status)
	}
	if r := put(ben.cuenta, "otro", b["10"], ben.perfil); r.status != 400 {
		t.Errorf("unknown tipo = %d, want 400", r.status)
	}
	if r := put(e.person(t, "Zoe").cuenta, "presupuesto", b["10"], ben.perfil); r.status != 404 {
		t.Errorf("outsider = %d, want 404", r.status)
	}
	// Removing a participant drops their votes.
	if r := e.do(t, ana.cuenta, "DELETE", p(oid, "/participantes/"+strconv.FormatInt(nico, 10)), nil); r.status != 204 || tally(b["30"]) != 1 {
		t.Errorf("remove participant = %d, tally %d, want their vote gone", r.status, tally(b["30"]))
	}
}

func TestCloseRulesWinnerAndTies(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai")
	fam := e.family(t, ana, ben, cai)
	oid := e.amigo(t, fam)
	b := e.options(t, oid, "presupuesto")
	closeP := func(c int64, tipo string) resp {
		return e.do(t, c, "POST", p(oid, "/cerrar"), map[string]any{"tipo": tipo})
	}
	put := func(who person, tipo string, opt int64) {
		t.Helper()
		if r := e.do(t, who.cuenta, "PUT", vote(oid), map[string]any{"tipo": tipo, "opcionId": opt, "perfilId": who.perfil}); r.status != 204 {
			t.Fatalf("vote = %d %s", r.status, r.raw)
		}
	}

	if r := closeP(ana.cuenta, "presupuesto"); r.status != 409 {
		t.Errorf("close without votes = %d, want 409", r.status)
	}
	put(ana, "presupuesto", b["50"])
	put(ben, "presupuesto", b["30"])
	if r := closeP(ben.cuenta, "presupuesto"); r.status != 403 {
		t.Errorf("non-admin close = %d, want 403", r.status)
	}
	if r := closeP(ana.cuenta, "otro"); r.status != 400 {
		t.Errorf("unknown tipo = %d, want 400", r.status)
	}
	if r := closeP(ana.cuenta, "presupuesto"); r.status != 200 || num(r.body["ganadora"]) != b["30"] {
		t.Errorf("tie goes to the lower amount: %d %s", r.status, r.raw)
	}
	if r := closeP(ana.cuenta, "presupuesto"); r.status != 409 {
		t.Errorf("close twice = %d, want 409", r.status)
	}
	if r := e.do(t, ana.cuenta, "POST", p(oid, "/opciones"), map[string]any{"tipo": "presupuesto", "valor": "99"}); r.status != 409 {
		t.Errorf("add option to a closed poll = %d, want 409", r.status)
	}
	if r := e.do(t, cai.cuenta, "PUT", vote(oid), map[string]any{"tipo": "presupuesto", "opcionId": b["10"], "perfilId": cai.perfil}); r.status != 409 {
		t.Errorf("vote in a closed poll = %d, want 409", r.status)
	}
	st := e.do(t, ana.cuenta, "GET", p(oid, ""), nil)
	pre := st.body["votaciones"].(map[string]any)["presupuesto"].(map[string]any)
	if pre["cerrada"] != true || num(pre["ganadora"]) != b["30"] {
		t.Errorf("closed poll state = %v", pre)
	}

	// The date: most votes wins, a tie goes to the earlier day, and it becomes the occasion's fecha.
	add := func(v string) int64 {
		r := e.do(t, ana.cuenta, "POST", p(oid, "/opciones"), map[string]any{"tipo": "fecha", "valor": v})
		return num(r.body["id"])
	}
	d1, d2 := add("2026-12-27"), add("2026-12-24")
	put(ana, "fecha", d1)
	put(ben, "fecha", d2)
	if r := closeP(ana.cuenta, "fecha"); r.status != 200 || num(r.body["ganadora"]) != d2 {
		t.Fatalf("fecha tie goes to the earlier day: %d %s", r.status, r.raw)
	}
	var fecha string
	e.db.QueryRow(`SELECT fecha FROM ocasiones WHERE id = ?`, oid).Scan(&fecha)
	if fecha != "2026-12-24" {
		t.Errorf("ocasiones.fecha = %q, want the winning day", fecha)
	}
	if st := e.do(t, ana.cuenta, "GET", p(oid, ""), nil); st.body["ocasion"].(map[string]any)["fecha"] != "2026-12-24" {
		t.Errorf("state fecha = %v", st.body["ocasion"])
	}
}

func TestPollsAreLockedOnceDrawn(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai")
	fam := e.family(t, ana, ben, cai)
	oid := e.amigo(t, fam)
	b := e.options(t, oid, "presupuesto")
	e.do(t, ana.cuenta, "PUT", vote(oid), map[string]any{"tipo": "presupuesto", "opcionId": b["10"], "perfilId": ana.perfil})
	if r := e.do(t, ana.cuenta, "POST", p(oid, "/sorteo"), map[string]any{}); r.status != 200 {
		t.Fatal(r.raw)
	}
	if r := e.do(t, ana.cuenta, "POST", p(oid, "/opciones"), map[string]any{"tipo": "presupuesto", "valor": "15"}); r.status != 409 {
		t.Errorf("add option after the draw = %d, want 409", r.status)
	}
	if r := e.do(t, ben.cuenta, "PUT", vote(oid), map[string]any{"tipo": "presupuesto", "opcionId": b["10"], "perfilId": ben.perfil}); r.status != 409 {
		t.Errorf("vote after the draw = %d, want 409", r.status)
	}
}

func TestPollCanBeClosedAfterTheDrawButOnlyOnce(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai")
	fam := e.family(t, ana, ben, cai)
	oid := e.amigo(t, fam)
	day := num(e.do(t, ana.cuenta, "POST", p(oid, "/opciones"), map[string]any{"tipo": "fecha", "valor": "2026-12-24"}).body["id"])
	e.do(t, ana.cuenta, "PUT", vote(oid), map[string]any{"tipo": "fecha", "opcionId": day, "perfilId": ana.perfil})
	if r := e.do(t, ana.cuenta, "POST", p(oid, "/sorteo"), map[string]any{}); r.status != 200 {
		t.Fatal(r.raw)
	}
	closeF := func() resp { return e.do(t, ana.cuenta, "POST", p(oid, "/cerrar"), map[string]any{"tipo": "fecha"}) }
	if r := closeF(); r.status != 200 || num(r.body["ganadora"]) != day {
		t.Fatalf("close after the draw = %d %s", r.status, r.raw)
	}
	var fecha string
	e.db.QueryRow(`SELECT fecha FROM ocasiones WHERE id = ?`, oid).Scan(&fecha)
	if fecha != "2026-12-24" {
		t.Errorf("ocasiones.fecha = %q, want the winning day", fecha)
	}
	if r := closeF(); r.status != 409 || r.body["error"] != "closed" {
		t.Errorf("second close = %d %s, want 409 closed", r.status, r.raw)
	}
}

func TestConcurrentClosesAnswerOkAndClosed(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai")
	fam := e.family(t, ana, ben, cai)
	oid := e.amigo(t, fam)
	b := e.options(t, oid, "presupuesto")
	e.do(t, ana.cuenta, "PUT", vote(oid), map[string]any{"tipo": "presupuesto", "opcionId": b["10"], "perfilId": ana.perfil})
	const n = 8
	codes := make(chan string, n)
	for range n {
		go func() {
			r := e.do(t, ana.cuenta, "POST", p(oid, "/cerrar"), map[string]any{"tipo": "presupuesto"})
			codes <- fmt.Sprint(r.status, " ", r.body["error"])
		}()
	}
	got := map[string]int{}
	for range n {
		got[<-codes]++
	}
	if got["200 <nil>"] != 1 || got["409 closed"] != n-1 {
		t.Errorf("concurrent closes = %v, want one 200 and %d 409 closed", got, n-1)
	}
}

func TestStateFlagsTestMembersAndTheyTakePartInTheDraw(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	// Test members as the families feature creates them: a flagged cuenta with its own perfil, a normal member.
	for _, n := range []string{"Lucía", "Hugo", "Pilar"} {
		c := e.exec(t, `INSERT INTO cuentas (email, name, prueba, created_at) VALUES (?, ?, 1, 0)`, strings.ToLower(n)+"@prueba.invalid", n)
		p := e.exec(t, `INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, ?, 1, 0)`, c, n)
		e.join(t, fam, p)
	}
	oid := e.amigo(t, fam)

	r := e.do(t, ana.cuenta, "GET", p(oid, ""), nil)
	if got := len(r.body["participantes"].([]any)); got != 4 {
		t.Fatalf("participantes = %d, want 4", got)
	}
	flagged := 0
	for _, m := range r.list("miembros") {
		if m["prueba"] == true {
			flagged++
		} else if m["nombre"] != "Ana" {
			t.Errorf("test member not flagged: %v", m)
		}
	}
	if flagged != 3 {
		t.Errorf("flagged = %d, want 3", flagged)
	}
	if d := e.do(t, ana.cuenta, "POST", p(oid, "/sorteo"), map[string]any{}); d.status != 200 {
		t.Fatalf("draw = %d %s", d.status, d.raw)
	}
	// Ana can only be paired with a test member, and the result says so.
	res := e.do(t, ana.cuenta, "GET", p(oid, ""), nil).list("resultados")
	if len(res) != 1 {
		t.Fatalf("resultados = %v", res)
	}
	if para, _ := res[0]["para"].(map[string]any); para["prueba"] != true {
		t.Errorf("para = %v, want prueba true", para)
	}
}

func TestRedrawDropsParticipantsWhoLeftTheFamily(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai, dan := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai"), e.person(t, "Dan")
	fam := e.family(t, ana, ben, cai, dan)
	oid := e.amigo(t, fam)
	if r := e.do(t, ana.cuenta, "POST", p(oid, "/sorteo"), map[string]any{}); r.status != 200 {
		t.Fatal(r.raw)
	}
	e.exec(t, `DELETE FROM miembros WHERE familia_id = ? AND perfil_id = ?`, fam, dan.perfil)
	if r := e.do(t, ana.cuenta, "POST", p(oid, "/sorteo"), map[string]any{"rehacer": true}); r.status != 200 {
		t.Fatalf("redraw = %d %s", r.status, r.raw)
	}
	for _, q := range []string{
		`SELECT count(*) FROM amigo_parejas WHERE ocasion_id = ? AND ? IN (da_perfil_id, recibe_perfil_id)`,
		`SELECT count(*) FROM amigo_participantes WHERE ocasion_id = ? AND perfil_id = ?`,
	} {
		var n int
		e.db.QueryRow(q, oid, dan.perfil).Scan(&n)
		if n != 0 {
			t.Errorf("%s: %d rows for the perfil that left", q, n)
		}
	}
	var pairs int
	e.db.QueryRow(`SELECT count(*) FROM amigo_parejas WHERE ocasion_id = ?`, oid).Scan(&pairs)
	if pairs != 3 {
		t.Errorf("pairs = %d, want 3", pairs)
	}
}
