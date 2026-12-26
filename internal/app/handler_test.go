package app_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/alvaroofernaandez/familista/internal/app"
)

func site() fstest.MapFS {
	return fstest.MapFS{
		"index.html":      {Data: []byte("<h1>home</h1>")},
		"lista.html":      {Data: []byte("<h1>lista</h1>")},
		"404.html":        {Data: []byte("<h1>no encontrado</h1>")},
		".keep":           {Data: nil},
		"docs/index.html": {Data: []byte("<h1>docs</h1>")},
	}
}

func get(t *testing.T, h http.Handler, path string) (*http.Response, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	return res, string(body)
}

func okPing(context.Context) error { return nil }

func TestHealthOK(t *testing.T) {
	h := app.NewHandler(site(), okPing, nil)
	res, body := get(t, h, "/health")
	if res.StatusCode != 200 || body != "ok" {
		t.Fatalf("got %d %q", res.StatusCode, body)
	}
}

func TestHealthFailsWhenDatabaseDown(t *testing.T) {
	h := app.NewHandler(site(), func(context.Context) error { return errors.New("down") }, nil)
	res, _ := get(t, h, "/health")
	if res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", res.StatusCode)
	}
}

func TestStaticResolution(t *testing.T) {
	h := app.NewHandler(site(), okPing, nil)
	cases := map[string]string{
		"/index.html": "home",
		"/lista":      "lista",
		"/lista.html": "lista",
		"/docs":       "docs",
		"/docs/":      "docs",
	}
	for path, want := range cases {
		res, body := get(t, h, path)
		if res.StatusCode != 200 || !strings.Contains(body, want) {
			t.Errorf("%s: %d %q, want 200 containing %q", path, res.StatusCode, body, want)
		}
	}
}

func TestNotFoundUses404Page(t *testing.T) {
	h := app.NewHandler(site(), okPing, nil)
	res, body := get(t, h, "/nope")
	if res.StatusCode != 404 || !strings.Contains(body, "no encontrado") {
		t.Fatalf("got %d %q", res.StatusCode, body)
	}
}

func TestNotFoundWithoutPage(t *testing.T) {
	h := app.NewHandler(fstest.MapFS{"index.html": {Data: []byte("x")}}, okPing, nil)
	res, _ := get(t, h, "/nope")
	if res.StatusCode != 404 {
		t.Fatalf("status = %d", res.StatusCode)
	}
}

func TestDotfilesAndTraversalAreNotServed(t *testing.T) {
	h := app.NewHandler(site(), okPing, nil)
	for _, p := range []string{"/.keep", "/../go.mod", "/a/../.keep"} {
		res, _ := get(t, h, p)
		if res.StatusCode == 200 {
			t.Errorf("%s served with 200", p)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	h := app.NewHandler(site(), okPing, nil)
	for _, p := range []string{"/", "/health", "/nope"} {
		res, _ := get(t, h, p)
		if got := res.Header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s X-Content-Type-Options = %q", p, got)
		}
		if got := res.Header.Get("Referrer-Policy"); got == "" {
			t.Errorf("%s missing Referrer-Policy", p)
		}
		if csp := res.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'none'") || !strings.Contains(csp, "default-src 'self'") {
			t.Errorf("%s CSP = %q", p, csp)
		}
	}
}

func TestHealthcheckCommand(t *testing.T) {
	srv := httptest.NewServer(app.NewHandler(site(), okPing, nil))
	defer srv.Close()
	if err := app.Healthcheck(context.Background(), srv.URL+"/health"); err != nil {
		t.Fatalf("healthy server: %v", err)
	}
	bad := httptest.NewServer(app.NewHandler(site(), func(context.Context) error { return errors.New("x") }, nil))
	defer bad.Close()
	if err := app.Healthcheck(context.Background(), bad.URL+"/health"); err == nil {
		t.Fatal("expected failure for unhealthy server")
	}
}

func echoAPI(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/echo", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "done") })
}

func TestCrossOriginAPIWritesAreRejected(t *testing.T) {
	h := app.NewHandler(site(), okPing, nil, echoAPI)
	cases := []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"cross-site fetch", map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.test"}, http.StatusForbidden},
		{"foreign origin", map[string]string{"Origin": "https://evil.test"}, http.StatusForbidden},
		{"same origin fetch", map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "http://example.com"}, http.StatusOK},
		{"same host origin", map[string]string{"Origin": "http://example.com"}, http.StatusOK},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodPost, "/api/echo", nil)
		for k, v := range c.headers {
			r.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != c.want {
			t.Errorf("%s: status %d, want %d", c.name, rec.Code, c.want)
		}
	}
}

func TestOnlySignInPageAllowsTurnstile(t *testing.T) {
	h := app.NewHandler(site(), okPing, nil)
	for path, want := range map[string]bool{"/entrar": true, "/entrar.html": true, "/": false, "/lista": false, "/entrar/enlace": false} {
		res, _ := get(t, h, path)
		csp := res.Header.Get("Content-Security-Policy")
		has := strings.Contains(csp, "script-src 'self' https://challenges.cloudflare.com") &&
			strings.Contains(csp, "frame-src https://challenges.cloudflare.com")
		if has != want {
			t.Errorf("%s: Turnstile allowed = %v, want %v (CSP %q)", path, has, want, csp)
		}
	}
}

func TestServiceWorkerAndManifestAreNeverCachedLong(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":        {Data: []byte("x")},
		"sw.js":             {Data: []byte("self.skipWaiting()")},
		"site.webmanifest":  {Data: []byte("{}")},
		"_astro/app.abc.js": {Data: []byte("1")},
	}
	h := app.NewHandler(fsys, okPing, nil)
	res, _ := get(t, h, "/sw.js")
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Errorf("sw.js content type = %q", ct)
	}
	for _, p := range []string{"/sw.js", "/site.webmanifest"} {
		res, _ := get(t, h, p)
		if cc := res.Header.Get("Cache-Control"); cc != "no-cache" {
			t.Errorf("%s Cache-Control = %q, want no-cache", p, cc)
		}
	}
	if res, _ := get(t, h, "/_astro/app.abc.js"); !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Errorf("hashed assets lost their immutable cache")
	}
}

func TestRootRedirectsToSignIn(t *testing.T) {
	h := app.NewHandler(site(), okPing, nil)
	res, _ := get(t, h, "/")
	if res.StatusCode != http.StatusFound || res.Header.Get("Location") != "/entrar" {
		t.Fatalf("got %d Location %q, want 302 /entrar", res.StatusCode, res.Header.Get("Location"))
	}
}

func TestAdminRoutesAreNotOnThePublicListener(t *testing.T) {
	h := app.NewHandler(site(), okPing, nil)
	for _, p := range []string{"/api/admin/resumen", "/api/admin/eventos", "/api/admin/eventos?desde=0"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.Header.Set("Authorization", "Bearer dev-token")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), `"schema"`) {
			t.Errorf("GET %s on the public listener = %d, want 404", p, rec.Code)
		}
	}
}

// A live stream flushes and clears its write deadline through ResponseController,
// which only works if every middleware wrapper exposes the real writer.
func TestMiddlewareKeepsStreamingPossible(t *testing.T) {
	var flushErr, deadlineErr error
	handled := make(chan struct{}) // closed once the handler is done writing the errors
	h := app.NewHandler(site(), okPing, nil, func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/stream", func(w http.ResponseWriter, r *http.Request) {
			defer close(handled)
			rc := http.NewResponseController(w)
			deadlineErr = rc.SetWriteDeadline(time.Time{})
			io.WriteString(w, "data\n\n")
			flushErr = rc.Flush()
		})
	})
	srv := httptest.NewServer(h)
	defer srv.Close()
	res, err := http.Get(srv.URL + "/api/stream")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	<-handled
	if flushErr != nil {
		t.Errorf("flush through the middleware: %v", flushErr)
	}
	if deadlineErr != nil {
		t.Errorf("write deadline through the middleware: %v", deadlineErr)
	}
}

func deployFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":                {Data: []byte("x")},
		"entrar.html":               {Data: []byte("<h1>entrar</h1>")},
		"familia/invitar.html":      {Data: []byte("<h1>invitar</h1>")},
		"404.html":                  {Data: []byte("nf")},
		"css/components.css":        {Data: []byte(".card-head{}")},
		"js/seasons.js":             {Data: []byte("1")},
		"fonts/Gluten.woff2":        {Data: []byte("f")},
		"icons/sprite.svg":          {Data: []byte("<svg/>")},
		"wallpapers/otono.webp":     {Data: []byte("w")},
		"img/logo.png":              {Data: []byte("i")},
		"sw.js":                     {Data: []byte("const VERSION = '__REVISION__';")},
		"_astro/invitar.abc123.css": {Data: []byte("a")},
	}
}

// A deploy must reach people without clearing data: HTML and the assets that
// keep their name between builds are revalidated on every use (a CDN such as
// Cloudflare would otherwise keep serving the old CSS for hours), while hashed
// bundles never change and stay immutable.
func TestPagesAndUnhashedAssetsAreRevalidated(t *testing.T) {
	h := app.NewHandler(deployFS(), okPing, nil)
	for _, p := range []string{"/entrar", "/familia/invitar", "/css/components.css", "/js/seasons.js", "/nada"} {
		res, _ := get(t, h, p)
		if cc := res.Header.Get("Cache-Control"); cc != "no-cache" {
			t.Errorf("%s Cache-Control = %q, want no-cache", p, cc)
		}
	}
	if res, _ := get(t, h, "/_astro/invitar.abc123.css"); !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Error("hashed bundle lost its immutable cache")
	}
}

// Pages link their stylesheets and scripts as /css/x.css?v=<content hash>: that address never changes
// its content, and Cloudflare replaces no-cache with four hours, which paired new pages with old styles.
func TestVersionedAssetsAreImmutable(t *testing.T) {
	h := app.NewHandler(deployFS(), okPing, nil)
	for p, want := range map[string]string{
		"/css/components.css?v=0a1b2c3d4e": "public, max-age=31536000, immutable",
		"/js/seasons.js?v=0a1b2c3d4e":      "public, max-age=31536000, immutable",
		"/icons/sprite.svg?v=0a1b2c3d4e":   "public, max-age=31536000, immutable",
		"/entrar?v=0a1b2c3d4e":             "no-cache",
		"/sw.js?v=0a1b2c3d4e":              "no-cache",
		"/css/components.css?v=":           "no-cache",
	} {
		res, _ := get(t, h, p)
		if cc := res.Header.Get("Cache-Control"); cc != want {
			t.Errorf("%s Cache-Control = %q, want %q", p, cc, want)
		}
	}
}

func TestUnhashedAssetsRevalidateWithAnETag(t *testing.T) {
	h := app.NewHandler(deployFS(), okPing, nil)
	res, _ := get(t, h, "/css/components.css")
	tag := res.Header.Get("ETag")
	if tag == "" {
		t.Fatal("no ETag: every revalidation would download the file again")
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/css/components.css", nil)
	req.Header.Set("If-None-Match", tag)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Errorf("If-None-Match answered %d, want 304", rec.Code)
	}
}

// The worker caches under a name taken from the build revision, so every
// deploy installs a fresh worker and drops the old caches.
func TestServiceWorkerCacheIsKeyedByRevision(t *testing.T) {
	h := app.NewHandler(deployFS(), okPing, nil)
	_, body := get(t, h, "/sw.js")
	if strings.Contains(body, "__REVISION__") || !strings.Contains(body, "'"+app.Revision()+"'") {
		t.Errorf("sw.js = %q, want the build revision %q in place of the placeholder", body, app.Revision())
	}
}

func TestRequestLogDoesNotLeakInviteCodes(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	h := app.NewHandler(site(), okPing, log, func(mux *http.ServeMux) {
		mux.HandleFunc("GET /i/{code}", func(http.ResponseWriter, *http.Request) {})
		mux.HandleFunc("GET /api/invitaciones/{code}", func(http.ResponseWriter, *http.Request) {})
		mux.HandleFunc("POST /api/invitaciones/{code}/unirse", func(http.ResponseWriter, *http.Request) {})
	})
	for _, c := range []struct{ method, path string }{
		{"GET", "/i/SECRETCODE1"}, {"GET", "/api/invitaciones/SECRETCODE2"}, {"POST", "/api/invitaciones/SECRETCODE3/unirse"},
	} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(c.method, c.path, nil))
	}
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/lista", nil))
	out := buf.String()
	if strings.Contains(out, "SECRETCODE") {
		t.Errorf("log leaks an invite code:\n%s", out)
	}
	if !strings.Contains(out, "/i/") || !strings.Contains(out, "/lista") {
		t.Errorf("log lost the paths:\n%s", out)
	}
}

// Fonts, wallpapers, images and icons are large and rarely change: they are
// served from cache for a week and revalidated in the background.
func TestMediaIsCachedForAWeek(t *testing.T) {
	h := app.NewHandler(deployFS(), okPing, nil)
	for _, p := range []string{"/fonts/Gluten.woff2", "/wallpapers/otono.webp", "/img/logo.png", "/icons/sprite.svg"} {
		res, _ := get(t, h, p)
		if cc := res.Header.Get("Cache-Control"); cc != "public, max-age=604800, stale-while-revalidate=86400" {
			t.Errorf("%s Cache-Control = %q", p, cc)
		}
		if res.Header.Get("ETag") == "" {
			t.Errorf("%s has no ETag", p)
		}
	}
}

// countingFS counts the Read calls made on the files it opens.
type countingFS struct {
	fstest.MapFS
	reads *int
}

type countingFile struct {
	fs.File
	reads *int
}

func (c countingFile) Read(p []byte) (int, error) { *c.reads++; return c.File.Read(p) }
func (c countingFile) Seek(off int64, whence int) (int64, error) {
	return c.File.(io.Seeker).Seek(off, whence)
}

func (c countingFS) Open(name string) (fs.File, error) {
	f, err := c.MapFS.Open(name)
	if err != nil {
		return nil, err
	}
	return countingFile{f, c.reads}, nil
}

func TestETagIsComputedOncePerFile(t *testing.T) {
	var reads int
	h := app.NewHandler(countingFS{deployFS(), &reads}, okPing, nil)
	res, _ := get(t, h, "/css/components.css")
	tag := res.Header.Get("ETag")
	reads = 0
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/css/components.css", nil)
	req.Header.Set("If-None-Match", tag)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified || reads != 0 {
		t.Errorf("revalidation: status %d after %d reads, want 304 without re-hashing", rec.Code, reads)
	}
}

func comingSoonFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":              {Data: []byte("<h1>home</h1>")},
		"404.html":                {Data: []byte("<h1>no encontrado</h1>")},
		"proximamente/index.html": {Data: []byte("<h1>Próximamente</h1>")},
		"_astro/app.abc123.js":    {Data: []byte("console.log(1)")},
		"favicon.svg":             {Data: []byte("<svg/>")},
		"img/horizontal.svg":      {Data: []byte("<svg/>")},
		"sw.js":                   {Data: []byte("self.x = '__REVISION__'")},
		"site.webmanifest":        {Data: []byte("{}")},
		"entrar/index.html":       {Data: []byte("<h1>entrar</h1>")},
		"inicio.html":             {Data: []byte("<h1>inicio</h1>")},
	}
}

func TestComingSoonServesTheNoticeEverywhereAndNoAPI(t *testing.T) {
	mounted := false
	h := app.NewComingSoonHandler(nil, comingSoonFS(), okPing, nil)
	_ = mounted
	for _, p := range []string{"/", "/entrar", "/inicio", "/i/xyz", "/nope", "/proximamente", "/entrar/correo", "/index.html", "/404.html"} {
		res, body := get(t, h, p)
		if res.StatusCode != 200 || !strings.Contains(body, "Próximamente") {
			t.Errorf("GET %s = %d %q, want 200 with the notice", p, res.StatusCode, body)
		}
		if got := res.Header.Get("Cache-Control"); got != "no-store" {
			t.Errorf("GET %s Cache-Control = %q, want no-store", p, got)
		}
		if got := res.Header.Get("X-Robots-Tag"); got != "noindex" {
			t.Errorf("GET %s X-Robots-Tag = %q, want noindex", p, got)
		}
	}
}

func TestComingSoonKeepsHealthAndAssets(t *testing.T) {
	h := app.NewComingSoonHandler(nil, comingSoonFS(), okPing, nil)
	if res, body := get(t, h, "/health"); res.StatusCode != 200 || body != "ok" {
		t.Errorf("/health = %d %q", res.StatusCode, body)
	}
	for _, p := range []string{"/_astro/app.abc123.js", "/favicon.svg", "/img/horizontal.svg"} {
		if res, body := get(t, h, p); res.StatusCode != 200 || strings.Contains(body, "Próximamente") {
			t.Errorf("GET %s = %d %q, want the asset", p, res.StatusCode, body)
		}
	}
}

func TestComingSoonDoesNotServeServiceWorkerOrManifest(t *testing.T) {
	h := app.NewComingSoonHandler(nil, comingSoonFS(), okPing, nil)
	for _, p := range []string{"/sw.js", "/site.webmanifest"} {
		if res, _ := get(t, h, p); res.StatusCode != 404 {
			t.Errorf("GET %s = %d, want 404", p, res.StatusCode)
		}
	}
}

func TestComingSoonHasNoAPI(t *testing.T) {
	h := app.NewComingSoonHandler(nil, comingSoonFS(), okPing, nil)
	for _, p := range []string{"/api", "/api/auth/config", "/api/me", "/api/auth/google/callback", "/api/invitaciones/xyz"} {
		if res, _ := get(t, h, p); res.StatusCode != 404 {
			t.Errorf("GET %s = %d, want 404", p, res.StatusCode)
		}
	}
}

func TestComingSoonRejectsWrites(t *testing.T) {
	h := app.NewComingSoonHandler(nil, comingSoonFS(), okPing, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/auth/email", strings.NewReader("{}")))
	if rec.Code != 405 && rec.Code != 404 {
		t.Errorf("POST /api/auth/email = %d, want 404 or 405", rec.Code)
	}
}

func TestRevalidatedNotFoundPageIsNotAnEmpty404(t *testing.T) {
	h := app.NewHandler(site(), okPing, nil)
	res, _ := get(t, h, "/nope")
	tag := res.Header.Get("ETag")
	if tag == "" {
		t.Fatal("the 404 page has no ETag")
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/nope", nil)
	req.Header.Set("If-None-Match", tag)
	h.ServeHTTP(rec, req)
	if rec.Code == http.StatusNotFound && rec.Body.Len() == 0 {
		t.Errorf("revalidating the 404 page answered an empty 404")
	}
}
