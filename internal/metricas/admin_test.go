package metricas_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/metricas"
)

// adminNow is 2026-12-02 12:00:00 UTC.
var adminNow = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

type adminEnv struct {
	h   http.Handler
	d   *db.DB
	rec *metricas.Recorder
}

func newAdmin(t *testing.T) *adminEnv {
	t.Helper()
	path := filepath.Join(t.TempDir(), "admin.sqlite")
	d, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(t.Context(), d, db.Migrations()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	rec := newRecorder(t, d, metricas.Config{Now: func() time.Time { return adminNow }})
	return &adminEnv{
		d: d, rec: rec,
		h: rec.AdminHandler("s3cret", metricas.AdminInfo{Revision: "abc123", DatabasePath: path}),
	}
}

func (e *adminEnv) get(path, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func (e *adminEnv) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := e.d.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func TestAdminRejectsMissingWrongOrMalformedTokens(t *testing.T) {
	e := newAdmin(t)
	for _, path := range []string{"/api/admin/resumen", "/api/admin/eventos", "/api/admin/nada"} {
		for _, auth := range []string{"", "Bearer wrong", "Bearer s3cre", "Bearer s3cret2", "Basic s3cret", "s3cret", "Bearer", "Bearer "} {
			if got := e.get(path, auth).Code; got != 401 {
				t.Errorf("GET %s with %q = %d, want 401", path, auth, got)
			}
		}
		if got := e.get(path, "Bearer s3cret").Code; got == 401 {
			t.Errorf("GET %s with the right token was refused", path)
		}
	}
}

func TestAdminWithoutAConfiguredTokenRefusesEverything(t *testing.T) {
	e := newAdmin(t)
	h := e.rec.AdminHandler("", metricas.AdminInfo{})
	for _, auth := range []string{"", "Bearer ", "Bearer x"} {
		req := httptest.NewRequest("GET", "/api/admin/resumen", nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 401 {
			t.Errorf("empty token, auth %q = %d, want 401", auth, rec.Code)
		}
	}
}

func TestAdminOnlyServesGetOnItsTwoRoutes(t *testing.T) {
	e := newAdmin(t)
	req := httptest.NewRequest("POST", "/api/admin/resumen", nil)
	req.Header.Set("Authorization", "Bearer s3cret")
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Code != 405 {
		t.Errorf("POST = %d, want 405", rec.Code)
	}
	if got := e.get("/api/familias", "Bearer s3cret").Code; got != 404 {
		t.Errorf("a non-admin path = %d, want 404", got)
	}
}

type eventosOut struct {
	Schema  int `json:"schema"`
	Eventos []struct {
		ID     int64  `json:"id"`
		Evento string `json:"evento"`
	} `json:"eventos"`
	Siguiente int64 `json:"siguiente"`
}

func (e *adminEnv) eventos(t *testing.T, query string) eventosOut {
	t.Helper()
	rec := e.get("/api/admin/eventos"+query, "Bearer s3cret")
	if rec.Code != 200 {
		t.Fatalf("eventos%s = %d: %s", query, rec.Code, rec.Body)
	}
	var out eventosOut
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func ids(o eventosOut) []int64 {
	out := []int64{}
	for _, e := range o.Eventos {
		out = append(out, e.ID)
	}
	return out
}

func TestEventosCursorIsExclusiveAscendingAndBounded(t *testing.T) {
	e := newAdmin(t)
	for i := 1; i <= 5; i++ {
		e.exec(t, `INSERT INTO eventos (at, evento, estado, ms, cuenta) VALUES (?, ?, 201, 4, 'a1b2c3d4e5f6')`, adminNow.Unix()-1000+int64(i), fmt.Sprintf("POST /e%d", i))
	}
	if o := e.eventos(t, ""); fmt.Sprint(ids(o)) != "[1 2 3 4 5]" || o.Siguiente != 5 || o.Schema != 1 {
		t.Errorf("all = %v next %d schema %d", ids(o), o.Siguiente, o.Schema)
	}
	if o := e.eventos(t, "?desde=0&limite=2"); fmt.Sprint(ids(o)) != "[1 2]" || o.Siguiente != 2 {
		t.Errorf("page 1 = %v next %d", ids(o), o.Siguiente)
	}
	if o := e.eventos(t, "?desde=2&limite=2"); fmt.Sprint(ids(o)) != "[3 4]" || o.Siguiente != 4 {
		t.Errorf("page 2 = %v next %d", ids(o), o.Siguiente)
	}
	o := e.eventos(t, "?desde=5")
	if len(o.Eventos) != 0 || o.Siguiente != 5 {
		t.Errorf("nothing new = %v next %d, want [] and 5", ids(o), o.Siguiente)
	}
	if body := e.get("/api/admin/eventos?desde=5", "Bearer s3cret").Body.String(); !contains(body, `"eventos":[]`) {
		t.Errorf("empty list must be [] not null: %s", body)
	}
	for _, q := range []string{"?limite=0", "?limite=501", "?limite=x", "?desde=-1", "?desde=x", "?limite="} {
		if got := e.get("/api/admin/eventos"+q, "Bearer s3cret").Code; got != 400 {
			t.Errorf("eventos%s = %d, want 400", q, got)
		}
	}
	if got := e.get("/api/admin/eventos?limite=500", "Bearer s3cret").Code; got != 200 {
		t.Errorf("limite=500 = %d, want 200", got)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// seed fills the app tables and events so every figure of the summary is known.
func (e *adminEnv) seed(t *testing.T) {
	t.Helper()
	day := func(back int) int64 { return adminNow.AddDate(0, 0, -back).Unix() }
	e.exec(t, `INSERT INTO cuentas (id, email, name, created_at) VALUES (1, 'a@x.test', 'A', ?), (2, 'b@x.test', 'B', ?), (3, 'c@x.test', 'C', ?)`, day(40), day(3), day(0))
	e.exec(t, `INSERT INTO perfiles (id, cuenta_id, nombre, propio, created_at) VALUES (1, 1, 'Ana', 1, 0), (2, 2, 'Ben', 1, 0), (3, 1, 'Peque', 0, 0), (4, 3, 'Cris', 1, 0)`)
	e.exec(t, `INSERT INTO familias (id, nombre, created_at) VALUES (1, 'F1', ?), (2, 'F2', ?)`, day(40), day(0))
	e.exec(t, `INSERT INTO ocasiones (id, familia_id, nombre, fecha, tipo, created_at) VALUES (1, 1, 'Navidad', '2026-12-25', 'grupo', 0), (2, 1, 'Cumple', '2026-03-04', 'cumple', 0), (3, 1, 'Cumple2', '2026-04-04', 'cumple', 0), (4, 1, 'Amigo', '', 'amigo', 0)`)
	e.exec(t, `INSERT INTO deseos (id, perfil_id, ocasion_id, titulo, posicion, created_at, updated_at) VALUES (1, 1, 1, 'Libro', 0, 0, 0), (2, 1, 1, 'Taza', 1, 0, 0)`)
	e.exec(t, `INSERT INTO reservas (deseo_id, cuenta_id, created_at) VALUES (1, 2, 0)`)
	e.exec(t, `INSERT INTO fotos (cuenta_id, mime, bytes, sha256, created_at) VALUES (1, 'image/png', x'01', 'h', 0)`)
	e.exec(t, `INSERT INTO invitaciones (familia_id, code, created_at, expires_at, revoked_at) VALUES
		(1, 'vivo', 0, ?, NULL), (1, 'caducada', 0, ?, NULL), (1, 'revocada', 0, ?, 5)`, adminNow.Unix()+3600, adminNow.Unix()-3600, adminNow.Unix()+3600)
	ev := func(at int64, evento, cuenta string) {
		e.exec(t, `INSERT INTO eventos (at, evento, estado, ms, cuenta, familia) VALUES (?, ?, 200, 5, ?, '')`, at, evento, cuenta)
	}
	ev(adminNow.Unix()-60, "POST /api/familias", "aaaaaaaaaaaa")  // today, account a
	ev(adminNow.Unix()-120, "POST /api/familias", "aaaaaaaaaaaa") // today, account a again
	ev(day(3), "POST /api/familias", "bbbbbbbbbbbb")              // 3 days ago, account b
	ev(day(3), "POST /api/perfiles/{p}/deseos", "bbbbbbbbbbbb")   // same day, same account
	ev(day(20), "POST /api/perfiles/{p}/deseos", "cccccccccccc")  // 20 days ago, account c
	ev(day(45), "POST /api/perfiles/{p}/deseos", "dddddddddddd")  // out of the 30 d window
	ev(day(2), "GET /api/boom", "")                               // anonymous 5xx
}

type resumen struct {
	Schema   int    `json:"schema"`
	Generado int64  `json:"generado"`
	App      string `json:"app"`
	Revision string `json:"revision"`
	KPIs     []struct {
		ID, Etiqueta, Grupo string
		Valor               float64
	} `json:"kpis"`
	Series struct {
		Dias   []string `json:"dias"`
		Lineas []struct {
			ID, Etiqueta string
			Valores      []int
		} `json:"lineas"`
	} `json:"series"`
	Uso []struct {
		Evento string
		D30    int
		Total  int
		Ultimo int64
	} `json:"uso"`
	Rendimiento struct {
		Rutas []struct{ Ruta, Etiqueta string }
	} `json:"rendimiento"`
	Runtime map[string]struct {
		Valor    float64
		Etiqueta string
	} `json:"runtime"`
	DB struct {
		Bytes  int64
		Tablas map[string]struct {
			Filas    int
			Etiqueta string
		}
	} `json:"db"`
}

func (e *adminEnv) resumen(t *testing.T) (resumen, []byte) {
	t.Helper()
	rec := e.get("/api/admin/resumen", "Bearer s3cret")
	if rec.Code != 200 {
		t.Fatalf("resumen = %d: %s", rec.Code, rec.Body)
	}
	var r resumen
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	return r, rec.Body.Bytes()
}

func TestResumenFiguresComeFromTheTablesAndEvents(t *testing.T) {
	e := newAdmin(t)
	e.seed(t)
	r, _ := e.resumen(t)
	if r.Schema != 1 || r.App != "familista" || r.Revision != "abc123" || r.Generado != adminNow.Unix() {
		t.Errorf("header = %+v", r)
	}
	want := map[string]float64{
		"cuentas": 3, "familias": 2, "perfiles": 4, "deseos": 2, "reservas": 1, "fotos": 1, "invitacionesPendientes": 1,
		"ocasiones_grupo": 1, "ocasiones_cumple": 2, "ocasiones_amigo": 1,
		"activos_d1": 1, "activos_d7": 2, "activos_d30": 3,
	}
	order := []string{"cuentas", "familias", "perfiles", "deseos", "reservas", "fotos", "invitacionesPendientes",
		"ocasiones_grupo", "ocasiones_cumple", "ocasiones_amigo", "activos_d1", "activos_d7", "activos_d30"}
	if len(r.KPIs) != len(order) {
		t.Fatalf("kpis = %+v", r.KPIs)
	}
	for i, k := range r.KPIs {
		if k.ID != order[i] || k.Valor != want[k.ID] {
			t.Errorf("kpi %d = %+v, want %s=%v", i, k, order[i], want[order[i]])
		}
		if k.Etiqueta == "" || k.Grupo == "" {
			t.Errorf("kpi %s lacks etiqueta or grupo", k.ID)
		}
	}
	if len(r.Uso) != 3 {
		t.Fatalf("uso = %+v", r.Uso)
	}
	if u := r.Uso[0]; u.Evento != "POST /api/familias" || u.D30 != 3 || u.Total != 3 {
		t.Errorf("uso[0] = %+v", u)
	}
	if u := r.Uso[1]; u.Evento != "POST /api/perfiles/{p}/deseos" || u.D30 != 2 || u.Total != 3 {
		t.Errorf("uso[1] = %+v", u)
	}
	if u := r.Uso[2]; u.Evento != "GET /api/boom" || u.D30 != 1 {
		t.Errorf("uso[2] = %+v", u)
	}
	if r.DB.Bytes <= 0 || r.DB.Tablas["cuentas"].Filas != 3 || r.DB.Tablas["eventos"].Filas != 7 {
		t.Errorf("db = %+v", r.DB)
	}
	if _, ok := r.DB.Tablas["sqlite_sequence"]; ok {
		t.Error("internal sqlite tables listed")
	}
	for _, k := range []string{"memoriaMB", "goroutines", "streamsAbiertos"} {
		if _, ok := r.Runtime[k]; !ok {
			t.Errorf("runtime lacks %s", k)
		}
	}
}

func TestResumenLabelsRuntimeTablesAndRoutesInSpanish(t *testing.T) {
	e := newAdmin(t)
	e.seed(t)
	e.rec.Observe("GET /api/familias/{id}", 3*time.Millisecond, 200)
	e.rec.Observe("GET /api/not-labelled", 3*time.Millisecond, 200)
	r, _ := e.resumen(t)
	if got := r.Runtime["memoriaMB"].Etiqueta; got != "Memoria en uso (MB)" {
		t.Errorf("memoriaMB label = %q", got)
	}
	for k, v := range r.Runtime {
		if v.Etiqueta == "" {
			t.Errorf("runtime %s has no etiqueta", k)
		}
	}
	if got := r.DB.Tablas["cuentas"].Etiqueta; got != "Cuentas" {
		t.Errorf("cuentas label = %q", got)
	}
	for name, v := range r.DB.Tablas {
		if v.Etiqueta == "" || v.Etiqueta == name {
			t.Errorf("table %s has no Spanish etiqueta (%q)", name, v.Etiqueta)
		}
	}
	labels := map[string]string{}
	for _, x := range r.Rendimiento.Rutas {
		labels[x.Ruta] = x.Etiqueta
	}
	if labels["GET /api/familias/{id}"] != "Ver una familia" {
		t.Errorf("route labels = %v", labels)
	}
	if labels["GET /api/not-labelled"] != "" {
		t.Errorf("an unknown route got a label: %v", labels)
	}
}

func TestResumenSeriesCover30UTCDaysAndAllLinesMatchTheDays(t *testing.T) {
	e := newAdmin(t)
	e.seed(t)
	r, _ := e.resumen(t)
	if len(r.Series.Dias) != 30 || r.Series.Dias[0] != "2026-11-03" || r.Series.Dias[29] != "2026-12-02" {
		t.Fatalf("dias = %v", r.Series.Dias)
	}
	wantIDs := []string{"altas", "activos", "eventos", "familias"}
	if len(r.Series.Lineas) != 4 {
		t.Fatalf("lineas = %+v", r.Series.Lineas)
	}
	for i, l := range r.Series.Lineas {
		if l.ID != wantIDs[i] || l.Etiqueta == "" {
			t.Errorf("linea %d = %+v", i, l)
		}
		if len(l.Valores) != len(r.Series.Dias) {
			t.Errorf("linea %s has %d values for %d days", l.ID, len(l.Valores), len(r.Series.Dias))
		}
	}
	at := func(id, day string) int {
		for _, l := range r.Series.Lineas {
			if l.ID == id {
				for i, d := range r.Series.Dias {
					if d == day {
						return l.Valores[i]
					}
				}
			}
		}
		t.Fatalf("no %s/%s", id, day)
		return -1
	}
	if got := at("altas", "2026-12-02"); got != 1 {
		t.Errorf("altas today = %d", got)
	}
	if got := at("altas", "2026-11-29"); got != 1 {
		t.Errorf("altas 3 days ago = %d", got)
	}
	if got := at("familias", "2026-12-02"); got != 1 {
		t.Errorf("familias today = %d", got)
	}
	if got := at("eventos", "2026-11-29"); got != 2 {
		t.Errorf("eventos 3 days ago = %d", got)
	}
	if got := at("activos", "2026-11-29"); got != 1 {
		t.Errorf("activos 3 days ago = %d (one account twice)", got)
	}
	if got := at("eventos", "2026-12-02"); got != 2 {
		t.Errorf("eventos today = %d", got)
	}
}

// volatile fields are replaced so the golden file is stable.
func normalise(t *testing.T, body []byte) []byte {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatal(err)
	}
	rt := m["runtime"].(map[string]any)
	for k := range rt {
		rt[k].(map[string]any)["valor"] = 0
	}
	dbm := m["db"].(map[string]any)
	dbm["bytes"], dbm["walBytes"] = 0, 0
	tablas := dbm["tablas"].(map[string]any)
	dbm["tablas"] = map[string]any{"cuentas": tablas["cuentas"], "eventos": tablas["eventos"]}
	m["arranque"] = 0
	m["rendimiento"].(map[string]any)["desde"] = 0
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(out, '\n')
}

func TestResumenMatchesTheGoldenShape(t *testing.T) {
	e := newAdmin(t)
	e.seed(t)
	e.rec.Observe("GET /api/familias/{id}", 3*time.Millisecond, 200)
	e.rec.Observe("GET /api/boom", 40*time.Millisecond, 500)
	_, body := e.resumen(t)
	got := normalise(t, body)
	golden := filepath.Join("testdata", "resumen.golden.json")
	if os.Getenv("UPDATE_GOLDEN") != "" {
		os.MkdirAll("testdata", 0o755)
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("resumen differs from %s (rerun with UPDATE_GOLDEN=1 if the contract changed on purpose):\n%s", golden, got)
	}
}
