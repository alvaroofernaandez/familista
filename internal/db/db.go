// Package db opens the SQLite database and applies embedded migrations.
package db

import (
	"database/sql"
	"net/url"

	_ "modernc.org/sqlite" // pure-Go driver, no cgo
)

// DB is the application database handle.
type DB struct{ *sql.DB }

// Open opens (creating if needed) the SQLite file at path with the pragmas
// Familista relies on: WAL, foreign keys, busy timeout and NORMAL sync.
func Open(path string) (*DB, error) {
	q := url.Values{}
	for _, p := range []string{
		"journal_mode(WAL)",
		"foreign_keys(1)",
		"busy_timeout(5000)",
		"synchronous(NORMAL)",
	} {
		q.Add("_pragma", p)
	}
	// Immediate transactions take the write lock up front, so a read-then-write
	// one waits (busy_timeout) instead of failing with SQLITE_BUSY_SNAPSHOT.
	q.Set("_txlock", "immediate")
	d, err := sql.Open("sqlite", "file:"+path+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	if err := d.Ping(); err != nil {
		d.Close()
		return nil, err
	}
	return &DB{d}, nil
}
