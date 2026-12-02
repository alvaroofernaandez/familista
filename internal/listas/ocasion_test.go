package listas_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
)

func id(n int64) string { return strconv.FormatInt(n, 10) }

// fam is familia that returns the family id.
func (e *env) fam(t *testing.T, perfiles ...int64) int64 {
	t.Helper()
	f := e.exec(t, `INSERT INTO familias (nombre, created_at) VALUES ('F', 0)`)
	for _, p := range perfiles {
		e.exec(t, `INSERT INTO miembros (familia_id, perfil_id, joined_at) VALUES (?, ?, 0)`, f, p)
	}
	return f
}

// grupo and cumple insert an occasion; cumple is about perfil.
func (e *env) grupo(t *testing.T, fam int64, nombre string) int64 {
	return e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (?, ?, '2026-12-25', 'grupo', 0)`, fam, nombre)
}

func (e *env) cumple(t *testing.T, fam int64, nombre string, perfil int64) int64 {
	return e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, perfil_id, created_at) VALUES (?, ?, '2026-12-20', 'cumple', ?, 0)`, fam, nombre, perfil)
}

func cartaIn(o, p int64) string  { return "/api/ocasiones/" + id(o) + "/perfiles/" + id(p) + "/carta" }
func deseosIn(o, p int64) string { return "/api/ocasiones/" + id(o) + "/perfiles/" + id(p) + "/deseos" }

func TestGroupOccasionGivesEveryMemberTheirOwnCarta(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	fam := e.fam(t, w.anaP, w.beaP, w.abuelaP)
	navidad := e.grupo(t, fam, "Navidad 2026")
	reyes := e.grupo(t, fam, "Reyes 2027")

	for _, c := range []struct {
		who, perfil int64
		title       string
	}{{w.ana, w.anaP, "Libro"}, {w.bea, w.beaP, "Bici"}, {w.ana, w.abuelaP, "Chal"}} {
		if r := e.do(t, c.who, "POST", deseosIn(navidad, c.perfil), map[string]any{"titulo": c.title}); r.status != http.StatusCreated {
			t.Fatalf("create %s = %d %v", c.title, r.status, r.body)
		}
	}
	e.do(t, w.ana, "POST", deseosIn(reyes, w.anaP), map[string]any{"titulo": "Taza"})

	if got := strings.Join(e.do(t, w.bea, "GET", cartaIn(navidad, w.anaP), nil).titles(), ","); got != "Libro" {
		t.Errorf("Ana's carta in Navidad = %q, want Libro", got)
	}
	if got := strings.Join(e.do(t, w.bea, "GET", cartaIn(reyes, w.anaP), nil).titles(), ","); got != "Taza" {
		t.Errorf("Ana's carta in Reyes = %q, want Taza", got)
	}
	r := e.do(t, w.ana, "GET", cartaIn(navidad, w.beaP), nil)
	if oc, _ := r.body["ocasion"].(map[string]any); r.status != 200 || oc["nombre"] != "Navidad 2026" || oc["tipo"] != "grupo" {
		t.Errorf("carta = %d %v", r.status, r.body)
	}
	// A member reads but does not write the others' cartas.
	if r := e.do(t, w.bea, "POST", deseosIn(navidad, w.anaP), map[string]any{"titulo": "x"}); r.status != http.StatusForbidden {
		t.Errorf("member create on another's carta = %d, want 403", r.status)
	}
}

func TestBirthdayOnlyAdmitsTheHonoreesCarta(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	fam := e.fam(t, w.anaP, w.beaP, w.abuelaP)
	cumple := e.cumple(t, fam, "Cumple Bea 2026", w.beaP)

	if r := e.do(t, w.bea, "POST", deseosIn(cumple, w.beaP), map[string]any{"titulo": "Bici"}); r.status != http.StatusCreated {
		t.Fatalf("honoree create = %d", r.status)
	}
	// Anyone else's carta is not part of the birthday: 404, even for its owner.
	for name, c := range map[string]struct {
		who, perfil int64
		method      string
		path        string
	}{
		"owner reads own":       {w.ana, w.anaP, "GET", cartaIn(cumple, w.anaP)},
		"owner writes own":      {w.ana, w.anaP, "POST", deseosIn(cumple, w.anaP)},
		"manager writes abuela": {w.ana, w.abuelaP, "POST", deseosIn(cumple, w.abuelaP)},
		"reorder other":         {w.ana, w.anaP, "PUT", deseosIn(cumple, w.anaP) + "/orden"},
	} {
		if r := e.do(t, c.who, c.method, c.path, map[string]any{"titulo": "x", "ids": []int64{}}); r.status != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", name, r.status)
		}
	}
	// Everyone else in the family sees the honoree's carta, read only.
	if got := strings.Join(e.do(t, w.ana, "GET", cartaIn(cumple, w.beaP), nil).titles(), ","); got != "Bici" {
		t.Errorf("family view = %q, want Bici", got)
	}
	if r := e.do(t, w.ana, "POST", deseosIn(cumple, w.beaP), map[string]any{"titulo": "x"}); r.status != http.StatusForbidden {
		t.Errorf("non-honoree create on honoree carta = %d, want 403", r.status)
	}
}

func TestOutsidersAndMismatchedPerfilsGet404OnOccasionRoutes(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	fam := e.fam(t, w.anaP, w.beaP)
	oc := e.grupo(t, fam, "Navidad")
	e.do(t, w.ana, "POST", deseosIn(oc, w.anaP), map[string]any{"titulo": "Libro"})
	id1 := e.firstIDIn(t, w.ana, oc, w.anaP)
	// Cai is in another family with her own occasion.
	other := e.fam(t, w.caiP)
	otherOc := e.grupo(t, other, "De Cai")

	for name, r := range map[string]resp{
		"outsider reads":        e.do(t, w.cai, "GET", cartaIn(oc, w.anaP), nil),
		"outsider writes":       e.do(t, w.cai, "POST", deseosIn(oc, w.anaP), map[string]any{"titulo": "x"}),
		"outsider reorders":     e.do(t, w.cai, "PUT", deseosIn(oc, w.anaP)+"/orden", map[string]any{"ids": []int64{id1}}),
		"unknown occasion":      e.do(t, w.ana, "GET", cartaIn(9999, w.anaP), nil),
		"perfil not in family":  e.do(t, w.ana, "GET", cartaIn(oc, w.caiP), nil),
		"occasion of other fam": e.do(t, w.ana, "GET", cartaIn(otherOc, w.anaP), nil),
		"own perfil elsewhere":  e.do(t, w.cai, "POST", deseosIn(oc, w.caiP), map[string]any{"titulo": "x"}),
	} {
		if r.status != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", name, r.status)
		}
	}
	if r := e.do(t, 0, "GET", cartaIn(oc, w.anaP), nil); r.status != http.StatusUnauthorized {
		t.Errorf("signed out = %d, want 401", r.status)
	}
}

func (e *env) firstIDIn(t *testing.T, viewer, oc, perfil int64) int64 {
	t.Helper()
	ds := e.do(t, viewer, "GET", cartaIn(oc, perfil), nil).deseos()
	if len(ds) == 0 {
		t.Fatal("carta is empty")
	}
	return int64(ds[0]["id"].(float64))
}

func TestCartaIsCappedAtThirtyWishesPerOccasion(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	fam := e.fam(t, w.anaP, w.beaP)
	a, b := e.grupo(t, fam, "A"), e.grupo(t, fam, "B")
	for i := 0; i < 30; i++ {
		if r := e.do(t, w.ana, "POST", deseosIn(a, w.anaP), map[string]any{"titulo": "d" + id(int64(i))}); r.status != http.StatusCreated {
			t.Fatalf("wish %d = %d", i, r.status)
		}
	}
	if r := e.do(t, w.ana, "POST", deseosIn(a, w.anaP), map[string]any{"titulo": "31"}); r.status != http.StatusConflict || r.body["error"] != "carta_full" {
		t.Errorf("31st wish = %d %v, want 409 carta_full", r.status, r.body)
	}
	if r := e.do(t, w.ana, "POST", deseosIn(b, w.anaP), map[string]any{"titulo": "other occasion"}); r.status != http.StatusCreated {
		t.Errorf("same perfil, other occasion = %d, want 201 (the cap is per carta)", r.status)
	}
	if r := e.do(t, w.bea, "POST", deseosIn(a, w.beaP), map[string]any{"titulo": "Bea's"}); r.status != http.StatusCreated {
		t.Errorf("other perfil, same occasion = %d, want 201", r.status)
	}
}

func TestOrderIsPerOccasion(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	fam := e.fam(t, w.anaP, w.beaP)
	a, b := e.grupo(t, fam, "A"), e.grupo(t, fam, "B")
	for _, oc := range []int64{a, b} {
		for _, title := range []string{"1", "2"} {
			e.do(t, w.ana, "POST", deseosIn(oc, w.anaP), map[string]any{"titulo": title + "-" + id(oc)})
		}
	}
	idsA := []int64{}
	for _, d := range e.do(t, w.ana, "GET", cartaIn(a, w.anaP), nil).deseos() {
		idsA = append(idsA, int64(d["id"].(float64)))
	}
	idsB := []int64{}
	for _, d := range e.do(t, w.ana, "GET", cartaIn(b, w.anaP), nil).deseos() {
		idsB = append(idsB, int64(d["id"].(float64)))
	}
	if r := e.do(t, w.ana, "PUT", deseosIn(a, w.anaP)+"/orden", map[string]any{"ids": append(append([]int64{}, idsA...), idsB...)}); r.status != http.StatusBadRequest {
		t.Errorf("order with another occasion's wishes = %d, want 400", r.status)
	}
	if r := e.do(t, w.ana, "PUT", deseosIn(a, w.anaP)+"/orden", map[string]any{"ids": []int64{idsA[1], idsA[0]}}); r.status != http.StatusNoContent {
		t.Fatalf("reorder = %d", r.status)
	}
	if got := strings.Join(e.do(t, w.ana, "GET", cartaIn(a, w.anaP), nil).titles(), ","); got != "2-"+id(a)+",1-"+id(a) {
		t.Errorf("A order = %q", got)
	}
	if got := strings.Join(e.do(t, w.ana, "GET", cartaIn(b, w.anaP), nil).titles(), ","); got != "1-"+id(b)+",2-"+id(b) {
		t.Errorf("B order changed: %q", got)
	}
}

func TestWishEndpointsDeriveTheOccasionFromTheWish(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	fam := e.fam(t, w.anaP, w.beaP)
	cumple := e.cumple(t, fam, "Cumple Bea", w.beaP)
	e.do(t, w.bea, "POST", deseosIn(cumple, w.beaP), map[string]any{"titulo": "Bici"})
	wish := e.firstIDIn(t, w.ana, cumple, w.beaP)

	if r := e.do(t, w.ana, "PATCH", deseo(wish), map[string]any{"titulo": "x"}); r.status != http.StatusForbidden {
		t.Errorf("other member patch = %d, want 403", r.status)
	}
	if r := e.do(t, w.cai, "PATCH", deseo(wish), map[string]any{"titulo": "x"}); r.status != http.StatusNotFound {
		t.Errorf("outsider patch = %d, want 404", r.status)
	}
	if r := e.do(t, w.bea, "PATCH", deseo(wish), map[string]any{"titulo": "Bici roja"}); r.status != http.StatusOK {
		t.Errorf("honoree patch = %d", r.status)
	}
	if r := e.do(t, w.bea, "DELETE", deseo(wish), nil); r.status != http.StatusNoContent {
		t.Errorf("honoree delete = %d", r.status)
	}
}

func TestLegacyCartaRoutesAdaptToTheListaGeneral(t *testing.T) {
	e := newEnv(t)
	ana, bea, cai := e.cuenta(t, "ana@x.es"), e.cuenta(t, "bea@x.es"), e.cuenta(t, "cai@x.es")
	pa, pb, pc := e.perfil(t, ana, "Ana", true), e.perfil(t, bea, "Bea", true), e.perfil(t, cai, "Cai", true)
	fam := e.fam(t, pa, pb)
	e.fam(t, pc)
	navidad := e.grupo(t, fam, "Navidad")
	general := e.exec(t, `INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (?, 'Lista general', '2026-01-01', 'grupo', 0)`, fam)
	e.do(t, ana, "POST", deseosIn(navidad, pa), map[string]any{"titulo": "De Navidad"})

	if r := e.do(t, ana, "POST", deseos(pa), map[string]any{"titulo": "General"}); r.status != http.StatusCreated {
		t.Fatalf("legacy create = %d", r.status)
	}
	if got := strings.Join(e.do(t, bea, "GET", carta(pa), nil).titles(), ","); got != "General" {
		t.Errorf("legacy carta = %q, want only the Lista general wish", got)
	}
	if got := strings.Join(e.do(t, bea, "GET", cartaIn(general, pa), nil).titles(), ","); got != "General" {
		t.Errorf("Lista general carta = %q", got)
	}
	if r := e.do(t, cai, "GET", carta(pa), nil); r.status != http.StatusNotFound {
		t.Errorf("legacy outsider = %d, want 404", r.status)
	}
	id1 := e.firstIDIn(t, ana, general, pa)
	if r := e.do(t, ana, "PUT", deseos(pa)+"/orden", map[string]any{"ids": []int64{id1}}); r.status != http.StatusNoContent {
		t.Errorf("legacy reorder = %d, want 204", r.status)
	}
}

func copiarIn(o, p int64) string { return deseosIn(o, p) + "/copiar" }

func TestCopyWishesFromAnotherOccasionHasNoReservations(t *testing.T) {
	e := newEnv(t)
	ana, bea := e.cuenta(t, "ana@x.es"), e.cuenta(t, "bea@x.es")
	pa, pb := e.perfil(t, ana, "Ana", true), e.perfil(t, bea, "Bea", true)
	fam := e.fam(t, pa, pb)
	navidad, reyes := e.grupo(t, fam, "Navidad 2026"), e.grupo(t, fam, "Reyes 2027")
	e.do(t, ana, "POST", deseosIn(navidad, pa), map[string]any{"titulo": "Libro", "enlace": "https://tienda.test/p/1", "nota": "azul", "precioCents": 1500, "ilusion": true})
	e.do(t, ana, "POST", deseosIn(navidad, pa), map[string]any{"titulo": "Taza"})
	first := e.firstIDIn(t, ana, navidad, pa)
	e.exec(t, `INSERT INTO reservas (deseo_id, cuenta_id, created_at) VALUES (?, ?, 0)`, first, bea)
	e.do(t, ana, "POST", deseosIn(reyes, pa), map[string]any{"titulo": "Ya estaba"})

	r := e.do(t, ana, "POST", copiarIn(reyes, pa), map[string]any{"desde": navidad})
	if r.status != http.StatusCreated || r.body["copiados"] != float64(2) {
		t.Fatalf("copy = %d %v", r.status, r.body)
	}
	got := e.do(t, bea, "GET", cartaIn(reyes, pa), nil)
	if strings.Join(got.titles(), ",") != "Ya estaba,Libro,Taza" {
		t.Errorf("Reyes carta = %v, want the copies appended in order", got.titles())
	}
	libro := got.deseos()[1]
	if libro["enlace"] != "https://tienda.test/p/1" || libro["nota"] != "azul" || libro["precioCents"] != float64(1500) || libro["ilusion"] != true {
		t.Errorf("copy lost fields: %v", libro)
	}
	if pv, _ := libro["preview"].(map[string]any); pv == nil || pv["imagen"] == "" {
		t.Errorf("copy lost its preview image: %v", libro)
	}
	var n int
	e.db.QueryRow(`SELECT count(*) FROM reservas`).Scan(&n)
	if n != 1 {
		t.Errorf("reservations = %d, want 1: the copy is not reserved", n)
	}
	if got := strings.Join(e.do(t, bea, "GET", cartaIn(navidad, pa), nil).titles(), ","); got != "Libro,Taza" {
		t.Errorf("source carta changed: %q", got)
	}
}

func TestCopyChosenWishesAndTheRules(t *testing.T) {
	e := newEnv(t)
	ana, bea, cai := e.cuenta(t, "ana@x.es"), e.cuenta(t, "bea@x.es"), e.cuenta(t, "cai@x.es")
	pa, pb, pc := e.perfil(t, ana, "Ana", true), e.perfil(t, bea, "Bea", true), e.perfil(t, cai, "Cai", true)
	fam := e.fam(t, pa, pb)
	e.fam(t, pc)
	a, b := e.grupo(t, fam, "A"), e.grupo(t, fam, "B")
	cumple := e.cumple(t, fam, "Cumple Bea", pb)
	for _, title := range []string{"1", "2", "3"} {
		e.do(t, ana, "POST", deseosIn(a, pa), map[string]any{"titulo": title})
	}
	e.do(t, bea, "POST", deseosIn(a, pb), map[string]any{"titulo": "de Bea"})
	ids := []int64{}
	for _, d := range e.do(t, ana, "GET", cartaIn(a, pa), nil).deseos() {
		ids = append(ids, int64(d["id"].(float64)))
	}
	beaWish := e.firstIDIn(t, bea, a, pb)

	if r := e.do(t, ana, "POST", copiarIn(b, pa), map[string]any{"desde": a, "ids": []int64{ids[2], ids[0]}}); r.status != http.StatusCreated || r.body["copiados"] != float64(2) {
		t.Fatalf("copy chosen = %d %v", r.status, r.body)
	}
	if got := strings.Join(e.do(t, ana, "GET", cartaIn(b, pa), nil).titles(), ","); got != "3,1" {
		t.Errorf("chosen copies = %q, want 3,1 in the order given", got)
	}
	for name, c := range map[string]struct {
		who    int64
		path   string
		body   map[string]any
		status int
	}{
		"same occasion":            {ana, copiarIn(a, pa), map[string]any{"desde": a}, http.StatusBadRequest},
		"foreign wish":             {ana, copiarIn(b, pa), map[string]any{"desde": a, "ids": []int64{beaWish}}, http.StatusBadRequest},
		"missing source":           {ana, copiarIn(b, pa), map[string]any{"desde": 9999}, http.StatusNotFound},
		"no desde":                 {ana, copiarIn(b, pa), map[string]any{}, http.StatusBadRequest},
		"member copies for ana":    {bea, copiarIn(b, pa), map[string]any{"desde": a}, http.StatusForbidden},
		"outsider":                 {cai, copiarIn(b, pa), map[string]any{"desde": a}, http.StatusNotFound},
		"into a birthday not hers": {ana, copiarIn(cumple, pa), map[string]any{"desde": a}, http.StatusNotFound},
	} {
		if r := e.do(t, c.who, "POST", c.path, c.body); r.status != c.status {
			t.Errorf("%s = %d, want %d", name, r.status, c.status)
		}
	}
	// The honoree copies into her birthday, never from somebody else's carta.
	if r := e.do(t, bea, "POST", copiarIn(cumple, pb), map[string]any{"desde": a}); r.status != http.StatusCreated || r.body["copiados"] != float64(1) {
		t.Errorf("honoree copy = %d %v", r.status, r.body)
	}
}

func TestCopyNeverExceedsTheCap(t *testing.T) {
	e := newEnv(t)
	ana := e.cuenta(t, "ana@x.es")
	pa := e.perfil(t, ana, "Ana", true)
	fam := e.fam(t, pa)
	a, b := e.grupo(t, fam, "A"), e.grupo(t, fam, "B")
	for i := 0; i < 20; i++ {
		e.do(t, ana, "POST", deseosIn(a, pa), map[string]any{"titulo": "a" + id(int64(i))})
		e.do(t, ana, "POST", deseosIn(b, pa), map[string]any{"titulo": "b" + id(int64(i))})
	}
	if r := e.do(t, ana, "POST", copiarIn(b, pa), map[string]any{"desde": a}); r.status != http.StatusConflict || r.body["error"] != "carta_full" {
		t.Errorf("over the cap = %d %v, want 409 carta_full", r.status, r.body)
	}
	if n := len(e.do(t, ana, "GET", cartaIn(b, pa), nil).deseos()); n != 20 {
		t.Errorf("a refused copy left %d wishes, want 20 (all or nothing)", n)
	}
}
