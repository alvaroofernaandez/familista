package app

import (
	"context"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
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
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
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
		log.Info("request", "method", r.Method, "path", r.URL.Path, "status", rec.status, "ms", time.Since(start).Milliseconds())
	})
}

// siteHandler serves files from site with clean URLs: /lista resolves to
// lista.html, /docs to docs/index.html; misses render 404.html when present.
func siteHandler(site fs.FS) http.Handler {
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

func notFound(w http.ResponseWriter, r *http.Request, site fs.FS) {
	if !serveFile(w, r, site, "404.html", http.StatusNotFound) {
		http.NotFound(w, r)
	}
}

func serveFile(w http.ResponseWriter, r *http.Request, site fs.FS, name string, status int) bool {
	f, err := site.Open(name)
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
	switch {
	case strings.HasPrefix(name, "_astro/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	case name == "sw.js" || name == "site.webmanifest":
		// The browser must always revalidate the worker and the manifest, or a fix would never reach installed apps.
		w.Header().Set("Cache-Control", "no-cache")
	}
	if status != http.StatusOK {
		// ServeContent cannot set a custom status: buffer through a wrapper.
		w = &statusOverride{ResponseWriter: w, status: status}
	}
	http.ServeContent(w, r, name, info.ModTime(), rs)
	return true
}

// statusOverride rewrites the 200 that ServeContent emits (used for 404.html).
type statusOverride struct {
	http.ResponseWriter
	status int
}

func (s *statusOverride) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (s *statusOverride) WriteHeader(int) { s.ResponseWriter.WriteHeader(s.status) }
