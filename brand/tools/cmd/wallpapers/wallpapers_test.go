package main

import (
	"encoding/xml"
	"github.com/alvaroofernaandez/familista/brand/tools/tokens"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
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

// heroMin is the smallest bounding radius (canvas px at scale k = 1) of a scene's hero.
const heroMin = 52.0

// Each wallpaper is a composed scene (F7): one hero clearly bigger than anything
// else, and no big motif repeated right next to itself.
func TestSceneHasOneHeroAndNoTwinMotifs(t *testing.T) {
	eachWallpaper(t, func(t *testing.T, s screen, th theme, f format) {
		_, placed := render(s, th, f)
		var near []placement
		for _, p := range placed {
			if p.near {
				near = append(near, p)
			}
		}
		sort.Slice(near, func(i, j int) bool { return near[i].r > near[j].r })
		if len(near) < 2 {
			t.Fatalf("%d near motifs, want a hero and supporting motifs", len(near))
		}
		if hero := near[0]; hero.r < heroMin*f.k {
			t.Errorf("biggest motif %q r%.0f, want a hero of at least r%.0f", hero.id, hero.r, heroMin*f.k)
		}
		if near[0].r < 1.3*near[1].r {
			t.Errorf("hero %q r%.0f is not clearly bigger than %q r%.0f (want 1.3x)", near[0].id, near[0].r, near[1].id, near[1].r)
		}
		for i, a := range near {
			for _, b := range near[i+1:] {
				if a.id == b.id && b.r >= 36*f.k && math.Hypot(a.x-b.x, a.y-b.y) < 2.5*(a.r+b.r) {
					t.Errorf("twin %q motifs side by side at (%.0f,%.0f) and (%.0f,%.0f)", a.id, a.x, a.y, b.x, b.y)
				}
			}
		}
	})
}

// Around the content there is drawing, but also deliberate empty stretches: at least
// a third of the 96 px tiles outside the safe zone carry (almost) no ink.
func TestInkOutsideSafeZoneWithNegativeSpace(t *testing.T) {
	eachWallpaper(t, func(t *testing.T, s screen, th theme, f format) {
		t.Parallel()
		safe := half(s.safe(f))
		png := raster(t, s, th, f)
		_, at := inkMap(png, th.ground, th.line)
		const tile = 48
		var tiles, empty, on, all int
		for ty := 0; ty+tile <= int(f.H/2); ty += tile {
			for tx := 0; tx+tile <= int(f.W/2); tx += tile {
				r := rect{float64(tx), float64(ty), tile, tile}
				if r.X < safe.X+safe.W && r.X+r.W > safe.X && r.Y < safe.Y+safe.H && r.Y+r.H > safe.Y {
					continue
				}
				tiles++
				ink := 0
				for y := ty; y < ty+tile; y++ {
					for x := tx; x < tx+tile; x++ {
						if at(x, y) >= .1 {
							ink++
						}
					}
				}
				on += ink
				all += tile * tile
				if ink < tile*tile/200 {
					empty++
				}
			}
		}
		if tiles == 0 {
			t.Fatal("no tiles outside the safe zone")
		}
		if got := float64(on) / float64(all); got < .01 {
			t.Errorf("%.2f%% of the pixels outside the safe zone carry ink, want at least 1%%", got*100)
		}
		if got := float64(empty) / float64(tiles); got < 1.0/3 {
			t.Errorf("%.0f%% of the tiles outside the safe zone are empty, want at least a third (negative space)", got*100)
		}
	})
}
