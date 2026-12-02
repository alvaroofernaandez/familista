package db_test

import (
	"context"
	"sync"
	"testing"
)

// A transaction that reads and then writes fails with SQLITE_BUSY_SNAPSHOT
// when it starts deferred and another writer commits in between; starting
// every transaction immediate serialises them instead.
func TestReadThenWriteTransactionsDoNotFailWithBusy(t *testing.T) {
	d := openTemp(t)
	ctx := context.Background()
	if _, err := d.ExecContext(ctx, `CREATE TABLE c (n INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.ExecContext(ctx, `INSERT INTO c VALUES (0)`); err != nil {
		t.Fatal(err)
	}
	const workers = 8
	errs := make(chan error, workers*10)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				errs <- func() error {
					tx, err := d.BeginTx(ctx, nil)
					if err != nil {
						return err
					}
					defer tx.Rollback()
					var n int
					if err := tx.QueryRowContext(ctx, `SELECT n FROM c`).Scan(&n); err != nil {
						return err
					}
					if _, err := tx.ExecContext(ctx, `UPDATE c SET n = ?`, n+1); err != nil {
						return err
					}
					return tx.Commit()
				}()
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("transaction failed: %v", err)
		}
	}
	if got := countRows(t, d, `SELECT n FROM c`); got != workers*10 {
		t.Fatalf("counter = %d, want %d (lost update)", got, workers*10)
	}
}
