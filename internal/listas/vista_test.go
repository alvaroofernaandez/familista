package listas_test

import (
	"encoding/base64"
	"net/http"
	"testing"

	"github.com/alvaroofernaandez/familista/internal/listas"
)

const vista = "/api/enlaces/vista"

func TestLinkIsReadBeforeSaving(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	link := "https://tienda.test/p/1"
	r := e.do(t, w.ana, "POST", vista, map[string]any{"enlace": " " + link + " "})
	if r.status != http.StatusOK {
		t.Fatalf("vista = %d %v", r.status, r.body)
	}
	photo := "data:image/png;base64," + base64.StdEncoding.EncodeToString(testPNG)
	if r.body["titulo"] != "Tienda: "+link || r.body["sitio"] != "Tienda" || r.body["precioCents"] != float64(6490) || r.body["imagen"] != photo {
		t.Errorf("vista = %v", r.body)
	}

	// Saving that link does not ask the shop again, and keeps its photo.
	e.do(t, w.ana, "POST", e.deseos(t, w.anaP), map[string]any{"titulo": "Taza", "enlace": link})
	if len(e.fetched) != 1 || len(e.images) != 1 {
		t.Errorf("fetches = %v %v, want one of each", e.fetched, e.images)
	}
	d := e.first(t, w.ana, w.anaP)
	if pv, _ := d["preview"].(map[string]any); pv["titulo"] != "Tienda: "+link || pv["imagen"] != imagen(int64(d["id"].(float64))) {
		t.Errorf("preview = %v", pv)
	}
}

func TestLinkReadByAnotherAccountIsNotShared(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	link := "https://tienda.test/p/1"
	e.do(t, w.bea, "POST", vista, map[string]any{"enlace": link})
	e.do(t, w.ana, "POST", e.deseos(t, w.anaP), map[string]any{"titulo": "Taza", "enlace": link})
	if len(e.fetched) != 2 {
		t.Errorf("fetches = %v, want one per account", e.fetched)
	}
}

func TestLinkThatCannotBeRead(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	for name, tc := range map[string]struct {
		cuenta int64
		link   string
		status int
	}{
		"signed out":    {0, "https://tienda.test/p/1", http.StatusUnauthorized},
		"empty":         {w.ana, "", http.StatusBadRequest},
		"not a web":     {w.ana, "javascript:alert(1)", http.StatusBadRequest},
		"shop fails":    {w.ana, "https://broken.test/x", http.StatusUnprocessableEntity},
		"without photo": {w.ana, "https://tienda.test/noimage", http.StatusOK},
	} {
		if r := e.do(t, tc.cuenta, "POST", vista, map[string]any{"enlace": tc.link}); r.status != tc.status {
			t.Errorf("%s = %d %v, want %d", name, r.status, r.body, tc.status)
		}
	}
}

func TestLinkReadsAreLimitedPerAccount(t *testing.T) {
	e := newEnv(t)
	w := newWorld(t, e)
	for range listas.VistasPerHour {
		if r := e.do(t, w.ana, "POST", vista, map[string]any{"enlace": "https://tienda.test/p/1"}); r.status != http.StatusOK {
			t.Fatalf("within the limit = %d", r.status)
		}
	}
	if r := e.do(t, w.ana, "POST", vista, map[string]any{"enlace": "https://tienda.test/p/1"}); r.status != http.StatusTooManyRequests {
		t.Errorf("over the limit = %d, want 429", r.status)
	}
	if r := e.do(t, w.bea, "POST", vista, map[string]any{"enlace": "https://tienda.test/p/1"}); r.status != http.StatusOK {
		t.Errorf("another account = %d, want 200", r.status)
	}
	// Reading the same link again asked the shop once.
	if len(e.fetched) != 2 {
		t.Errorf("fetches = %d, want one per account", len(e.fetched))
	}
}
