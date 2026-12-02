// Package sugerencias is the suggestions feature: a signed-in person tells
// the Familista team an idea. It is stored, emailed to the team and
// acknowledged to the author.
package sugerencias

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/email"
	"github.com/alvaroofernaandez/familista/internal/mail"
)

// Limits. Exported so tests read the same numbers.
const (
	MinLength = 10   // runes, after trimming
	MaxLength = 2000 // runes
	PerHour   = 5    // suggestions per cuenta per hour
)

const window = time.Hour

// Author is the signed-in person sending the suggestion.
type Author struct {
	ID          int64
	Email, Name string
}

// Authenticator resolves the author of a request (the session of cuentas).
// It lives in the composition root so that this package needs no sibling.
type Authenticator func(w http.ResponseWriter, r *http.Request) (Author, bool)

// Config configures the service.
type Config struct {
	Inbox string           // where the team reads suggestions
	Now   func() time.Time // default time.Now
}

// Service holds the suggestions feature.
type Service struct {
	cfg  Config
	db   *db.DB
	mail mail.Sender
	auth Authenticator
	log  *slog.Logger
}

// New builds the service. log may be nil.
func New(d *db.DB, sender mail.Sender, cfg Config, auth Authenticator, log *slog.Logger) *Service {
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Service{cfg: cfg, db: d, mail: sender, auth: auth, log: log}
}

// Routes registers the suggestions API on mux.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/sugerencias", s.handleCreate)
	mux.HandleFunc("GET /api/sugerencias", s.handleList)
}

type sugerenciaView struct {
	ID     int64  `json:"id"`
	Texto  string `json:"texto"`
	Estado string `json:"estado"`
	Creada string `json:"creada"`
}

// handleList returns the signed-in cuenta's own suggestions, newest first.
func (s *Service) handleList(w http.ResponseWriter, r *http.Request) {
	a, ok := s.auth(w, r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	rows, err := s.db.QueryContext(r.Context(),
		`SELECT id, message, estado, created_at FROM sugerencias WHERE cuenta_id = ? ORDER BY created_at DESC, id DESC`, a.ID)
	if err != nil {
		s.log.Error("list suggestions", "err", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	defer rows.Close()
	out := []sugerenciaView{}
	for rows.Next() {
		var v sugerenciaView
		var created int64
		if err := rows.Scan(&v.ID, &v.Texto, &v.Estado, &created); err != nil {
			s.log.Error("scan suggestion", "err", err)
			writeError(w, http.StatusInternalServerError, "internal")
			return
		}
		v.Creada = time.Unix(created, 0).UTC().Format(time.RFC3339)
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		s.log.Error("list suggestions", "err", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Service) handleCreate(w http.ResponseWriter, r *http.Request) {
	a, ok := s.auth(w, r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	var in struct{ Message string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4*MaxLength+1024)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request")
		return
	}
	msg := strings.TrimSpace(in.Message)
	if n := utf8.RuneCountInString(msg); n < MinLength || n > MaxLength {
		writeError(w, http.StatusBadRequest, "invalid_suggestion")
		return
	}
	stored, err := s.store(r.Context(), a.ID, msg)
	if err != nil {
		s.log.Error("store suggestion", "err", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	if !stored {
		w.Header().Set("Retry-After", strconv.Itoa(int(window/time.Second)))
		writeError(w, http.StatusTooManyRequests, "rate_limited")
		return
	}
	s.notify(r.Context(), a, msg)
	writeJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

// store inserts the suggestion unless the cuenta already sent PerHour in the
// last hour; one statement, so concurrent requests cannot slip past the limit.
func (s *Service) store(ctx context.Context, cuentaID int64, msg string) (bool, error) {
	now := s.cfg.Now()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO sugerencias (cuenta_id, message, created_at)
		 SELECT ?1, ?2, ?3 WHERE (SELECT COUNT(*) FROM sugerencias WHERE cuenta_id = ?1 AND created_at > ?4) < ?5`,
		cuentaID, msg, now.Unix(), now.Add(-window).Unix(), PerHour)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// notify emails the team and the author. It is best effort: the suggestion is
// already stored, so a mail failure is logged, not shown.
func (s *Service) notify(ctx context.Context, a Author, msg string) {
	team := mail.Message{
		To:      s.cfg.Inbox,
		Subject: "Nueva sugerencia en Familista",
		Text:    "De: " + oneLine(a.Name+" <"+a.Email+">") + "\n\n" + msg + "\n",
	}
	if err := s.mail.Send(ctx, team); err != nil {
		s.log.Error("send suggestion to the team", "err", err)
	}
	name := a.Name
	if name == "" {
		name, _, _ = strings.Cut(a.Email, "@")
	}
	rendered, err := email.Render(email.KindSuggestionReceived, email.SuggestionReceived{Name: name, SuggestionTitle: title(msg)})
	if err == nil {
		err = s.mail.Send(ctx, mail.Message{To: a.Email, Subject: rendered.Subject, Text: rendered.Text, HTML: rendered.HTML})
	}
	if err != nil {
		s.log.Error("send suggestion receipt", "err", err)
	}
}

// title is the first line of msg, cut to a length that reads well in an email.
func title(msg string) string {
	line, _, _ := strings.Cut(msg, "\n")
	line = strings.TrimSpace(line)
	if r := []rune(line); len(r) > 80 {
		return strings.TrimSpace(string(r[:80])) + "…"
	}
	return line
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
