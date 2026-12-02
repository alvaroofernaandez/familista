package db_test

import (
	"context"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/alvaroofernaandez/familista/internal/db"
)

// migrationsBefore is the embedded migrations up to, not including, the one
// that starts with prefix.
func migrationsBefore(t *testing.T, prefix string) fstest.MapFS {
	t.Helper()
	out := fstest.MapFS{}
	real := db.Migrations()
	names, err := fs.Glob(real, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		if n >= prefix {
			continue
		}
		b, err := fs.ReadFile(real, n)
		if err != nil {
			t.Fatal(err)
		}
		out[n] = &fstest.MapFile{Data: b}
	}
	return out
}

func mustExec(t *testing.T, d *db.DB, q string, args ...any) {
	t.Helper()
	if _, err := d.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func TestMigration0012KeepsWishesAndReservationsAndGivesEveryWishAnOccasion(t *testing.T) {
	d := openTemp(t)
	ctx := context.Background()
	if err := db.Migrate(ctx, d, migrationsBefore(t, "0012")); err != nil {
		t.Fatal(err)
	}
	mustExec(t, d, `INSERT INTO cuentas (id, email, name, created_at) VALUES (1, 'a@x.test', 'A', 0), (2, 'b@x.test', 'B', 0), (3, 'c@x.test', 'C', 0)`)
	mustExec(t, d, `INSERT INTO perfiles (id, cuenta_id, nombre, propio, created_at) VALUES (1, 1, 'Ana', 1, 0), (2, 2, 'Ben', 1, 0), (3, 3, 'Cai', 1, 0)`)
	mustExec(t, d, `INSERT INTO familias (id, nombre, created_at) VALUES (1, 'F1', 0), (2, 'F2', 0)`)
	// Ana is in both families: her wishes go to the lowest one. Cai is in none.
	mustExec(t, d, `INSERT INTO miembros (familia_id, perfil_id, joined_at) VALUES (2, 1, 0), (1, 1, 0), (2, 2, 0)`)
	mustExec(t, d, `INSERT INTO deseos (id, perfil_id, titulo, posicion, ilusion, ocasion, created_at, updated_at)
		VALUES (10, 1, 'Libro', 0, 1, 'Reyes', 5, 6), (11, 1, 'Taza', 1, 0, '', 5, 6), (12, 2, 'Bici', 0, 0, '', 5, 6), (13, 3, 'Gorra', 0, 0, '', 5, 6)`)
	mustExec(t, d, `INSERT INTO reservas (deseo_id, cuenta_id, created_at) VALUES (10, 2, 7)`)
	mustExec(t, d, `INSERT INTO deseo_imagenes (deseo_id, tipo, datos) VALUES (11, 'image/png', x'0102'), (13, 'image/gif', x'03')`)
	mustExec(t, d, `INSERT INTO reservas (deseo_id, cuenta_id, created_at) VALUES (13, 2, 8)`)
	mustExec(t, d, `INSERT INTO ocasiones (id, familia_id, nombre, fecha, anual, perfil_id, created_at) VALUES (1, 1, 'Cumple Ben', '2020-03-04', 1, 2, 0), (2, 1, 'Navidad', '2020-12-25', 1, NULL, 0)`)

	if err := db.Migrate(ctx, d, db.Migrations()); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	q := func(query string) int { return countRows(t, d, query) }
	if got := q(`SELECT count(*) FROM deseos`); got != 3 {
		t.Errorf("deseos = %d, want 3 (Cai has no family: kept apart, not deleted)", got)
	}
	if got := q(`SELECT count(*) FROM deseos_sin_familia`); got != 1 {
		t.Errorf("deseos_sin_familia = %d, want 1", got)
	}
	if q(`SELECT count(*) FROM reservas_sin_familia`) != 1 || q(`SELECT count(*) FROM deseo_imagenes_sin_familia`) != 1 {
		t.Error("reservation or image of a wish without family was dropped")
	}
	if got := q(`SELECT count(*) FROM deseos WHERE ocasion_id IS NULL`); got != 0 {
		t.Errorf("deseos without occasion = %d, want 0", got)
	}
	if got := q(`SELECT count(*) FROM reservas WHERE deseo_id = 10 AND cuenta_id = 2 AND created_at = 7`); got != 1 {
		t.Errorf("reservation lost: %d", got)
	}
	if got := q(`SELECT count(*) FROM deseo_imagenes WHERE deseo_id = 11`); got != 1 {
		t.Errorf("image lost: %d", got)
	}
	if got := q(`SELECT count(*) FROM deseos WHERE id = 10 AND ilusion = 1 AND ocasion = 'Reyes' AND created_at = 5 AND updated_at = 6`); got != 1 {
		t.Errorf("deseo columns not preserved")
	}
	// Ana's wishes sit in family 1's "Lista general"; Ben's (family 2 only) in family 2's.
	if got := q(`SELECT count(*) FROM deseos d JOIN ocasiones o ON o.id = d.ocasion_id
		WHERE d.perfil_id = 1 AND o.familia_id = 1 AND o.nombre = 'Lista general' AND o.tipo = 'grupo' AND o.perfil_id IS NULL`); got != 2 {
		t.Errorf("Ana's wishes in family 1 Lista general = %d, want 2", got)
	}
	if got := q(`SELECT count(*) FROM deseos d JOIN ocasiones o ON o.id = d.ocasion_id
		WHERE d.perfil_id = 2 AND o.familia_id = 2 AND o.nombre = 'Lista general'`); got != 1 {
		t.Errorf("Ben's wish in family 2 Lista general = %d, want 1", got)
	}
	if got := q(`SELECT count(*) FROM ocasiones WHERE nombre = 'Lista general'`); got != 2 {
		t.Errorf("Lista general occasions = %d, want 2 (one per family that needs it)", got)
	}
	// Existing occasions are kept; the birthday becomes tipo cumple, anual stays.
	if got := q(`SELECT count(*) FROM ocasiones WHERE id = 1 AND tipo = 'cumple' AND anual = 1`); got != 1 {
		t.Errorf("birthday not typed cumple")
	}
	if got := q(`SELECT count(*) FROM ocasiones WHERE id = 2 AND tipo = 'grupo' AND anual = 1`); got != 1 {
		t.Errorf("group occasion not typed grupo")
	}
	// The foreign key still holds: a wish cannot point at a missing occasion.
	if _, err := d.Exec(`INSERT INTO deseos (perfil_id, ocasion_id, titulo, posicion, created_at, updated_at) VALUES (1, 999, 'x', 0, 0, 0)`); err == nil {
		t.Error("deseo with a missing occasion was accepted")
	}
	if _, err := d.Exec(`INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (1, 'x', '2026-01-01', 'otro', 0)`); err == nil {
		t.Error("invalid tipo accepted")
	}
}
