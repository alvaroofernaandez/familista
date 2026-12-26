package reservas_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/alvaroofernaandez/familista/internal/db"
	"github.com/alvaroofernaandez/familista/internal/listas"
	"github.com/alvaroofernaandez/familista/internal/mail"
	"github.com/alvaroofernaandez/familista/internal/reservas"
)

const testCuenta = "X-Test-Cuenta"

type outbox struct {
	mu   sync.Mutex
	sent []mail.Message
}

func (o *outbox) Send(_ context.Context, m mail.Message) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if m.To == "" {
		return errors.New("no recipient")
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
	h   http.Handler
	db  *db.DB
	svc *reservas.Service
	out *outbox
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
	e := &env{db: d, out: &outbox{}}
	cuentaOf := func(r *http.Request) (int64, bool) {
		id, err := strconv.ParseInt(r.Header.Get(testCuenta), 10, 64)
		return id, err == nil
	}
	e.svc = reservas.New(d, func(_ http.ResponseWriter, r *http.Request) (reservas.Viewer, bool) {
		id, ok := cuentaOf(r)
		return reservas.Viewer{CuentaID: id}, ok
	}, e.out, reservas.Config{PublicURL: "https://familista.test"})
	cartas := listas.New(d, func(_ http.ResponseWriter, r *http.Request) (listas.Viewer, bool) {
		id, ok := cuentaOf(r)
		return listas.Viewer{CuentaID: id}, ok
	}, listas.Config{WillDelete: e.svc.WillDeleteDeseo})
	mux := http.NewServeMux()
	e.svc.Routes(mux)
	cartas.Routes(mux)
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

func (e *env) cuenta(t *testing.T, name string) int64 {
	return e.exec(t, `INSERT INTO cuentas (email, name, created_at) VALUES (?, ?, 0)`, strings.ToLower(name)+"@x.es", name)
}

func (e *env) perfil(t *testing.T, cuenta int64, nombre string, propio bool) int64 {
	return e.exec(t, `INSERT INTO perfiles (cuenta_id, nombre, propio, created_at) VALUES (?, ?, ?, 0)`, cuenta, nombre, propio)
}

func (e *env) familia(t *testing.T, perfiles ...int64) {
	f := e.exec(t, `INSERT INTO familias (nombre, created_at) VALUES ('F', 0)`)
	for _, p := range perfiles {
		e.exec(t, `INSERT INTO miembros (familia_id, perfil_id, joined_at) VALUES (?, ?, 0)`, f, p)
	}
}

// general is the "Lista general" occasion of the first family of the perfil,
// created on first use.
func (e *env) general(t *testing.T, perfil int64) int64 {
	t.Helper()
	var fam int64
	if err := e.db.QueryRow(`SELECT min(familia_id) FROM miembros WHERE perfil_id = ?`, perfil).Scan(&fam); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := e.db.QueryRow(`SELECT id FROM ocasiones WHERE familia_id = ? AND nombre = 'Lista general'`, fam).Scan(&id); err == nil {
		return id
	}
	return e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (?, 'Lista general', '2026-01-01', 'grupo', 0)`, fam)
}

func (e *env) deseo(t *testing.T, perfil int64, titulo string) int64 {
	return e.exec(t, `INSERT INTO deseos (perfil_id, ocasion_id, titulo, posicion, created_at, updated_at)
		VALUES (?, ?, ?, (SELECT count(*) FROM deseos WHERE perfil_id = ?), 0, 0)`, perfil, e.general(t, perfil), titulo, perfil)
}

type resp struct {
	status int
	raw    string
}

func (e *env) do(t *testing.T, cuenta int64, method, path string) resp {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if cuenta != 0 {
		req.Header.Set(testCuenta, strconv.FormatInt(cuenta, 10))
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return resp{status: w.Code, raw: w.Body.String()}
}

func (r resp) reservas() map[int64]bool { // deseo -> reserved by the viewer
	var body struct {
		Reservas []struct {
			Deseo int64 `json:"deseo"`
			PorTi bool  `json:"porTi"`
		} `json:"reservas"`
	}
	json.Unmarshal([]byte(r.raw), &body)
	out := map[int64]bool{}
	for _, x := range body.Reservas {
		out[x.Deseo] = x.PorTi
	}
	return out
}

func id(n int64) string { return strconv.FormatInt(n, 10) }

// listPath and cartaPath address the perfil in its "Lista general"; a perfil in no
// family gets an occasion that does not exist.
func (e *env) scope(t *testing.T, p int64) string {
	t.Helper()
	var fam int64
	if err := e.db.QueryRow(`SELECT min(familia_id) FROM miembros WHERE perfil_id = ?`, p).Scan(&fam); err != nil || fam == 0 {
		return "/api/ocasiones/999999/perfiles/" + id(p)
	}
	return "/api/ocasiones/" + id(e.general(t, p)) + "/perfiles/" + id(p)
}
func (e *env) listPath(t *testing.T, p int64) string  { return e.scope(t, p) + "/reservas" }
func (e *env) cartaPath(t *testing.T, p int64) string { return e.scope(t, p) + "/carta" }
func reservaPath(d int64) string                      { return "/api/deseos/" + id(d) + "/reserva" }
func deseoPath(d int64) string                        { return "/api/deseos/" + id(d) }

// world: Ana owns a carta and manages Abuela's; Bea, Cai and Dan share the
// family; Eva shares nothing.
type world struct {
	ana, bea, cai, dan, eva int64
	anaP, beaP, abuelaP     int64
	deseoAna, deseoAbuela   int64
}

func newWorld(t *testing.T, e *env) world {
	w := world{}
	w.ana, w.bea, w.cai, w.dan, w.eva = e.cuenta(t, "Ana"), e.cuenta(t, "Bea"), e.cuenta(t, "Cai"), e.cuenta(t, "Dan"), e.cuenta(t, "Eva")
	w.anaP, w.beaP = e.perfil(t, w.ana, "Ana", true), e.perfil(t, w.bea, "Bea", true)
	caiP, danP := e.perfil(t, w.cai, "Cai", true), e.perfil(t, w.dan, "Dan", true)
	e.perfil(t, w.eva, "Eva", true)
	w.abuelaP = e.perfil(t, w.ana, "Abuela", false)
	e.familia(t, w.anaP, w.beaP, caiP, danP, w.abuelaP)
	w.deseoAna = e.deseo(t, w.anaP, "Bicicleta")
	w.deseoAbuela = e.deseo(t, w.abuelaP, "Chal")
	return w
}

// THE privacy test (D23): whoever owns or manages a carta gets byte-identical
// answers whether or not a deseo is reserved, and is never emailed.
func TestHolderAndManagerNeverLearnAboutReservations(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	spare := e.deseo(t, w.anaP, "Libro") // stays unreserved all along
	spareAbuela := e.deseo(t, w.abuelaP, "Bufanda")

	holderView := func() []string {
		var out []string
		for _, p := range []struct {
			method, path string
		}{
			{"GET", e.cartaPath(t, w.anaP)}, {"GET", e.cartaPath(t, w.abuelaP)},
			{"GET", e.listPath(t, w.anaP)}, {"GET", e.listPath(t, w.abuelaP)},
			{"POST", reservaPath(w.deseoAna)}, {"DELETE", reservaPath(w.deseoAna)},
			{"POST", reservaPath(w.deseoAbuela)}, {"DELETE", reservaPath(w.deseoAbuela)},
		} {
			r := e.do(t, w.ana, p.method, p.path)
			out = append(out, p.method+" "+p.path+" -> "+strconv.Itoa(r.status)+" "+r.raw)
		}
		return out
	}
	before := holderView()

	// The holder's refusals do not depend on the reservation state either.
	for _, m := range []string{"POST", "DELETE"} {
		a := e.do(t, w.ana, m, reservaPath(w.deseoAna))
		b := e.do(t, w.ana, m, reservaPath(spare))
		if a.status != b.status || a.raw != b.raw {
			t.Errorf("%s answers differ by state: %d %q vs %d %q", m, a.status, a.raw, b.status, b.raw)
		}
		if m == "POST" && a.status != http.StatusForbidden {
			t.Errorf("holder reserving = %d, want 403", a.status)
		}
	}

	for _, d := range []int64{w.deseoAna, w.deseoAbuela} {
		if r := e.do(t, w.bea, "POST", reservaPath(d)); r.status != http.StatusCreated {
			t.Fatalf("reserve %d = %d %s", d, r.status, r.raw)
		}
	}
	e.svc.Wait()

	after := holderView()
	for i := range before {
		if before[i] != after[i] {
			t.Errorf("holder response changed after a reservation:\n before %s\n after  %s", before[i], after[i])
		}
	}
	for _, line := range after {
		for _, leak := range []string{"Bea", "bea@x.es", "reserv", "porTi"} {
			if strings.Contains(line, leak) && !strings.Contains(line, "-> 403") {
				t.Errorf("holder response mentions %q: %s", leak, line)
			}
		}
	}
	if n := len(e.out.to("ana@x.es")); n != 0 {
		t.Errorf("holder/manager got %d emails after a reservation", n)
	}

	// Deleting a reserved deseo: same answer as for an unreserved one, and
	// the holder still hears nothing.
	del := e.do(t, w.ana, "DELETE", deseoPath(w.deseoAna))
	delSpare := e.do(t, w.ana, "DELETE", deseoPath(spare))
	delAbuela := e.do(t, w.ana, "DELETE", deseoPath(w.deseoAbuela))
	delSpareAbuela := e.do(t, w.ana, "DELETE", deseoPath(spareAbuela))
	e.svc.Wait()
	for _, r := range []resp{del, delSpare, delAbuela, delSpareAbuela} {
		if r.status != http.StatusNoContent || r.raw != "" {
			t.Errorf("holder delete = %d %q, want identical 204", r.status, r.raw)
		}
	}
	if n := len(e.out.to("ana@x.es")); n != 0 {
		t.Errorf("holder/manager got %d emails after deleting reserved deseos", n)
	}
	for _, m := range e.out.sent {
		if m.To != "bea@x.es" {
			t.Errorf("unexpected email to %s", m.To)
		}
	}
}

func TestMembersSeeReservedAndOwnReservation(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	other := e.deseo(t, w.anaP, "Libro")

	if got := e.do(t, w.bea, "GET", e.listPath(t, w.anaP)); got.status != http.StatusOK || len(got.reservas()) != 0 {
		t.Fatalf("empty list = %d %s", got.status, got.raw)
	}
	if r := e.do(t, w.bea, "POST", reservaPath(w.deseoAna)); r.status != http.StatusCreated {
		t.Fatalf("reserve = %d %s", r.status, r.raw)
	}
	e.svc.Wait()

	if got := e.do(t, w.bea, "GET", e.listPath(t, w.anaP)).reservas(); len(got) != 1 || !got[w.deseoAna] {
		t.Errorf("reserver sees %v, want own reservation", got)
	}
	if got := e.do(t, w.cai, "GET", e.listPath(t, w.anaP)).reservas(); len(got) != 1 || got[w.deseoAna] {
		t.Errorf("other member sees %v, want reserved but not theirs", got)
	}
	if r := e.do(t, w.cai, "POST", reservaPath(other)); r.status != http.StatusCreated {
		t.Errorf("a second deseo is reservable by someone else, got %d", r.status)
	}

	mails := e.out.to("bea@x.es")
	if len(mails) != 1 || !strings.Contains(mails[0].Text, "Bicicleta") || !strings.Contains(mails[0].Text, "Ana") {
		t.Fatalf("confirmation = %+v", mails)
	}
	if !strings.Contains(mails[0].Text, "https://familista.test/familia?id=") {
		t.Errorf("confirmation lacks the family link: %s", mails[0].Text)
	}
}

func TestSecondReservationIsRejected(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	if r := e.do(t, w.bea, "POST", reservaPath(w.deseoAna)); r.status != http.StatusCreated {
		t.Fatalf("first = %d", r.status)
	}
	if r := e.do(t, w.cai, "POST", reservaPath(w.deseoAna)); r.status != http.StatusConflict {
		t.Errorf("second by another = %d, want 409", r.status)
	}
	if r := e.do(t, w.bea, "POST", reservaPath(w.deseoAna)); r.status != http.StatusConflict {
		t.Errorf("repeat by the reserver = %d, want 409", r.status)
	}
	e.svc.Wait()
	if n := e.out.count(); n != 1 {
		t.Errorf("%d emails, want only the first confirmation", n)
	}
}

func TestConcurrentReservationsLeaveOne(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	reservers := []int64{w.bea, w.cai, w.dan}
	var wg sync.WaitGroup
	var mu sync.Mutex
	created, conflict := 0, 0
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := e.do(t, reservers[i%len(reservers)], "POST", reservaPath(w.deseoAna))
			mu.Lock()
			defer mu.Unlock()
			switch r.status {
			case http.StatusCreated:
				created++
			case http.StatusConflict:
				conflict++
			}
		}()
	}
	wg.Wait()
	e.svc.Wait()
	if created != 1 || conflict != 11 {
		t.Errorf("created %d, conflict %d; want 1 and 11", created, conflict)
	}
	var n int
	e.db.QueryRow(`SELECT count(*) FROM reservas WHERE deseo_id = ?`, w.deseoAna).Scan(&n)
	if n != 1 || e.out.count() != 1 {
		t.Errorf("%d rows, %d emails; want 1 and 1", n, e.out.count())
	}
}

func TestOnlyTheReserverReleases(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	e.do(t, w.bea, "POST", reservaPath(w.deseoAna))

	if r := e.do(t, w.cai, "DELETE", reservaPath(w.deseoAna)); r.status != http.StatusForbidden {
		t.Errorf("release by another member = %d, want 403", r.status)
	}
	if got := e.do(t, w.cai, "GET", e.listPath(t, w.anaP)).reservas(); len(got) != 1 {
		t.Errorf("reservation was released by a stranger: %v", got)
	}
	if r := e.do(t, w.bea, "DELETE", reservaPath(w.deseoAna)); r.status != http.StatusNoContent {
		t.Errorf("release by the reserver = %d, want 204", r.status)
	}
	if r := e.do(t, w.bea, "DELETE", reservaPath(w.deseoAna)); r.status != http.StatusNotFound {
		t.Errorf("release of a free deseo = %d, want 404", r.status)
	}
	if r := e.do(t, w.cai, "POST", reservaPath(w.deseoAna)); r.status != http.StatusCreated {
		t.Errorf("reserve after release = %d, want 201", r.status)
	}
}

func TestOutsidersGet404(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	e.do(t, w.bea, "POST", reservaPath(w.deseoAna))
	for _, c := range []struct{ m, p string }{
		{"GET", e.listPath(t, w.anaP)}, {"POST", reservaPath(w.deseoAna)}, {"DELETE", reservaPath(w.deseoAna)},
		{"POST", reservaPath(w.deseoAna + 99)}, {"GET", e.listPath(t, w.anaP+99)},
	} {
		if r := e.do(t, w.eva, c.m, c.p); r.status != http.StatusNotFound {
			t.Errorf("outsider %s %s = %d, want 404", c.m, c.p, r.status)
		}
	}
	if r := e.do(t, 0, "POST", reservaPath(w.deseoAna)); r.status != http.StatusUnauthorized {
		t.Errorf("anonymous = %d, want 401", r.status)
	}
}

func TestDeletingAReservedDeseoTellsOnlyTheReserver(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	e.do(t, w.bea, "POST", reservaPath(w.deseoAna))
	e.svc.Wait()
	if r := e.do(t, w.ana, "DELETE", deseoPath(w.deseoAna)); r.status != http.StatusNoContent {
		t.Fatalf("delete = %d", r.status)
	}
	e.svc.Wait()
	mails := e.out.to("bea@x.es")
	if len(mails) != 2 || !strings.Contains(mails[1].Text, "Bicicleta") {
		t.Fatalf("reserver emails = %+v", mails)
	}
	if e.out.count() != 2 {
		t.Errorf("%d emails, want confirmation + removal only", e.out.count())
	}
	var n int
	e.db.QueryRow(`SELECT count(*) FROM reservas`).Scan(&n)
	if n != 0 {
		t.Errorf("%d reservations survive their deseo", n)
	}
}

func TestDeletingAnUnreservedDeseoSendsNothing(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	e.do(t, w.ana, "DELETE", deseoPath(w.deseoAna))
	e.svc.Wait()
	if e.out.count() != 0 {
		t.Errorf("%d emails, want none", e.out.count())
	}
}

func TestDeletingTheReserverCuentaFreesTheDeseo(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	e.do(t, w.bea, "POST", reservaPath(w.deseoAna))
	e.exec(t, `DELETE FROM cuentas WHERE id = ?`, w.bea)
	var n int
	e.db.QueryRow(`SELECT count(*) FROM reservas`).Scan(&n)
	if n != 0 {
		t.Errorf("%d reservations survive their cuenta", n)
	}
	if r := e.do(t, w.cai, "POST", reservaPath(w.deseoAna)); r.status != http.StatusCreated {
		t.Errorf("reserve after the reserver left = %d, want 201", r.status)
	}
}

// --- Occasions -----------------------------------------------------------------

func listIn(o, p int64) string { return "/api/ocasiones/" + id(o) + "/perfiles/" + id(p) + "/reservas" }

// occasion inserts a group occasion in the family of the perfil, or a
// birthday when about is not zero.
func (e *env) occasion(t *testing.T, perfil int64, name string, about int64) int64 {
	t.Helper()
	var fam int64
	if err := e.db.QueryRow(`SELECT min(familia_id) FROM miembros WHERE perfil_id = ?`, perfil).Scan(&fam); err != nil {
		t.Fatal(err)
	}
	if about != 0 {
		return e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, perfil_id, created_at) VALUES (?, ?, '2026-12-20', 'cumple', ?, 0)`, fam, name, about)
	}
	return e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (?, ?, '2026-12-25', 'grupo', 0)`, fam, name)
}

func (e *env) deseoIn(t *testing.T, oc, perfil int64, titulo string) int64 {
	t.Helper()
	return e.exec(t, `INSERT INTO deseos (perfil_id, ocasion_id, titulo, posicion, created_at, updated_at)
		VALUES (?, ?, ?, (SELECT count(*) FROM deseos WHERE ocasion_id = ? AND perfil_id = ?), 0, 0)`, perfil, oc, titulo, oc, perfil)
}

func TestTheSameWishReservesIndependentlyPerOccasion(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	navidad, reyes := e.occasion(t, w.anaP, "Navidad 2026", 0), e.occasion(t, w.anaP, "Reyes 2027", 0)
	inNavidad, inReyes := e.deseoIn(t, navidad, w.anaP, "Bicicleta"), e.deseoIn(t, reyes, w.anaP, "Bicicleta")

	if r := e.do(t, w.bea, "POST", reservaPath(inNavidad)); r.status != http.StatusCreated {
		t.Fatalf("Bea reserves in Navidad = %d", r.status)
	}
	if r := e.do(t, w.bea, "GET", listIn(navidad, w.anaP)); !r.reservas()[inNavidad] || len(r.reservas()) != 1 {
		t.Errorf("Navidad list = %v, want only the Navidad wish, by Bea", r.reservas())
	}
	if r := e.do(t, w.bea, "GET", listIn(reyes, w.anaP)); len(r.reservas()) != 0 {
		t.Errorf("Reyes list = %v, want none: reservations do not carry over", r.reservas())
	}
	if r := e.do(t, w.cai, "POST", reservaPath(inReyes)); r.status != http.StatusCreated {
		t.Errorf("Cai reserves the same wish in Reyes = %d, want 201", r.status)
	}
	if r := e.do(t, w.cai, "POST", reservaPath(inNavidad)); r.status != http.StatusConflict {
		t.Errorf("Cai reserves the taken Navidad wish = %d, want 409", r.status)
	}
	if mine, taken := e.do(t, w.cai, "GET", listIn(navidad, w.anaP)).reservas()[inNavidad]; !taken || mine {
		t.Errorf("Cai's Navidad list: wish taken = %v, by Cai = %v; want taken by someone else", taken, mine)
	}
	var n int
	e.db.QueryRow(`SELECT count(*) FROM reservas`).Scan(&n)
	if n != 2 {
		t.Errorf("reservations = %d, want 2", n)
	}
}

func TestOwnerNeverSeesReservationsInAnyOccasion(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	navidad := e.occasion(t, w.anaP, "Navidad 2026", 0)
	reserved, spare := e.deseoIn(t, navidad, w.anaP, "Bicicleta"), e.deseoIn(t, navidad, w.anaP, "Libro")
	e.do(t, w.bea, "POST", reservaPath(reserved))

	for _, m := range []string{"GET", "POST", "DELETE"} {
		p := listIn(navidad, w.anaP)
		if m != "GET" {
			p = reservaPath(reserved)
		}
		a := e.do(t, w.ana, m, p)
		if a.status != http.StatusForbidden {
			t.Errorf("owner %s = %d, want 403", m, a.status)
		}
	}
	a, b := e.do(t, w.ana, "POST", reservaPath(reserved)), e.do(t, w.ana, "POST", reservaPath(spare))
	if a.status != b.status || a.raw != b.raw {
		t.Errorf("owner answers differ by reservation state: %q vs %q", a.raw, b.raw)
	}
	// The manager of Abuela cannot see her reservations either.
	abuelaOc := e.occasion(t, w.abuelaP, "Navidad Abuela", 0)
	abuelaWish := e.deseoIn(t, abuelaOc, w.abuelaP, "Chal 2")
	e.do(t, w.bea, "POST", reservaPath(abuelaWish))
	if r := e.do(t, w.ana, "GET", listIn(abuelaOc, w.abuelaP)); r.status != http.StatusForbidden {
		t.Errorf("manager list = %d, want 403", r.status)
	}
}

func TestBirthdayReservationsGoToTheHonoreesCartaOnly(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	cumple := e.occasion(t, w.anaP, "Cumple Bea 2026", w.beaP)
	wish := e.deseoIn(t, cumple, w.beaP, "Bici")

	if r := e.do(t, w.ana, "POST", reservaPath(wish)); r.status != http.StatusCreated {
		t.Fatalf("family member reserves the honoree's wish = %d", r.status)
	}
	if r := e.do(t, w.cai, "GET", listIn(cumple, w.beaP)); r.status != http.StatusOK || r.reservas()[wish] {
		t.Errorf("another member's list = %d %v, want 200 with the wish taken by someone else", r.status, r.reservas())
	}
	if r := e.do(t, w.bea, "GET", listIn(cumple, w.beaP)); r.status != http.StatusForbidden {
		t.Errorf("honoree list = %d, want 403", r.status)
	}
	if r := e.do(t, w.bea, "POST", reservaPath(wish)); r.status != http.StatusForbidden {
		t.Errorf("honoree reserve = %d, want 403", r.status)
	}
	// Ana has no carta in this birthday.
	if r := e.do(t, w.bea, "GET", listIn(cumple, w.anaP)); r.status != http.StatusNotFound {
		t.Errorf("non-honoree carta list = %d, want 404", r.status)
	}
}

func TestOccasionListIsNotReachableOutsideTheFamily(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	navidad := e.occasion(t, w.anaP, "Navidad 2026", 0)
	wish := e.deseoIn(t, navidad, w.anaP, "Bicicleta")
	if r := e.do(t, w.eva, "GET", listIn(navidad, w.anaP)); r.status != http.StatusNotFound {
		t.Errorf("outsider list = %d, want 404", r.status)
	}
	if r := e.do(t, w.eva, "POST", reservaPath(wish)); r.status != http.StatusNotFound {
		t.Errorf("outsider reserve = %d, want 404", r.status)
	}
	if r := e.do(t, w.bea, "GET", listIn(9999, w.anaP)); r.status != http.StatusNotFound {
		t.Errorf("unknown occasion = %d, want 404", r.status)
	}
}

func TestAmigoOccasionHasNoReservations(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	var fam int64
	e.db.QueryRow(`SELECT min(familia_id) FROM miembros WHERE perfil_id = ?`, w.anaP).Scan(&fam)
	oc := e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (?, 'Amigo invisible', '', 'amigo', 0)`, fam)
	deseo := e.deseoIn(t, oc, w.anaP, "Colado")
	for name, r := range map[string]resp{
		"list":    e.do(t, w.bea, "GET", listIn(oc, w.anaP)),
		"reserve": e.do(t, w.bea, "POST", reservaPath(deseo)),
	} {
		if r.status != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", name, r.status)
		}
	}
}

func leftPath(o int64) string { return "/api/ocasiones/" + id(o) + "/reservas" }

func TestLeftToGivePerCartaOfAnOccasion(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	oc := e.general(t, w.anaP)
	e.deseo(t, w.anaP, "Libro")
	e.deseo(t, w.anaP, "Taza")
	if r := e.do(t, w.bea, "GET", leftPath(oc)); r.status != 200 || strings.TrimSpace(r.raw) != `{"cartas":[{"perfil":`+id(w.anaP)+`,"libres":3,"porTi":0},{"perfil":`+id(w.abuelaP)+`,"libres":1,"porTi":0}]}` {
		t.Fatalf("nothing reserved = %d %s", r.status, r.raw)
	}
	e.do(t, w.bea, "POST", reservaPath(w.deseoAna))
	e.do(t, w.cai, "POST", reservaPath(w.deseoAbuela))
	want := `{"cartas":[{"perfil":` + id(w.anaP) + `,"libres":2,"porTi":1},{"perfil":` + id(w.abuelaP) + `,"libres":0,"porTi":0}]}`
	if r := e.do(t, w.bea, "GET", leftPath(oc)); strings.TrimSpace(r.raw) != want {
		t.Errorf("Bea sees %s, want %s", r.raw, want)
	}
}

// D23 for the counts: the cartas one owns or manages are not in the answer at all.
func TestLeftToGiveNeverTellsTheOwnerOrTheManager(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	oc := e.general(t, w.anaP)
	e.deseo(t, w.beaP, "Bufanda")
	before := e.do(t, w.ana, "GET", leftPath(oc))
	if !strings.Contains(before.raw, `"perfil":`+id(w.beaP)+`,`) {
		t.Fatalf("Ana does not see Bea's carta: %s", before.raw)
	}
	for _, p := range []int64{w.anaP, w.abuelaP} {
		if strings.Contains(before.raw, `"perfil":`+id(p)+`,`) {
			t.Errorf("Ana is told about perfil %d, which is hers: %s", p, before.raw)
		}
	}
	e.do(t, w.bea, "POST", reservaPath(w.deseoAna))
	e.do(t, w.bea, "POST", reservaPath(w.deseoAbuela))
	if after := e.do(t, w.ana, "GET", leftPath(oc)); after != before {
		t.Errorf("the answer to Ana depends on her reservations: %s -> %s", before.raw, after.raw)
	}
}

func TestLeftToGiveIsOnlyForTheFamily(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	oc := e.general(t, w.anaP)
	amigo := e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) SELECT familia_id, 'Amigo', '', 'amigo', 0 FROM ocasiones WHERE id = ?`, oc)
	for name, tc := range map[string]struct {
		cuenta, ocasion int64
		want            int
	}{"outsider": {w.eva, oc, 404}, "signed out": {0, oc, 401}, "unknown": {w.bea, 9999, 404}, "amigo": {w.bea, amigo, 404}} {
		if r := e.do(t, tc.cuenta, "GET", leftPath(tc.ocasion)); r.status != tc.want {
			t.Errorf("%s = %d, want %d", name, r.status, tc.want)
		}
	}
}
