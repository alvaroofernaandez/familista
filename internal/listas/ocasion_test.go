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
