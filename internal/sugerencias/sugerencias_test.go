package sugerencias_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/mail"
	"github.com/alvaroofernaandez/familista/internal/sugerencias"
)

type fakeMail struct {
	mu   sync.Mutex
	sent []mail.Message
}

func (f *fakeMail) Send(_ context.Context, m mail.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, m)
	return nil
}

func (f *fakeMail) to(addr string) []mail.Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []mail.Message
	for _, m := range f.sent {
		if m.To == addr {
			out = append(out, m)
		}
	}
	return out
}

const inbox = "hola@familista.test"

type env struct {
	h    http.Handler
	mail *fakeMail
	db   *db.DB
	now  time.Time
}

// newEnv seeds cuentas 1 (Lucía) and 2 (Pablo); the request header X-Test-Cuenta picks who is signed in.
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
	for _, q := range []string{
		`INSERT INTO cuentas (id, email, name, created_at) VALUES (1, 'lucia@ejemplo.es', 'Lucía', 0)`,
		`INSERT INTO cuentas (id, email, name, created_at) VALUES (2, 'pablo@ejemplo.es', '', 0)`,
	} {
		if _, err := d.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	e := &env{mail: &fakeMail{}, db: d, now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	auth := func(w http.ResponseWriter, r *http.Request) (sugerencias.Author, bool) {
		switch r.Header.Get("X-Test-Cuenta") {
		case "1":
			return sugerencias.Author{ID: 1, Email: "lucia@ejemplo.es", Name: "Lucía"}, true
		case "2":
			return sugerencias.Author{ID: 2, Email: "pablo@ejemplo.es"}, true
		}
		return sugerencias.Author{}, false
	}
	svc := sugerencias.New(d, e.mail, sugerencias.Config{Inbox: inbox, Now: func() time.Time { return e.now }}, auth, nil)
	mux := http.NewServeMux()
	svc.Routes(mux)
	e.h = mux
	return e
}

func (e *env) post(t *testing.T, cuenta, message string) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"message": message})
	r := httptest.NewRequest("POST", "/api/sugerencias", strings.NewReader(string(b)))
	r.Header.Set("Content-Type", "application/json")
	if cuenta != "" {
		r.Header.Set("X-Test-Cuenta", cuenta)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, r)
	return rec
}

func (e *env) stored(t *testing.T) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM sugerencias`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSuggestionIsStoredAndEmailed(t *testing.T) {
	e := newEnv(t)
	rec := e.post(t, "1", "  Me encantaría poder añadir fotos a los deseos.  ")
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if e.stored(t) != 1 {
		t.Fatal("suggestion not stored")
	}
	team := e.mail.to(inbox)
	if len(team) != 1 {
		t.Fatalf("mails to the team: %d", len(team))
	}
	if !strings.Contains(team[0].Text, "Me encantaría poder añadir fotos") || !strings.Contains(team[0].Text, "lucia@ejemplo.es") {
		t.Errorf("team mail lacks message or author:\n%s", team[0].Text)
	}
	if strings.ContainsAny(team[0].Subject, "\r\n") {
		t.Errorf("subject has a line break: %q", team[0].Subject)
	}
	thanks := e.mail.to("lucia@ejemplo.es")
	if len(thanks) != 1 || !strings.Contains(thanks[0].Text, "Me encantaría poder añadir fotos") {
		t.Errorf("author confirmation: %+v", thanks)
	}
}

func TestSuggestionNeedsASession(t *testing.T) {
	e := newEnv(t)
	if rec := e.post(t, "", "Una idea muy buena para Familista."); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
	if e.stored(t) != 0 || len(e.mail.sent) != 0 {
		t.Fatal("anonymous suggestion was accepted")
	}
}

func TestSuggestionLengthIsValidated(t *testing.T) {
	e := newEnv(t)
	for name, msg := range map[string]string{
		"empty": "", "blank": "     ", "too short": "hola", "too long": strings.Repeat("a", sugerencias.MaxLength+1),
	} {
		rec := e.post(t, "1", msg)
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "invalid_suggestion") {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if rec := e.post(t, "1", strings.Repeat("a", sugerencias.MaxLength)); rec.Code != 201 {
		t.Errorf("max length refused: %d", rec.Code)
	}
}

func TestSuggestionsAreRateLimitedPerCuenta(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < sugerencias.PerHour; i++ {
		if rec := e.post(t, "1", "Idea número "+strings.Repeat("x", i+10)); rec.Code != 201 {
			t.Fatalf("suggestion %d: %d", i, rec.Code)
		}
	}
	rec := e.post(t, "1", "Una más de las mías, por favor.")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("over the limit: %d retry-after=%q", rec.Code, rec.Header().Get("Retry-After"))
	}
	if rec := e.post(t, "2", "Yo también tengo una idea."); rec.Code != 201 {
		t.Errorf("another cuenta was limited: %d", rec.Code)
	}
	e.now = e.now.Add(61 * time.Minute)
	if rec := e.post(t, "1", "Ya ha pasado la hora, vuelvo."); rec.Code != 201 {
		t.Errorf("after the window: %d", rec.Code)
	}
}

func TestDeletingTheCuentaDeletesItsSuggestions(t *testing.T) {
	e := newEnv(t)
	e.post(t, "1", "Una idea que no quiero que se quede.")
	if _, err := e.db.Exec(`DELETE FROM cuentas WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if e.stored(t) != 0 {
		t.Fatal("suggestion survived its author")
	}
}

func (e *env) list(t *testing.T, cuenta string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("GET", "/api/sugerencias", nil)
	if cuenta != "" {
		r.Header.Set("X-Test-Cuenta", cuenta)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, r)
	return rec
}

func TestOwnSuggestionsAreListedNewestFirst(t *testing.T) {
	e := newEnv(t)
	e.post(t, "1", "La primera idea de Lucía, vieja.")
	e.now = e.now.Add(time.Minute)
	e.post(t, "2", "Una idea de Pablo que Lucía no debe ver.")
	e.now = e.now.Add(time.Minute)
	e.post(t, "1", "La segunda idea de Lucía, nueva.")
	if _, err := e.db.Exec(`UPDATE sugerencias SET estado = 'hecha' WHERE message LIKE '%vieja%'`); err != nil {
		t.Fatal(err)
	}

	rec := e.list(t, "1")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var got []struct {
		ID     int64  `json:"id"`
		Texto  string `json:"texto"`
		Estado string `json:"estado"`
		Creada string `json:"creada"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d suggestions, want 2: %s", len(got), rec.Body)
	}
	if got[0].Texto != "La segunda idea de Lucía, nueva." || got[0].Estado != "recibida" || got[0].Creada != "2026-12-02T10:02:00Z" {
		t.Errorf("first = %+v", got[0])
	}
	if got[1].Texto != "La primera idea de Lucía, vieja." || got[1].Estado != "hecha" || got[1].ID == 0 {
		t.Errorf("second = %+v", got[1])
	}
	if strings.Contains(rec.Body.String(), "Pablo") {
		t.Errorf("another cuenta's suggestion leaked: %s", rec.Body)
	}
	if rec := e.list(t, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("signed out = %d, want 401", rec.Code)
	}
}

func TestNoSuggestionsListsAsEmptyArray(t *testing.T) {
	e := newEnv(t)
	if body := strings.TrimSpace(e.list(t, "1").Body.String()); body != "[]" {
		t.Errorf("body = %s, want []", body)
	}
}

func TestSuggestionEstadoIsConstrained(t *testing.T) {
	e := newEnv(t)
	e.post(t, "1", "Una idea con estado válido.")
	if _, err := e.db.Exec(`UPDATE sugerencias SET estado = 'nope'`); err == nil {
		t.Fatal("invalid estado accepted")
	}
}
