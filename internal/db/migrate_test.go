package db_test

import (
	"context"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/alvaroofernaandez/familista/internal/db"
)

func openTemp(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func countRows(t *testing.T, d *db.DB, query string) int {
	t.Helper()
	var n int
	if err := d.QueryRow(query).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func TestMigrateAppliesOnceAndIsIdempotent(t *testing.T) {
	d := openTemp(t)
	fsys := fstest.MapFS{
		"0001_a.sql": {Data: []byte("CREATE TABLE a (id INTEGER PRIMARY KEY);")},
		"0002_b.sql": {Data: []byte("CREATE TABLE b (id INTEGER PRIMARY KEY);")},
	}
	for i := 0; i < 2; i++ {
		if err := db.Migrate(context.Background(), d, fsys); err != nil {
			t.Fatalf("migrate run %d: %v", i, err)
		}
	}
	if got := countRows(t, d, "SELECT COUNT(*) FROM schema_migrations"); got != 2 {
		t.Fatalf("schema_migrations rows = %d, want 2", got)
	}
	if got := countRows(t, d, "SELECT COUNT(*) FROM sqlite_master WHERE name IN ('a','b')"); got != 2 {
		t.Fatalf("tables = %d, want 2", got)
	}
}

func TestMigrateAppliesPendingOnly(t *testing.T) {
	d := openTemp(t)
	fsys := fstest.MapFS{"0001_a.sql": {Data: []byte("CREATE TABLE a (id INTEGER PRIMARY KEY);")}}
	if err := db.Migrate(context.Background(), d, fsys); err != nil {
		t.Fatal(err)
	}
	fsys["0002_b.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE b (id INTEGER PRIMARY KEY);")}
	if err := db.Migrate(context.Background(), d, fsys); err != nil {
		t.Fatal(err)
	}
	if got := countRows(t, d, "SELECT COUNT(*) FROM schema_migrations"); got != 2 {
		t.Fatalf("rows = %d, want 2", got)
	}
}

func TestMigrateFailureRollsBack(t *testing.T) {
	d := openTemp(t)
	fsys := fstest.MapFS{
		"0001_ok.sql":  {Data: []byte("CREATE TABLE ok (id INTEGER PRIMARY KEY);")},
		"0002_bad.sql": {Data: []byte("CREATE TABLE half (id INTEGER PRIMARY KEY); THIS IS NOT SQL;")},
	}
	if err := db.Migrate(context.Background(), d, fsys); err == nil {
		t.Fatal("expected error from bad migration")
	}
	if got := countRows(t, d, "SELECT COUNT(*) FROM sqlite_master WHERE name = 'half'"); got != 0 {
		t.Fatal("failed migration left a partial table behind")
	}
	if got := countRows(t, d, "SELECT COUNT(*) FROM schema_migrations"); got != 1 {
		t.Fatalf("recorded = %d, want only 0001", got)
	}
}

func TestOpenSetsPragmas(t *testing.T) {
	d := openTemp(t)
	want := map[string]string{"journal_mode": "wal", "foreign_keys": "1", "busy_timeout": "5000", "synchronous": "1"}
	for pragma, exp := range want {
		var got string
		if err := d.QueryRow("PRAGMA " + pragma).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != exp {
			t.Errorf("PRAGMA %s = %q, want %q", pragma, got, exp)
		}
	}
}

func TestEmbeddedMigrationsApply(t *testing.T) {
	d := openTemp(t)
	if err := db.Migrate(context.Background(), d, db.Migrations()); err != nil {
		t.Fatalf("embedded migrations: %v", err)
	}
}
