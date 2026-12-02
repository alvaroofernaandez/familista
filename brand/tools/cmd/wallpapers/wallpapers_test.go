package main

import (
	"encoding/xml"
	"github.com/alvaroofernaandez/familista/brand/tools/tokens"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func eachWallpaper(t *testing.T, fn func(t *testing.T, s screen, th theme, f format)) {
	t.Helper()
	if len(screens) != 10 || len(themes) != 3 || len(formats) != 2 {
		t.Fatalf("want 10 screens x 3 themes x 2 formats, got %d x %d x %d", len(screens), len(themes), len(formats))
	}
	for _, s := range allScreens() {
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
		if n := len(a); n == 0 || n > 40*1024 {
			t.Fatalf("size %d bytes, want 1..40960", n)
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

// raster renders one wallpaper to a half-size PNG, or skips when rsvg-convert is missing.
func raster(t *testing.T, s screen, th theme, f format) string {
	t.Helper()
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert not on PATH")
	}
	svg, _ := render(s, th, f)
	dir := t.TempDir()
	in, out := filepath.Join(dir, "w.svg"), filepath.Join(dir, "w.png")
	if err := os.WriteFile(in, []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("rsvg-convert", "-w", strconv.Itoa(int(f.W/2)), "-o", out, in).Run(); err != nil {
		t.Fatal(err)
	}
	return out
}

func half(r rect) rect { return rect{r.X / 2, r.Y / 2, r.W / 2, r.H / 2} }

// The decoration must never take over the content-safe zone: the worst tile stays
// at or under the README limit (8 % ink).
func TestSafeZoneInkStaysUnderLimit(t *testing.T) {
	eachWallpaper(t, func(t *testing.T, s screen, th theme, f format) {
		t.Parallel()
		_, worst := coverage(raster(t, s, th, f), half(s.safe(f)), th.ground, th.line)
		if worst > maxTile {
			t.Fatalf("worst tile %.1f%% ink in the safe zone, limit %.0f%%", worst*100, maxTile*100)
		}
	})
}

// minEdgeInk is the share of pixels each edge strip must carry: the frame is there on
// every side that has room for it.
const minEdgeInk = .02

// The frame must be present on every side: no empty edge band.
func TestEveryEdgeBandHasInk(t *testing.T) {
	eachWallpaper(t, func(t *testing.T, s screen, th theme, f format) {
		t.Parallel()
		safe := s.safe(f)
		strips := map[string]rect{
			"top":    {0, 0, f.W, safe.Y},
			"bottom": {0, safe.Y + safe.H, f.W, f.H - safe.Y - safe.H},
			"left":   {0, 0, safe.X, f.H},
			"right":  {safe.X + safe.W, 0, f.W - safe.X - safe.W, f.H},
		}
		png := raster(t, s, th, f)
		for side, r := range strips {
			if r.W < 24 || r.H < 24 {
				continue
			}
			if got := inked(png, half(r), th.ground, th.line); got < minEdgeInk {
				t.Errorf("%s band %+v has %.2f%% ink, want at least %.0f%%", side, r, got*100, minEdgeInk*100)
			}
		}
	})
}
