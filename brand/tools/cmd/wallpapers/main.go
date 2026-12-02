// Command wallpapers writes the Familista screen backgrounds (brand/wallpapers),
// checks that decoration stays faint inside each content-safe zone and renders
// the contact sheet. Run from the repository root:
//
//	go run ./brand/tools/cmd/wallpapers
//
// Needs rsvg-convert and oxipng on PATH for the sheet (-sheet=false skips it).
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// maxTile is the coverage budget: the mean ink of any tile under the safe zone.
const maxTile = .08

func fileName(s screen, t theme, f format) string {
	return s.name + "-" + t.name + "-" + f.name
}

func main() {
	out := flag.String("out", "brand/wallpapers", "output directory")
	sheet := flag.Bool("sheet", true, "render previews, check coverage and write wallpapers-sheet.png")
	keep := flag.String("previews", "", "keep the half-size PNG previews in this directory")
	flag.Parse()
	must(os.MkdirAll(*out, 0o755))
	for _, s := range allScreens() {
		for _, t := range themes {
			for _, f := range formats {
				svg, _ := render(s, t, f)
				p := filepath.Join(*out, fileName(s, t, f)+".svg")
				must(os.WriteFile(p, []byte(svg), 0o644))
				fmt.Printf("%-34s %6.1f KB\n", filepath.Base(p), float64(len(svg))/1024)
			}
		}
	}
	if !*sheet {
		return
	}
	tmp := *keep
	if tmp == "" {
		var err error
		tmp, err = os.MkdirTemp("", "wallpapers-")
		must(err)
		defer os.RemoveAll(tmp)
	}
	must(os.MkdirAll(tmp, 0o755))
	failed := false
	fmt.Println("\ncoverage under the safe zone (mean / worst 96 px tile, budget", maxTile, ")")
	for _, s := range allScreens() {
		for _, t := range themes {
			for _, f := range formats {
				name := fileName(s, t, f)
				png := filepath.Join(tmp, name+".png")
				run("rsvg-convert", "-w", strconv.Itoa(int(f.W/2)), "-o", png, filepath.Join(*out, name+".svg"))
				r := s.safe(f)
				mean, worst := coverage(png, rect{r.X / 2, r.Y / 2, r.W / 2, r.H / 2}, t.ground, t.line)
				flag := ""
				if worst > maxTile {
					flag, failed = "  OVER BUDGET", true
				}
				fmt.Printf("%-30s %5.1f%% / %5.1f%%%s\n", name, mean*100, worst*100, flag)
			}
		}
	}
	writeSheet(tmp, *out)
	if failed {
		fmt.Fprintln(os.Stderr, "some safe zones are over the coverage budget")
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stderr = os.Stderr
	must(cmd.Run())
}

func hexRGB(s string) [3]float64 {
	v, _ := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	return [3]float64{float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255)}
}

// coverage is how far pixels in r move from the ground towards the line colour
// (0 = bare ground, 1 = solid ink): the mean and the worst 48 px tile.
func coverage(file string, r rect, ground, ink string) (mean, worst float64) {
	img, at := inkMap(file, ground, ink)
	b := image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H)).Intersect(img.Bounds())
	const tile = 48
	var sum float64
	var cnt int
	for ty := b.Min.Y; ty < b.Max.Y; ty += tile {
		for tx := b.Min.X; tx < b.Max.X; tx += tile {
			var ts float64
			var tc int
			for y := ty; y < min(ty+tile, b.Max.Y); y++ {
				for x := tx; x < min(tx+tile, b.Max.X); x++ {
					v := at(x, y)
					ts += v
					tc++
				}
			}
			sum += ts
			cnt += tc
			if tc > tile*tile/4 {
				worst = math.Max(worst, ts/float64(tc))
			}
		}
	}
	return sum / float64(cnt), worst
}

// inkMap decodes a PNG and returns it with a function giving, per pixel, how far
// it sits from the ground colour towards the ink colour (0 = bare ground, 1 = solid ink).
func inkMap(file, ground, ink string) (image.Image, func(x, y int) float64) {
	fh, err := os.Open(file)
	must(err)
	defer fh.Close()
	img, err := png.Decode(fh)
	must(err)
	g, l := hexRGB(ground), hexRGB(ink)
	full := math.Abs(l[0]-g[0]) + math.Abs(l[1]-g[1]) + math.Abs(l[2]-g[2])
	return img, func(x, y int) float64 {
		cr, cg, cb, _ := img.At(x, y).RGBA()
		d := math.Abs(float64(cr>>8)-g[0]) + math.Abs(float64(cg>>8)-g[1]) + math.Abs(float64(cb>>8)-g[2])
		return math.Min(1, d/full)
	}
}

// inked is the share of pixels in r that carry any visible ink (at least 3 % of full strength).
func inked(file string, r rect, ground, ink string) float64 {
	img, at := inkMap(file, ground, ink)
	b := image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H)).Intersect(img.Bounds())
	var on, all int
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			all++
			if at(x, y) >= .03 {
				on++
			}
		}
	}
	if all == 0 {
		return 0
	}
	return float64(on) / float64(all)
}
