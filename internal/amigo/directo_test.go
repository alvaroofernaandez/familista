package amigo_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alvaroofernaandez/familista/internal/amigo"
)

// stream is an open /directo connection read line by line.
type stream struct {
	resp  *http.Response
	lines chan string
	stop  context.CancelFunc
}

func (e *env) connect(t *testing.T, srv *httptest.Server, cuenta, oid int64) *stream {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/ocasiones/"+strconv.FormatInt(oid, 10)+"/directo", nil)
	req.Header.Set(testCuenta, strconv.FormatInt(cuenta, 10))
	resp, err := srv.Client().Do(req)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	s := &stream{resp: resp, lines: make(chan string, 64), stop: cancel}
	go func() {
		defer close(s.lines)
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			s.lines <- sc.Text()
		}
	}()
	t.Cleanup(func() { cancel(); resp.Body.Close() })
	return s
}

func (s *stream) line(t *testing.T) string {
	t.Helper()
	select {
	case l, ok := <-s.lines:
		if !ok {
			t.Fatal("stream closed")
		}
		return l
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for the stream")
	}
	return ""
}

// event reads the next named event, skipping comments, and decodes its data.
func (s *stream) event(t *testing.T) (string, map[string]any) {
	t.Helper()
	var name string
	for {
		l := s.line(t)
		switch {
		case strings.HasPrefix(l, "event: "):
			name = strings.TrimPrefix(l, "event: ")
		case strings.HasPrefix(l, "data: "):
			var d map[string]any
			if err := json.Unmarshal([]byte(strings.TrimPrefix(l, "data: ")), &d); err != nil {
				t.Fatalf("bad data %q: %v", l, err)
			}
			return name, d
		}
	}
}

func ids(v any) []int64 {
	var out []int64
	for _, x := range v.([]any) {
		out = append(out, num(x))
	}
	return out
}

func TestStreamSendsPresenceOnConnectAndDisconnect(t *testing.T) {
	e := newEnv(t)
	ana, ben, zoe := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Zoe")
	e.child(t, ben, "Nico")
	fam := e.family(t, ana, ben)
	e.family(t, zoe)
	oid := e.amigo(t, fam)
	srv := httptest.NewServer(e.h)
	t.Cleanup(srv.Close)

	a := e.connect(t, srv, ana.cuenta, oid)
	if ct := a.resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type = %q", ct)
	}
	if a.resp.Header.Get("Cache-Control") != "no-cache" || a.resp.Header.Get("X-Accel-Buffering") != "no" {
		t.Errorf("headers = %v", a.resp.Header)
	}
	if name, d := a.event(t); name != "presencia" || len(ids(d["conectados"])) != 1 || ids(d["conectados"])[0] != ana.perfil {
		t.Errorf("first event = %s %v", name, d)
	}
	b := e.connect(t, srv, ben.cuenta, oid)
	b2 := e.connect(t, srv, ben.cuenta, oid) // a second tab of the same account does not duplicate
	for _, s := range []*stream{a, b} {
		var got []int64
		for len(got) != 2 {
			name, d := s.event(t)
			if name != "presencia" {
				t.Fatalf("event %s", name)
			}
			got = ids(d["conectados"])
		}
		if got[0] != ana.perfil || got[1] != ben.perfil {
			t.Errorf("conectados = %v, want Ana and Ben once", got)
		}
	}
	b.stop()
	b2.stop()
	for {
		_, d := a.event(t)
		if got := ids(d["conectados"]); len(got) == 1 && got[0] == ana.perfil {
			break
		}
	}
	req, _ := http.NewRequest("GET", srv.URL+"/api/ocasiones/"+strconv.FormatInt(oid, 10)+"/directo", nil)
	req.Header.Set(testCuenta, strconv.FormatInt(zoe.cuenta, 10))
	if resp, err := srv.Client().Do(req); err != nil || resp.StatusCode != 404 {
		t.Errorf("outsider stream = %v %v, want 404", resp, err)
	}
}

func TestStreamPublishesAfterEachWriteCommits(t *testing.T) {
	e := newEnv(t)
	ana, ben, cai := e.person(t, "Ana"), e.person(t, "Ben"), e.person(t, "Cai")
	fam := e.family(t, ana, ben, cai)
	oid := e.amigo(t, fam)
	srv := httptest.NewServer(e.h)
	t.Cleanup(srv.Close)
	a := e.connect(t, srv, ana.cuenta, oid)
	a.event(t) // own presence

	expect := func(name, que string) {
		t.Helper()
		for {
			got, d := a.event(t)
			if got == "presencia" {
				continue
			}
			if got != name || (que != "" && d["que"] != que) {
				t.Fatalf("event = %s %v, want %s %s", got, d, name, que)
			}
			return
		}
	}
	b := e.options(t, oid, "presupuesto")
	if r := e.do(t, ben.cuenta, "PUT", vote(oid), map[string]any{"tipo": "presupuesto", "opcionId": b["20"], "perfilId": ben.perfil}); r.status != 204 {
		t.Fatal(r.raw)
	}
	expect("cambio", "votos")
	e.do(t, ben.cuenta, "POST", p(oid, "/opciones"), map[string]any{"tipo": "presupuesto", "valor": "15"})
	expect("cambio", "opciones")
	e.do(t, ana.cuenta, "POST", p(oid, "/cerrar"), map[string]any{"tipo": "presupuesto"})
	expect("cambio", "cerrada")
	e.do(t, ana.cuenta, "DELETE", p(oid, "/participantes/"+strconv.FormatInt(cai.perfil, 10)), nil)
	expect("cambio", "participantes")
	e.do(t, ana.cuenta, "PUT", p(oid, "/participantes/"+strconv.FormatInt(cai.perfil, 10)), nil)
	expect("cambio", "participantes")

	// A refused write publishes nothing: the next event is the draw itself.
	e.do(t, ben.cuenta, "POST", p(oid, "/cerrar"), map[string]any{"tipo": "fecha"}) // 403
	if r := e.do(t, ana.cuenta, "POST", p(oid, "/sorteo"), map[string]any{}); r.status != 200 {
		t.Fatal(r.raw)
	}
	got, d := a.event(t)
	if got != "sorteo" || int64(d["at"].(float64)) != e.now.Unix() {
		t.Errorf("event = %s %v, want sorteo at %d", got, d, e.now.Unix())
	}
}

func TestStreamKeepsAliveAndOutlivesTheServerWriteTimeout(t *testing.T) {
	e := newEnv(t)
	ana := e.person(t, "Ana")
	fam := e.family(t, ana)
	oid := e.amigo(t, fam)
	e.svc = amigo.New(e.db, func(_ http.ResponseWriter, r *http.Request) (amigo.Viewer, bool) {
		id, err := strconv.ParseInt(r.Header.Get(testCuenta), 10, 64)
		return amigo.Viewer{CuentaID: id}, err == nil
	}, amigo.Config{Heartbeat: 40 * time.Millisecond})
	mux := http.NewServeMux()
	e.svc.Routes(mux)
	srv := httptest.NewUnstartedServer(mux)
	srv.Config.WriteTimeout = 150 * time.Millisecond
	srv.Start()
	t.Cleanup(srv.Close)

	a := e.connect(t, srv, ana.cuenta, oid)
	start := time.Now()
	pings := 0
	for pings < 8 {
		if strings.HasPrefix(a.line(t), ": ping") {
			pings++
		}
	}
	if time.Since(start) < 250*time.Millisecond {
		t.Errorf("8 pings in %v: the test did not outlive the write timeout", time.Since(start))
	}
}

func TestStreamsPerAccountAreCapped(t *testing.T) {
	e := newEnv(t)
	ana, ben := e.person(t, "Ana"), e.person(t, "Ben")
	fam := e.family(t, ana, ben)
	oid := e.amigo(t, fam)
	srv := httptest.NewServer(e.h)
	t.Cleanup(srv.Close)
	open := func(cuenta int64) (*http.Response, context.CancelFunc) {
		ctx, cancel := context.WithCancel(t.Context())
		req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/ocasiones/"+strconv.FormatInt(oid, 10)+"/directo", nil)
		req.Header.Set(testCuenta, strconv.FormatInt(cuenta, 10))
		resp, err := srv.Client().Do(req)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		t.Cleanup(func() { cancel(); resp.Body.Close() })
		return resp, cancel
	}
	var cancels []context.CancelFunc
	for i := 0; i < amigo.MaxStreamsPerCuenta; i++ {
		resp, cancel := open(ana.cuenta)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("stream %d: status %d", i, resp.StatusCode)
		}
		cancels = append(cancels, cancel)
	}
	if resp, _ := open(ana.cuenta); resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("stream over the cap: status %d, want 429", resp.StatusCode)
	}
	if resp, _ := open(ben.cuenta); resp.StatusCode != http.StatusOK {
		t.Fatalf("another account is capped too: status %d", resp.StatusCode)
	}
	cancels[0]()
	deadline := time.Now().Add(3 * time.Second)
	for {
		resp, _ := open(ana.cuenta)
		if resp.StatusCode == http.StatusOK {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("closing a stream did not free a slot")
		}
		<-time.After(20 * time.Millisecond)
	}
}

func TestStreamEndsOnAHeartbeatOnceTheAccountLeftTheFamily(t *testing.T) {
	e := newEnv(t)
	ana, ben := e.person(t, "Ana"), e.person(t, "Ben")
	fam := e.family(t, ana, ben)
	oid := e.amigo(t, fam)
	e.svc = amigo.New(e.db, func(_ http.ResponseWriter, r *http.Request) (amigo.Viewer, bool) {
		id, err := strconv.ParseInt(r.Header.Get(testCuenta), 10, 64)
		return amigo.Viewer{CuentaID: id}, err == nil
	}, amigo.Config{Heartbeat: 40 * time.Millisecond})
	mux := http.NewServeMux()
	e.svc.Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	s := e.connect(t, srv, ben.cuenta, oid)
	for !strings.HasPrefix(s.line(t), ": ping") {
	}
	e.exec(t, `DELETE FROM miembros WHERE familia_id = ? AND perfil_id = ?`, fam, ben.perfil)
	deadline := time.After(3 * time.Second)
	for {
		select {
		case _, ok := <-s.lines:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("the stream of an account that left is still open")
		}
	}
}
