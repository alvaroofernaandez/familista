package familias_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
)

func perfilPath(id int64) string { return "/api/perfiles/" + strconv.FormatInt(id, 10) + "/perfil" }

// foto stores a photo uploaded by cuenta and returns its id.
func (e *env) foto(t *testing.T, cuenta int64, data string) int64 {
	t.Helper()
	res, err := e.db.Exec(`INSERT INTO fotos (cuenta_id, mime, bytes, sha256, created_at) VALUES (?, 'image/webp', ?, ?, 0)`,
		cuenta, []byte(data), strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func (e *env) fotoExists(id int64) bool {
	var n int
	e.db.QueryRow(`SELECT count(*) FROM fotos WHERE id = ?`, id).Scan(&n)
	return n == 1
}

// duo is a family of ana (admin) and bea, plus eve who is in none.
type duo struct {
	ana, bea, eve   int64
	familia         int64
	anaPerf, beaPer int64
}

func newDuo(t *testing.T, e *env) duo {
	t.Helper()
	d := duo{ana: e.cuenta(t, "ana@x.es", "Ana"), bea: e.cuenta(t, "bea@x.es", "Bea"), eve: e.cuenta(t, "eve@x.es", "Eve")}
	d.familia = e.createFamily(t, d.ana, "Ruiz")
	e.mustStatus(t, e.join(t, d.bea, e.invite(t, d.ana, d.familia)), http.StatusOK)
	det := e.mustStatus(t, e.do(t, d.ana, "GET", famPath(d.familia, ""), nil), http.StatusOK)
	d.anaPerf, d.beaPer = perfilID(member(t, det, "Ana")), perfilID(member(t, det, "Bea"))
	return d
}

func TestPerfilStartsEmpty(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	r := e.mustStatus(t, e.do(t, d.ana, "GET", perfilPath(d.anaPerf), nil), http.StatusOK)
	if r.num("perfilId") != d.anaPerf || r.str("nombre") != "Ana" || r.body["editable"] != true {
		t.Fatalf("header = %s", r.raw)
	}
	for _, k := range []string{"foto", "frase", "tallaRopa", "tallaPantalon", "tallaCalzado", "color"} {
		if r.str(k) != "" {
			t.Errorf("%s = %q, want empty", k, r.str(k))
		}
	}
	if r.body["cumple"] != nil {
		t.Errorf("cumple = %v, want null", r.body["cumple"])
	}
	for _, k := range []string{"meEncanta", "noRegalar"} {
		if l, ok := r.body[k].([]any); !ok || len(l) != 0 {
			t.Errorf("%s = %v, want []", k, r.body[k])
		}
	}
}

func TestPerfilRoundTrip(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	foto := e.foto(t, d.ana, "one")
	in := map[string]any{
		"fotoId": foto, "frase": "Café y libros", "color": "acebo",
		"cumple":    map[string]any{"dia": 29, "mes": 2, "anio": 1992},
		"tallaRopa": "M", "tallaPantalon": "EU 38", "tallaCalzado": "EU 39",
		"meEncanta": []string{"Té", "  Puzzles ", ""}, "noRegalar": []string{"Calcetines"},
	}
	r := e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), in), http.StatusOK)
	// A member reads the same.
	g := e.mustStatus(t, e.do(t, d.bea, "GET", perfilPath(d.anaPerf), nil), http.StatusOK)
	for _, got := range []resp{r, g} {
		if got.str("frase") != "Café y libros" || got.str("color") != "acebo" || got.str("tallaRopa") != "M" || got.str("tallaPantalon") != "EU 38" || got.str("tallaCalzado") != "EU 39" {
			t.Errorf("scalars = %s", got.raw)
		}
		if !strings.HasPrefix(got.str("foto"), "/api/fotos/"+strconv.FormatInt(foto, 10)+"?v=") {
			t.Errorf("foto = %q", got.str("foto"))
		}
		c, _ := got.body["cumple"].(map[string]any)
		if c["dia"] != float64(29) || c["mes"] != float64(2) || c["anio"] != float64(1992) {
			t.Errorf("cumple = %v", c)
		}
		if l := got.body["meEncanta"].([]any); len(l) != 2 || l[0] != "Té" || l[1] != "Puzzles" {
			t.Errorf("meEncanta = %v, want trimmed without blanks", l)
		}
		if l := got.body["noRegalar"].([]any); len(l) != 1 || l[0] != "Calcetines" {
			t.Errorf("noRegalar = %v", l)
		}
	}
	if g.body["editable"] != false {
		t.Errorf("member editable = %v, want false", g.body["editable"])
	}
	// Birthday without a year.
	in["cumple"] = map[string]any{"dia": 3, "mes": 12}
	r = e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), in), http.StatusOK)
	if c, _ := r.body["cumple"].(map[string]any); c["anio"] != nil || c["dia"] != float64(3) {
		t.Errorf("cumple without year = %v", c)
	}
	// No birthday, no photo.
	in["cumple"], in["fotoId"] = nil, nil
	r = e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), in), http.StatusOK)
	if r.body["cumple"] != nil || r.str("foto") != "" {
		t.Errorf("cleared = %s", r.raw)
	}
}

func TestPerfilAccess(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	body := map[string]any{"frase": "hola"}
	if r := e.do(t, 0, "GET", perfilPath(d.anaPerf), nil); r.status != http.StatusUnauthorized {
		t.Errorf("signed out GET = %d", r.status)
	}
	if r := e.do(t, 0, "PUT", perfilPath(d.anaPerf), body); r.status != http.StatusUnauthorized {
		t.Errorf("signed out PUT = %d", r.status)
	}
	if r := e.do(t, d.eve, "GET", perfilPath(d.anaPerf), nil); r.status != http.StatusNotFound {
		t.Errorf("stranger GET = %d, want 404", r.status)
	}
	if r := e.do(t, d.eve, "PUT", perfilPath(d.anaPerf), body); r.status != http.StatusNotFound {
		t.Errorf("stranger PUT = %d, want 404", r.status)
	}
	if r := e.do(t, d.bea, "PUT", perfilPath(d.anaPerf), body); r.status != http.StatusForbidden {
		t.Errorf("member PUT = %d, want 403", r.status)
	}
	if r := e.do(t, d.ana, "GET", perfilPath(9999), nil); r.status != http.StatusNotFound {
		t.Errorf("missing perfil = %d, want 404", r.status)
	}
	// A manager edits the managed perfil; the other family members only read it.
	kid := e.mustStatus(t, e.do(t, d.bea, "POST", "/api/perfiles", map[string]string{"nombre": "Pilar"}), http.StatusCreated).num("id")
	e.mustStatus(t, e.do(t, d.bea, "POST", famPath(d.familia, "/perfiles"), map[string]int64{"perfilId": kid}), http.StatusOK)
	e.mustStatus(t, e.do(t, d.bea, "PUT", perfilPath(kid), body), http.StatusOK)
	if r := e.do(t, d.ana, "PUT", perfilPath(kid), body); r.status != http.StatusForbidden {
		t.Errorf("non-manager PUT managed = %d, want 403", r.status)
	}
	e.mustStatus(t, e.do(t, d.ana, "GET", perfilPath(kid), nil), http.StatusOK)
}

func TestPerfilValidation(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	others := e.foto(t, d.bea, "bea")
	items := func(n int, size int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = strings.Repeat("é", size)
		}
		return out
	}
	cases := []struct {
		name string
		body any
		want int
	}{
		{"frase 120", map[string]any{"frase": strings.Repeat("é", 120)}, http.StatusOK},
		{"frase 121", map[string]any{"frase": strings.Repeat("é", 121)}, http.StatusBadRequest},
		{"frase control", map[string]any{"frase": "a\x00b"}, http.StatusBadRequest},
		{"talla ropa free text", map[string]any{"tallaRopa": "mediana"}, http.StatusBadRequest},
		{"talla ropa 21", map[string]any{"tallaRopa": strings.Repeat("x", 21)}, http.StatusBadRequest},
		{"talla pantalon free text", map[string]any{"tallaPantalon": "42"}, http.StatusBadRequest},
		{"talla calzado free text", map[string]any{"tallaCalzado": "39"}, http.StatusBadRequest},
		{"talla calzado out of range", map[string]any{"tallaCalzado": "EU 51"}, http.StatusBadRequest},
		{"10 items of 60", map[string]any{"meEncanta": items(10, 60)}, http.StatusOK},
		{"11 items", map[string]any{"meEncanta": items(11, 3)}, http.StatusBadRequest},
		{"item of 61", map[string]any{"noRegalar": items(1, 61)}, http.StatusBadRequest},
		{"11 no regalar", map[string]any{"noRegalar": items(11, 3)}, http.StatusBadRequest},
		{"color unknown", map[string]any{"color": "fucsia"}, http.StatusBadRequest},
		{"color css injection", map[string]any{"color": "red;x"}, http.StatusBadRequest},
		{"color lacre", map[string]any{"color": "lacre"}, http.StatusOK},
		{"month 13", map[string]any{"cumple": map[string]any{"dia": 1, "mes": 13}}, http.StatusBadRequest},
		{"day 0", map[string]any{"cumple": map[string]any{"dia": 0, "mes": 1}}, http.StatusBadRequest},
		{"31 april", map[string]any{"cumple": map[string]any{"dia": 31, "mes": 4}}, http.StatusBadRequest},
		{"29 feb no year", map[string]any{"cumple": map[string]any{"dia": 29, "mes": 2}}, http.StatusOK},
		{"29 feb 1993", map[string]any{"cumple": map[string]any{"dia": 29, "mes": 2, "anio": 1993}}, http.StatusBadRequest},
		{"year 1800", map[string]any{"cumple": map[string]any{"dia": 1, "mes": 1, "anio": 1800}}, http.StatusBadRequest},
		{"year in the future", map[string]any{"cumple": map[string]any{"dia": 1, "mes": 1, "anio": 2999}}, http.StatusBadRequest},
		{"foto of someone else", map[string]any{"fotoId": others}, http.StatusBadRequest},
		{"foto missing", map[string]any{"fotoId": 9999}, http.StatusBadRequest},
		{"not an object", "oops", http.StatusBadRequest},
	}
	for _, c := range cases {
		if got := e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), c.body).status; got != c.want {
			t.Errorf("%s: status = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestReplacingOrRemovingThePhotoDeletesTheOldOne(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	first, second := e.foto(t, d.ana, "one"), e.foto(t, d.ana, "two")
	e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{"fotoId": first}), http.StatusOK)
	// Saving again with the same photo keeps it.
	e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{"fotoId": first, "frase": "x"}), http.StatusOK)
	if !e.fotoExists(first) {
		t.Fatal("photo deleted by a save that did not change it")
	}
	e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{"fotoId": second}), http.StatusOK)
	if e.fotoExists(first) || !e.fotoExists(second) {
		t.Fatalf("after replace: first exists %v, second exists %v", e.fotoExists(first), e.fotoExists(second))
	}
	e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{"fotoId": nil}), http.StatusOK)
	if e.fotoExists(second) {
		t.Fatal("removed photo still stored")
	}
}

func TestDeletingAManagedPerfilDeletesItsPhoto(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	kid := e.mustStatus(t, e.do(t, d.bea, "POST", "/api/perfiles", map[string]string{"nombre": "Pilar"}), http.StatusCreated).num("id")
	foto := e.foto(t, d.bea, "kid")
	e.mustStatus(t, e.do(t, d.bea, "PUT", perfilPath(kid), map[string]any{"fotoId": foto}), http.StatusOK)
	e.mustStatus(t, e.do(t, d.bea, "DELETE", "/api/perfiles/"+strconv.FormatInt(kid, 10), nil), http.StatusNoContent)
	if e.fotoExists(foto) {
		t.Fatal("photo of a deleted perfil survived")
	}
}

func TestAvatarFieldsAppearWherePerfilesAreListed(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	foto := e.foto(t, d.ana, "one")
	e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{"fotoId": foto, "color": "ciruela"}), http.StatusOK)

	det := e.mustStatus(t, e.do(t, d.bea, "GET", famPath(d.familia, ""), nil), http.StatusOK)
	ana, bea := member(t, det, "Ana"), member(t, det, "Bea")
	if f, _ := ana["foto"].(string); !strings.HasPrefix(f, "/api/fotos/") || ana["color"] != "ciruela" {
		t.Errorf("member with photo = %v", ana)
	}
	if bea["foto"] != "" || bea["color"] != "" {
		t.Errorf("member without = %v", bea)
	}
	if ana["nombre"] != "Ana" || ana["rol"] != "admin" {
		t.Errorf("existing fields lost: %v", ana)
	}

	list := e.mustStatus(t, e.do(t, d.ana, "GET", "/api/perfiles", nil), http.StatusOK)
	if !strings.Contains(list.raw, `"foto":"/api/fotos/`) || !strings.Contains(list.raw, `"color":"ciruela"`) {
		t.Errorf("/api/perfiles = %s", list.raw)
	}
}

// --- Family cover ------------------------------------------------------------

func TestFamilyCover(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	foto := e.foto(t, d.ana, "cover")
	path := famPath(d.familia, "/portada")

	if r := e.do(t, d.bea, "PUT", path, map[string]any{"fotoId": e.foto(t, d.bea, "b")}); r.status != http.StatusForbidden {
		t.Errorf("member PUT = %d, want 403", r.status)
	}
	if r := e.do(t, d.bea, "DELETE", path, nil); r.status != http.StatusForbidden {
		t.Errorf("member DELETE = %d, want 403", r.status)
	}
	if r := e.do(t, d.eve, "PUT", path, map[string]any{"fotoId": foto}); r.status != http.StatusNotFound {
		t.Errorf("stranger PUT = %d, want 404", r.status)
	}
	if r := e.do(t, 0, "PUT", path, map[string]any{"fotoId": foto}); r.status != http.StatusUnauthorized {
		t.Errorf("signed out PUT = %d, want 401", r.status)
	}
	if r := e.do(t, d.ana, "PUT", path, map[string]any{"fotoId": e.foto(t, d.bea, "other")}); r.status != http.StatusBadRequest {
		t.Errorf("foreign photo = %d, want 400", r.status)
	}
	if r := e.do(t, d.ana, "PUT", path, map[string]any{}); r.status != http.StatusBadRequest {
		t.Errorf("no photo = %d, want 400", r.status)
	}

	r := e.mustStatus(t, e.do(t, d.ana, "PUT", path, map[string]any{"fotoId": foto}), http.StatusOK)
	url := r.str("portada")
	if !strings.HasPrefix(url, "/api/fotos/"+strconv.FormatInt(foto, 10)+"?v=") {
		t.Fatalf("PUT portada = %s", r.raw)
	}
	for _, c := range []int64{d.ana, d.bea} {
		det := e.mustStatus(t, e.do(t, c, "GET", famPath(d.familia, ""), nil), http.StatusOK)
		if det.str("portada") != url {
			t.Errorf("detail portada = %q, want %q", det.str("portada"), url)
		}
		list := e.mustStatus(t, e.do(t, c, "GET", "/api/familias", nil), http.StatusOK)
		if fam := list.list("familias"); len(fam) != 1 || fam[0]["portada"] != url {
			t.Errorf("list = %s", list.raw)
		}
	}

	// Replacing deletes the old photo.
	next := e.foto(t, d.ana, "next")
	e.mustStatus(t, e.do(t, d.ana, "PUT", path, map[string]any{"fotoId": next}), http.StatusOK)
	if e.fotoExists(foto) || !e.fotoExists(next) {
		t.Errorf("after replace: old %v, new %v", e.fotoExists(foto), e.fotoExists(next))
	}
	// Removing deletes it and the family has no cover.
	e.mustStatus(t, e.do(t, d.ana, "DELETE", path, nil), http.StatusNoContent)
	if e.fotoExists(next) {
		t.Error("removed cover still stored")
	}
	det := e.mustStatus(t, e.do(t, d.ana, "GET", famPath(d.familia, ""), nil), http.StatusOK)
	if det.str("portada") != "" {
		t.Errorf("portada = %q after removal", det.str("portada"))
	}
}

// --- Account deletion --------------------------------------------------------

func TestDeletingAnAccountDeletesItsPhotos(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	mine, cover, hers := e.foto(t, d.bea, "mine"), e.foto(t, d.bea, "cover"), e.foto(t, d.ana, "hers")
	e.mustStatus(t, e.do(t, d.bea, "PUT", perfilPath(d.beaPer), map[string]any{"fotoId": mine}), http.StatusOK)
	// bea is not an admin; give her the cover directly as if she had been one.
	e.db.Exec(`UPDATE familias SET portada_id = ? WHERE id = ?`, cover, d.familia)

	e.forget(t, d.bea)
	if e.fotoExists(mine) || e.fotoExists(cover) {
		t.Error("photos of a deleted account survived")
	}
	if !e.fotoExists(hers) {
		t.Error("another account's photo was deleted")
	}
	det := e.mustStatus(t, e.do(t, d.ana, "GET", famPath(d.familia, ""), nil), http.StatusOK)
	if det.str("portada") != "" {
		t.Errorf("portada = %q, want none after its photo went", det.str("portada"))
	}
}

func TestAPhotoInUseCannotBeTakenByAnotherHolder(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	foto := e.foto(t, d.ana, "one")
	e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{"fotoId": foto}), http.StatusOK)
	if r := e.do(t, d.ana, "PUT", famPath(d.familia, "/portada"), map[string]any{"fotoId": foto}); r.status != http.StatusBadRequest {
		t.Errorf("avatar photo as cover = %d, want 400", r.status)
	}
	if !e.fotoExists(foto) {
		t.Error("rejected request deleted the photo")
	}
}

func TestProfilePhotoOwnRoute(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	path := "/api/perfiles/" + strconv.FormatInt(d.anaPerf, 10) + "/foto"
	first, second := e.foto(t, d.ana, "one"), e.foto(t, d.ana, "two")

	// It sets only the photo: the rest of the profile stays as it was.
	e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{"frase": "hola"}), http.StatusOK)
	r := e.mustStatus(t, e.do(t, d.ana, "PUT", path, map[string]any{"fotoId": first}), http.StatusOK)
	if !strings.HasPrefix(r.str("foto"), "/api/fotos/"+strconv.FormatInt(first, 10)+"?v=") {
		t.Fatalf("foto = %q", r.str("foto"))
	}
	got := e.mustStatus(t, e.do(t, d.ana, "GET", perfilPath(d.anaPerf), nil), http.StatusOK)
	if got.str("frase") != "hola" || got.str("foto") != r.str("foto") {
		t.Fatalf("profile after set: frase %q, foto %q", got.str("frase"), got.str("foto"))
	}

	// Replacing drops the old photo.
	r = e.mustStatus(t, e.do(t, d.ana, "PUT", path, map[string]any{"fotoId": second}), http.StatusOK)
	if !strings.Contains(r.str("foto"), "/"+strconv.FormatInt(second, 10)+"?") || e.fotoExists(first) || !e.fotoExists(second) {
		t.Fatalf("after replace: foto %q, first exists %v, second exists %v", r.str("foto"), e.fotoExists(first), e.fotoExists(second))
	}

	// Someone else's photo is refused and nothing changes.
	if r := e.do(t, d.ana, "PUT", path, map[string]any{"fotoId": e.foto(t, d.bea, "b")}); r.status != http.StatusBadRequest || r.str("error") != "invalid_foto" {
		t.Errorf("foreign photo = %d %q, want 400 invalid_foto", r.status, r.str("error"))
	}
	if !e.fotoExists(second) {
		t.Fatal("a refused request dropped the current photo")
	}

	// A perfil the viewer cannot edit is refused.
	if r := e.do(t, d.bea, "PUT", path, map[string]any{"fotoId": e.foto(t, d.bea, "c")}); r.status != http.StatusForbidden {
		t.Errorf("member PUT = %d, want 403", r.status)
	}
	if r := e.do(t, d.eve, "PUT", path, map[string]any{"fotoId": nil}); r.status != http.StatusNotFound {
		t.Errorf("stranger PUT = %d, want 404", r.status)
	}
	if r := e.do(t, 0, "PUT", path, map[string]any{"fotoId": nil}); r.status != http.StatusUnauthorized {
		t.Errorf("signed out PUT = %d, want 401", r.status)
	}

	// null removes it and deletes the file.
	r = e.mustStatus(t, e.do(t, d.ana, "PUT", path, map[string]any{"fotoId": nil}), http.StatusOK)
	if r.str("foto") != "" || e.fotoExists(second) {
		t.Fatalf("after remove: foto %q, second exists %v", r.str("foto"), e.fotoExists(second))
	}
}

func TestFamilyListCarriesTheFirstMembersForTheAvatarStack(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	foto := e.foto(t, d.ana, "one")
	e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{"fotoId": foto, "color": "ciruela"}), http.StatusOK)
	// Seven more people: the list shows only the first few.
	for i := 0; i < 5; i++ {
		c := e.cuenta(t, "x"+strconv.Itoa(i)+"@x.es", "Extra"+strconv.Itoa(i))
		e.mustStatus(t, e.join(t, c, e.invite(t, d.ana, d.familia)), http.StatusOK)
	}

	l := e.mustStatus(t, e.do(t, d.bea, "GET", "/api/familias", nil), http.StatusOK)
	fam := l.list("familias")[0]
	if fam["miembros"] != float64(7) {
		t.Fatalf("miembros = %v, want 7", fam["miembros"])
	}
	personas, _ := fam["personas"].([]any)
	if len(personas) != 4 {
		t.Fatalf("personas = %d, want 4: %v", len(personas), personas)
	}
	first := personas[0].(map[string]any)
	if first["id"] != float64(d.anaPerf) || first["nombre"] != "Ana" || first["color"] != "ciruela" || !strings.HasPrefix(first["foto"].(string), "/api/fotos/") {
		t.Errorf("first person = %v", first)
	}
	if second := personas[1].(map[string]any); second["nombre"] != "Bea" || second["foto"] != "" {
		t.Errorf("second person = %v", second)
	}
}

func TestTallasComeFromTheLists(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	for _, c := range []struct{ field, value string }{
		{"tallaRopa", "XS"}, {"tallaRopa", "XXXL"}, {"tallaRopa", "2 años"}, {"tallaRopa", "16 años"},
		{"tallaPantalon", "2 años"}, {"tallaPantalon", "EU 32"}, {"tallaPantalon", "EU 56"},
		{"tallaCalzado", "EU 16"}, {"tallaCalzado", "EU 36,5"}, {"tallaCalzado", "EU 50"}, {"tallaCalzado", ""},
	} {
		r := e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{c.field: c.value}), http.StatusOK)
		if r.str(c.field) != c.value {
			t.Errorf("%s = %q, want %q", c.field, r.str(c.field), c.value)
		}
	}
	for _, c := range []struct{ field, value string }{
		{"tallaRopa", "EU 38"}, {"tallaRopa", "1 años"}, {"tallaRopa", "17 años"}, {"tallaRopa", "xl"},
		{"tallaPantalon", "M"}, {"tallaPantalon", "EU 31"}, {"tallaPantalon", "EU 57"},
		{"tallaCalzado", "EU 15"}, {"tallaCalzado", "EU 36,6"}, {"tallaCalzado", "EU 50,5"}, {"tallaCalzado", "EU 36.5"},
	} {
		if got := e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{c.field: c.value}).status; got != http.StatusBadRequest {
			t.Errorf("%s %q: status = %d, want 400", c.field, c.value, got)
		}
	}
}

func TestLegacyTallaIsKeptButNotAccepted(t *testing.T) {
	e := newEnv(t)
	d := newDuo(t, e)
	if _, err := e.db.Exec(`UPDATE perfiles SET talla_ropa = 'M/L', talla_calzado = '41 ancho' WHERE id = ?`, d.anaPerf); err != nil {
		t.Fatal(err)
	}
	// Saving again with the stored free text keeps it.
	r := e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf),
		map[string]any{"tallaRopa": "M/L", "tallaCalzado": "41 ancho", "frase": "hola"}), http.StatusOK)
	if r.str("tallaRopa") != "M/L" || r.str("tallaCalzado") != "41 ancho" {
		t.Fatalf("legacy tallas = %s", r.raw)
	}
	// Another free text is not accepted, and a list value replaces the legacy one.
	if got := e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{"tallaRopa": "L/XL", "tallaCalzado": "41 ancho"}).status; got != http.StatusBadRequest {
		t.Errorf("new free text: status = %d, want 400", got)
	}
	r = e.mustStatus(t, e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{"tallaRopa": "L", "tallaCalzado": "EU 41"}), http.StatusOK)
	if r.str("tallaRopa") != "L" || r.str("tallaCalzado") != "EU 41" {
		t.Fatalf("replaced = %s", r.raw)
	}
	// Once replaced, the old free text is gone for good.
	if got := e.do(t, d.ana, "PUT", perfilPath(d.anaPerf), map[string]any{"tallaRopa": "M/L"}).status; got != http.StatusBadRequest {
		t.Errorf("old legacy after replacing: status = %d, want 400", got)
	}
}
