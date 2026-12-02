package listas_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/listas"
)

const testCuenta = "X-Test-Cuenta"

type env struct {
	h  http.Handler
	db *db.DB

	mu      sync.Mutex
	fetched []string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "t.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if err := db.Migrate(context.Background(), d, db.Migrations()); err != nil {
		t.Fatal(err)
	}
	e := &env{db: d}
	auth := func(_ http.ResponseWriter, r *http.Request) (listas.Viewer, bool) {
		id, err := strconv.ParseInt(r.Header.Get(testCuenta), 10, 64)
		return listas.Viewer{CuentaID: id}, err == nil
	}
	preview := func(_ context.Context, raw string) (listas.Preview, error) {
		e.mu.Lock()
		e.fetched = append(e.fetched, raw)
		e.mu.Unlock()
		if strings.Contains(raw, "broken") {
			return listas.Preview{}, errors.New("boom")
		}
		return listas.Preview{Title: "Tienda: " + raw, Image: "https://img.test/p.png", SiteName: "Tienda"}, nil
	}
	mux := http.NewServeMux()
	listas.New(d, auth, listas.Config{Preview: preview}).Routes(mux)
	e.h = mux
	return e
}

func (e *env) exec(t *testing.T, q string, args ...any) int64 {
	t.Helper()
	res, err := e.db.Exec(q, args...)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func (e *env) cuenta(t *testing.T, email string) int64 {
	return e.exec(t, `INSERT INTO cuentas (email, name, created_at) VALUES (?, ?, 0)`, email, email)
}

// perfil inserts a perfil of cuenta.
func (e *env) perfil(t *testing.T, cuenta int64, nombre string, propio bool) int64 {
	return e.exec(t, `INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, ?, ?, 0)`, cuenta, nombre, propio)
}

// familia puts the perfiles in one new family.
func (e *env) familia(t *testing.T, perfiles ...int64) {
	f := e.exec(t, `INSERT INTO familias (nombre, created_at) VALUES ('F', 0)`)
	for _, p := range perfiles {
		e.exec(t, `INSERT INTO miembros (familia_id, perfil_id, joined_at) VALUES (?, ?, 0)`, f, p)
	}
}

type resp struct {
	status int
	body   map[string]any
}

func (r resp) deseos() []map[string]any {
	items, _ := r.body["deseos"].([]any)
	out := []map[string]any{}
	for _, it := range items {
		m, _ := it.(map[string]any)
		out = append(out, m)
	}
	return out
}

func (r resp) titles() []string {
	out := []string{}
	for _, d := range r.deseos() {
		out = append(out, d["titulo"].(string))
	}
	return out
}

func (e *env) do(t *testing.T, cuenta int64, method, path string, body any) resp {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, strings.NewReader(string(b)))
	if cuenta != 0 {
		req.Header.Set(testCuenta, strconv.FormatInt(cuenta, 10))
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	out := resp{status: w.Code, body: map[string]any{}}
	json.Unmarshal(w.Body.Bytes(), &out.body)
	return out
}

// firstID is the id of the first deseo of a carta, as viewer sees it.
func (e *env) firstID(t *testing.T, viewer, perfil int64) int64 {
	t.Helper()
	ds := e.do(t, viewer, "GET", carta(perfil), nil).deseos()
	if len(ds) == 0 {
		t.Fatal("carta is empty")
	}
	return int64(ds[0]["id"].(float64))
}

func (e *env) first(t *testing.T, viewer, perfil int64) map[string]any {
	t.Helper()
	e.firstID(t, viewer, perfil)
	return e.do(t, viewer, "GET", carta(perfil), nil).deseos()[0]
}

func carta(p int64) string  { return "/api/perfiles/" + strconv.FormatInt(p, 10) + "/carta" }
func deseos(p int64) string { return "/api/perfiles/" + strconv.FormatInt(p, 10) + "/deseos" }
func deseo(id int64) string { return "/api/deseos/" + strconv.FormatInt(id, 10) }

// world: ana (owner), bea (family member), cai (outsider), and a managed
// perfil of ana ("Abuela") that is in ana's family.
type world struct {
	ana, bea, cai             int64
	anaP, beaP, caiP, abuelaP int64
}

func newWorld(t *testing.T, e *env) world {
	w := world{}
	w.ana, w.bea, w.cai = e.cuenta(t, "ana@x.es"), e.cuenta(t, "bea@x.es"), e.cuenta(t, "cai@x.es")
	w.anaP, w.beaP, w.caiP = e.perfil(t, w.ana, "Ana", true), e.perfil(t, w.bea, "Bea", true), e.perfil(t, w.cai, "Cai", true)
	w.abuelaP = e.perfil(t, w.ana, "Abuela", false)
	e.familia(t, w.anaP, w.beaP, w.abuelaP)
	return w
}

func TestOnlyOwnerOrManagerEdits(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	add := map[string]any{"titulo": "Libro"}

	if r := e.do(t, w.ana, "POST", deseos(w.anaP), add); r.status != http.StatusCreated {
		t.Fatalf("owner create = %d", r.status)
	}
	if r := e.do(t, w.ana, "POST", deseos(w.abuelaP), add); r.status != http.StatusCreated {
		t.Fatalf("manager create = %d", r.status)
	}
	id := e.firstID(t, w.ana, w.anaP)

	// A family member can read but not write.
	if r := e.do(t, w.bea, "GET", carta(w.anaP), nil); r.status != http.StatusOK || len(r.deseos()) != 1 {
		t.Fatalf("member read = %d %v", r.status, r.body)
	}
	if r := e.do(t, w.bea, "POST", deseos(w.anaP), add); r.status != http.StatusForbidden {
		t.Errorf("member create = %d, want 403", r.status)
	}
	if r := e.do(t, w.bea, "PATCH", deseo(id), map[string]any{"titulo": "x"}); r.status != http.StatusForbidden {
		t.Errorf("member patch = %d, want 403", r.status)
	}
	if r := e.do(t, w.bea, "DELETE", deseo(id), nil); r.status != http.StatusForbidden {
		t.Errorf("member delete = %d, want 403", r.status)
	}
	if r := e.do(t, w.bea, "PUT", deseos(w.anaP)+"/orden", map[string]any{"ids": []int64{id}}); r.status != http.StatusForbidden {
		t.Errorf("member reorder = %d, want 403", r.status)
	}
	if n := len(e.do(t, w.ana, "GET", carta(w.anaP), nil).deseos()); n != 1 {
		t.Errorf("deseos after member attempts = %d, want 1", n)
	}

	// The owner edits.
	if r := e.do(t, w.ana, "PATCH", deseo(id), map[string]any{"titulo": "Libro nuevo"}); r.status != http.StatusOK {
		t.Errorf("owner patch = %d", r.status)
	}
	if r := e.do(t, w.ana, "DELETE", deseo(id), nil); r.status != http.StatusNoContent {
		t.Errorf("owner delete = %d", r.status)
	}
}

func TestNonMemberGets404(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	e.do(t, w.ana, "POST", deseos(w.anaP), map[string]any{"titulo": "Libro"})
	id := e.firstID(t, w.ana, w.anaP)

	nope := e.do(t, w.cai, "GET", carta(9999), nil)
	for name, r := range map[string]resp{
		"read":    e.do(t, w.cai, "GET", carta(w.anaP), nil),
		"create":  e.do(t, w.cai, "POST", deseos(w.anaP), map[string]any{"titulo": "x"}),
		"patch":   e.do(t, w.cai, "PATCH", deseo(id), map[string]any{"titulo": "x"}),
		"delete":  e.do(t, w.cai, "DELETE", deseo(id), nil),
		"reorder": e.do(t, w.cai, "PUT", deseos(w.anaP)+"/orden", map[string]any{"ids": []int64{id}}),
		"managed": e.do(t, w.cai, "GET", carta(w.abuelaP), nil),
	} {
		if r.status != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", name, r.status)
		}
		if nope.status != http.StatusNotFound {
			t.Fatalf("missing perfil = %d", nope.status)
		}
	}
	if r := e.do(t, 0, "GET", carta(w.anaP), nil); r.status != http.StatusUnauthorized {
		t.Errorf("signed out = %d, want 401", r.status)
	}
}

func TestOrdering(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	for _, title := range []string{"A", "B", "C"} {
		e.do(t, w.ana, "POST", deseos(w.anaP), map[string]any{"titulo": title})
	}
	r := e.do(t, w.bea, "GET", carta(w.anaP), nil)
	if got := strings.Join(r.titles(), ""); got != "ABC" {
		t.Fatalf("creation order = %s, want ABC", got)
	}
	ids := map[string]int64{}
	for _, d := range r.deseos() {
		ids[d["titulo"].(string)] = int64(d["id"].(float64))
	}
	order := []int64{ids["C"], ids["A"], ids["B"]}
	if r := e.do(t, w.ana, "PUT", deseos(w.anaP)+"/orden", map[string]any{"ids": order}); r.status != http.StatusNoContent {
		t.Fatalf("reorder = %d", r.status)
	}
	if got := strings.Join(e.do(t, w.bea, "GET", carta(w.anaP), nil).titles(), ""); got != "CAB" {
		t.Errorf("after reorder = %s, want CAB", got)
	}
	// New deseos go last.
	e.do(t, w.ana, "POST", deseos(w.anaP), map[string]any{"titulo": "D"})
	if got := strings.Join(e.do(t, w.ana, "GET", carta(w.anaP), nil).titles(), ""); got != "CABD" {
		t.Errorf("after add = %s, want CABD", got)
	}
	// A list that is not exactly the carta's deseos is rejected and changes nothing.
	for name, bad := range map[string][]int64{
		"missing":   {ids["C"], ids["A"]},
		"duplicate": {ids["C"], ids["C"], ids["A"], ids["B"]},
		"foreign":   {ids["C"], ids["A"], ids["B"], 9999},
	} {
		if r := e.do(t, w.ana, "PUT", deseos(w.anaP)+"/orden", map[string]any{"ids": bad}); r.status != http.StatusBadRequest {
			t.Errorf("%s: reorder = %d, want 400", name, r.status)
		}
	}
	if got := strings.Join(e.do(t, w.ana, "GET", carta(w.anaP), nil).titles(), ""); got != "CABD" {
		t.Errorf("after bad reorders = %s, want CABD", got)
	}
	// Deleting keeps the rest in order.
	e.do(t, w.ana, "DELETE", deseo(ids["A"]), nil)
	if got := strings.Join(e.do(t, w.ana, "GET", carta(w.anaP), nil).titles(), ""); got != "CBD" {
		t.Errorf("after delete = %s, want CBD", got)
	}
}

func TestPreviewStored(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	link := "https://tienda.test/p/1"
	r := e.do(t, w.ana, "POST", deseos(w.anaP), map[string]any{"titulo": "Taza", "enlace": link, "nota": "azul", "precioCents": 1299})
	if r.status != http.StatusCreated {
		t.Fatalf("create = %d %v", r.status, r.body)
	}
	d := e.first(t, w.bea, w.anaP)
	if d["enlace"] != link || d["nota"] != "azul" || d["precioCents"] != float64(1299) {
		t.Errorf("fields = %v", d)
	}
	pv, _ := d["preview"].(map[string]any)
	if pv["titulo"] != "Tienda: "+link || pv["imagen"] != "https://img.test/p.png" || pv["sitio"] != "Tienda" {
		t.Errorf("preview = %v", pv)
	}
	id := int64(d["id"].(float64))

	// Reading never fetches; saving the same link again does not refetch.
	e.do(t, w.bea, "GET", carta(w.anaP), nil)
	e.do(t, w.ana, "PATCH", deseo(id), map[string]any{"titulo": "Taza grande", "enlace": link})
	if len(e.fetched) != 1 {
		t.Errorf("fetches = %v, want exactly 1", e.fetched)
	}
	// A new link refetches; clearing it drops the preview.
	e.do(t, w.ana, "PATCH", deseo(id), map[string]any{"titulo": "Taza", "enlace": "https://tienda.test/p/2"})
	d = e.first(t, w.ana, w.anaP)
	if pv, _ := d["preview"].(map[string]any); pv["titulo"] != "Tienda: https://tienda.test/p/2" {
		t.Errorf("preview after change = %v", pv)
	}
	e.do(t, w.ana, "PATCH", deseo(id), map[string]any{"titulo": "Taza", "enlace": ""})
	d = e.first(t, w.ana, w.anaP)
	if d["preview"] != nil || d["enlace"] != "" {
		t.Errorf("after clearing link: %v", d)
	}
}

func TestPreviewFailureStillSaves(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	r := e.do(t, w.ana, "POST", deseos(w.anaP), map[string]any{"titulo": "Taza", "enlace": "https://broken.test/x"})
	if r.status != http.StatusCreated {
		t.Fatalf("create = %d", r.status)
	}
	d := e.first(t, w.ana, w.anaP)
	if d["enlace"] != "https://broken.test/x" || d["preview"] != nil {
		t.Errorf("deseo = %v", d)
	}
}

func TestValidation(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	for name, body := range map[string]map[string]any{
		"empty title":    {"titulo": "  "},
		"long title":     {"titulo": strings.Repeat("a", 121)},
		"long note":      {"titulo": "x", "nota": strings.Repeat("a", 1001)},
		"js link":        {"titulo": "x", "enlace": "javascript:alert(1)"},
		"no host link":   {"titulo": "x", "enlace": "https://"},
		"negative price": {"titulo": "x", "precioCents": -1},
		"control char":   {"titulo": "a\x00b"},
	} {
		if r := e.do(t, w.ana, "POST", deseos(w.anaP), body); r.status != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, r.status)
		}
	}
	if len(e.fetched) != 0 {
		t.Errorf("invalid input fetched %v", e.fetched)
	}
}

func TestDeletingAccountRemovesItsCartas(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	e.do(t, w.ana, "POST", deseos(w.anaP), map[string]any{"titulo": "Libro"})
	e.do(t, w.ana, "POST", deseos(w.abuelaP), map[string]any{"titulo": "Chal"})
	e.do(t, w.bea, "POST", deseos(w.beaP), map[string]any{"titulo": "Disco"})
	e.exec(t, `DELETE FROM cuentas WHERE id = ?`, w.ana)
	var n int
	e.db.QueryRow(`SELECT count(*) FROM deseos`).Scan(&n)
	if n != 1 {
		t.Errorf("deseos left = %d, want only Bea's 1", n)
	}
}
