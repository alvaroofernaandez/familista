package familias_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/familias"
	"github.com/alvaroofernaandez/familista/internal/mail"
)

// outbox records the emails the service sends; fail makes Send return an error.
type outbox struct {
	mu   sync.Mutex
	sent []mail.Message
	fail bool
}

func (o *outbox) Send(_ context.Context, m mail.Message) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.fail {
		return errors.New("smtp down")
	}
	o.sent = append(o.sent, m)
	return nil
}

func (o *outbox) messages() []mail.Message {
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Clone(o.sent)
}

type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

const publicURL = "https://familista.test"

// joinPage mimics the built join page that /i/{code} serves.
const joinPage = `<!DOCTYPE html><html lang="es"><head><meta charset="utf-8">` +
	`<title>Únete a una familia · Familista</title>` +
	`<meta name="description" content="Te han invitado a una familia en Familista.">` +
	`</head><body><h1>join</h1></body></html>`

type env struct {
	h     http.Handler
	db    *db.DB
	clock *clock
	mail  *outbox
}

// testCuenta is the header the fake authenticator reads the account id from.
const testCuenta = "X-Test-Cuenta"

func newEnv(t *testing.T, opts ...func(*familias.Config)) *env {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "t.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if err := db.Migrate(context.Background(), d, db.Migrations()); err != nil {
		t.Fatal(err)
	}
	e := &env{db: d, mail: &outbox{}, clock: &clock{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}}
	auth := func(_ http.ResponseWriter, r *http.Request) (familias.Viewer, bool) {
		id, err := strconv.ParseInt(r.Header.Get(testCuenta), 10, 64)
		if err != nil {
			return familias.Viewer{}, false
		}
		var v familias.Viewer
		err = d.QueryRowContext(r.Context(), `SELECT id, name, email FROM cuentas WHERE id = ?`, id).Scan(&v.CuentaID, &v.Name, &v.Email)
		return v, err == nil
	}
	site := fstest.MapFS{"unirse/index.html": {Data: []byte(joinPage)}}
	cfg := familias.Config{PublicURL: publicURL, Site: site, Now: e.clock.Now, Mail: e.mail}
	for _, o := range opts {
		o(&cfg)
	}
	svc := familias.New(d, auth, cfg)
	mux := http.NewServeMux()
	svc.Routes(mux)
	e.h = mux
	return e
}

// cuenta inserts an account and returns its id.
func (e *env) cuenta(t *testing.T, email, name string) int64 {
	t.Helper()
	res, err := e.db.Exec(`INSERT INTO cuentas (email, name, created_at) VALUES (?, ?, 0)`, email, name)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

type resp struct {
	status int
	body   map[string]any
	raw    string
	header http.Header
}

func (r resp) str(key string) string { s, _ := r.body[key].(string); return s }
func (r resp) num(key string) int64  { f, _ := r.body[key].(float64); return int64(f) }
func (r resp) list(key string) []map[string]any {
	items, _ := r.body[key].([]any)
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		m, _ := it.(map[string]any)
		out = append(out, m)
	}
	return out
}

// do sends a request as cuenta (0 = signed out).
func (e *env) do(t *testing.T, cuenta int64, method, path string, body any) resp {
	t.Helper()
	var rd io.Reader = strings.NewReader("")
	if body != nil {
		b, _ := json.Marshal(body)
		rd = strings.NewReader(string(b))
	}
	r := httptest.NewRequest(method, path, rd)
	r.Header.Set("Content-Type", "application/json")
	if cuenta != 0 {
		r.Header.Set(testCuenta, strconv.FormatInt(cuenta, 10))
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, r)
	out := resp{status: rec.Code, raw: rec.Body.String(), header: rec.Header()}
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		var m map[string]any
		if json.Unmarshal(rec.Body.Bytes(), &m) == nil {
			out.body = m
		} else {
			out.body = map[string]any{"_list": json.RawMessage(rec.Body.Bytes())}
		}
	}
	return out
}

func (e *env) mustStatus(t *testing.T, r resp, want int) resp {
	t.Helper()
	if r.status != want {
		t.Fatalf("status = %d, want %d; body %s", r.status, want, r.raw)
	}
	return r
}

// createFamily creates a family as cuenta and returns its id.
func (e *env) createFamily(t *testing.T, cuenta int64, name string) int64 {
	t.Helper()
	r := e.mustStatus(t, e.do(t, cuenta, "POST", "/api/familias", map[string]string{"nombre": name}), http.StatusCreated)
	return r.num("id")
}

// invite creates an invite for family as cuenta and returns its code.
func (e *env) invite(t *testing.T, cuenta, family int64) string {
	t.Helper()
	r := e.mustStatus(t, e.do(t, cuenta, "POST", famPath(family, "/invitacion"), nil), http.StatusOK)
	code := r.str("code")
	if len(code) < 20 {
		t.Fatalf("invite code %q too short to be unguessable", code)
	}
	return code
}

func (e *env) join(t *testing.T, cuenta int64, code string) resp {
	t.Helper()
	return e.do(t, cuenta, "POST", "/api/invitaciones/"+code+"/unirse", map[string]string{})
}

func famPath(id int64, rest string) string {
	return "/api/familias/" + strconv.FormatInt(id, 10) + rest
}

// member finds the member row of perfil name in a family detail.
func member(t *testing.T, detail resp, name string) map[string]any {
	t.Helper()
	for _, m := range detail.list("miembros") {
		if m["nombre"] == name {
			return m
		}
	}
	t.Fatalf("no member %q in %s", name, detail.raw)
	return nil
}

func perfilID(m map[string]any) int64 { f, _ := m["perfilId"].(float64); return int64(f) }

// --- Families and roles -----------------------------------------------------

func TestCreatorIsAdminAndFamilyIsListed(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	id := e.createFamily(t, ana, "Familia Ruiz")

	d := e.mustStatus(t, e.do(t, ana, "GET", famPath(id, ""), nil), http.StatusOK)
	if d.str("nombre") != "Familia Ruiz" || d.str("rol") != "admin" {
		t.Fatalf("detail = %s", d.raw)
	}
	if m := member(t, d, "Ana"); m["rol"] != "admin" || m["yo"] != true {
		t.Fatalf("creator member = %v", m)
	}

	l := e.mustStatus(t, e.do(t, ana, "GET", "/api/familias", nil), http.StatusOK)
	fams := l.list("familias")
	if len(fams) != 1 || fams[0]["nombre"] != "Familia Ruiz" || fams[0]["rol"] != "admin" {
		t.Fatalf("list = %s", l.raw)
	}
}

func TestCreateFamilyValidatesName(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	for _, name := range []string{"", "   ", strings.Repeat("a", 61), "a\x00b"} {
		if r := e.do(t, ana, "POST", "/api/familias", map[string]string{"nombre": name}); r.status != http.StatusBadRequest {
			t.Errorf("name %q: status %d, want 400", name, r.status)
		}
	}
}

func TestSignedOutGets401(t *testing.T) {
	e := newEnv(t)
	for _, p := range []string{"/api/familias", "/api/perfiles"} {
		if r := e.do(t, 0, "GET", p, nil); r.status != http.StatusUnauthorized {
			t.Errorf("%s: %d, want 401", p, r.status)
		}
	}
}

// --- Invites ------------------------------------------------------------------

func TestJoinWithInvite(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "")
	id := e.createFamily(t, ana, "Familia Ruiz")
	code := e.invite(t, ana, id)

	p := e.mustStatus(t, e.do(t, 0, "GET", "/api/invitaciones/"+code, nil), http.StatusOK)
	if p.str("familia") != "Familia Ruiz" || p.str("invitadoPor") != "Ana" || p.num("miembros") != 1 {
		t.Fatalf("preview = %s", p.raw)
	}

	r := e.do(t, bea, "POST", "/api/invitaciones/"+code+"/unirse", map[string]string{"nombre": "Bea"})
	if e.mustStatus(t, r, http.StatusOK).num("familiaId") != id {
		t.Fatalf("join = %s", r.raw)
	}
	d := e.mustStatus(t, e.do(t, bea, "GET", famPath(id, ""), nil), http.StatusOK)
	if m := member(t, d, "Bea"); m["rol"] != "miembro" || m["yo"] != true {
		t.Fatalf("joined member = %v", m)
	}
	// Joining twice is harmless.
	e.mustStatus(t, e.join(t, bea, code), http.StatusOK)
	if n := len(e.mustStatus(t, e.do(t, bea, "GET", famPath(id, ""), nil), http.StatusOK).list("miembros")); n != 2 {
		t.Fatalf("members after double join = %d, want 2", n)
	}
}

func TestJoinNeedsSignIn(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	code := e.invite(t, ana, e.createFamily(t, ana, "Ruiz"))
	if r := e.join(t, 0, code); r.status != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", r.status)
	}
}

func TestInviteExpiresAfter14Days(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	code := e.invite(t, ana, e.createFamily(t, ana, "Ruiz"))

	e.clock.Advance(14*24*time.Hour - time.Second)
	e.mustStatus(t, e.do(t, 0, "GET", "/api/invitaciones/"+code, nil), http.StatusOK)

	e.clock.Advance(time.Second)
	if r := e.do(t, 0, "GET", "/api/invitaciones/"+code, nil); r.status != http.StatusNotFound {
		t.Fatalf("preview of expired invite: %d, want 404", r.status)
	}
	if r := e.join(t, bea, code); r.status != http.StatusNotFound {
		t.Fatalf("join with expired invite: %d, want 404", r.status)
	}
}

func TestRevokedInviteStopsWorking(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	code := e.invite(t, ana, id)

	e.mustStatus(t, e.do(t, ana, "DELETE", famPath(id, "/invitacion"), nil), http.StatusNoContent)
	if r := e.join(t, bea, code); r.status != http.StatusNotFound {
		t.Fatalf("join with revoked invite: %d, want 404", r.status)
	}
	if r := e.do(t, 0, "GET", "/i/"+code, nil); r.status != http.StatusNotFound {
		t.Fatalf("/i/ of revoked invite: %d, want 404", r.status)
	}
	if d := e.do(t, ana, "GET", famPath(id, ""), nil); d.body["invitacion"] != nil {
		t.Fatalf("revoked invite still shown: %s", d.raw)
	}
}

func TestNewInviteReplacesTheOldOne(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	old := e.invite(t, ana, id)
	fresh := e.invite(t, ana, id)
	if old == fresh {
		t.Fatal("same code twice")
	}
	if r := e.join(t, bea, old); r.status != http.StatusNotFound {
		t.Fatalf("join with replaced invite: %d, want 404", r.status)
	}
	e.mustStatus(t, e.join(t, bea, fresh), http.StatusOK)
}

func TestOnlyAdminsManageInvites(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)

	for _, m := range []string{"POST", "DELETE"} {
		if r := e.do(t, bea, m, famPath(id, "/invitacion"), nil); r.status != http.StatusForbidden {
			t.Errorf("%s invitacion as miembro: %d, want 403", m, r.status)
		}
	}
	if d := e.do(t, bea, "GET", famPath(id, ""), nil); d.body["invitacion"] != nil {
		t.Fatalf("miembro sees the invite: %s", d.raw)
	}
}

func TestInvitePageCarriesFamilyMeta(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	id := e.createFamily(t, ana, `Los "Ruiz" <script>`)
	code := e.invite(t, ana, id)

	r := e.mustStatus(t, e.do(t, 0, "GET", "/i/"+code, nil), http.StatusOK)
	if !strings.HasPrefix(r.header.Get("Content-Type"), "text/html") {
		t.Fatalf("content type %q", r.header.Get("Content-Type"))
	}
	for _, want := range []string{
		`<title>Únete a Los &#34;Ruiz&#34; &lt;script&gt; · Familista</title>`,
		`<meta property="og:title" content="Únete a Los &#34;Ruiz&#34; &lt;script&gt; · Familista">`,
		`<meta property="og:image" content="` + publicURL + `/og/familista.png">`,
		`<meta property="og:url" content="` + publicURL + `/i/` + code + `">`,
		`<meta name="robots" content="noindex">`,
		`<h1>join</h1>`,
	} {
		if !strings.Contains(r.raw, want) {
			t.Errorf("page lacks %s\n%s", want, r.raw)
		}
	}
	if strings.Contains(r.raw, "<script>") {
		t.Fatalf("family name not escaped:\n%s", r.raw)
	}
	if strings.Count(r.raw, "<title>") != 1 {
		t.Fatalf("want one <title>:\n%s", r.raw)
	}
}

func TestInvitePageForUnknownCodeIs404WithGenericMeta(t *testing.T) {
	e := newEnv(t)
	r := e.do(t, 0, "GET", "/i/AAAAAAAAAAAAAAAAAAAAAA", nil)
	if r.status != http.StatusNotFound || !strings.Contains(r.raw, "<h1>join</h1>") {
		t.Fatalf("status %d body %s", r.status, r.raw)
	}
	if !strings.Contains(r.raw, "<title>Únete a una familia · Familista</title>") {
		t.Fatalf("generic title lost:\n%s", r.raw)
	}
}

// --- Privacy: non-members get 404 everywhere ----------------------------------

func TestNonMemberGets404OnEveryFamilyAndPerfilResource(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	eve := e.cuenta(t, "eve@x.es", "Eve")
	id := e.createFamily(t, ana, "Ruiz")
	e.invite(t, ana, id)
	kid := e.mustStatus(t, e.do(t, ana, "POST", "/api/perfiles", map[string]string{"nombre": "Pilar"}), http.StatusCreated).num("id")
	anaPerfil := perfilID(member(t, e.do(t, ana, "GET", famPath(id, ""), nil), "Ana"))
	kidPath := "/api/perfiles/" + strconv.FormatInt(kid, 10)
	memberPath := famPath(id, "/miembros/"+strconv.FormatInt(anaPerfil, 10))

	cases := []struct {
		method, path string
		body         any
	}{
		{"GET", famPath(id, ""), nil},
		{"PATCH", famPath(id, ""), map[string]string{"nombre": "Mía"}},
		{"POST", famPath(id, "/invitacion"), nil},
		{"DELETE", famPath(id, "/invitacion"), nil},
		{"POST", famPath(id, "/salir"), nil},
		{"POST", famPath(id, "/perfiles"), map[string]int64{"perfilId": kid}},
		{"PATCH", memberPath, map[string]string{"rol": "miembro"}},
		{"DELETE", memberPath, nil},
		{"PATCH", kidPath, map[string]string{"nombre": "Otra"}},
		{"DELETE", kidPath, nil},
		{"GET", famPath(999, ""), nil},
	}
	for _, c := range cases {
		r := e.do(t, eve, c.method, c.path, c.body)
		if r.status != http.StatusNotFound {
			t.Errorf("eve %s %s: %d, want 404", c.method, c.path, r.status)
		}
		if strings.Contains(r.raw, "Ruiz") || strings.Contains(r.raw, "Pilar") {
			t.Errorf("eve %s %s leaks data: %s", c.method, c.path, r.raw)
		}
	}
	// Control: the same resources exist for Ana, so the 404s above are about
	// membership, not missing routes.
	e.mustStatus(t, e.do(t, ana, "GET", famPath(id, ""), nil), http.StatusOK)
	e.mustStatus(t, e.do(t, ana, "POST", famPath(id, "/perfiles"), map[string]int64{"perfilId": kid}), http.StatusOK)
	e.mustStatus(t, e.do(t, ana, "PATCH", kidPath, map[string]string{"nombre": "Pili"}), http.StatusOK)
	e.mustStatus(t, e.do(t, ana, "PATCH", famPath(id, ""), map[string]string{"nombre": "Ruiz Gil"}), http.StatusOK)
	// Eve's family list stays empty.
	if l := e.do(t, eve, "GET", "/api/familias", nil); len(l.list("familias")) != 0 {
		t.Fatalf("eve lists %s", l.raw)
	}
}

// --- Last admin ---------------------------------------------------------------

func TestLastAdminCannotLeaveOrBeDemoted(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)
	anaPerfil := perfilID(member(t, e.do(t, ana, "GET", famPath(id, ""), nil), "Ana"))
	anaMember := famPath(id, "/miembros/"+strconv.FormatInt(anaPerfil, 10))

	if r := e.do(t, ana, "POST", famPath(id, "/salir"), nil); r.status != http.StatusConflict || r.str("error") != "last_admin" {
		t.Fatalf("last admin leaves: %d %s", r.status, r.raw)
	}
	if r := e.do(t, ana, "PATCH", anaMember, map[string]string{"rol": "miembro"}); r.status != http.StatusConflict || r.str("error") != "last_admin" {
		t.Fatalf("last admin demotes self: %d %s", r.status, r.raw)
	}
	if r := e.do(t, ana, "DELETE", anaMember, nil); r.status != http.StatusConflict {
		t.Fatalf("last admin removes self: %d %s", r.status, r.raw)
	}
	if m := member(t, e.do(t, ana, "GET", famPath(id, ""), nil), "Ana"); m["rol"] != "admin" {
		t.Fatalf("ana lost admin: %v", m)
	}
}

func TestAdminHandsOverThenLeaves(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)
	d := e.do(t, ana, "GET", famPath(id, ""), nil)
	beaMember := famPath(id, "/miembros/"+strconv.FormatInt(perfilID(member(t, d, "Bea")), 10))

	// A miembro cannot promote anyone.
	if r := e.do(t, bea, "PATCH", beaMember, map[string]string{"rol": "admin"}); r.status != http.StatusForbidden {
		t.Fatalf("miembro promotes self: %d", r.status)
	}
	e.mustStatus(t, e.do(t, ana, "PATCH", beaMember, map[string]string{"rol": "admin"}), http.StatusOK)
	e.mustStatus(t, e.do(t, ana, "POST", famPath(id, "/salir"), nil), http.StatusNoContent)

	if r := e.do(t, ana, "GET", famPath(id, ""), nil); r.status != http.StatusNotFound {
		t.Fatalf("ana after leaving: %d, want 404", r.status)
	}
	d = e.mustStatus(t, e.do(t, bea, "GET", famPath(id, ""), nil), http.StatusOK)
	if n := len(d.list("miembros")); n != 1 || member(t, d, "Bea")["rol"] != "admin" {
		t.Fatalf("after hand-over: %s", d.raw)
	}
}

func TestSoleMemberLeavingDeletesTheFamily(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	id := e.createFamily(t, ana, "Ruiz")
	code := e.invite(t, ana, id)
	e.mustStatus(t, e.do(t, ana, "POST", famPath(id, "/salir"), nil), http.StatusNoContent)
	var n int
	e.db.QueryRow(`SELECT count(*) FROM familias WHERE id = ?`, id).Scan(&n)
	if n != 0 {
		t.Fatal("family survived its last member")
	}
	if r := e.do(t, 0, "GET", "/api/invitaciones/"+code, nil); r.status != http.StatusNotFound {
		t.Fatalf("invite of deleted family: %d", r.status)
	}
}

func TestConcurrentDemotionsKeepOneAdmin(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)
	d := e.do(t, ana, "GET", famPath(id, ""), nil)
	anaP, beaP := perfilID(member(t, d, "Ana")), perfilID(member(t, d, "Bea"))
	e.mustStatus(t, e.do(t, ana, "PATCH", famPath(id, "/miembros/"+strconv.FormatInt(beaP, 10)), map[string]string{"rol": "admin"}), http.StatusOK)

	// Both admins demote themselves at once: one must be refused.
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	for i, c := range []struct{ cuenta, perfil int64 }{{ana, anaP}, {bea, beaP}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			statuses[i] = e.do(t, c.cuenta, "PATCH", famPath(id, "/miembros/"+strconv.FormatInt(c.perfil, 10)), map[string]string{"rol": "miembro"}).status
		}()
	}
	wg.Wait()
	slices.Sort(statuses)
	if statuses[0] != http.StatusOK || statuses[1] != http.StatusConflict {
		t.Fatalf("statuses = %v, want one 200 and one 409", statuses)
	}
	var admins int
	e.db.QueryRow(`SELECT count(*) FROM miembros WHERE familia_id = ? AND rol = 'admin'`, id).Scan(&admins)
	if admins != 1 {
		t.Fatalf("admins = %d, want 1", admins)
	}
}

// --- Members and managed perfiles -------------------------------------------

func TestManagedPerfilJoinsAndLeavesWithItsManager(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)

	kid := e.mustStatus(t, e.do(t, bea, "POST", "/api/perfiles", map[string]string{"nombre": "Pilar"}), http.StatusCreated).num("id")
	e.mustStatus(t, e.do(t, bea, "POST", famPath(id, "/perfiles"), map[string]int64{"perfilId": kid}), http.StatusOK)

	d := e.mustStatus(t, e.do(t, ana, "GET", famPath(id, ""), nil), http.StatusOK)
	pilar := member(t, d, "Pilar")
	if pilar["gestionado"] != true || pilar["tuyo"] != false || pilar["gestor"] != "Bea" {
		t.Fatalf("managed member seen by ana = %v", pilar)
	}
	if m := member(t, e.do(t, bea, "GET", famPath(id, ""), nil), "Pilar"); m["tuyo"] != true {
		t.Fatalf("managed member seen by bea = %v", m)
	}
	// A managed perfil cannot be admin.
	if r := e.do(t, ana, "PATCH", famPath(id, "/miembros/"+strconv.FormatInt(kid, 10)), map[string]string{"rol": "admin"}); r.status != http.StatusBadRequest {
		t.Fatalf("promote managed perfil: %d, want 400", r.status)
	}
	// Ana cannot add Bea's perfil anywhere: not hers.
	if r := e.do(t, ana, "POST", famPath(id, "/perfiles"), map[string]int64{"perfilId": kid}); r.status != http.StatusNotFound {
		t.Fatalf("add someone else's perfil: %d, want 404", r.status)
	}

	e.mustStatus(t, e.do(t, bea, "POST", famPath(id, "/salir"), nil), http.StatusNoContent)
	d = e.mustStatus(t, e.do(t, ana, "GET", famPath(id, ""), nil), http.StatusOK)
	if n := len(d.list("miembros")); n != 1 {
		t.Fatalf("members after bea left = %s", d.raw)
	}
}

func TestAdminRemovesMemberAndTheirManagedPerfiles(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	cris := e.cuenta(t, "cris@x.es", "Cris")
	id := e.createFamily(t, ana, "Ruiz")
	code := e.invite(t, ana, id)
	e.mustStatus(t, e.join(t, bea, code), http.StatusOK)
	e.mustStatus(t, e.join(t, cris, code), http.StatusOK)
	kid := e.mustStatus(t, e.do(t, bea, "POST", "/api/perfiles", map[string]string{"nombre": "Pilar"}), http.StatusCreated).num("id")
	e.mustStatus(t, e.do(t, bea, "POST", famPath(id, "/perfiles"), map[string]int64{"perfilId": kid}), http.StatusOK)
	d := e.do(t, ana, "GET", famPath(id, ""), nil)
	beaMember := famPath(id, "/miembros/"+strconv.FormatInt(perfilID(member(t, d, "Bea")), 10))

	// A miembro cannot remove someone else.
	if r := e.do(t, cris, "DELETE", beaMember, nil); r.status != http.StatusForbidden {
		t.Fatalf("miembro removes other: %d, want 403", r.status)
	}
	e.mustStatus(t, e.do(t, ana, "DELETE", beaMember, nil), http.StatusNoContent)
	d = e.mustStatus(t, e.do(t, ana, "GET", famPath(id, ""), nil), http.StatusOK)
	if n := len(d.list("miembros")); n != 2 {
		t.Fatalf("after removing bea: %s", d.raw)
	}
	if r := e.do(t, bea, "GET", famPath(id, ""), nil); r.status != http.StatusNotFound {
		t.Fatalf("removed bea: %d, want 404", r.status)
	}
}

func TestManagerRemovesOwnManagedPerfilFromFamily(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)
	kid := e.mustStatus(t, e.do(t, bea, "POST", "/api/perfiles", map[string]string{"nombre": "Pilar"}), http.StatusCreated).num("id")
	e.mustStatus(t, e.do(t, bea, "POST", famPath(id, "/perfiles"), map[string]int64{"perfilId": kid}), http.StatusOK)
	e.mustStatus(t, e.do(t, bea, "DELETE", famPath(id, "/miembros/"+strconv.FormatInt(kid, 10)), nil), http.StatusNoContent)
	if n := len(e.do(t, ana, "GET", famPath(id, ""), nil).list("miembros")); n != 2 {
		t.Fatalf("members = %d, want 2", n)
	}
}

func TestPerfiles(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana.gil@x.es", "")
	l := e.mustStatus(t, e.do(t, ana, "GET", "/api/perfiles", nil), http.StatusOK)
	ps := l.list("perfiles")
	if len(ps) != 1 || ps[0]["propio"] != true || ps[0]["nombre"] != "ana.gil" {
		t.Fatalf("own perfil = %s", l.raw)
	}
	own := int64(ps[0]["id"].(float64))
	kid := e.mustStatus(t, e.do(t, ana, "POST", "/api/perfiles", map[string]string{"nombre": "Pilar"}), http.StatusCreated).num("id")
	e.mustStatus(t, e.do(t, ana, "PATCH", "/api/perfiles/"+strconv.FormatInt(own, 10), map[string]string{"nombre": "Ana"}), http.StatusOK)
	if r := e.do(t, ana, "DELETE", "/api/perfiles/"+strconv.FormatInt(own, 10), nil); r.status != http.StatusBadRequest {
		t.Fatalf("delete own perfil: %d, want 400", r.status)
	}
	e.mustStatus(t, e.do(t, ana, "DELETE", "/api/perfiles/"+strconv.FormatInt(kid, 10), nil), http.StatusNoContent)
	l = e.mustStatus(t, e.do(t, ana, "GET", "/api/perfiles", nil), http.StatusOK)
	if ps := l.list("perfiles"); len(ps) != 1 || ps[0]["nombre"] != "Ana" {
		t.Fatalf("after edits = %s", l.raw)
	}
}

// forget runs ForgetAccount and deletes the cuenta, as account deletion does.
func (e *env) forget(t *testing.T, cuenta int64) {
	t.Helper()
	ctx := context.Background()
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := familias.ForgetAccount(ctx, tx, cuenta); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM cuentas WHERE id = ?`, cuenta); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestDeletedAdminHandsOverToOldestMember(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	cai := e.cuenta(t, "cai@x.es", "Cai")
	id := e.createFamily(t, ana, "Ruiz")
	code := e.invite(t, ana, id)
	e.clock.Advance(time.Hour)
	e.mustStatus(t, e.join(t, bea, code), http.StatusOK)
	e.clock.Advance(time.Hour)
	e.mustStatus(t, e.join(t, cai, code), http.StatusOK)

	e.forget(t, ana)

	d := e.mustStatus(t, e.do(t, cai, "GET", famPath(id, ""), nil), http.StatusOK)
	if n := len(d.list("miembros")); n != 2 {
		t.Fatalf("members = %d, want 2: %s", n, d.raw)
	}
	if member(t, d, "Bea")["rol"] != "admin" || member(t, d, "Cai")["rol"] != "miembro" {
		t.Fatalf("after deleting the admin: %s", d.raw)
	}
}

func TestDeletedSoleMemberDeletesTheFamily(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	id := e.createFamily(t, ana, "Ruiz")
	e.forget(t, ana)
	var n int
	e.db.QueryRow(`SELECT count(*) FROM familias WHERE id = ?`, id).Scan(&n)
	if n != 0 {
		t.Fatal("family survived its last account")
	}
}

func TestMembersCarryTheirWishCount(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)

	d := e.mustStatus(t, e.do(t, bea, "GET", famPath(id, ""), nil), http.StatusOK)
	if m := member(t, d, "Ana"); m["deseos"] != float64(0) {
		t.Fatalf("empty carta count = %v, want 0 (%s)", m["deseos"], d.raw)
	}
	ana1 := perfilID(member(t, d, "Ana"))
	var oc int64
	if err := e.db.QueryRow(`INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (?, 'Lista general', '2026-01-01', 'grupo', 0) RETURNING id`, id).Scan(&oc); err != nil {
		t.Fatal(err)
	}
	for _, titulo := range []string{"Libro", "Bici"} {
		if _, err := e.db.Exec(`INSERT INTO deseos (perfil_id, ocasion_id, titulo, posicion, created_at, updated_at) VALUES (?, ?, ?, 0, 0, 0)`, ana1, oc, titulo); err != nil {
			t.Fatal(err)
		}
	}
	d = e.mustStatus(t, e.do(t, bea, "GET", famPath(id, ""), nil), http.StatusOK)
	if m := member(t, d, "Ana"); m["deseos"] != float64(2) {
		t.Errorf("Ana count = %v, want 2", m["deseos"])
	}
	if m := member(t, d, "Bea"); m["deseos"] != float64(0) {
		t.Errorf("Bea count = %v, want 0", m["deseos"])
	}

	// A wish in an occasion of another family is not part of this family's count.
	other := e.createFamily(t, ana, "Otra")
	var oc2 int64
	if err := e.db.QueryRow(`INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (?, 'Navidad', '2026-12-25', 'grupo', 0) RETURNING id`, other).Scan(&oc2); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`INSERT INTO deseos (perfil_id, ocasion_id, titulo, posicion, created_at, updated_at) VALUES (?, ?, 'Otro', 0, 0, 0)`, ana1, oc2); err != nil {
		t.Fatal(err)
	}
	d = e.mustStatus(t, e.do(t, bea, "GET", famPath(id, ""), nil), http.StatusOK)
	if m := member(t, d, "Ana"); m["deseos"] != float64(2) {
		t.Errorf("Ana count with a wish in another family = %v, want 2", m["deseos"])
	}
}

// --- Invite by email ---------------------------------------------------------

func invitePath(family int64) string { return famPath(family, "/invitacion/correo") }

func TestInviteByEmailSendsTheCurrentLink(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Familia Ruiz")
	code := e.invite(t, ana, id)
	e.mustStatus(t, e.join(t, bea, code), http.StatusOK)

	// Any member may invite, not only admins.
	if r := e.do(t, bea, "POST", invitePath(id), map[string]string{"email": "  Abuela@X.es "}); r.status != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; %s", r.status, r.raw)
	}
	sent := e.mail.messages()
	if len(sent) != 1 || sent[0].To != "abuela@x.es" {
		t.Fatalf("sent = %+v", sent)
	}
	m := sent[0]
	for _, want := range []string{publicURL + "/i/" + code, "Bea", "Familia Ruiz"} {
		if !strings.Contains(m.Text, want) {
			t.Errorf("text lacks %q:\n%s", want, m.Text)
		}
	}
	if !strings.Contains(m.HTML, publicURL+"/i/"+code) || !strings.Contains(m.Subject, "Familia Ruiz") {
		t.Errorf("html or subject incomplete: %q", m.Subject)
	}
	for _, part := range []string{m.Subject, m.Text, m.HTML} {
		if strings.Contains(strings.ToLower(part), "reserv") {
			t.Errorf("invitation mentions reservations: %q", part)
		}
	}
	// The link in the email is the one that is still current: no new invite was made.
	if got := e.do(t, ana, "GET", famPath(id, ""), nil).body["invitacion"].(map[string]any)["code"]; got != code {
		t.Errorf("current invite changed to %v", got)
	}
}

func TestInviteByEmailCreatesAnInviteWhenNoneIsActive(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	id := e.createFamily(t, ana, "Ruiz")
	if r := e.do(t, ana, "POST", invitePath(id), map[string]string{"email": "tio@x.es"}); r.status != http.StatusNoContent {
		t.Fatalf("status = %d; %s", r.status, r.raw)
	}
	inv, _ := e.do(t, ana, "GET", famPath(id, ""), nil).body["invitacion"].(map[string]any)
	if inv == nil {
		t.Fatal("no invitation was created")
	}
	sent := e.mail.messages()
	if len(sent) != 1 || !strings.Contains(sent[0].Text, inv["url"].(string)) {
		t.Fatalf("mail does not carry the new invite link: %+v", sent)
	}
}

func TestInviteByEmailAccess(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	cai := e.cuenta(t, "cai@x.es", "Cai")
	id := e.createFamily(t, ana, "Ruiz")
	body := map[string]string{"email": "tio@x.es"}
	if r := e.do(t, 0, "POST", invitePath(id), body); r.status != http.StatusUnauthorized {
		t.Errorf("signed out = %d, want 401", r.status)
	}
	if r := e.do(t, cai, "POST", invitePath(id), body); r.status != http.StatusNotFound {
		t.Errorf("non-member = %d, want 404", r.status)
	}
	if n := len(e.mail.messages()); n != 0 {
		t.Errorf("%d emails sent without access", n)
	}
}

func TestInviteByEmailValidatesTheAddress(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	id := e.createFamily(t, ana, "Ruiz")
	for _, addr := range []string{"", "  ", "sin-arroba", "a@b", "Ana <ana@x.es>", "a@x.es\r\nBcc: z@x.es", "a b@x.es", strings.Repeat("a", 250) + "@x.es"} {
		if r := e.do(t, ana, "POST", invitePath(id), map[string]string{"email": addr}); r.status != http.StatusBadRequest {
			t.Errorf("email %q: status %d, want 400", addr, r.status)
		}
	}
	if r := e.do(t, ana, "POST", invitePath(id), nil); r.status != http.StatusBadRequest {
		t.Errorf("no body: status %d, want 400", r.status)
	}
	if n := len(e.mail.messages()); n != 0 {
		t.Errorf("%d emails sent for invalid input", n)
	}
}

func TestInviteByEmailIsRateLimitedPerCuenta(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)
	for i := 0; i < familias.EmailInvitesPerHour; i++ {
		if r := e.do(t, ana, "POST", invitePath(id), map[string]string{"email": "p" + strconv.Itoa(i) + "@x.es"}); r.status != http.StatusNoContent {
			t.Fatalf("invite %d: %d", i, r.status)
		}
	}
	r := e.do(t, ana, "POST", invitePath(id), map[string]string{"email": "mas@x.es"})
	if r.status != http.StatusTooManyRequests || r.header.Get("Retry-After") == "" {
		t.Fatalf("over the limit: %d retry-after=%q", r.status, r.header.Get("Retry-After"))
	}
	if r := e.do(t, bea, "POST", invitePath(id), map[string]string{"email": "mas@x.es"}); r.status != http.StatusNoContent {
		t.Errorf("another cuenta was limited: %d", r.status)
	}
	e.clock.Advance(61 * time.Minute)
	if r := e.do(t, ana, "POST", invitePath(id), map[string]string{"email": "mas@x.es"}); r.status != http.StatusNoContent {
		t.Errorf("after the window: %d", r.status)
	}
}

func TestInviteByEmailIsRateLimitedPerRecipient(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)
	for i, addr := range []string{"victima@x.es", "Victima@x.es", "victima+" + "a@x.es"} {
		if r := e.do(t, ana, "POST", invitePath(id), map[string]string{"email": addr}); r.status != http.StatusNoContent {
			t.Fatalf("invite %d to %q: %d", i, addr, r.status)
		}
	}
	for _, c := range []int64{ana, bea} {
		r := e.do(t, c, "POST", invitePath(id), map[string]string{"email": "victima+b@x.es"})
		if r.status != http.StatusTooManyRequests || r.header.Get("Retry-After") == "" {
			t.Errorf("cuenta %d over the recipient limit: %d retry-after=%q", c, r.status, r.header.Get("Retry-After"))
		}
	}
	if n := len(e.mail.messages()); n != 3 {
		t.Errorf("emails sent = %d, want 3", n)
	}
	if r := e.do(t, ana, "POST", invitePath(id), map[string]string{"email": "otra@x.es"}); r.status != http.StatusNoContent {
		t.Errorf("another recipient: %d", r.status)
	}
	e.clock.Advance(25 * time.Hour)
	if r := e.do(t, ana, "POST", invitePath(id), map[string]string{"email": "victima@x.es"}); r.status != http.StatusNoContent {
		t.Errorf("after the window: %d", r.status)
	}
}

func TestInviteByEmailReportsADeliveryFailure(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	id := e.createFamily(t, ana, "Ruiz")
	e.mail.fail = true
	if r := e.do(t, ana, "POST", invitePath(id), map[string]string{"email": "tio@x.es"}); r.status != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", r.status)
	}
}

// seedAmigo inserts an amigo occasion in a family with the given perfiles as
// participants; drawn also writes the draw.
func (e *env) seedAmigo(t *testing.T, familia int64, drawn bool, perfiles ...int64) int64 {
	t.Helper()
	res, err := e.db.Exec(`INSERT INTO ocasiones (familia_id, nombre, fecha, created_at, tipo) VALUES (?, 'AI', '2026-12-24', 0, 'amigo')`, familia)
	if err != nil {
		t.Fatal(err)
	}
	oid, _ := res.LastInsertId()
	for _, p := range perfiles {
		if _, err := e.db.Exec(`INSERT INTO amigo_participantes (ocasion_id, perfil_id) VALUES (?, ?)`, oid, p); err != nil {
			t.Fatal(err)
		}
	}
	if drawn {
		if _, err := e.db.Exec(`INSERT INTO amigo_sorteos (ocasion_id, at) VALUES (?, 0)`, oid); err != nil {
			t.Fatal(err)
		}
		for i, p := range perfiles {
			next := perfiles[(i+1)%len(perfiles)]
			if _, err := e.db.Exec(`INSERT INTO amigo_parejas (ocasion_id, da_perfil_id, recibe_perfil_id) VALUES (?, ?, ?)`, oid, p, next); err != nil {
				t.Fatal(err)
			}
		}
	}
	return oid
}

func (e *env) ownPerfil(t *testing.T, cuenta int64) int64 {
	t.Helper()
	var id int64
	if err := e.db.QueryRow(`SELECT id FROM perfiles WHERE cuenta_id = ? AND propio = 1`, cuenta).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (e *env) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestLeavingDropsUndrawnParticipationAndReservations(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)
	pa, pb := e.ownPerfil(t, ana), e.ownPerfil(t, bea)
	open := e.seedAmigo(t, id, false, pa, pb)
	drawn := e.seedAmigo(t, id, true, pa, pb)
	res, err := e.db.Exec(`INSERT INTO deseos (perfil_id, ocasion_id, titulo, posicion, created_at, updated_at) VALUES (?, ?, 'Libro', 0, 0, 0)`, pa, open)
	if err != nil {
		t.Fatal(err)
	}
	deseo, _ := res.LastInsertId()
	if _, err := e.db.Exec(`INSERT INTO reservas (deseo_id, cuenta_id, created_at) VALUES (?, ?, 0)`, deseo, bea); err != nil {
		t.Fatal(err)
	}

	e.mustStatus(t, e.do(t, bea, "DELETE", famPath(id, "/miembros/"+strconv.FormatInt(pb, 10)), nil), http.StatusNoContent)

	if n := e.count(t, `SELECT count(*) FROM amigo_participantes WHERE ocasion_id = ? AND perfil_id = ?`, open, pb); n != 0 {
		t.Fatal("bea still participates in the undrawn occasion")
	}
	if n := e.count(t, `SELECT count(*) FROM amigo_participantes WHERE ocasion_id = ? AND perfil_id = ?`, drawn, pb); n != 1 {
		t.Fatal("a drawn occasion lost its participant")
	}
	if n := e.count(t, `SELECT count(*) FROM reservas`); n != 0 {
		t.Fatal("bea's reservation survived her leaving")
	}
}

func TestDeletingPerfilInDrawnAmigoResetsTheDraw(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)
	kid := e.mustStatus(t, e.do(t, ana, "POST", "/api/perfiles", map[string]string{"nombre": "Pilar"}), http.StatusCreated).num("id")
	oid := e.seedAmigo(t, id, true, e.ownPerfil(t, ana), e.ownPerfil(t, bea), kid)
	other := e.seedAmigo(t, id, true, e.ownPerfil(t, ana), e.ownPerfil(t, bea))

	e.mustStatus(t, e.do(t, ana, "DELETE", "/api/perfiles/"+strconv.FormatInt(kid, 10), nil), http.StatusNoContent)

	if n := e.count(t, `SELECT count(*) FROM amigo_sorteos WHERE ocasion_id = ?`, oid); n != 0 {
		t.Fatal("draw survived the deletion of a participant")
	}
	if n := e.count(t, `SELECT count(*) FROM amigo_parejas WHERE ocasion_id = ?`, oid); n != 0 {
		t.Fatal("pairs survived the deletion of a participant")
	}
	if e.count(t, `SELECT count(*) FROM amigo_parejas WHERE ocasion_id = ?`, other) != 2 {
		t.Fatal("an unrelated draw was touched")
	}
}

func TestDeletingAccountInDrawnAmigoResetsTheDraw(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	id := e.createFamily(t, ana, "Ruiz")
	e.mustStatus(t, e.join(t, bea, e.invite(t, ana, id)), http.StatusOK)
	oid := e.seedAmigo(t, id, true, e.ownPerfil(t, ana), e.ownPerfil(t, bea))

	e.forget(t, bea)

	if e.count(t, `SELECT count(*) FROM amigo_sorteos WHERE ocasion_id = ?`, oid) != 0 ||
		e.count(t, `SELECT count(*) FROM amigo_parejas WHERE ocasion_id = ?`, oid) != 0 {
		t.Fatal("draw survived the deletion of a participant's account")
	}
}

func TestRemovingManagedPerfilDropsUndrawnParticipation(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	id := e.createFamily(t, ana, "Ruiz")
	kid := e.mustStatus(t, e.do(t, ana, "POST", "/api/perfiles", map[string]string{"nombre": "Pilar"}), http.StatusCreated).num("id")
	e.mustStatus(t, e.do(t, ana, "POST", famPath(id, "/perfiles"), map[string]int64{"perfilId": kid}), http.StatusOK)
	pa := e.ownPerfil(t, ana)
	open := e.seedAmigo(t, id, false, pa, kid)

	e.mustStatus(t, e.do(t, ana, "DELETE", famPath(id, "/miembros/"+strconv.FormatInt(kid, 10)), nil), http.StatusNoContent)

	if n := e.count(t, `SELECT count(*) FROM amigo_participantes WHERE ocasion_id = ? AND perfil_id = ?`, open, kid); n != 0 {
		t.Fatal("a perfil taken out of the family still participates in the undrawn occasion")
	}
}

// seedCumple inserts a birthday occasion about perfil, with a wish on it.
func (e *env) seedCumple(t *testing.T, familia, perfil int64) int64 {
	t.Helper()
	res, err := e.db.Exec(`INSERT INTO ocasiones (familia_id, nombre, fecha, anual, perfil_id, created_at, tipo) VALUES (?, 'Cumple', '2027-01-01', 1, ?, 0, 'cumple')`, familia, perfil)
	if err != nil {
		t.Fatal(err)
	}
	oid, _ := res.LastInsertId()
	if _, err := e.db.Exec(`INSERT INTO deseos (perfil_id, ocasion_id, titulo, posicion, created_at, updated_at) VALUES (?, ?, 'Libro', 0, 0, 0)`, perfil, oid); err != nil {
		t.Fatal(err)
	}
	return oid
}

func TestLeavingOrRemovalDeletesTheBirthdaysOfThePerfilesThatLeave(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	cris := e.cuenta(t, "cris@x.es", "Cris")
	id := e.createFamily(t, ana, "Ruiz")
	code := e.invite(t, ana, id)
	e.mustStatus(t, e.join(t, bea, code), http.StatusOK)
	e.mustStatus(t, e.join(t, cris, code), http.StatusOK)
	kid := e.mustStatus(t, e.do(t, bea, "POST", "/api/perfiles", map[string]string{"nombre": "Pilar"}), http.StatusCreated).num("id")
	e.mustStatus(t, e.do(t, bea, "POST", famPath(id, "/perfiles"), map[string]int64{"perfilId": kid}), http.StatusOK)
	anaBday := e.seedCumple(t, id, e.ownPerfil(t, ana))
	beaBday := e.seedCumple(t, id, e.ownPerfil(t, bea))
	kidBday := e.seedCumple(t, id, kid)
	crisBday := e.seedCumple(t, id, e.ownPerfil(t, cris))
	exists := func(oid int64) bool { return e.count(t, `SELECT count(*) FROM ocasiones WHERE id = ?`, oid) == 1 }

	e.mustStatus(t, e.do(t, bea, "DELETE", famPath(id, "/miembros/"+strconv.FormatInt(kid, 10)), nil), http.StatusNoContent)
	if exists(kidBday) || !exists(beaBday) {
		t.Errorf("removing a managed perfil: its cumple exists = %v, its manager's = %v", exists(kidBday), exists(beaBday))
	}
	e.mustStatus(t, e.do(t, bea, "POST", famPath(id, "/salir"), nil), http.StatusNoContent)
	if exists(beaBday) {
		t.Error("the cumple of an account that left is still there")
	}
	e.mustStatus(t, e.do(t, ana, "DELETE", famPath(id, "/miembros/"+strconv.FormatInt(e.ownPerfil(t, cris), 10)), nil), http.StatusNoContent)
	if exists(crisBday) {
		t.Error("the cumple of a removed account is still there")
	}
	if !exists(anaBday) {
		t.Error("the cumple of a remaining member was deleted")
	}
	if n := e.count(t, `SELECT count(*) FROM deseos WHERE ocasion_id IN (?, ?, ?)`, beaBday, kidBday, crisBday); n != 0 {
		t.Errorf("%d wishes outlive their cumple", n)
	}
}

// --- Caps per account --------------------------------------------------------

func TestFamilyCapOnCreateAndJoin(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	bea := e.cuenta(t, "bea@x.es", "Bea")
	first := e.createFamily(t, ana, "F0")
	for i := 1; i < familias.MaxFamilias; i++ {
		e.createFamily(t, ana, "F"+strconv.Itoa(i))
	}
	r := e.do(t, ana, "POST", "/api/familias", map[string]string{"nombre": "Una más"})
	if r.status != http.StatusConflict || r.str("error") != "too_many_families" {
		t.Fatalf("create over the cap: %d %s", r.status, r.raw)
	}

	other := e.createFamily(t, bea, "De Bea")
	code := e.invite(t, bea, other)
	if r := e.join(t, ana, code); r.status != http.StatusConflict || r.str("error") != "too_many_families" {
		t.Fatalf("join over the cap: %d %s", r.status, r.raw)
	}

	// Rejoining a family she is already in is not a new membership.
	e.mustStatus(t, e.join(t, ana, e.invite(t, ana, first)), http.StatusOK)

	// Leaving one frees a slot.
	e.mustStatus(t, e.do(t, ana, "POST", famPath(first, "/salir"), nil), http.StatusNoContent)
	e.mustStatus(t, e.join(t, ana, code), http.StatusOK)
}

func TestManagedPerfilCap(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es", "Ana")
	for i := 0; i < familias.MaxPerfilesGestionados; i++ {
		e.mustStatus(t, e.do(t, ana, "POST", "/api/perfiles", map[string]string{"nombre": "P" + strconv.Itoa(i)}), http.StatusCreated)
	}
	r := e.do(t, ana, "POST", "/api/perfiles", map[string]string{"nombre": "Otro"})
	if r.status != http.StatusConflict || r.str("error") != "too_many_perfiles" {
		t.Fatalf("create over the cap: %d %s", r.status, r.raw)
	}
	bea := e.cuenta(t, "bea@x.es", "Bea")
	e.mustStatus(t, e.do(t, bea, "POST", "/api/perfiles", map[string]string{"nombre": "Suyo"}), http.StatusCreated)
}

func TestFamilyListCarriesTheNextOccasion(t *testing.T) {
	e := newEnv(t, func(c *familias.Config) {
		c.Proxima = func(_ context.Context, familiaID int64) (any, error) {
			return map[string]any{"nombre": "Reyes", "familia": familiaID}, nil
		}
	})
	ana := e.cuenta(t, "ana@x.es", "Ana")
	id := e.createFamily(t, ana, "Familia Ruiz")
	fam := e.mustStatus(t, e.do(t, ana, "GET", "/api/familias", nil), http.StatusOK).list("familias")[0]
	next, _ := fam["proxima"].(map[string]any)
	if next["nombre"] != "Reyes" || next["familia"] != float64(id) {
		t.Errorf("proxima = %v", fam["proxima"])
	}
}
