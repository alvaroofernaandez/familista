package metricas_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/metricas"
)

type row struct {
	At              int64
	Evento          string
	Estado, MS      int
	Cuenta, Familia string
}

func openDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "t.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(t.Context(), d, db.Migrations()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func newRecorder(t *testing.T, d *db.DB, cfg metricas.Config) *metricas.Recorder {
	t.Helper()
	rec, err := metricas.New(d, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rec.Close)
	return rec
}

func rows(t *testing.T, d *db.DB) []row {
	t.Helper()
	rs, err := d.Query(`SELECT at, evento, estado, ms, cuenta, familia FROM eventos ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Close()
	var out []row
	for rs.Next() {
		var r row
		if err := rs.Scan(&r.At, &r.Evento, &r.Estado, &r.MS, &r.Cuenta, &r.Familia); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func apiMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/familias", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(201) })
	mux.HandleFunc("POST /api/familias/{id}/salir", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	mux.HandleFunc("GET /api/familias/{id}", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	mux.HandleFunc("GET /api/boom", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", 500) })
	return mux
}

func do(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func account(id int64) func(*http.Request) (int64, bool) {
	return func(*http.Request) (int64, bool) { return id, id != 0 }
}

func TestAPostBecomesOneEventWithHashedIDs(t *testing.T) {
	d := openDB(t)
	now := time.Unix(1764699000, 0)
	rec := newRecorder(t, d, metricas.Config{Account: account(42), Now: func() time.Time { return now }})
	h := rec.Middleware(apiMux())

	do(h, "POST", "/api/familias/777/salir")
	rec.Sync()

	got := rows(t, d)
	if len(got) != 1 {
		t.Fatalf("events = %+v, want 1", got)
	}
	e := got[0]
	if e.Evento != "POST /api/familias/{id}/salir" || e.Estado != 204 || e.At != 1764699000 {
		t.Errorf("event = %+v", e)
	}
	for name, v := range map[string]string{"cuenta": e.Cuenta, "familia": e.Familia} {
		if len(v) != 12 {
			t.Errorf("%s hash = %q, want 12 hex chars", name, v)
		}
	}
	if e.Cuenta == "42" || e.Familia == "777" || e.Cuenta == e.Familia {
		t.Errorf("ids are not hashed: %+v", e)
	}
}

func TestTheSameAccountHashesTheSameAndAnotherDiffers(t *testing.T) {
	d := openDB(t)
	id := int64(1)
	rec := newRecorder(t, d, metricas.Config{Account: func(*http.Request) (int64, bool) { return id, true }})
	h := rec.Middleware(apiMux())
	do(h, "POST", "/api/familias")
	do(h, "POST", "/api/familias")
	id = 2
	do(h, "POST", "/api/familias")
	rec.Sync()
	got := rows(t, d)
	if len(got) != 3 || got[0].Cuenta != got[1].Cuenta || got[0].Cuenta == got[2].Cuenta {
		t.Errorf("hashes = %+v", got)
	}
}

func TestAnAnonymousWriteHasNoAccountAndAFamilyFreeRouteNoFamily(t *testing.T) {
	d := openDB(t)
	rec := newRecorder(t, d, metricas.Config{Account: account(0)})
	do(rec.Middleware(apiMux()), "POST", "/api/familias")
	rec.Sync()
	got := rows(t, d)
	if len(got) != 1 || got[0].Cuenta != "" || got[0].Familia != "" {
		t.Errorf("got %+v", got)
	}
}

func TestAGetIsNotAnEventButA5xxIs(t *testing.T) {
	d := openDB(t)
	rec := newRecorder(t, d, metricas.Config{Account: account(1)})
	h := rec.Middleware(apiMux())
	do(h, "GET", "/api/familias/3")
	do(h, "HEAD", "/api/familias/3")
	rec.Sync()
	if n := len(rows(t, d)); n != 0 {
		t.Fatalf("GET/HEAD recorded %d events", n)
	}
	do(h, "GET", "/api/boom")
	rec.Sync()
	got := rows(t, d)
	if len(got) != 1 || got[0].Evento != "GET /api/boom" || got[0].Estado != 500 {
		t.Errorf("got %+v", got)
	}
}

func TestJunkWritesAreNotEvents(t *testing.T) {
	d := openDB(t)
	rec := newRecorder(t, d, metricas.Config{Account: account(1)})
	mux := apiMux()
	mux.HandleFunc("POST /api/denied", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) })
	mux.HandleFunc("POST /api/missing", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404) })
	mux.HandleFunc("POST /api/slow", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(429) })
	h := rec.Middleware(mux)
	do(h, "POST", "/api/nope")    // no route: 404
	do(h, "GET", "/api/familias") // route exists for POST only: 405
	do(h, "POST", "/api/denied")
	do(h, "POST", "/api/missing")
	do(h, "POST", "/api/slow")
	rec.Sync()
	if got := rows(t, d); len(got) != 0 {
		t.Errorf("junk requests recorded %+v", got)
	}
	do(h, "POST", "/api/familias")
	rec.Sync()
	if got := rows(t, d); len(got) != 1 || got[0].Evento != "POST /api/familias" {
		t.Errorf("a matched 201 write: %+v", got)
	}
}

func TestNonAPIWritesAreNotEvents(t *testing.T) {
	d := openDB(t)
	rec := newRecorder(t, d, metricas.Config{Account: account(1)})
	mux := http.NewServeMux()
	mux.HandleFunc("POST /otro", func(w http.ResponseWriter, r *http.Request) {})
	do(rec.Middleware(mux), "POST", "/otro")
	rec.Sync()
	if n := len(rows(t, d)); n != 0 {
		t.Errorf("events = %d", n)
	}
}

func TestAFullQueueDropsAndCountsWithoutBlockingTheRequest(t *testing.T) {
	d := openDB(t)
	rec := newRecorder(t, d, metricas.Config{Account: account(1), Queue: 1})
	h := rec.Middleware(apiMux())
	done := make(chan struct{})
	go func() {
		for range 500 {
			do(h, "POST", "/api/familias")
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("requests blocked on a full queue")
	}
	rec.Sync()
	if stored, dropped := int64(len(rows(t, d))), rec.Dropped(); stored+dropped != 500 || dropped == 0 {
		t.Errorf("stored %d + dropped %d, want 500 with some dropped", stored, dropped)
	}
}

func TestCloseFlushesPendingEvents(t *testing.T) {
	d := openDB(t)
	rec, err := metricas.New(d, metricas.Config{Account: account(1)})
	if err != nil {
		t.Fatal(err)
	}
	h := rec.Middleware(apiMux())
	for range 20 {
		do(h, "POST", "/api/familias")
	}
	rec.Close()
	if n := len(rows(t, d)); n != 20 {
		t.Errorf("stored %d, want 20", n)
	}
	do(h, "POST", "/api/familias") // after Close: must not panic
}

func TestTheKeySurvivesARestart(t *testing.T) {
	d := openDB(t)
	hash := func() string {
		rec, err := metricas.New(d, metricas.Config{Account: account(9)})
		if err != nil {
			t.Fatal(err)
		}
		do(rec.Middleware(apiMux()), "POST", "/api/familias")
		rec.Close()
		got := rows(t, d)
		return got[len(got)-1].Cuenta
	}
	if a, b := hash(), hash(); a != b {
		t.Errorf("hash changed across restarts: %s vs %s", a, b)
	}
}

func TestPrunesEventsOlderThan180Days(t *testing.T) {
	d := openDB(t)
	now := time.Unix(1764699000, 0)
	old := now.AddDate(0, 0, -181).Unix()
	fresh := now.AddDate(0, 0, -179).Unix()
	for _, at := range []int64{old, fresh} {
		if _, err := d.Exec(`INSERT INTO eventos (at, evento, estado, ms) VALUES (?, 'x', 200, 1)`, at); err != nil {
			t.Fatal(err)
		}
	}
	rec := newRecorder(t, d, metricas.Config{Now: func() time.Time { return now }})
	rec.Prune()
	got := rows(t, d)
	if len(got) != 1 || got[0].At != fresh {
		t.Errorf("after prune: %+v", got)
	}
}

// flushWriter is a ResponseWriter that only supports Flush through Unwrap, as
// the real server's does for http.ResponseController.
type flushWriter struct {
	http.ResponseWriter
	flushed int
}

func (f *flushWriter) FlushError() error { f.flushed++; return nil }

func TestAStreamKeepsWorkingThroughTheWrapper(t *testing.T) {
	d := openDB(t)
	rec := newRecorder(t, d, metricas.Config{Account: account(1)})
	inside := make(chan struct{})
	release := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/directo", func(w http.ResponseWriter, r *http.Request) {
		rc := http.NewResponseController(w)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		fmt.Fprint(w, ": hi\n\n")
		if err := rc.Flush(); err != nil {
			t.Errorf("flush through the wrapper: %v", err)
		}
		close(inside)
		<-release
	})
	fw := &flushWriter{ResponseWriter: httptest.NewRecorder()}
	done := make(chan struct{})
	go func() {
		rec.Middleware(mux).ServeHTTP(fw, httptest.NewRequest("GET", "/api/directo", nil))
		close(done)
	}()
	<-inside
	if fw.flushed != 1 {
		t.Errorf("underlying flushes = %d, want 1", fw.flushed)
	}
	if got := rec.Streams(); got != 1 {
		t.Errorf("open streams = %d, want 1", got)
	}
	close(release)
	<-done
	if got := rec.Streams(); got != 0 {
		t.Errorf("open streams after = %d, want 0", got)
	}
	rec.Sync()
	if n := len(rows(t, d)); n != 0 {
		t.Errorf("a clean stream recorded %d events", n)
	}
	if r := rec.Rendimiento(); r.Peticiones != 0 {
		t.Errorf("a stream was timed: %+v", r)
	}
}

func TestEveryRequestIsTimedPerPattern(t *testing.T) {
	d := openDB(t)
	rec := newRecorder(t, d, metricas.Config{Account: account(1)})
	h := rec.Middleware(apiMux())
	do(h, "GET", "/api/familias/1")
	do(h, "GET", "/api/familias/2")
	do(h, "GET", "/api/boom")
	do(h, "GET", "/zzz")
	r := rec.Rendimiento()
	if r.Peticiones != 4 || r.Errores5xx != 1 || r.Desde == 0 {
		t.Fatalf("rendimiento = %+v", r)
	}
	if r.Rutas[0].Ruta != "GET /api/familias/{id}" || r.Rutas[0].N != 2 {
		t.Errorf("routes = %+v", r.Rutas)
	}
}

func TestPercentilesFromKnownSamples(t *testing.T) {
	d := openDB(t)
	rec := newRecorder(t, d, metricas.Config{})
	// 100 samples: 90 at 3 ms (bucket <=5), 5 at 40 ms (<=50), 4 at 400 ms (<=500), 1 at 9 s (overflow).
	for range 90 {
		rec.Observe("GET /x", 3*time.Millisecond, 200)
	}
	for range 5 {
		rec.Observe("GET /x", 40*time.Millisecond, 200)
	}
	for range 4 {
		rec.Observe("GET /x", 400*time.Millisecond, 200)
	}
	rec.Observe("GET /x", 9*time.Second, 503)
	r := rec.Rendimiento().Rutas
	if len(r) != 1 {
		t.Fatalf("routes = %+v", r)
	}
	x := r[0]
	if x.N != 100 || x.Errores != 1 || x.P50ms != 5 || x.P95ms != 50 || x.P99ms != 500 {
		t.Errorf("route = %+v, want n=100 errores=1 p50=5 p95=50 p99=500", x)
	}
}

func TestPercentilesOfASlowOutlierReportTheLastBound(t *testing.T) {
	d := openDB(t)
	rec := newRecorder(t, d, metricas.Config{})
	rec.Observe("GET /x", time.Minute, 200)
	if x := rec.Rendimiento().Rutas[0]; x.P99ms != 5000 {
		t.Errorf("p99 = %d, want 5000", x.P99ms)
	}
}

func TestAnonymousWritesThatEndIn4xxAreNotEventsButSignedInOnesAre(t *testing.T) {
	d := openDB(t)
	mux := apiMux()
	mux.HandleFunc("POST /api/entrar", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Ok") == "" {
			w.WriteHeader(400)
			return
		}
		w.WriteHeader(204)
	})
	post := func(h http.Handler, ok bool) {
		req := httptest.NewRequest("POST", "/api/entrar", nil)
		if ok {
			req.Header.Set("X-Ok", "1")
		}
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	anon := newRecorder(t, d, metricas.Config{Account: account(0)})
	post(anon.Middleware(mux), false)
	anon.Sync()
	if got := rows(t, d); len(got) != 0 {
		t.Fatalf("a junk anonymous 400 recorded %+v", got)
	}
	post(anon.Middleware(mux), true)
	anon.Sync()
	if got := rows(t, d); len(got) != 1 {
		t.Fatalf("a successful sign-in recorded %+v, want 1", got)
	}
	known := newRecorder(t, d, metricas.Config{Account: account(1)})
	post(known.Middleware(mux), false)
	known.Sync()
	if got := rows(t, d); len(got) != 2 || got[1].Estado != 400 {
		t.Errorf("a signed-in 400 should still be recorded: %+v", got)
	}
}
