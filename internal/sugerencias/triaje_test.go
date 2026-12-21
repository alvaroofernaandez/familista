package sugerencias_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/alvaroofernaandez/familista/internal/sugerencias"
)

func (e *env) triaje(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := sugerencias.Triaje(context.Background(), e.db, e.now, args, &out)
	return out.String(), err
}

func (e *env) pendientes(t *testing.T) []int64 {
	t.Helper()
	out, err := e.triaje(t)
	if err != nil {
		t.Fatal(err)
	}
	var list []struct{ ID int64 }
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		t.Fatalf("not a JSON list: %q", out)
	}
	ids := []int64{}
	for _, s := range list {
		ids = append(ids, s.ID)
	}
	return ids
}

func TestTriajeListsPendingWithoutTheAuthor(t *testing.T) {
	e := newEnv(t)
	if out, err := e.triaje(t); err != nil || strings.TrimSpace(out) != "[]" {
		t.Fatalf("empty queue: %q, %v", out, err)
	}
	e.post(t, "1", "Me gustaría poder añadir fotos")
	out, err := e.triaje(t)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Me gustaría poder añadir fotos") {
		t.Errorf("text missing: %s", out)
	}
	for _, private := range []string{"lucia@ejemplo.es", "Lucía", "cuenta"} {
		if strings.Contains(out, private) {
			t.Errorf("output reveals the author (%q): %s", private, out)
		}
	}
}

func TestTriajeMarksTakeASuggestionOutOfTheQueue(t *testing.T) {
	e := newEnv(t)
	e.post(t, "1", "Primera idea de prueba")
	e.post(t, "1", "Segunda idea de prueba")
	e.post(t, "1", "Tercera idea de prueba")
	if _, err := e.triaje(t, "mirando", "1"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.triaje(t, "descartar", "2"); err != nil {
		t.Fatal(err)
	}
	if got := e.pendientes(t); len(got) != 1 || got[0] != 3 {
		t.Errorf("pending = %v, want [3]", got)
	}
	for id, want := range map[int]string{1: "mirando", 2: "recibida", 3: "recibida"} {
		var got string
		if err := e.db.QueryRow(`SELECT estado FROM sugerencias WHERE id = ?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("suggestion %d: estado %q, want %q", id, got, want)
		}
	}
}

func TestTriajeRejectsWhatItCannotMark(t *testing.T) {
	e := newEnv(t)
	e.post(t, "1", "Una idea que ya está hecha")
	if _, err := e.db.Exec(`UPDATE sugerencias SET estado = 'hecha'`); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"mirando", "1"}, {"mirando", "99"}, {"mirando", "x"}, {"mirando"}, {"hecha", "1"}, {"descartar", "1", "2"}} {
		if _, err := e.triaje(t, args...); err == nil {
			t.Errorf("%v: no error", args)
		}
	}
	var got string
	if err := e.db.QueryRow(`SELECT estado FROM sugerencias WHERE id = 1`).Scan(&got); err != nil || got != "hecha" {
		t.Errorf("estado = %q, %v; want hecha untouched", got, err)
	}
}
