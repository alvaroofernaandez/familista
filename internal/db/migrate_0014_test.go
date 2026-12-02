package db_test

import (
	"context"
	"testing"

	"github.com/alvaroofernaandez/familista/internal/db"
)

func TestMigration0014AcceptsAmigoAndKeepsOccasionsAndTheirChildren(t *testing.T) {
	d := openTemp(t)
	ctx := context.Background()
	if err := db.Migrate(ctx, d, migrationsBefore(t, "0014")); err != nil {
		t.Fatal(err)
	}
	mustExec(t, d, `INSERT INTO cuentas (id, email, name, created_at) VALUES (1, 'a@x.test', 'A', 0), (2, 'b@x.test', 'B', 0)`)
	mustExec(t, d, `INSERT INTO perfiles (id, cuenta_id, nombre, propio, created_at) VALUES (1, 1, 'Ana', 1, 0), (2, 2, 'Ben', 1, 0)`)
	mustExec(t, d, `INSERT INTO familias (id, nombre, created_at) VALUES (1, 'F1', 0)`)
	mustExec(t, d, `INSERT INTO miembros (familia_id, perfil_id, joined_at) VALUES (1, 1, 0), (1, 2, 0)`)
	mustExec(t, d, `INSERT INTO ocasiones (id, familia_id, nombre, fecha, anual, perfil_id, tipo, created_at) VALUES (1, 1, 'Cumple Ben', '2020-03-04', 1, 2, 'cumple', 9), (2, 1, 'Navidad', '2020-12-25', 1, NULL, 'grupo', 9)`)
	mustExec(t, d, `INSERT INTO deseos (id, perfil_id, ocasion_id, titulo, posicion, created_at, updated_at) VALUES (10, 1, 2, 'Libro', 0, 5, 6)`)
	mustExec(t, d, `INSERT INTO reservas (deseo_id, cuenta_id, created_at) VALUES (10, 2, 7)`)
	mustExec(t, d, `INSERT INTO deseo_imagenes (deseo_id, tipo, datos) VALUES (10, 'image/png', x'0102')`)
	mustExec(t, d, `INSERT INTO recordatorios_enviados (ocasion_id, fecha, dias, cuenta_id, sent_at) VALUES (2, '2026-12-25', 7, 1, 8)`)

	if err := db.Migrate(ctx, d, db.Migrations()); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	q := func(query string) int { return countRows(t, d, query) }
	if got := q(`SELECT count(*) FROM ocasiones WHERE (id = 1 AND tipo = 'cumple' AND anual = 1 AND perfil_id = 2 AND created_at = 9) OR (id = 2 AND tipo = 'grupo' AND fecha = '2020-12-25')`); got != 2 {
		t.Errorf("occasions kept = %d, want 2", got)
	}
	if got := q(`SELECT count(*) FROM deseos WHERE id = 10 AND ocasion_id = 2`); got != 1 {
		t.Errorf("deseo lost: %d", got)
	}
	if q(`SELECT count(*) FROM reservas WHERE deseo_id = 10`) != 1 || q(`SELECT count(*) FROM deseo_imagenes WHERE deseo_id = 10`) != 1 {
		t.Error("reservation or image lost")
	}
	if got := q(`SELECT count(*) FROM recordatorios_enviados WHERE ocasion_id = 2`); got != 1 {
		t.Errorf("reminder lost: %d", got)
	}
	if got := q(`SELECT count(*) FROM pragma_foreign_key_check`); got != 0 {
		t.Errorf("foreign key violations: %d", got)
	}
	if _, err := d.Exec(`INSERT INTO ocasiones (id, familia_id, nombre, fecha, tipo, created_at) VALUES (3, 1, 'Amigo', '', 'amigo', 0)`); err != nil {
		t.Errorf("amigo tipo rejected: %v", err)
	}
	if _, err := d.Exec(`INSERT INTO ocasiones (familia_id, nombre, fecha, tipo, created_at) VALUES (1, 'x', '2026-01-01', 'otro', 0)`); err == nil {
		t.Error("invalid tipo accepted")
	}
	// Children still cascade from the rebuilt table.
	mustExec(t, d, `DELETE FROM ocasiones WHERE id = 2`)
	if q(`SELECT count(*) FROM deseos`) != 0 || q(`SELECT count(*) FROM recordatorios_enviados`) != 0 {
		t.Error("deleting an occasion no longer cascades")
	}

	// The amigo tables: a pair is unique both ways, a vote is one per participant and kind.
	mustExec(t, d, `INSERT INTO amigo_participantes (ocasion_id, perfil_id) VALUES (3, 1), (3, 2)`)
	mustExec(t, d, `INSERT INTO amigo_parejas (ocasion_id, da_perfil_id, recibe_perfil_id) VALUES (3, 1, 2)`)
	if _, err := d.Exec(`INSERT INTO amigo_parejas (ocasion_id, da_perfil_id, recibe_perfil_id) VALUES (3, 1, 1)`); err == nil {
		t.Error("giver twice accepted")
	}
	if _, err := d.Exec(`INSERT INTO amigo_parejas (ocasion_id, da_perfil_id, recibe_perfil_id) VALUES (3, 2, 2)`); err == nil {
		t.Error("receiver twice accepted")
	}
	mustExec(t, d, `INSERT INTO amigo_opciones (id, ocasion_id, tipo, valor, created_at) VALUES (1, 3, 'presupuesto', '20', 0), (2, 3, 'presupuesto', '30', 0)`)
	if _, err := d.Exec(`INSERT INTO amigo_opciones (ocasion_id, tipo, valor, created_at) VALUES (3, 'presupuesto', '20', 0)`); err == nil {
		t.Error("duplicate option accepted")
	}
	if _, err := d.Exec(`INSERT INTO amigo_opciones (ocasion_id, tipo, valor, created_at) VALUES (3, 'otro', '1', 0)`); err == nil {
		t.Error("invalid option kind accepted")
	}
	mustExec(t, d, `INSERT INTO amigo_votos (ocasion_id, tipo, perfil_id, opcion_id) VALUES (3, 'presupuesto', 1, 1)`)
	if _, err := d.Exec(`INSERT INTO amigo_votos (ocasion_id, tipo, perfil_id, opcion_id) VALUES (3, 'presupuesto', 1, 2)`); err == nil {
		t.Error("second vote of one participant accepted")
	}
	mustExec(t, d, `DELETE FROM ocasiones WHERE id = 3`)
	for _, tbl := range []string{"amigo_participantes", "amigo_parejas", "amigo_opciones", "amigo_votos"} {
		if q(`SELECT count(*) FROM `+tbl) != 0 {
			t.Errorf("%s not cascaded from ocasiones", tbl)
		}
	}
}
