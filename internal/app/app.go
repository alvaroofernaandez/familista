// Package app wires configuration, database, HTTP server and shutdown.
package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"
	_ "time/tzdata" // the distroless image has no zoneinfo

	"github.com/alvaroofernaandez/familista/internal/amigo"
	"github.com/alvaroofernaandez/familista/internal/cuentas"
	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/email"
	"github.com/alvaroofernaandez/familista/internal/familias"
	"github.com/alvaroofernaandez/familista/internal/fotos"
	"github.com/alvaroofernaandez/familista/internal/listas"
	"github.com/alvaroofernaandez/familista/internal/mail"
	"github.com/alvaroofernaandez/familista/internal/metricas"
	"github.com/alvaroofernaandez/familista/internal/ocasiones"
	"github.com/alvaroofernaandez/familista/internal/reservas"
	"github.com/alvaroofernaandez/familista/internal/sugerencias"
	"github.com/alvaroofernaandez/familista/web"
)

// Run executes the program: `healthcheck` probes a running server,
// `sugerencias` triages the suggestions (see sugerencias.Triaje), anything else
// starts the server and blocks until ctx is cancelled.
func Run(ctx context.Context, args []string, getenv func(string) string, stdout io.Writer) error {
	cfg := LoadConfig(getenv)
	if len(args) > 0 && args[0] == "healthcheck" {
		return Healthcheck(ctx, healthURL(cfg.Addr))
	}
	if len(args) > 0 && args[0] == "sugerencias" {
		database, err := db.Open(cfg.DatabasePath) // no migrations: the running server owns them
		if err != nil {
			return fmt.Errorf("open database: %w", err)
		}
		defer database.Close()
		return sugerencias.Triaje(ctx, database, time.Now(), args[1:], stdout)
	}
	return serve(ctx, cfg, stdout)
}

// suggestionsInbox is where the team reads the suggestions people send.
const suggestionsInbox = "hola@alvarofernandez.dev"

// startReminders runs the occasions scheduler: one tick at boot, then one per
// interval (ticks are idempotent, see ocasiones.Tick). The returned function
// stops it and waits, so it can run before the database closes.
func startReminders(ctx context.Context, svc *ocasiones.Service, every time.Duration) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	ticks := make(chan time.Time, 1)
	ticks <- time.Now()
	done := make(chan struct{})
	go func() {
		defer close(done)
		svc.Run(ctx, ticks)
	}()
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-t.C:
				select {
				case ticks <- now:
				default: // a tick is already pending
				}
			}
		}
	}()
	return func() { cancel(); <-done }
}

// reminderHour is the local hour from which reminders go out.
const reminderHour = 9

// reminderLocation is the calendar the occasions live in.
func reminderLocation() *time.Location {
	if loc, err := time.LoadLocation("Europe/Madrid"); err == nil {
		return loc
	}
	return time.UTC
}

func newLogger(cfg Config, w io.Writer) *slog.Logger {
	if cfg.Dev {
		return slog.New(slog.NewTextHandler(w, nil))
	}
	return slog.New(slog.NewJSONHandler(w, nil))
}

func serve(ctx context.Context, cfg Config, stdout io.Writer) error {
	log := newLogger(cfg, stdout)
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("config: %w", err)
	}

	database, err := openDatabase(ctx, cfg)
	if err != nil {
		return err
	}
	defer database.Close()

	sender := newSender(cfg, stdout)
	accounts := cuentas.New(database, sender, cuentas.Config{
		PublicURL:        cfg.PublicURL,
		SecureCookies:    cfg.SecureCookies(),
		TurnstileSiteKey: cfg.TurnstileSiteKey,
		TurnstileSecret:  cfg.TurnstileSecretKey,
		Google:           cuentas.GoogleConfig{ClientID: cfg.GoogleClientID, ClientSecret: cfg.GoogleClientSecret},
		BeforeDelete:     familias.ForgetAccount,
		Pruebas:          cfg.Pruebas,
	}, log)
	suggestions := sugerencias.New(database, sender, sugerencias.Config{Inbox: suggestionsInbox}, func(w http.ResponseWriter, r *http.Request) (sugerencias.Author, bool) {
		c, ok := accounts.Authenticate(w, r)
		return sugerencias.Author{ID: c.ID, Email: c.Email, Name: c.Name}, ok
	}, log)

	occasions := ocasiones.New(database, func(w http.ResponseWriter, r *http.Request) (ocasiones.Viewer, bool) {
		c, ok := accounts.Authenticate(w, r)
		return ocasiones.Viewer{CuentaID: c.ID}, ok
	}, sender, ocasiones.Config{PublicURL: cfg.PublicURL, Location: reminderLocation(), SendHour: reminderHour, Log: log})

	families := familias.New(database, func(w http.ResponseWriter, r *http.Request) (familias.Viewer, bool) {
		c, ok := accounts.Authenticate(w, r)
		return familias.Viewer{CuentaID: c.ID, Name: c.Name, Email: c.Email}, ok
	}, familias.Config{PublicURL: cfg.PublicURL, Site: web.Dist(), Log: log, Mail: sender, Proxima: occasions.Proxima, NewPrueba: newPrueba(cfg)})

	photos := fotos.New(database, func(w http.ResponseWriter, r *http.Request) (fotos.Viewer, bool) {
		c, ok := accounts.Authenticate(w, r)
		return fotos.Viewer{CuentaID: c.ID}, ok
	}, fotos.Config{Log: log})

	reservations := reservas.New(database, func(w http.ResponseWriter, r *http.Request) (reservas.Viewer, bool) {
		c, ok := accounts.Authenticate(w, r)
		return reservas.Viewer{CuentaID: c.ID}, ok
	}, sender, reservas.Config{PublicURL: cfg.PublicURL, Log: log})
	defer reservations.Wait()

	cartas := listas.New(database, func(w http.ResponseWriter, r *http.Request) (listas.Viewer, bool) {
		c, ok := accounts.Authenticate(w, r)
		return listas.Viewer{CuentaID: c.ID}, ok
	}, listas.Config{Log: log, WillDelete: reservations.WillDeleteDeseo})

	if !cfg.Proximamente { // the notice mode has no users to remind
		defer startReminders(ctx, occasions, time.Hour)()
	}

	friends := amigo.New(database, func(w http.ResponseWriter, r *http.Request) (amigo.Viewer, bool) {
		c, ok := accounts.Authenticate(w, r)
		return amigo.Viewer{CuentaID: c.ID}, ok
	}, amigo.Config{Log: log})

	recorder, err := metricas.New(database, metricas.Config{Account: accounts.Peek, Log: log})
	if err != nil {
		return fmt.Errorf("metrics: %w", err)
	}
	defer recorder.Close() // after the server stopped taking requests, before the database closes

	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", cfg.Addr, err)
	}
	handler := NewHandlerWrapped(recorder.Middleware, web.Dist(), database.PingContext, log, accounts.Routes, suggestions.Routes, families.Routes, photos.Routes, occasions.Routes, friends.Routes, cartas.Routes, reservations.Routes)
	if cfg.Proximamente { // nothing of the API is mounted, so nobody can sign in or join
		handler = NewComingSoonHandler(recorder.Middleware, web.Dist(), database.PingContext, log)
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	var adminSrv *http.Server
	var adminErrc chan error
	if cfg.AdminAddr != "" {
		adminLn, err := net.Listen("tcp", cfg.AdminAddr)
		if err != nil {
			ln.Close()
			return fmt.Errorf("listen admin %s: %w", cfg.AdminAddr, err)
		}
		adminSrv = &http.Server{
			Handler:           recorder.AdminHandler(cfg.MetricsToken, metricas.AdminInfo{Revision: Revision(), DatabasePath: cfg.DatabasePath}),
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		}
		adminErrc = make(chan error, 1)
		go func() { adminErrc <- adminSrv.Serve(adminLn) }()
		log.Info("admin listening", "addr", adminLn.Addr().String())
	}

	srv.RegisterOnShutdown(friends.CloseStreams) // live streams never go idle on their own

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	log.Info("listening", "addr", ln.Addr().String(), "dev", cfg.Dev)

	select {
	case err := <-errc:
		if adminSrv != nil {
			adminSrv.Close()
		}
		return err
	case err := <-adminErrc: // nil channel without an admin listener: never ready
		srv.Close()
		return fmt.Errorf("admin server: %w", err)
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var shutdownErr error
	if adminSrv != nil { // the public server must be shut down even if this fails
		if err := adminSrv.Shutdown(shutdownCtx); err != nil {
			shutdownErr = fmt.Errorf("admin shutdown: %w", err)
		}
	}
	if err := srv.Shutdown(shutdownCtx); err != nil {
		shutdownErr = errors.Join(shutdownErr, fmt.Errorf("shutdown: %w", err))
	}
	if shutdownErr != nil {
		return shutdownErr
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// newSender sends through Resend when a key is set; otherwise (development
// only, see Config.Validate) it prints every email, links and codes included.
func newSender(cfg Config, stdout io.Writer) mail.Sender {
	if cfg.ResendAPIKey != "" {
		r := mail.NewResend(cfg.ResendAPIKey, cfg.MailFrom)
		r.Inline = []mail.Inline{{CID: email.LogoCID, ContentType: "image/png", Data: email.LogoPNG()}}
		return r
	}
	return mail.NewLog(stdout)
}

func openDatabase(ctx context.Context, cfg Config) (*db.DB, error) {
	if err := ensureDir(cfg.DatabasePath); err != nil {
		return nil, err
	}
	database, err := db.Open(cfg.DatabasePath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.Migrate(ctx, database, db.Migrations()); err != nil {
		database.Close()
		return nil, err
	}
	return database, nil
}

// Healthcheck GETs url and fails unless it answers 200. Used by the container
// HEALTHCHECK, since the distroless image ships no curl.
func Healthcheck(ctx context.Context, url string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck: status %d", res.StatusCode)
	}
	return nil
}

func healthURL(addr string) string {
	_, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		port = "8080"
	}
	return "http://127.0.0.1:" + port + "/health"
}

// newPrueba is the test cuenta factory of the families feature: only on preprod.
func newPrueba(cfg Config) func(context.Context, *sql.Tx, time.Time) (int64, string, string, error) {
	if !cfg.Pruebas {
		return nil
	}
	return cuentas.CreatePrueba
}
