// Package metricas records usage events and request timings for the panel.
//
// One middleware turns every write to the API and every 5xx into a row of
// eventos, with account and family ids replaced by a keyed hash. Rows are
// written by a single background goroutine behind a bounded queue, so a
// request never waits for the database. Timings of every request feed
// in-memory histograms per route pattern.
package metricas

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alvaroofernaandez/familista/internal/db"
)

const (
	// Retention is how long events are kept.
	Retention = 180 * 24 * time.Hour

	defaultQueue = 1024
	batchSize    = 100
	pruneEvery   = 24 * time.Hour
	hashLen      = 12 // hex chars kept of the HMAC
)

// Config wires a Recorder.
type Config struct {
	// Account resolves the signed-in account of a request without side
	// effects (no session refresh); nil means events carry no account.
	Account func(r *http.Request) (cuenta int64, ok bool)
	Log     *slog.Logger
	// Queue is how many events may wait for the writer; zero means 1024.
	Queue int
	Now   func() time.Time
}

type event struct {
	at      int64
	evento  string
	estado  int
	ms      int64
	cuenta  string
	familia string
}

// item is an event, or a barrier that Sync waits on.
type item struct {
	ev      event
	barrier chan struct{}
}

// Recorder turns requests into events and timings.
type Recorder struct {
	db      *db.DB
	key     []byte
	account func(*http.Request) (int64, bool)
	log     *slog.Logger
	now     func() time.Time
	started time.Time

	mu     sync.RWMutex // guards closed against sends on q
	closed bool
	q      chan item
	done   chan struct{} // writer finished
	stop   chan struct{} // ends the pruner
	pruned chan struct{} // pruner finished

	dropped atomic.Int64
	streams atomic.Int64
	hist    histogramas
}

// New loads the hashing key and starts the writer and the daily prune.
// Close flushes and stops them.
func New(d *db.DB, cfg Config) (*Recorder, error) {
	var key []byte
	if err := d.QueryRow(`SELECT clave FROM metricas_clave WHERE id = 1`).Scan(&key); err != nil {
		return nil, err
	}
	r := &Recorder{
		db: d, key: key, account: cfg.Account, log: cfg.Log, now: cfg.Now,
		q:      make(chan item, or(cfg.Queue, defaultQueue)),
		done:   make(chan struct{}),
		stop:   make(chan struct{}),
		pruned: make(chan struct{}),
	}
	if r.log == nil {
		r.log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if r.now == nil {
		r.now = time.Now
	}
	r.started = r.now()
	go r.write()
	go r.pruneLoop()
	return r, nil
}

func or(n, def int) int {
	if n <= 0 {
		return def
	}
	return n
}

// Started is when the process metrics began (the Recorder's creation).
func (r *Recorder) Started() time.Time { return r.started }

// Middleware records the events and timings of the requests it wraps. It
// must wrap the ServeMux itself: the matched pattern is read after it ran.
func (r *Recorder) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()
		isWrite := req.Method != http.MethodGet && req.Method != http.MethodHead
		var cuenta int64
		var haveAccount bool
		if isWrite && strings.HasPrefix(req.URL.Path, "/api/") && r.account != nil {
			// Before the handler: a sign-out ends the session it is about to read.
			cuenta, haveAccount = r.account(req)
		}
		rw := &writer{ResponseWriter: w, status: http.StatusOK, rec: r}
		defer func() {
			rw.leaveStream()
			pattern := req.Pattern
			matched := pattern != ""
			if !matched {
				pattern = "unmatched"
			}
			elapsed := time.Since(start)
			if !rw.stream {
				r.Observe(pattern, elapsed, rw.status)
			}
			// Junk (no route, unauthenticated, missing, throttled) must not grow eventos.
			switch rw.status {
			case http.StatusUnauthorized, http.StatusNotFound, http.StatusMethodNotAllowed, http.StatusTooManyRequests:
				return
			}
			if isWrite && !haveAccount && rw.status >= 400 && rw.status < 500 {
				return // anonymous junk (failed sign-ins and the like); the KPIs only read events with an account
			}
			if !matched || !(isWrite && strings.HasPrefix(req.URL.Path, "/api/") || rw.status >= 500) {
				return
			}
			if !haveAccount && r.account != nil && !isWrite {
				cuenta, haveAccount = r.account(req)
			}
			ev := event{at: r.now().Unix(), evento: pattern, estado: rw.status, ms: elapsed.Milliseconds()}
			if haveAccount {
				ev.cuenta = r.hash("c", cuenta)
			}
			if strings.Contains(pattern, "/api/familias/{id}") {
				if id, err := strconv.ParseInt(req.PathValue("id"), 10, 64); err == nil {
					ev.familia = r.hash("f", id)
				}
			}
			r.enqueue(item{ev: ev})
		}()
		next.ServeHTTP(rw, req)
	})
}

// hash is the first 12 hex chars of HMAC-SHA256(key, kind:id); kind keeps an
// account and a family with the same number apart.
func (r *Recorder) hash(kind string, id int64) string {
	m := hmac.New(sha256.New, r.key)
	m.Write([]byte(kind + ":" + strconv.FormatInt(id, 10)))
	return hex.EncodeToString(m.Sum(nil))[:hashLen]
}

// enqueue never blocks: a full queue drops the event and counts it.
func (r *Recorder) enqueue(it item) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
		r.dropped.Add(1)
		return
	}
	select {
	case r.q <- it:
	default:
		r.dropped.Add(1)
	}
}

// write is the single writer: it stores events in small transactions.
func (r *Recorder) write() {
	defer close(r.done)
	for it := range r.q {
		batch := []item{it}
	fill:
		for len(batch) < batchSize {
			select {
			case more, ok := <-r.q:
				if !ok {
					break fill
				}
				batch = append(batch, more)
			default:
				break fill
			}
		}
		r.store(batch)
		for _, b := range batch {
			if b.barrier != nil {
				close(b.barrier)
			}
		}
	}
}

func (r *Recorder) store(batch []item) {
	tx, err := r.db.Begin()
	if err != nil {
		r.log.Error("metricas: begin", "err", err)
		return
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO eventos (at, evento, estado, ms, cuenta, familia) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		r.log.Error("metricas: prepare", "err", err)
		return
	}
	defer stmt.Close()
	for _, b := range batch {
		if b.barrier != nil {
			continue
		}
		e := b.ev
		if _, err := stmt.Exec(e.at, e.evento, e.estado, e.ms, e.cuenta, e.familia); err != nil {
			r.log.Error("metricas: insert", "err", err)
		}
	}
	if err := tx.Commit(); err != nil {
		r.log.Error("metricas: commit", "err", err)
	}
}

// Sync blocks until every event queued so far is stored.
func (r *Recorder) Sync() {
	r.mu.RLock()
	if r.closed {
		r.mu.RUnlock()
		return
	}
	b := make(chan struct{})
	r.q <- item{barrier: b} // blocking on purpose: callers are tests and shutdown paths
	r.mu.RUnlock()
	<-b
}

// Close flushes the queue and stops the background work. Events recorded
// afterwards are dropped.
func (r *Recorder) Close() {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	r.closed = true
	close(r.q)
	r.mu.Unlock()
	close(r.stop)
	<-r.done
	<-r.pruned
}

func (r *Recorder) pruneLoop() {
	defer close(r.pruned)
	r.Prune()
	t := time.NewTicker(pruneEvery)
	defer t.Stop()
	for {
		select {
		case <-r.stop:
			return
		case <-t.C:
			r.Prune()
		}
	}
}

// Prune deletes the events past the retention window.
func (r *Recorder) Prune() {
	cut := r.now().Add(-Retention).Unix()
	if _, err := r.db.Exec(`DELETE FROM eventos WHERE at < ?`, cut); err != nil {
		r.log.Error("metricas: prune", "err", err)
	}
}

// Dropped is how many events were discarded because the queue was full.
func (r *Recorder) Dropped() int64 { return r.dropped.Load() }

// Streams is how many long-lived event streams are open.
func (r *Recorder) Streams() int { return int(r.streams.Load()) }

// Observe adds one request to the histogram of its route pattern.
func (r *Recorder) Observe(ruta string, d time.Duration, status int) {
	r.hist.observe(ruta, d, status)
}

// Rendimiento is a snapshot of the request metrics since the process started.
func (r *Recorder) Rendimiento() Rendimiento {
	rutas, n, errs := r.hist.snapshot()
	return Rendimiento{Desde: r.started.Unix(), Peticiones: n, Errores5xx: errs, Rutas: rutas}
}

// writer captures the status and spots event streams, and stays transparent
// for http.ResponseController (Unwrap) and http.Flusher.
type writer struct {
	http.ResponseWriter
	rec    *Recorder
	status int
	wrote  bool
	stream bool
}

func (w *writer) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *writer) WriteHeader(code int) {
	if code >= 200 || code == http.StatusSwitchingProtocols {
		if !w.wrote {
			w.status = code
		}
		w.noteHeader()
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *writer) Write(p []byte) (int, error) {
	w.noteHeader()
	return w.ResponseWriter.Write(p)
}

func (w *writer) FlushError() error {
	w.noteHeader()
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *writer) Flush() { _ = w.FlushError() }

// noteHeader runs when the response starts: a text/event-stream body counts
// as an open stream until the handler returns.
func (w *writer) noteHeader() {
	if w.wrote {
		return
	}
	w.wrote = true
	if strings.HasPrefix(w.Header().Get("Content-Type"), "text/event-stream") {
		w.stream = true
		w.rec.streams.Add(1)
	}
}

func (w *writer) leaveStream() {
	if w.stream {
		w.rec.streams.Add(-1)
	}
}
