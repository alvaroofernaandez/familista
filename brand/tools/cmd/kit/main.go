// Command kit regenerates the logo kit SVG masters (brand/logo/kit/svg), web/favicon.svg,
// svg/_sizes.json and board/_meta.json, then the PNG rasters and favicon.ico.
//
// Run from the repo root:
//
//	go run ./brand/tools/cmd/kit -out brand/logo/kit
//
// PNGs and favicon.ico need rsvg-convert on PATH (the ICO container is written in Go).
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"

	"path/filepath"
	"strconv"
	"strings"

	"github.com/alvaroofernaandez/familista/brand/tools/hand"
	"github.com/alvaroofernaandez/familista/brand/tools/logo"
)

const rj = logo.RJ

func small(c logo.Pal, fillEnv bool) string {
	env := c.P
	if !fillEnv {
		env = "none"
	}
	return fmt.Sprintf(`<path fill="%[1]s" stroke="%[2]s" stroke-width="18" %[6]s d="M46 108 L60 46 L97 84 L128 30 L159 84 L196 46 L210 108 Z"/>`+
		`<rect x="30" y="104" width="196" height="124" rx="16" fill="%[4]s" stroke="%[2]s" stroke-width="20"/>`+
		`<path d="M48 122 L128 180 L208 122" fill="none" stroke="%[2]s" stroke-width="18" %[6]s/>`+
		`<g fill="%[3]s"><circle cx="60" cy="36" r="15"/><circle cx="128" cy="20" r="16"/><circle cx="196" cy="36" r="15"/></g>`,
		c.A, c.I, c.B, env, c.P, rj)
}

type file struct {
	name, inner string
	w, h        float64
}

func lum(h string) float64 {
	var r [3]float64
	for i := range r {
		v, _ := strconv.ParseUint(h[1+2*i:3+2*i], 16, 8)
		x := float64(v) / 255
		if x <= .04045 {
			x /= 12.92
		} else {
			x = math.Pow((x+.055)/1.055, 2.4)
		}
		r[i] = x
	}
	return .2126*r[0] + .7152*r[1] + .0722*r[2]
}

func contrast(a, b string) float64 {
	x, y := lum(a), lum(b)
	if x < y {
		x, y = y, x
	}
	return (x + .05) / (y + .05)
}

func rgb(h string) [3]int {
	var r [3]int
	for i := range r {
		v, _ := strconv.ParseUint(h[1+2*i:3+2*i], 16, 8)
		r[i] = int(v)
	}
	return r
}

func rnd(v float64) int { return int(math.RoundToEven(v)) }

func cmyk(h string) string {
	c := rgb(h)
	var f [3]float64
	k := 0.0
	for i := range f {
		f[i] = float64(c[i]) / 255
		k = math.Max(k, f[i])
	}
	k = 1 - k
	if k == 1 {
		return "0 0 0 100"
	}
	s := ""
	for i := range f {
		s += strconv.Itoa(rnd((1-f[i]-k)/(1-k)*100)) + " "
	}
	return s + strconv.Itoa(rnd(k*100))
}

func main() {
	wmPath := flag.String("wordmarks", "brand/tools/wordmarks.json", "cached outlined wordmarks")
	out := flag.String("out", "brand/logo/kit", "kit folder")
	noPNG := flag.Bool("no-png", false, "write the SVGs and JSON only")
	flag.Parse()
	WM, err := logo.LoadWordmarks(*wmPath)
	must(err)
	w8 := WM["p8"]
	for _, s := range []string{"svg", "png", "web", "board"} {
		must(os.MkdirAll(filepath.Join(*out, s), 0o755))
	}
	c := logo.Pal{I: "#2D4E9C", A: "#F7C843", B: "#E94B3C", P: "#FFFDF6"}
	cr := c
	cr.I = c.P
	const WH, WCY = 116.0, 140.0
	H := func(sym, col string) (string, float64, float64) {
		t, ww := logo.Wm(w8, col, 292, WCY, WH)
		return sym + t, 292 + ww + 8, 256
	}
	S := func(sym, col string) (string, float64, float64) {
		h := WH * .82
		ww := w8.W * h / w8.H
		W := math.Max(256, ww+16)
		t, _ := logo.Wm(w8, col, (W-ww)/2, 256+34+h/2, h)
		return fmt.Sprintf(`<g transform="translate(%s 0)">%s</g>`, hand.F((W-256)/2, 1), sym) + t, W, 256 + 40 + h
	}
	variants := []struct {
		suf string
		c   logo.Pal
		wc  string
	}{{"", c, c.I}, {"-reversed", cr, c.P}, {"-black", logo.Mono("#111111", "#FFFFFF"), "#111111"}, {"-white", logo.Mono("#FFFFFF", "#2D4E9C"), "#FFFFFF"}}
	var files []file
	for _, v := range variants {
		sym := logo.S8(v.c)
		files = append(files, file{"symbol" + v.suf, sym, 256, 256}, file{"symbol-small" + v.suf, small(v.c, true), 256, 256})
		i, w, h := H(sym, v.wc)
		files = append(files, file{"horizontal" + v.suf, i, w, h})
		i, w, h = S(sym, v.wc)
		files = append(files, file{"stacked" + v.suf, i, w, h})
		t, ww := logo.Wm(w8, v.wc, 4, 64, 116)
		files = append(files, file{"wordmark" + v.suf, t, ww + 8, 128})
	}
	icon := func(pad, r string) string {
		return fmt.Sprintf(`<rect width="256" height="256" rx="%s" fill="%s"/><g transform="translate(128 132) scale(%s) translate(-128 -128)">%s</g>`, r, c.I, pad, small(cr, false))
	}
	files = append(files, file{"app-icon", icon("0.72", "56"), 256, 256}, file{"app-icon-maskable", icon("0.56", "0"), 256, 256})
	for _, f := range files {
		write(filepath.Join(*out, "svg", f.name+".svg"), logo.Svgf(f.inner, f.w, f.h))
	}
	write(filepath.Join(*out, "web", "favicon.svg"), logo.Svgf(small(c, true), 256, 256))

	var sz []string
	for _, f := range files {
		sz = append(sz, fmt.Sprintf(`"%s": [%d, %d]`, f.name, rnd(f.w), rnd(f.h)))
	}
	write(filepath.Join(*out, "svg", "_sizes.json"), "{"+strings.Join(sz, ", ")+"}")

	pairs := []struct{ name, a, b string }{
		{"Ink on Paper", "#2D4E9C", "#FFFDF6"}, {"Paper on Ink", "#FFFDF6", "#2D4E9C"}, {"Ink on Crown yellow", "#2D4E9C", "#F7C843"},
		{"Seal red on Paper", "#E94B3C", "#FFFDF6"}, {"Paper on Seal red", "#FFFDF6", "#E94B3C"}, {"Crown yellow on Paper", "#F7C843", "#FFFDF6"}}
	cols := []struct{ k, hex string }{{"I", c.I}, {"A", c.A}, {"B", c.B}, {"P", c.P}}
	var m strings.Builder
	m.WriteString("{\n \"contrast\": {\n")
	for i, p := range pairs {
		v, _ := strconv.ParseFloat(hand.F(contrast(p.a, p.b), 2), 64)
		sep := ","
		if i == len(pairs)-1 {
			sep = ""
		}
		fmt.Fprintf(&m, "  %q: %s%s\n", p.name, hand.Repr(v), sep)
	}
	m.WriteString(" },\n \"cmyk\": {\n")
	for i, k := range cols {
		fmt.Fprintf(&m, "  %q: %q%s\n", k.k, cmyk(k.hex), map[bool]string{true: "", false: ","}[i == len(cols)-1])
	}
	m.WriteString(" },\n \"rgb\": {\n")
	for i, k := range cols {
		r := rgb(k.hex)
		fmt.Fprintf(&m, "  %q: [\n   %d,\n   %d,\n   %d\n  ]%s\n", k.k, r[0], r[1], r[2], map[bool]string{true: "", false: ","}[i == len(cols)-1])
	}
	m.WriteString(" }\n}")
	write(filepath.Join(*out, "board", "_meta.json"), m.String())
	if !*noPNG {
		rasters(*out, files)
	}
}

// rasters renders png/ (1200 px wide, small cut and app icons 512), the web icons and favicon.ico.
func rasters(out string, files []file) {
	for _, f := range files {
		w := "1200"
		if strings.HasPrefix(f.name, "symbol-small") || strings.HasPrefix(f.name, "app-icon") {
			w = "512"
		}
		must(hand.Rsvg(filepath.Join(out, "svg", f.name+".svg"), filepath.Join(out, "png", f.name+".png"), "-w", w))
	}
	web := func(svg string, w int, name string) {
		must(hand.Rsvg(filepath.Join(out, "svg", svg+".svg"), filepath.Join(out, "web", name), "-w", strconv.Itoa(w)))
	}
	web("app-icon", 180, "apple-touch-icon.png")
	web("app-icon", 192, "icon-192.png")
	web("app-icon", 512, "icon-512.png")
	web("app-icon-maskable", 512, "icon-maskable-512.png")
	var pngs [][]byte
	for _, s := range []int{16, 32, 48} {
		tmp := filepath.Join(out, "web", fmt.Sprintf(".ico-%d.png", s))
		must(hand.Rsvg(filepath.Join(out, "web", "favicon.svg"), tmp, "-w", strconv.Itoa(s)))
		b, err := os.ReadFile(tmp)
		must(err)
		must(os.Remove(tmp))
		pngs = append(pngs, b)
	}
	write(filepath.Join(out, "web", "favicon.ico"), string(ico(pngs, []int{16, 32, 48})))
}

// ico packs PNG images into an ICO container (PNG-in-ICO, 32 bpp).
func ico(pngs [][]byte, sizes []int) []byte {
	var b []byte
	le16 := func(v int) { b = append(b, byte(v), byte(v>>8)) }
	le32 := func(v int) { b = append(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24)) }
	le16(0)
	le16(1)
	le16(len(pngs))
	off := 6 + 16*len(pngs)
	for i, p := range pngs {
		b = append(b, byte(sizes[i]), byte(sizes[i]), 0, 0)
		le16(0)
		le16(32)
		le32(len(p))
		le32(off)
		off += len(p)
	}
	for _, p := range pngs {
		b = append(b, p...)
	}
	return b
}

func write(path, s string) { must(os.WriteFile(path, []byte(s), 0o644)) }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
