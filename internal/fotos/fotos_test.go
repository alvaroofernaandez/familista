package fotos_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/fotos"
)

const testCuenta = "X-Test-Cuenta"

var (
	testPNG  = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89")
	testWebP = []byte("RIFF\x24\x00\x00\x00WEBPVP8 \x18\x00\x00\x00" + strings.Repeat("\x00", 24))
	testJPEG = []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00\xff\xd9")
)

type env struct {
	h   http.Handler
	db  *db.DB
	now time.Time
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
	e := &env{db: d, now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	auth := func(_ http.ResponseWriter, r *http.Request) (fotos.Viewer, bool) {
		id, err := strconv.ParseInt(r.Header.Get(testCuenta), 10, 64)
		return fotos.Viewer{CuentaID: id}, err == nil
	}
	svc := fotos.New(d, auth, fotos.Config{Now: func() time.Time { return e.now }})
	mux := http.NewServeMux()
	svc.Routes(mux)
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

// familia puts the own perfiles of the cuentas in one new family.
func (e *env) familia(t *testing.T, cuentas ...int64) {
	t.Helper()
	f := e.exec(t, `INSERT INTO familias (nombre, created_at) VALUES ('F', 0)`)
	for _, c := range cuentas {
		p := e.exec(t, `INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, 'P', 1, 0)`, c)
		e.exec(t, `INSERT INTO miembros (familia_id, perfil_id, joined_at) VALUES (?, ?, 0)`, f, p)
	}
}

func (e *env) send(cuenta int64, method, path string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if cuenta != 0 {
		req.Header.Set(testCuenta, strconv.FormatInt(cuenta, 10))
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return w
}

// upload posts body as cuenta and returns the new photo's id and url.
func (e *env) upload(t *testing.T, cuenta int64, body []byte) (int64, string) {
	t.Helper()
	w := e.send(cuenta, "POST", "/api/fotos", body)
	if w.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, want 201; body %s", w.Code, w.Body)
	}
	var out struct {
		ID  int64
		URL string
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.ID, out.URL
}

func TestUploadStoresTheImageAndReturnsAVersionedURL(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es")
	for name, body := range map[string][]byte{"png": testPNG, "webp": testWebP, "jpeg": testJPEG} {
		id, url := e.upload(t, ana, body)
		if !strings.HasPrefix(url, "/api/fotos/"+strconv.FormatInt(id, 10)+"?v=") || len(url) < len("/api/fotos/1?v=")+8 {
			t.Errorf("%s: url = %q", name, url)
		}
		w := e.send(ana, "GET", url, nil)
		if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), body) {
			t.Errorf("%s: GET = %d, bytes equal %v", name, w.Code, bytes.Equal(w.Body.Bytes(), body))
		}
	}
	_, a := e.upload(t, ana, testPNG)
	_, b := e.upload(t, ana, append(append([]byte{}, testPNG...), 0))
	if a[strings.Index(a, "?v="):] == b[strings.Index(b, "?v="):] {
		t.Error("different bytes share one version")
	}
}

func TestUploadRejections(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es")
	cases := []struct {
		name   string
		cuenta int64
		body   []byte
		want   int
	}{
		{"signed out", 0, testPNG, http.StatusUnauthorized},
		{"empty", ana, nil, http.StatusBadRequest},
		{"text", ana, []byte("hello world"), http.StatusUnsupportedMediaType},
		{"html", ana, []byte("<html><script>alert(1)</script></html>"), http.StatusUnsupportedMediaType},
		{"gif", ana, []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), http.StatusUnsupportedMediaType},
		{"svg", ana, []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), http.StatusUnsupportedMediaType},
		{"just over 400 KB", ana, append(append([]byte{}, testPNG...), make([]byte, 400<<10)...), http.StatusRequestEntityTooLarge},
	}
	for _, c := range cases {
		if got := e.send(c.cuenta, "POST", "/api/fotos", c.body).Code; got != c.want {
			t.Errorf("%s: status = %d, want %d", c.name, got, c.want)
		}
	}
	// Exactly the cap is accepted.
	max := append(append([]byte{}, testPNG...), make([]byte, 400<<10-len(testPNG))...)
	if got := e.send(ana, "POST", "/api/fotos", max).Code; got != http.StatusCreated {
		t.Errorf("400 KB: status = %d, want 201", got)
	}
}

func TestServeHeaders(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es")
	_, url := e.upload(t, ana, testWebP)
	w := e.send(ana, "GET", url, nil)
	for k, want := range map[string]string{
		"Content-Type":           "image/webp",
		"Cache-Control":          "private, max-age=31536000, immutable",
		"X-Content-Type-Options": "nosniff",
	} {
		if got := w.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

func TestPhotosAreFamilyPrivate(t *testing.T) {
	e := newEnv(t)
	ana, bea, cai := e.cuenta(t, "ana@x.es"), e.cuenta(t, "bea@x.es"), e.cuenta(t, "cai@x.es")
	e.familia(t, ana, bea)
	_, url := e.upload(t, ana, testPNG)
	for name, c := range map[string]struct {
		cuenta int64
		want   int
	}{
		"owner":         {ana, http.StatusOK},
		"family member": {bea, http.StatusOK},
		"stranger":      {cai, http.StatusNotFound},
		"signed out":    {0, http.StatusUnauthorized},
	} {
		if got := e.send(c.cuenta, "GET", url, nil).Code; got != c.want {
			t.Errorf("%s: status = %d, want %d", name, got, c.want)
		}
	}
	if got := e.send(ana, "GET", "/api/fotos/999", nil).Code; got != http.StatusNotFound {
		t.Errorf("missing photo: status = %d, want 404", got)
	}
	if got := e.send(ana, "GET", "/api/fotos/abc", nil).Code; got != http.StatusNotFound {
		t.Errorf("bad id: status = %d, want 404", got)
	}
}

func TestUploadCleansUpOldOrphans(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es")
	e.upload(t, ana, testPNG)
	e.now = e.now.Add(2 * time.Hour)
	e.upload(t, ana, testWebP)
	var n int
	var mime string
	e.db.QueryRow(`SELECT count(*), min(mime) FROM fotos`).Scan(&n, &mime)
	if n != 1 || mime != "image/webp" {
		t.Errorf("after the next upload: %d photos (%s), want only the new webp", n, mime)
	}
}

func TestUploadKeepsUsedPhotos(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es")
	used, _ := e.upload(t, ana, testPNG)
	p := e.exec(t, `INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, 'A', 1, 0)`, ana)
	e.exec(t, `UPDATE perfiles SET foto_id = ? WHERE id = ?`, used, p)
	e.now = e.now.Add(2 * time.Hour)
	e.upload(t, ana, testWebP)
	var n int
	e.db.QueryRow(`SELECT count(*) FROM fotos WHERE id = ?`, used).Scan(&n)
	if n != 1 {
		t.Error("a photo in use was cleaned up")
	}
}

func TestUploadsPerAccountAreCapped(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es")
	for i := 0; i < fotos.MaxPerCuenta; i++ {
		e.upload(t, ana, append(append([]byte{}, testPNG...), byte(i)))
	}
	if got := e.send(ana, "POST", "/api/fotos", testWebP).Code; got != http.StatusTooManyRequests {
		t.Errorf("over the cap: status = %d, want 429", got)
	}
}

func TestFamilyCoverStaysReadableAfterItsUploaderLeft(t *testing.T) {
	e := newEnv(t)
	ana, bea, cai := e.cuenta(t, "ana@x.es"), e.cuenta(t, "bea@x.es"), e.cuenta(t, "cai@x.es")
	e.familia(t, ana, bea)
	id, url := e.upload(t, ana, testPNG)
	e.exec(t, `UPDATE familias SET portada_id = ?`, id)
	e.exec(t, `DELETE FROM miembros WHERE perfil_id IN (SELECT id FROM perfiles WHERE cuenta_id = ?)`, ana)
	if got := e.send(bea, "GET", url, nil).Code; got != http.StatusOK {
		t.Errorf("member reads the cover: status = %d, want 200", got)
	}
	if got := e.send(cai, "GET", url, nil).Code; got != http.StatusNotFound {
		t.Errorf("stranger reads the cover: status = %d, want 404", got)
	}
}
