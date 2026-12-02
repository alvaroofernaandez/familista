package db_test

import (
	"context"
	"testing"

	"github.com/alvaroofernaandez/familista/internal/db"
)

func TestMigration0016AddsPruebaFlagOffByDefault(t *testing.T) {
	d := openTemp(t)
	if err := db.Migrate(context.Background(), d, db.Migrations()); err != nil {
		t.Fatal(err)
	}
	mustExec(t, d, `INSERT INTO cuentas (email, created_at) VALUES ('a@x.test', 1)`)
	mustExec(t, d, `INSERT INTO cuentas (email, created_at, prueba) VALUES ('prueba-1@prueba.invalid', 1, 1)`)
	if got := countRows(t, d, `SELECT prueba FROM cuentas WHERE email = 'a@x.test'`); got != 0 {
		t.Errorf("default prueba = %d, want 0", got)
	}
	if got := countRows(t, d, `SELECT count(*) FROM cuentas WHERE prueba = 1`); got != 1 {
		t.Errorf("test cuentas = %d, want 1", got)
	}
	if _, err := d.Exec(`INSERT INTO cuentas (email, created_at, prueba) VALUES ('b@x.test', 1, 2)`); err == nil {
		t.Error("prueba = 2 was accepted")
	}
}
