package main_test

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// waitHealthy polls url until it answers 200 or ctx ends, using a ticker.
func waitHealthy(ctx context.Context, url string, exited <-chan error) error {
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if resp, err := http.DefaultClient.Do(req); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-exited:
			if err == nil {
				err = context.Canceled
			}
			return err
		case <-tick.C:
		}
	}
}

func TestSmokeBinaryServesHealthAndStopsOnSIGTERM(t *testing.T) {
	if testing.Short() {
		t.Skip("smoke test builds and runs the real binary")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "familista")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	addr := freeAddr(t)
	cmd := exec.Command(bin)
	// Production mode with placeholder secrets: nothing is contacted at boot.
	cmd.Env = append(os.Environ(), "ADDR="+addr, "DATABASE_PATH="+filepath.Join(dir, "smoke.sqlite"), "DEV=0",
		"PUBLIC_URL=https://familista.test", "RESEND_API_KEY=placeholder",
		"TURNSTILE_SITE_KEY=placeholder", "TURNSTILE_SECRET_KEY=placeholder",
		"GOOGLE_CLIENT_ID=", "GOOGLE_CLIENT_SECRET=")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := waitHealthy(ctx, "http://"+addr+"/health", exited); err != nil {
		t.Fatalf("/health never returned 200: %v", err)
	}

	// Every API area must be mounted: signed out, each answers 401 (never the static fallback).
	for _, path := range []string{"/api/familias", "/api/familias/1/ocasiones", "/api/familias/1/ocasiones/1", "/api/ocasiones/1/perfiles/1/carta", "/api/ocasiones/1/perfiles/1/reservas", "/api/sugerencias"} {
		res, err := http.Get("http://" + addr + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("GET %s signed out = %d, want 401 (is the area mounted?)", path, res.StatusCode)
		}
	}

	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("binary did not exit cleanly after SIGTERM: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("binary did not exit after SIGTERM")
	}
}
