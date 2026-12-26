package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"
)

// csp suits an Astro static site served from the same origin. Astro inlines
// small styles, hence style-src 'unsafe-inline'; scripts are same-origin only.
const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; " +
	"base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

// turnstileOrigin hosts the Cloudflare Turnstile script and its iframe.
const turnstileOrigin = "https://challenges.cloudflare.com"

// signInCSP loosens csp for the sign-in page only, as far as Turnstile needs.
var signInCSP = strings.Replace(csp, "script-src 'self';", "script-src 'self' "+turnstileOrigin+"; frame-src "+turnstileOrigin+";", 1)

// signInPages are the cleaned paths that render the sign-in page.
var signInPages = map[string]bool{"entrar": true, "entrar.html": true, "entrar/index.html": true}

// NewHandler wires /health, the routes added by mounts (the API) and the
// static site behind the middleware chain. ping checks the database; log may
// be nil. Unsafe cross-origin browser requests are rejected (CSRF).
func NewHandler(site fs.FS, ping func(context.Context) error, log *slog.Logger, mounts ...func(*http.ServeMux)) http.Handler {
	return NewHandlerWrapped(nil, site, ping, log, mounts...)
}

// NewHandlerWrapped is NewHandler with wrap around the route mux itself (inside
// the security and logging middleware), so it can read the matched pattern
// after the mux ran. A nil wrap is the identity.
func NewHandlerWrapped(wrap func(http.Handler) http.Handler, site fs.FS, ping func(context.Context) error, log *slog.Logger, mounts ...func(*http.ServeMux)) http.Handler {
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	mux := http.NewServeMux()
	mux.Handle("GET /health", healthHandler(ping, log))
	for _, mount := range mounts {
		mount(mux)
	}
	// No landing for now: the root goes straight to sign-in, before any page paints.
	mux.Handle("GET /{$}", http.RedirectHandler("/entrar", http.StatusFound))
	mux.Handle("GET /", siteHandler(site))
	var root http.Handler = mux
	if wrap != nil {
		root = wrap(mux)
	}
	return logRequests(log, securityHeaders(http.NewCrossOriginProtection().Handler(root)))
}

func healthHandler(ping func(context.Context) error, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			log.Error("health: database ping failed", "err", err)
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, "ok")
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		policy := csp
		if signInPages[strings.Trim(path.Clean("/"+r.URL.Path), "/")] {
			policy = signInCSP
		}
		h.Set("Content-Security-Policy", policy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

// Unwrap lets http.ResponseController reach the server's writer (flush, deadlines).
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func logRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Info("request", "method", r.Method, "path", redactPath(r.URL.Path), "status", rec.status, "ms", time.Since(start).Milliseconds())
	})
}

// redactPath hides the invite code, a bearer secret, from /i/{code} and
// /api/invitaciones/{code}[/...] before the path reaches the log.
func redactPath(p string) string {
	for _, prefix := range []string{"/i/", "/api/invitaciones/"} {
		if rest, ok := strings.CutPrefix(p, prefix); ok {
			_, tail, _ := strings.Cut(rest, "/")
			if tail != "" {
				tail = "/" + tail
			}
			return prefix + "{code}" + tail
		}
	}
	return p
}

// siteHandler serves files from site with clean URLs: /lista resolves to
// lista.html, /docs to docs/index.html; misses render 404.html when present.
func siteHandler(fsys fs.FS) http.Handler {
	site := &staticSite{fs: fsys}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := strings.Trim(path.Clean("/"+r.URL.Path), "/")
		if hasDotSegment(clean) {
			notFound(w, r, site)
			return
		}
		for _, name := range candidates(clean) {
			if serveFile(w, r, site, name, http.StatusOK) {
				return
			}
		}
		notFound(w, r, site)
	})
}

func candidates(clean string) []string {
	if clean == "" {
		return []string{"index.html"}
	}
	return []string{clean, clean + ".html", clean + "/index.html"}
}

func hasDotSegment(p string) bool {
	for _, seg := range strings.Split(p, "/") {
		if strings.HasPrefix(seg, ".") && seg != "" {
			return true
		}
	}
	return false
}

// staticSite is the embedded site plus the ETags computed so far: the files
// never change while the process runs, so each is hashed once.
type staticSite struct {
	fs    fs.FS
	etags sync.Map // file name -> ETag
}

// mediaDirs hold large files that rarely change under one name.
var mediaDirs = []string{"fonts/", "wallpapers/", "img/", "icons/"}

func isMedia(name string) bool {
	for _, d := range mediaDirs {
		if strings.HasPrefix(name, d) {
			return true
		}
	}
	return false
}

// etag returns the cached ETag of name, hashing rs the first time.
func (s *staticSite) etag(name string, rs io.ReadSeeker) (string, bool) {
	if v, ok := s.etags.Load(name); ok {
		return v.(string), true
	}
	sum := sha256.New()
	if _, err := io.Copy(sum, rs); err != nil {
		return "", false
	}
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return "", false
	}
	tag := `"` + hex.EncodeToString(sum.Sum(nil))[:32] + `"`
	s.etags.Store(name, tag)
	return tag, true
}

func notFound(w http.ResponseWriter, r *http.Request, site *staticSite) {
	if !serveFile(w, r, site, "404.html", http.StatusNotFound) {
		http.NotFound(w, r)
	}
}

func serveFile(w http.ResponseWriter, r *http.Request, site *staticSite, name string, status int) bool {
	f, err := site.fs.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		return false
	}
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		return false
	}
	var body io.ReadSeeker = rs
	h := w.Header()
	switch {
	case strings.HasPrefix(name, "_astro/"):
		// Hashed bundles never change under one name.
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	case name == "sw.js":
		// The worker names its cache after the build revision, so each deploy installs a fresh worker
		// and drops the old caches. The browser must always revalidate it.
		src, err := io.ReadAll(rs)
		if err != nil {
			return false
		}
		out := strings.ReplaceAll(string(src), "__REVISION__", cacheSafe(Revision()))
		body = strings.NewReader(out)
		h.Set("Cache-Control", "no-cache")
	case (strings.HasPrefix(name, "css/") || strings.HasPrefix(name, "js/") || strings.HasPrefix(name, "icons/")) && r.URL.Query().Get("v") != "":
		// Linked with a hash of the content (web/src/lib/assets.ts): a new build has a new address.
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	default:
		// HTML and every asset that keeps its name between builds (css, js, manifest): revalidated on
		// each use. Without this a CDN or the browser keeps the old file for hours and a deploy never
		// reaches people. The ETag makes the revalidation a cheap 304.
		h.Set("Cache-Control", "no-cache")
		if isMedia(name) {
			// Fonts, wallpapers, images and icons: heavy and rarely replaced, so the browser reuses
			// them for a week and refreshes in the background.
			h.Set("Cache-Control", "public, max-age=604800, stale-while-revalidate=86400")
		}
		tag, ok := site.etag(name, rs)
		if !ok {
			return false
		}
		h.Set("ETag", tag)
	}
	if status != http.StatusOK {
		// ServeContent cannot set a custom status: buffer through a wrapper.
		w = &statusOverride{ResponseWriter: w, status: status}
	}
	http.ServeContent(w, r, name, info.ModTime(), body)
	return true
}

// statusOverride rewrites only the 200 that ServeContent emits (used for 404.html);
// a 304, 206 or 416 passes through.
type statusOverride struct {
	http.ResponseWriter
	status int
}

func (s *statusOverride) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (s *statusOverride) WriteHeader(code int) {
	if code == http.StatusOK {
		code = s.status
	}
	s.ResponseWriter.WriteHeader(code)
}

// cacheSafe keeps a revision usable inside a JavaScript string and a cache name.
func cacheSafe(rev string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, rev)
}

// NewComingSoonHandler is the handler of PROXIMAMENTE mode: /health, the static
// assets the notice needs and the notice itself for every other GET. No API is
// mounted, and neither the service worker nor the manifest is served.
func NewComingSoonHandler(wrap func(http.Handler) http.Handler, site fs.FS, ping func(context.Context) error, log *slog.Logger) http.Handler {
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	mux := http.NewServeMux()
	mux.Handle("GET /health", healthHandler(ping, log))
	mux.Handle("GET /", comingSoonSite(site))
	var root http.Handler = mux
	if wrap != nil {
		root = wrap(mux)
	}
	return logRequests(log, securityHeaders(http.NewCrossOriginProtection().Handler(root)))
}

func comingSoonSite(fsys fs.FS) http.Handler {
	site := &staticSite{fs: fsys}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := strings.Trim(path.Clean("/"+r.URL.Path), "/")
		if clean == "sw.js" || clean == "site.webmanifest" || clean == "api" || strings.HasPrefix(clean, "api/") { // the worker would install the app
			http.NotFound(w, r)
			return
		}
		// Hashed bundles, fonts and icons only: pages are not assets here.
		if ext := path.Ext(clean); ext != "" && ext != ".html" && !hasDotSegment(clean) {
			if serveFile(w, r, site, clean, http.StatusOK) {
				return
			}
		}
		w = noStoreNoIndex{w}
		for _, name := range []string{"proximamente.html", "proximamente/index.html"} {
			if serveFile(w, r, site, name, http.StatusOK) {
				return
			}
		}
		http.NotFound(w, r)
	})
}

// noStoreNoIndex stamps the notice just before its headers go out, after serveFile set its own.
type noStoreNoIndex struct{ http.ResponseWriter }

func (n noStoreNoIndex) Unwrap() http.ResponseWriter { return n.ResponseWriter }

func (n noStoreNoIndex) WriteHeader(code int) {
	n.Header().Set("Cache-Control", "no-store")
	n.Header().Set("X-Robots-Tag", "noindex")
	n.ResponseWriter.WriteHeader(code)
}
