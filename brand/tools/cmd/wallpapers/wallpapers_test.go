package main

import (
	"encoding/xml"
	"github.com/alvaroofernaandez/familista/brand/tools/tokens"
	"io"
	"strings"
	"testing"
)

func eachWallpaper(t *testing.T, fn func(t *testing.T, s screen, th theme, f format)) {
	t.Helper()
	if len(screens) != 10 || len(themes) != 3 || len(formats) != 2 {
		t.Fatalf("want 10 screens x 3 themes x 2 formats, got %d x %d x %d", len(screens), len(themes), len(formats))
	}
	for _, s := range screens {
		for _, th := range themes {
			for _, f := range formats {
				t.Run(s.name+"-"+th.name+"-"+f.name, func(t *testing.T) { fn(t, s, th, f) })
			}
		}
	}
}

func TestWallpapersAreDeterministicSmallAndValid(t *testing.T) {
	eachWallpaper(t, func(t *testing.T, s screen, th theme, f format) {
		a, _ := render(s, th, f)
		b, _ := render(s, th, f)
		if a != b {
			t.Fatal("output differs between two runs")
		}
		if n := len(a); n == 0 || n > 30*1024 {
			t.Fatalf("size %d bytes, want 1..30720", n)
		}
		dec := xml.NewDecoder(strings.NewReader(a))
		for {
			if _, err := dec.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("invalid XML: %v", err)
			}
		}
	})
}

// Focal (near) motifs must never sit inside the content-safe zone; only the faint
// far layer and paper texture may cross it.
func TestNearMotifsStayOutOfSafeZone(t *testing.T) {
	eachWallpaper(t, func(t *testing.T, s screen, th theme, f format) {
		_, placed := render(s, th, f)
		safe := s.safe(f)
		if safe.W <= 0 || safe.H <= 0 {
			t.Fatal("no safe zone")
		}
		for _, p := range placed {
			if p.near && safe.hitsCircle(p.x, p.y, p.r) {
				t.Errorf("near motif %q at (%.0f,%.0f) r%.0f overlaps safe zone %+v", p.id, p.x, p.y, p.r, safe)
			}
		}
	})
}

// The ground of every wallpaper is a brand token, never a hard-coded colour.
func TestGroundsComeFromTokens(t *testing.T) {
	tk, _, err := tokens.Load()
	if err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{"light": "light", "dark": "dark", "hc": "light"} {
		want, err := tk.Hex("theme", path, "bg")
		if err != nil {
			t.Fatal(err)
		}
		for _, th := range themes {
			if th.name == name && th.ground != want {
				t.Errorf("%s ground = %s, want %s from theme.%s.bg", name, th.ground, want, path)
			}
		}
	}
}
