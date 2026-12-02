package db_test

import (
	"context"
	"testing"

	"github.com/alvaroofernaandez/familista/internal/db"
)

func TestMigration0015CreatesEventsAndASingleRandomKey(t *testing.T) {
	d := openTemp(t)
	if err := db.Migrate(context.Background(), d, db.Migrations()); err != nil {
		t.Fatal(err)
	}
	mustExec(t, d, `INSERT INTO eventos (at, evento, estado, ms, cuenta, familia) VALUES (1, 'POST /api/familias', 201, 8, 'a1b2c3d4e5f6', '')`)
	if got := countRows(t, d, `SELECT count(*) FROM pragma_index_list('eventos') WHERE name = 'eventos_at'`); got != 1 {
		t.Errorf("index eventos_at missing")
	}
	var n int
	if err := d.QueryRow(`SELECT length(clave) FROM metricas_clave`).Scan(&n); err != nil || n != 32 {
		t.Errorf("key length = %d, err %v; want 32", n, err)
	}
	if _, err := d.Exec(`INSERT INTO metricas_clave (id, clave) VALUES (2, randomblob(32))`); err == nil {
		t.Error("a second key row was accepted")
	}

	// Two installs get different keys.
	other := openTemp(t)
	if err := db.Migrate(context.Background(), other, db.Migrations()); err != nil {
		t.Fatal(err)
	}
	var a, b []byte
	d.QueryRow(`SELECT clave FROM metricas_clave`).Scan(&a)
	other.QueryRow(`SELECT clave FROM metricas_clave`).Scan(&b)
	if string(a) == string(b) {
		t.Error("two installs share a key")
	}
}
