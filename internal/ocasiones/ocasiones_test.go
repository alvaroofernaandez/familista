package ocasiones_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/mail"
	"github.com/alvaroofernaandez/familista/internal/ocasiones"
)

type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

type outbox struct {
	mu   sync.Mutex
	sent []mail.Message
	fail map[string]bool // recipients whose send fails
}

func (o *outbox) Send(_ context.Context, m mail.Message) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.fail[m.To] {
		return errors.New("smtp down")
	}
	o.sent = append(o.sent, m)
	return nil
}

func (o *outbox) to(addr string) []mail.Message {
	o.mu.Lock()
	defer o.mu.Unlock()
	var out []mail.Message
	for _, m := range o.sent {
		if m.To == addr {
			out = append(out, m)
		}
	}
	return out
}

func (o *outbox) count() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.sent)
}

type env struct {
	h     http.Handler
	svc   *ocasiones.Service
	db    *db.DB
	clock *clock
	out   *outbox
}

const testCuenta = "X-Test-Cuenta"

func day(y int, m time.Month, d, hh int) time.Time { return time.Date(y, m, d, hh, 0, 0, 0, time.UTC) }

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
	e := &env{db: d, clock: &clock{now: day(2026, 12, 2, 10)}, out: &outbox{fail: map[string]bool{}}}
	auth := func(_ http.ResponseWriter, r *http.Request) (ocasiones.Viewer, bool) {
		id, err := strconv.ParseInt(r.Header.Get(testCuenta), 10, 64)
		return ocasiones.Viewer{CuentaID: id}, err == nil
	}
	e.svc = ocasiones.New(d, auth, e.out, ocasiones.Config{
		PublicURL: "https://familista.test", Now: e.clock.Now, Location: time.UTC, SendHour: 9,
	})
	mux := http.NewServeMux()
	e.svc.Routes(mux)
	e.h = mux
	return e
}

type person struct {
	cuenta, perfil int64
	email          string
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

// person inserts an account with its own perfil.
func (e *env) person(t *testing.T, name string) person {
	t.Helper()
	p := person{email: strings.ToLower(name) + "@example.test"}
	p.cuenta = e.exec(t, `INSERT INTO cuentas (email, name, created_at) VALUES (?, ?, 0)`, p.email, name)
	p.perfil = e.exec(t, `INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, ?, 1, 0)`, p.cuenta, name)
	return p
}

func (e *env) family(t *testing.T, admin person, members ...person) int64 {
	t.Helper()
	id := e.exec(t, `INSERT INTO familias (nombre, created_at) VALUES ('Casa', 0)`)
	e.exec(t, `INSERT INTO miembros (familia_id, perfil_id, rol, joined_at) VALUES (?, ?, 'admin', 0)`, id, admin.perfil)
	for _, m := range members {
		e.exec(t, `INSERT INTO miembros (familia_id, perfil_id, rol, joined_at) VALUES (?, ?, 'miembro', 0)`, id, m.perfil)
	}
	return id
}

type resp struct {
	status int
	body   map[string]any
}

func (r resp) list(key string) []map[string]any {
	items, _ := r.body[key].([]any)
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		m, _ := it.(map[string]any)
		out = append(out, m)
	}
	return out
}

func (e *env) do(t *testing.T, cuenta int64, method, path string, body any) resp {
	t.Helper()
	var rd io.Reader = strings.NewReader("")
	if body != nil {
		b, _ := json.Marshal(body)
		rd = strings.NewReader(string(b))
	}
	req := httptest.NewRequest(method, path, rd)
	if cuenta != 0 {
		req.Header.Set(testCuenta, strconv.FormatInt(cuenta, 10))
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	out := resp{status: w.Code}
	json.Unmarshal(w.Body.Bytes(), &out.body)
	return out
}

func (e *env) tick(t *testing.T) {
	t.Helper()
	if err := e.svc.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func (e *env) occasion(t *testing.T, fam int64, name, date string, yearly bool, perfil int64) int64 {
	t.Helper()
	var p any
	if perfil != 0 {
		p = perfil
	}
	tipo := "grupo"
	if perfil != 0 {
		tipo = "cumple"
	}
	return e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, anual, perfil_id, tipo, created_at) VALUES (?, ?, ?, ?, ?, ?, 0)`,
		fam, name, date, yearly, p, tipo)
}

func path(fam int64, rest ...string) string {
	return "/api/familias/" + strconv.FormatInt(fam, 10) + "/ocasiones" + strings.Join(rest, "")
}

// --- Reminders -----------------------------------------------------------------

func TestReminderIsSentExactlyOnceAcrossTwoTicksOnTheSameDay(t *testing.T) {
	e := newEnv(t)
	ana, ben, out := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Out")
	fam := e.family(t, ana, ben)
	e.family(t, out)
	e.occasion(t, fam, "Cena de Nochebuena", "2026-12-16", false, 0)

	e.tick(t)
	e.tick(t)

	for _, p := range []person{ana, ben} {
		got := e.out.to(p.email)
		if len(got) != 1 {
			t.Fatalf("%s got %d reminders, want 1", p.email, len(got))
		}
		if !strings.Contains(got[0].Subject, "14 días") || !strings.Contains(got[0].Subject, "Cena de Nochebuena") {
			t.Errorf("subject = %q", got[0].Subject)
		}
		if !strings.Contains(got[0].Text, "/familia?id="+strconv.FormatInt(fam, 10)) {
			t.Errorf("text has no family link: %q", got[0].Text)
		}
	}
	if n := len(e.out.to(out.email)); n != 0 {
		t.Errorf("outsider got %d reminders", n)
	}
	if e.out.count() != 2 {
		t.Errorf("sent %d emails, want 2", e.out.count())
	}
}

func TestReminderIsRemindedAgainAtThreeDaysButNotInBetween(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.occasion(t, fam, "Fiesta", "2026-12-16", false, 0)

	e.tick(t)
	e.clock.Set(day(2026, 12, 3, 10)) // 13 days left
	e.tick(t)
	if n := e.out.count(); n != 1 {
		t.Fatalf("after day 13: %d emails, want 1", n)
	}
	e.clock.Set(day(2026, 12, 13, 10)) // 3 days left
	e.tick(t)
	e.tick(t)
	got := e.out.to(ana.email)
	if len(got) != 2 || !strings.Contains(got[1].Subject, "3 días") {
		t.Fatalf("emails = %d, want 2 with the last at 3 days: %+v", len(got), got)
	}
}

func TestYearlyOccasionRemindsEveryYear(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.occasion(t, fam, "Navidad", "2020-12-25", true, 0)

	e.clock.Set(day(2026, 12, 11, 10))
	e.tick(t)
	e.clock.Set(day(2027, 12, 11, 10))
	e.tick(t)
	if n := len(e.out.to(ana.email)); n != 2 {
		t.Fatalf("emails = %d, want 2 (one per year)", n)
	}
}

func TestYearlyLeapDayFallsOnFeb28InCommonYears(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.occasion(t, fam, "Cumple", "2020-02-29", true, 0)

	e.clock.Set(day(2027, 2, 14, 10)) // 14 days before Feb 28, 2027
	e.tick(t)
	if n := e.out.count(); n != 1 {
		t.Fatalf("emails = %d, want 1", n)
	}
}

func TestBirthdayPersonIsNotRemindedOfTheirOwnBirthday(t *testing.T) {
	e := newEnv(t)
	ana, ben := e.person(t, "Ana"), e.person(t, "Ben")
	fam := e.family(t, ana, ben)
	e.occasion(t, fam, "Cumpleaños de Ben", "1990-12-16", true, ben.perfil)

	e.tick(t)
	if n := len(e.out.to(ben.email)); n != 0 {
		t.Errorf("Ben got %d reminders of his own birthday", n)
	}
	if n := len(e.out.to(ana.email)); n != 1 {
		t.Errorf("Ana got %d reminders, want 1", n)
	}
}

func TestNothingIsSentBeforeSendHour(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.occasion(t, fam, "Fiesta", "2026-12-16", false, 0)

	e.clock.Set(day(2026, 12, 2, 7))
	e.tick(t)
	if n := e.out.count(); n != 0 {
		t.Fatalf("sent %d emails before 09:00", n)
	}
	e.clock.Set(day(2026, 12, 2, 9))
	e.tick(t)
	if n := e.out.count(); n != 1 {
		t.Fatalf("sent %d emails at 09:00, want 1", n)
	}
}

func TestFailedSendIsRetriedAndOthersAreNotBlocked(t *testing.T) {
	e := newEnv(t)
	ana, ben := e.person(t, "Ana"), e.person(t, "Ben")
	fam := e.family(t, ana, ben)
	e.occasion(t, fam, "Fiesta", "2026-12-16", false, 0)

	e.out.fail[ana.email] = true
	if err := e.svc.Tick(context.Background()); err == nil {
		t.Fatal("Tick hid the failed send")
	}
	if n := len(e.out.to(ben.email)); n != 1 {
		t.Fatalf("Ben got %d, want 1 despite Ana's failure", n)
	}
	delete(e.out.fail, ana.email)
	e.tick(t)
	if n := len(e.out.to(ana.email)); n != 1 {
		t.Errorf("Ana got %d after retry, want 1", n)
	}
	if n := len(e.out.to(ben.email)); n != 1 {
		t.Errorf("Ben got %d after retry, want still 1", n)
	}
}

func TestPastOneOffOccasionIsNeverReminded(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.occasion(t, fam, "Vieja", "2025-12-16", false, 0) // same month/day, a year ago

	e.tick(t)
	if n := e.out.count(); n != 0 {
		t.Fatalf("sent %d emails for a past one-off", n)
	}
}

func TestRunTicksAndStopsWithItsContext(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.occasion(t, fam, "Fiesta", "2026-12-16", false, 0)

	ctx, cancel := context.WithCancel(context.Background())
	ticks := make(chan time.Time)
	done := make(chan struct{})
	go func() { e.svc.Run(ctx, ticks); close(done) }()
	ticks <- e.clock.Now()
	ticks <- e.clock.Now() // accepted only after the first tick finished
	cancel()
	<-done
	if n := e.out.count(); n != 1 {
		t.Fatalf("sent %d emails, want 1", n)
	}
}

// --- API -------------------------------------------------------------------------

func TestNonMemberGetsNotFoundOnEveryRoute(t *testing.T) {
	e := newEnv(t)
	ana, out := e.person(t, "Ana"), e.person(t, "Out")
	fam := e.family(t, ana)
	e.family(t, out)
	oc := e.occasion(t, fam, "Fiesta", "2026-12-16", false, 0)

	if r := e.do(t, ana.cuenta, "GET", path(fam), nil); r.status != 200 || len(r.list("ocasiones")) != 1 {
		t.Fatalf("member list = %d %v, want 200 with one occasion", r.status, r.body)
	}
	body := map[string]any{"nombre": "X", "fecha": "2027-01-01"}
	one := path(fam, "/", strconv.FormatInt(oc, 10))
	for _, c := range []struct{ method, path string }{
		{"GET", path(fam)}, {"POST", path(fam)}, {"PATCH", one}, {"DELETE", one},
	} {
		if r := e.do(t, out.cuenta, c.method, c.path, body); r.status != 404 {
			t.Errorf("%s %s as non-member = %d, want 404", c.method, c.path, r.status)
		}
	}
	if r := e.do(t, 0, "GET", path(fam), nil); r.status != 401 {
		t.Errorf("signed out = %d, want 401", r.status)
	}
	var n int
	e.db.QueryRow(`SELECT count(*) FROM ocasiones`).Scan(&n)
	if n != 1 {
		t.Errorf("occasions = %d, the non-member changed something", n)
	}
}

func TestMembersViewButOnlyAdminsChange(t *testing.T) {
	e := newEnv(t)
	ana, ben := e.person(t, "Ana"), e.person(t, "Ben")
	fam := e.family(t, ana, ben)
	oc := e.occasion(t, fam, "Fiesta", "2026-12-16", false, 0)
	one := path(fam, "/", strconv.FormatInt(oc, 10))
	body := map[string]any{"nombre": "Nueva", "fecha": "2027-01-01"}

	if r := e.do(t, ben.cuenta, "GET", path(fam), nil); r.status != 200 || r.body["puedeEditar"] != false {
		t.Errorf("member list = %d puedeEditar=%v", r.status, r.body["puedeEditar"])
	}
	for _, c := range []struct{ method, path string }{{"POST", path(fam)}, {"PATCH", one}, {"DELETE", one}} {
		if r := e.do(t, ben.cuenta, c.method, c.path, body); r.status != 403 {
			t.Errorf("%s as member = %d, want 403", c.method, r.status)
		}
	}
	if r := e.do(t, ana.cuenta, "GET", path(fam), nil); r.body["puedeEditar"] != true {
		t.Errorf("admin puedeEditar = %v", r.body["puedeEditar"])
	}
	if r := e.do(t, ana.cuenta, "POST", path(fam), body); r.status != 201 {
		t.Fatalf("admin create = %d", r.status)
	}
	if r := e.do(t, ana.cuenta, "PATCH", one, map[string]any{"nombre": "Renombrada", "fecha": "2026-12-20", "anual": true}); r.status != 200 {
		t.Fatalf("admin patch = %d", r.status)
	}
	var name string
	var yearly bool
	e.db.QueryRow(`SELECT nombre, anual FROM ocasiones WHERE id = ?`, oc).Scan(&name, &yearly)
	if name != "Renombrada" || yearly {
		t.Errorf("after patch: %q yearly=%v (O3: an update never makes an occasion anual)", name, yearly)
	}
	if r := e.do(t, ana.cuenta, "DELETE", one, nil); r.status != 204 {
		t.Fatalf("admin delete = %d", r.status)
	}
	if r := e.do(t, ana.cuenta, "DELETE", one, nil); r.status != 404 {
		t.Errorf("second delete = %d, want 404", r.status)
	}
}

func TestOccasionOfAnotherFamilyIsNotReachable(t *testing.T) {
	e := newEnv(t)
	ana, zoe := e.person(t, "Ana"), e.person(t, "Zoe")
	e.family(t, ana)
	other := e.family(t, zoe)
	oc := e.occasion(t, other, "De Zoe", "2026-12-16", false, 0)
	mine := e.family(t, ana)

	one := path(mine, "/", strconv.FormatInt(oc, 10))
	if r := e.do(t, ana.cuenta, "PATCH", one, map[string]any{"nombre": "x", "fecha": "2027-01-01"}); r.status != 404 {
		t.Errorf("patch = %d, want 404", r.status)
	}
	if r := e.do(t, ana.cuenta, "DELETE", one, nil); r.status != 404 {
		t.Errorf("delete = %d, want 404", r.status)
	}
}

func TestCreateValidatesInput(t *testing.T) {
	e := newEnv(t)
	ana, zoe := e.person(t, "Ana"), e.person(t, "Zoe")
	fam := e.family(t, ana)
	e.family(t, zoe)

	for name, body := range map[string]map[string]any{
		"empty name":     {"nombre": " ", "fecha": "2027-01-01"},
		"long name":      {"nombre": strings.Repeat("a", 61), "fecha": "2027-01-01"},
		"bad date":       {"nombre": "X", "fecha": "2027-02-30"},
		"not a date":     {"nombre": "X", "fecha": "mañana"},
		"year too far":   {"nombre": "X", "fecha": "1800-01-01"},
		"foreign perfil": {"nombre": "X", "fecha": "2027-01-01", "perfilId": zoe.perfil},
		"missing perfil": {"nombre": "X", "fecha": "2027-01-01", "perfilId": 99999},
	} {
		if r := e.do(t, ana.cuenta, "POST", path(fam), body); r.status != 400 {
			t.Errorf("%s: status %d, want 400", name, r.status)
		}
	}
	ok := map[string]any{"nombre": "Cumple de Ana", "fecha": "1990-05-04", "anual": true, "perfilId": ana.perfil}
	if r := e.do(t, ana.cuenta, "POST", path(fam), ok); r.status != 201 {
		t.Fatalf("valid create = %d %v", r.status, r.body)
	}
}

func TestListOrdersUpcomingFirstWithDaysLeft(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.occasion(t, fam, "Vieja", "2025-01-01", false, 0)
	e.occasion(t, fam, "Navidad", "2020-12-25", true, 0)
	e.occasion(t, fam, "Pronto", "2026-12-05", false, 0)

	r := e.do(t, ana.cuenta, "GET", path(fam), nil)
	items := r.list("ocasiones")
	if len(items) != 3 {
		t.Fatalf("items = %d", len(items))
	}
	want := []struct {
		name string
		days float64
	}{{"Pronto", 3}, {"Navidad", 23}}
	for i, w := range want {
		if items[i]["nombre"] != w.name || items[i]["dias"] != w.days || items[i]["proxima"] == "" {
			t.Errorf("item %d = %v, want %s in %v days", i, items[i], w.name, w.days)
		}
	}
	if items[2]["nombre"] != "Vieja" || items[2]["pasada"] != true {
		t.Errorf("last = %v, want the past one flagged", items[2])
	}
}

func TestDeletingTheFamilyDropsOccasionsAndSentRecords(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.occasion(t, fam, "Fiesta", "2026-12-16", false, 0)
	e.tick(t)
	e.exec(t, `DELETE FROM familias WHERE id = ?`, fam)
	var n int
	e.db.QueryRow(`SELECT (SELECT count(*) FROM ocasiones) + (SELECT count(*) FROM recordatorios_enviados)`).Scan(&n)
	if n != 0 {
		t.Errorf("%d rows left", n)
	}
}

func TestTipoRulesOnCreateAndUpdate(t *testing.T) {
	e := newEnv(t)
	ana, ben := e.person(t, "Ana"), e.person(t, "Ben")
	fam := e.family(t, ana, ben)

	bad := map[string]map[string]any{
		"cumple without perfil": {"nombre": "X", "fecha": "2027-01-01", "tipo": "cumple"},
		"grupo with perfil":     {"nombre": "X", "fecha": "2027-01-01", "tipo": "grupo", "perfilId": ben.perfil},
		"unknown tipo":          {"nombre": "X", "fecha": "2027-01-01", "tipo": "boda"},
	}
	for name, body := range bad {
		if r := e.do(t, ana.cuenta, "POST", path(fam), body); r.status != 400 {
			t.Errorf("create %s: status %d, want 400", name, r.status)
		}
	}
	r := e.do(t, ana.cuenta, "POST", path(fam), map[string]any{"nombre": "Cumple Ben 2026", "fecha": "2026-12-20", "tipo": "cumple", "perfilId": ben.perfil, "anual": true})
	if r.status != 201 {
		t.Fatalf("create cumple = %d %v", r.status, r.body)
	}
	cumple := int64(r.body["id"].(float64))
	r = e.do(t, ana.cuenta, "POST", path(fam), map[string]any{"nombre": "Navidad 2026", "fecha": "2026-12-25", "tipo": "grupo", "anual": true})
	if r.status != 201 {
		t.Fatalf("create grupo = %d %v", r.status, r.body)
	}
	grupo := int64(r.body["id"].(float64))

	items := e.do(t, ana.cuenta, "GET", path(fam), nil).list("ocasiones")
	got := map[string]map[string]any{}
	for _, it := range items {
		got[it["nombre"].(string)] = it
	}
	if got["Cumple Ben 2026"]["tipo"] != "cumple" || got["Navidad 2026"]["tipo"] != "grupo" {
		t.Errorf("tipo in list = %v / %v", got["Cumple Ben 2026"]["tipo"], got["Navidad 2026"]["tipo"])
	}
	// O3: a new occasion is a one-off even when the client asks for anual.
	if got["Cumple Ben 2026"]["anual"] == true || got["Navidad 2026"]["anual"] == true {
		t.Errorf("new occasions must not be anual: %v", got)
	}

	one := func(id int64) string { return path(fam, "/", strconv.FormatInt(id, 10)) }
	for name, c := range map[string]struct {
		id   int64
		body map[string]any
	}{
		"cumple to grupo keeping perfil": {cumple, map[string]any{"nombre": "X", "fecha": "2027-01-01", "tipo": "grupo", "perfilId": ben.perfil}},
		"grupo to cumple without perfil": {grupo, map[string]any{"nombre": "X", "fecha": "2027-01-01", "tipo": "cumple"}},
		"unknown tipo":                   {grupo, map[string]any{"nombre": "X", "fecha": "2027-01-01", "tipo": "otro"}},
	} {
		if r := e.do(t, ana.cuenta, "PATCH", one(c.id), c.body); r.status != 400 {
			t.Errorf("update %s: status %d, want 400", name, r.status)
		}
	}
	if r := e.do(t, ana.cuenta, "PATCH", one(grupo), map[string]any{"nombre": "Fiesta", "fecha": "2027-01-01", "tipo": "cumple", "perfilId": ana.perfil}); r.status != 200 {
		t.Errorf("update grupo to cumple = %d %v", r.status, r.body)
	}
}

func TestTipoIsInferredFromPerfilWhenOmitted(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.do(t, ana.cuenta, "POST", path(fam), map[string]any{"nombre": "Cumple de Ana", "fecha": "2027-05-04", "perfilId": ana.perfil})
	e.do(t, ana.cuenta, "POST", path(fam), map[string]any{"nombre": "Cena", "fecha": "2027-05-05"})
	tipos := map[any]any{}
	for _, it := range e.do(t, ana.cuenta, "GET", path(fam), nil).list("ocasiones") {
		tipos[it["nombre"]] = it["tipo"]
	}
	if tipos["Cumple de Ana"] != "cumple" || tipos["Cena"] != "grupo" {
		t.Errorf("tipos = %v", tipos)
	}
}

// --- Detail ----------------------------------------------------------------------

func (e *env) wish(t *testing.T, oc, perfil int64, title string) {
	t.Helper()
	e.exec(t, `INSERT INTO deseos (perfil_id, ocasion_id, titulo, posicion, created_at, updated_at) VALUES (?, ?, ?, 0, 0, 0)`, perfil, oc, title)
}

func cartaOfPerfil(r resp, perfil int64) map[string]any {
	for _, c := range r.list("cartas") {
		if int64(c["perfilId"].(float64)) == perfil {
			return c
		}
	}
	return nil
}

func TestDetailListsTheViewersOwnCartaFirstThenTheOnesTheyManage(t *testing.T) {
	e := newEnv(t)
	ana, ben, cleo := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cleo")
	fam := e.family(t, ana, ben, cleo)
	peque := e.exec(t, `INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, 'Peque', 0, 0)`, ben.cuenta)
	e.exec(t, `INSERT INTO miembros (familia_id, perfil_id, joined_at) VALUES (?, ?, 0)`, fam, peque)
	navidad := e.occasion(t, fam, "Navidad 2026", "2026-12-25", false, 0)

	r := e.do(t, ben.cuenta, "GET", path(fam, "/", strconv.FormatInt(navidad, 10)), nil)
	var got []int64
	for _, c := range r.list("cartas") {
		got = append(got, int64(c["perfilId"].(float64)))
	}
	want := []int64{ben.perfil, peque, ana.perfil, cleo.perfil}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("carta order = %v, want own, managed, rest = %v", got, want)
	}
	for perfil, own := range map[int64]bool{ben.perfil: true, peque: false, ana.perfil: false} {
		if c := cartaOfPerfil(r, perfil); c["propia"] != own {
			t.Errorf("carta of %d propia = %v, want %v", perfil, c["propia"], own)
		}
	}
}

func TestDetailPutsTheCartasWithWishesBeforeTheEmptyOnes(t *testing.T) {
	e := newEnv(t)
	ana, ben, cleo, dan := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cleo"), e.person(t, "Dan")
	fam := e.family(t, ana, ben, cleo, dan)
	peque := e.exec(t, `INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, 'Peque', 0, 0)`, ana.cuenta)
	e.exec(t, `INSERT INTO miembros (familia_id, perfil_id, joined_at) VALUES (?, ?, 0)`, fam, peque)
	navidad := e.occasion(t, fam, "Navidad 2026", "2026-12-25", false, 0)
	e.wish(t, navidad, cleo.perfil, "Libro")
	e.wish(t, navidad, dan.perfil, "Taza")
	e.wish(t, navidad, dan.perfil, "Bici")

	var got []int64
	for _, c := range e.do(t, ana.cuenta, "GET", path(fam, "/", strconv.FormatInt(navidad, 10)), nil).list("cartas") {
		got = append(got, int64(c["perfilId"].(float64)))
	}
	want := []int64{ana.perfil, peque, cleo.perfil, dan.perfil, ben.perfil}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("carta order = %v, want own, managed, with wishes, empty = %v", got, want)
	}
}

func TestCartasOfAPersonAreTheUpcomingOnesOfTheSharedFamilies(t *testing.T) {
	e := newEnv(t)
	ana, ben, zoe := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Zoe")
	shared, onlyBen, onlyAna := e.family(t, ana, ben), e.family(t, ben), e.family(t, ana)
	reyes := e.occasion(t, shared, "Reyes 2027", "2027-01-06", false, 0)
	navidad := e.occasion(t, shared, "Navidad 2026", "2026-12-25", false, 0)
	cumple := e.occasion(t, shared, "Cumple de Ben", "2027-03-01", false, ben.perfil)
	e.occasion(t, shared, "Cumple de Ana", "2027-02-01", false, ana.perfil)
	e.occasion(t, shared, "Pasada", "2026-11-01", false, 0)
	e.occasion(t, onlyBen, "De Ben", "2026-12-24", false, 0)
	e.occasion(t, onlyAna, "De Ana", "2026-12-24", false, 0)
	e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (?, 'Amigo', '2026-12-20', 'amigo', 0)`, shared)
	e.wish(t, reyes, ben.perfil, "Bici")
	e.wish(t, reyes, ana.perfil, "De otra persona")
	e.exec(t, `INSERT INTO reservas (deseo_id, cuenta_id, created_at) SELECT id, ?, 0 FROM deseos WHERE titulo = 'Bici'`, ana.cuenta)

	url := "/api/perfiles/" + strconv.FormatInt(ben.perfil, 10) + "/cartas"
	r := e.do(t, ana.cuenta, "GET", url, nil)
	var got []string
	for _, c := range r.list("cartas") {
		got = append(got, fmt.Sprint(c["id"], c["familiaId"], c["familia"], c["dias"], c["deseos"]))
	}
	want := []string{fmt.Sprint(navidad, shared, "Casa", 23, 0), fmt.Sprint(reyes, shared, "Casa", 35, 1), fmt.Sprint(cumple, shared, "Casa", 89, 0)}
	if r.status != 200 || fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("cartas of Ben for Ana = %d %v, want %v", r.status, got, want)
	}
	if strings.Contains(fmt.Sprint(r.body), "reserv") {
		t.Errorf("mentions reservations: %v", r.body)
	}
	if own := e.do(t, ben.cuenta, "GET", url, nil).list("cartas"); len(own) != 3 || own[0]["familiaId"] != float64(onlyBen) {
		t.Errorf("Ben sees %v, want his next 3 cartas from both families", own)
	}
	if s := e.do(t, zoe.cuenta, "GET", url, nil).status; s != 404 {
		t.Errorf("a stranger = %d, want 404", s)
	}
	if s := e.do(t, 0, "GET", url, nil).status; s != 401 {
		t.Errorf("signed out = %d, want 401", s)
	}
	if r := e.do(t, zoe.cuenta, "GET", "/api/perfiles/"+strconv.FormatInt(zoe.perfil, 10)+"/cartas", nil); r.status != 200 || len(r.list("cartas")) != 0 {
		t.Errorf("somebody in no family = %d %v, want an empty list", r.status, r.body)
	}
}

func TestDetailOfAGroupOccasionListsEveryMembersCartaWithWishCounts(t *testing.T) {
	e := newEnv(t)
	ana, ben := e.person(t, "Ana"), e.person(t, "Ben")
	fam := e.family(t, ana, ben)
	abuela := e.exec(t, `INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, 'Abuela', 0, 0)`, ana.cuenta)
	e.exec(t, `INSERT INTO miembros (familia_id, perfil_id, joined_at) VALUES (?, ?, 0)`, fam, abuela)
	navidad := e.occasion(t, fam, "Navidad 2026", "2026-12-25", false, 0)
	reyes := e.occasion(t, fam, "Reyes 2027", "2027-01-06", false, 0)
	e.wish(t, navidad, ana.perfil, "Libro")
	e.wish(t, navidad, ana.perfil, "Taza")
	e.wish(t, navidad, ben.perfil, "Bici")
	e.wish(t, reyes, ben.perfil, "Otra")
	e.exec(t, `INSERT INTO reservas (deseo_id, cuenta_id, created_at) SELECT id, ?, 0 FROM deseos WHERE titulo = 'Bici'`, ana.cuenta)

	r := e.do(t, ben.cuenta, "GET", path(fam, "/", strconv.FormatInt(navidad, 10)), nil)
	if r.status != 200 {
		t.Fatalf("detail = %d %v", r.status, r.body)
	}
	oc, _ := r.body["ocasion"].(map[string]any)
	if oc["nombre"] != "Navidad 2026" || oc["tipo"] != "grupo" || oc["dias"] != float64(23) {
		t.Errorf("ocasion = %v", oc)
	}
	if n := len(r.list("cartas")); n != 3 {
		t.Fatalf("cartas = %d, want one per member (3)", n)
	}
	for perfil, want := range map[int64]float64{ana.perfil: 2, ben.perfil: 1, abuela: 0} {
		c := cartaOfPerfil(r, perfil)
		if c == nil || c["deseos"] != want {
			t.Errorf("carta of %d = %v, want %v wishes (only this occasion's)", perfil, c, want)
		}
	}
	if c := cartaOfPerfil(r, ben.perfil); c["editable"] != true {
		t.Errorf("Ben's own carta is not editable for Ben: %v", c)
	}
	if c := cartaOfPerfil(r, ana.perfil); c["editable"] != false {
		t.Errorf("Ana's carta is editable for Ben: %v", c)
	}
	if strings.Contains(fmt.Sprint(r.body), "reserv") {
		t.Errorf("detail mentions reservations: %v", r.body)
	}
	if c := cartaOfPerfil(e.do(t, ana.cuenta, "GET", path(fam, "/", strconv.FormatInt(navidad, 10)), nil), abuela); c == nil || c["editable"] != true {
		t.Errorf("the manager cannot edit Abuela's carta: %v", c)
	}
}

func TestDetailOfABirthdayHasOnlyTheHonoreesCarta(t *testing.T) {
	e := newEnv(t)
	ana, ben := e.person(t, "Ana"), e.person(t, "Ben")
	fam := e.family(t, ana, ben)
	oc := e.occasion(t, fam, "Cumple Ben 2026", "2026-12-20", false, ben.perfil)
	e.wish(t, oc, ben.perfil, "Bici")

	r := e.do(t, ana.cuenta, "GET", path(fam, "/", strconv.FormatInt(oc, 10)), nil)
	cartas := r.list("cartas")
	if r.status != 200 || len(cartas) != 1 || int64(cartas[0]["perfilId"].(float64)) != ben.perfil || cartas[0]["deseos"] != float64(1) {
		t.Errorf("detail = %d %v", r.status, r.body)
	}
}

func TestDetailIsNotReachableOutsideTheFamily(t *testing.T) {
	e := newEnv(t)
	ana, zoe := e.person(t, "Ana"), e.person(t, "Zoe")
	mine := e.family(t, ana)
	other := e.family(t, zoe)
	oc := e.occasion(t, other, "De Zoe", "2026-12-16", false, 0)
	mineOc := e.occasion(t, mine, "Mía", "2026-12-16", false, 0)

	for name, r := range map[string]resp{
		"outsider":        e.do(t, zoe.cuenta, "GET", path(mine, "/", strconv.FormatInt(mineOc, 10)), nil),
		"other family id": e.do(t, ana.cuenta, "GET", path(mine, "/", strconv.FormatInt(oc, 10)), nil),
		"unknown":         e.do(t, ana.cuenta, "GET", path(mine, "/9999"), nil),
	} {
		if r.status != 404 {
			t.Errorf("%s = %d, want 404", name, r.status)
		}
	}
	if r := e.do(t, 0, "GET", path(mine, "/", strconv.FormatInt(mineOc, 10)), nil); r.status != 401 {
		t.Errorf("signed out = %d, want 401", r.status)
	}
}

func TestAmigoOccasionNeedsNoDateAndSeedsParticipantsAndBudgets(t *testing.T) {
	e := newEnv(t)
	ana, ben := e.person(t, "Ana"), e.person(t, "Ben")
	fam := e.family(t, ana, ben)

	if r := e.do(t, ana.cuenta, "POST", path(fam), map[string]any{"nombre": "X", "fecha": "", "tipo": "grupo"}); r.status != 400 {
		t.Errorf("grupo without date = %d, want 400", r.status)
	}
	if r := e.do(t, ana.cuenta, "POST", path(fam), map[string]any{"nombre": "X", "fecha": "", "tipo": "amigo", "perfilId": ana.perfil}); r.status != 400 {
		t.Errorf("amigo with perfil = %d, want 400", r.status)
	}
	if r := e.do(t, ana.cuenta, "POST", path(fam), map[string]any{"nombre": "X", "fecha": "mañana", "tipo": "amigo"}); r.status != 400 {
		t.Errorf("amigo with a bad date = %d, want 400", r.status)
	}
	r := e.do(t, ana.cuenta, "POST", path(fam), map[string]any{"nombre": "Amigo invisible", "fecha": "", "tipo": "amigo"})
	if r.status != 201 {
		t.Fatalf("create amigo = %d %v", r.status, r.body)
	}
	oid := int64(r.body["id"].(float64))
	count := func(q string) int {
		var n int
		if err := e.db.QueryRow(q, oid).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if got := count(`SELECT count(*) FROM amigo_participantes WHERE ocasion_id = ?`); got != 2 {
		t.Errorf("participants = %d, want every member (2)", got)
	}
	var vals string
	e.db.QueryRow(`SELECT group_concat(valor) FROM (SELECT valor FROM amigo_opciones WHERE ocasion_id = ? AND tipo = 'presupuesto' ORDER BY CAST(valor AS INTEGER))`, oid).Scan(&vals)
	if vals != "10,20,30,50" {
		t.Errorf("seeded budgets = %q", vals)
	}

	if r := e.do(t, ana.cuenta, "PATCH", path(fam, "/", strconv.FormatInt(oid, 10)), map[string]any{"nombre": "X", "fecha": "2027-01-01", "tipo": "grupo"}); r.status != 400 {
		t.Errorf("turning an amigo into a grupo = %d, want 400", r.status)
	}
	// An undated amigo is safe everywhere: update, list (last, no countdown), detail, reminders.
	if r := e.do(t, ana.cuenta, "PATCH", path(fam, "/", strconv.FormatInt(oid, 10)), map[string]any{"nombre": "Amigo", "fecha": "", "tipo": "amigo"}); r.status != 200 {
		t.Errorf("update undated amigo = %d %v", r.status, r.body)
	}
	e.occasion(t, fam, "Navidad", "2026-12-25", false, 0)
	e.occasion(t, fam, "Vieja", "2020-01-01", false, 0)
	list := e.do(t, ben.cuenta, "GET", path(fam), nil).list("ocasiones")
	if len(list) != 3 {
		t.Fatalf("list = %v", list)
	}
	if last := list[2]; last["tipo"] != "amigo" || last["fecha"] != "" || last["proxima"] != "" || last["dias"] != float64(0) || last["pasada"] == true {
		t.Errorf("undated amigo should sort last with no countdown, got %v", last)
	}
	d := e.do(t, ben.cuenta, "GET", path(fam, "/", strconv.FormatInt(oid, 10)), nil)
	if d.status != 200 || len(d.list("cartas")) != 0 {
		t.Errorf("amigo detail = %d cartas %v, want 200 and no cartas", d.status, d.list("cartas"))
	}
	e.clock.Set(day(2026, 12, 2, 10))
	e.tick(t)
	for _, m := range e.out.sent {
		if strings.Contains(m.Subject, "Amigo") {
			t.Errorf("an undated amigo was reminded: %q", m.Subject)
		}
	}
}

func TestUpdateRefusesToStrandWishesOfOtherPerfiles(t *testing.T) {
	e := newEnv(t)
	ana, ben := e.person(t, "Ana"), e.person(t, "Ben")
	fam := e.family(t, ana, ben)
	one := func(id int64) string { return path(fam, "/", strconv.FormatInt(id, 10)) }
	create := func(body map[string]any) int64 {
		r := e.do(t, ana.cuenta, "POST", path(fam), body)
		if r.status != 201 {
			t.Fatalf("create = %d %v", r.status, r.body)
		}
		return int64(r.body["id"].(float64))
	}
	grupo := create(map[string]any{"nombre": "Cena", "fecha": "2027-05-05", "tipo": "grupo"})
	cumple := create(map[string]any{"nombre": "Cumple Ben", "fecha": "2027-05-06", "tipo": "cumple", "perfilId": ben.perfil})
	e.wish(t, grupo, ana.perfil, "Libro")
	e.wish(t, grupo, ben.perfil, "Disco")
	e.wish(t, cumple, ben.perfil, "Gorra")

	if r := e.do(t, ana.cuenta, "PATCH", one(grupo), map[string]any{"nombre": "Cena", "fecha": "2027-05-05", "tipo": "cumple", "perfilId": ana.perfil}); r.status != 409 || r.body["error"] != "has_wishes" {
		t.Errorf("grupo with wishes of others to cumple = %d %v, want 409 has_wishes", r.status, r.body)
	}
	if r := e.do(t, ana.cuenta, "PATCH", one(cumple), map[string]any{"nombre": "Cumple Ben", "fecha": "2027-05-06", "tipo": "cumple", "perfilId": ana.perfil}); r.status != 409 || r.body["error"] != "has_wishes" {
		t.Errorf("cumple to another perfil with wishes = %d %v, want 409 has_wishes", r.status, r.body)
	}
	if r := e.do(t, ana.cuenta, "PATCH", one(cumple), map[string]any{"nombre": "Cumple de Ben", "fecha": "2027-06-06", "tipo": "cumple", "perfilId": ben.perfil}); r.status != 200 {
		t.Errorf("rename a cumple keeping its perfil = %d %v", r.status, r.body)
	}
	if r := e.do(t, ana.cuenta, "PATCH", one(grupo), map[string]any{"nombre": "Fiesta", "fecha": "2027-05-05", "tipo": "grupo"}); r.status != 200 {
		t.Errorf("rename a grupo = %d %v", r.status, r.body)
	}
}

// --- Cap of upcoming occasions -------------------------------------------------

func TestUpcomingOccasionCapOnCreateAndUpdate(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	// A hundred past ones do not count: occasions are one-offs and pile up over the years.
	for i := 0; i < ocasiones.MaxOcasionesProximas; i++ {
		e.occasion(t, fam, "Vieja", "2025-01-01", false, 0)
	}
	create := func(date string) resp {
		return e.do(t, ana.cuenta, "POST", path(fam), map[string]any{"nombre": "Nueva", "fecha": date})
	}
	// Today itself is upcoming.
	for i := 0; i < ocasiones.MaxOcasionesProximas-1; i++ {
		e.occasion(t, fam, "Próxima", "2026-12-02", false, 0)
	}
	if r := create("2027-01-01"); r.status != http.StatusCreated {
		t.Fatalf("the 100th upcoming: %d %v", r.status, r.body)
	}
	if r := create("2027-01-02"); r.status != http.StatusConflict || r.body["error"] != "too_many_occasions" {
		t.Fatalf("the 101st upcoming: %d %v", r.status, r.body)
	}
	if r := create("2025-06-01"); r.status != http.StatusCreated {
		t.Fatalf("a past one is not capped: %d %v", r.status, r.body)
	}

	// An update that makes a past one upcoming is refused; one that stays past or
	// edits an upcoming one in place is not.
	past := e.occasion(t, fam, "Pasada", "2025-02-02", false, 0)
	patch := func(oid int64, date string) resp {
		return e.do(t, ana.cuenta, "PATCH", path(fam, "/", strconv.FormatInt(oid, 10)), map[string]any{"nombre": "X", "fecha": date})
	}
	if r := patch(past, "2027-03-03"); r.status != http.StatusConflict || r.body["error"] != "too_many_occasions" {
		t.Fatalf("past made upcoming: %d %v", r.status, r.body)
	}
	if r := patch(past, "2025-03-03"); r.status != http.StatusOK {
		t.Fatalf("past stays past: %d %v", r.status, r.body)
	}
	var upcoming int64
	e.db.QueryRow(`SELECT id FROM ocasiones WHERE familia_id = ? AND fecha = '2027-01-01'`, fam).Scan(&upcoming)
	if r := patch(upcoming, "2027-05-05"); r.status != http.StatusOK {
		t.Fatalf("an upcoming one moved: %d %v", r.status, r.body)
	}
}

// --- Catch-up of missed reminders ----------------------------------------------

func (e *env) occasionCreatedAt(t *testing.T, fam int64, date string, at time.Time) {
	t.Helper()
	e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, anual, tipo, created_at) VALUES (?, 'Fiesta', ?, 0, 'grupo', ?)`,
		fam, date, at.Unix())
}

func TestMissedReminderGoesOutLateWithTheRealDaysLeft(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.occasion(t, fam, "Fiesta", "2026-12-16", false, 0) // 14 days left was yesterday
	e.clock.Set(day(2026, 12, 3, 10))
	e.tick(t)
	e.tick(t)
	got := e.out.to(ana.email)
	if len(got) != 1 || !strings.Contains(got[0].Subject, "13 días") {
		t.Fatalf("emails = %+v, want one saying 13 days", got)
	}
	var dias int
	e.db.QueryRow(`SELECT dias FROM recordatorios_enviados WHERE fecha = '2026-12-16'`).Scan(&dias)
	if dias != 14 {
		t.Errorf("claim dias = %d, want the offset 14", dias)
	}
}

func TestReminderMissedForTooLongIsLost(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	e.occasion(t, e.family(t, ana), "Fiesta", "2026-12-16", false, 0)
	e.clock.Set(day(2026, 12, 5, 10)) // the 14-day reminder was due 3 days ago
	e.tick(t)
	if n := e.out.count(); n != 0 {
		t.Fatalf("sent %d emails, want 0", n)
	}
}

func TestLateReminderNeedsTheOccasionToExistOnTheDueDay(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.clock.Set(day(2026, 12, 3, 10))
	e.occasionCreatedAt(t, fam, "2026-12-16", e.clock.Now()) // created today, 13 days ahead
	e.tick(t)
	if n := e.out.count(); n != 0 {
		t.Fatalf("sent %d emails for an occasion created after the due day", n)
	}
	e.occasionCreatedAt(t, fam, "2026-12-16", day(2026, 12, 2, 23)) // late on the due day itself
	e.tick(t)
	if n := e.out.count(); n != 1 {
		t.Fatalf("sent %d emails for one created on the due day, want 1", n)
	}
}

func TestThreeDayReminderLateByTwoDaysSaysOneDay(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	e.occasion(t, e.family(t, ana), "Fiesta", "2026-12-16", false, 0)
	e.clock.Set(day(2026, 12, 15, 10))
	e.tick(t)
	got := e.out.to(ana.email)
	if len(got) != 1 || !strings.Contains(got[0].Subject, "1 día") {
		t.Fatalf("emails = %+v, want one saying 1 day", got)
	}
}

func TestCatchUpNeverRemindsOfTodayOrThePast(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	e.occasion(t, fam, "Hoy", "2026-12-16", false, 0)
	e.occasion(t, fam, "Ayer", "2026-12-15", false, 0)
	e.clock.Set(day(2026, 12, 16, 10))
	e.tick(t)
	if n := e.out.count(); n != 0 {
		t.Fatalf("sent %d emails about today or the past", n)
	}
}

func TestProximaIsTheNearestUpcomingOccasion(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam, quiet := e.family(t, ana), e.family(t, ana)
	e.occasion(t, fam, "Boda", "2026-11-30", false, 0) // already passed
	e.occasion(t, fam, "Reyes", "2027-01-06", false, 0)
	e.occasion(t, fam, "Cumple de Ana", "1990-12-12", true, ana.perfil)
	e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (?, 'Amigo sin día', '', 'amigo', 0)`, fam)
	e.occasion(t, quiet, "Pasada", "2026-11-30", false, 0)

	next := func(id int64) string {
		got, err := e.svc.Proxima(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(got)
		return string(b)
	}
	if got := next(fam); !strings.Contains(got, `"nombre":"Cumple de Ana"`) || !strings.Contains(got, `"proxima":"2026-12-12"`) || !strings.Contains(got, `"dias":10`) {
		t.Errorf("proxima = %s", got)
	}
	if got := next(quiet); got != "null" {
		t.Errorf("a family with nothing ahead = %s, want null", got)
	}
}
