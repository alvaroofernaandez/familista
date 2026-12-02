// Command build2 regenerates the eight logo proposals (brand/logo/explorations/proposals-v2):
// per proposal the symbol, horizontal, stacked, mono and app-icon SVGs plus a sheet, and
// one overview.
//
// Run from the repo root:
//
//	go run ./brand/tools/cmd/build2 -out brand/logo/explorations/proposals-v2
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/alvaroofernaandez/familista/brand/tools/hand"
	"github.com/alvaroofernaandez/familista/brand/tools/logo"
)

type prop struct {
	key, name, font, idea string
	pal                   logo.Pal
	rmode                 string
	wh, wcy               float64
}

var props = []prop{
	{"p1", "Sobre goloso", "Caprasimo", "Corona de puntas redondas sobre un sobre macizo: gordita, golosa, de roscón.", logo.Pal{I: "#2E1A12", A: "#FF7A1A", B: "#FFC83D", P: "#FFF4E6"}, "swap", 116, 146},
	{"p2", "Carta lacrada", "Piazzolla", "El lacre que cierra la carta lleva grabada la corona.", logo.Pal{I: "#1F3A2E", A: "#D9A441", B: "#B8322A", P: "#F6F0E4"}, "ink", 104, 136},
	{"p3", "Carta al vuelo", "Shrikhand", "La carta sale disparada hacia Oriente con la corona ladeada.", logo.Pal{I: "#1C1838", A: "#F4A81D", B: "#D7263D", P: "#FFF6EC"}, "ink", 112, 150},
	{"p4", "Bloques", "Familjen Grotesk", "Corona, solapa y sobre como tres bloques de color puros.", logo.Pal{I: "#2340B5", A: "#FFC629", B: "#E8412C", P: "#F2EFE8"}, "swap", 112, 140},
	{"p5", "Lacre", "Gloock", "Sello de cera irregular con la carta coronada en relieve.", logo.Pal{I: "#2E1A2B", A: "#C9A04A", B: "#A8231C", P: "#F7F2EA"}, "ink", 104, 128},
	{"p6", "Pegatina", "Corben", "Pegatina de nevera con borde blanco, aire setentero.", logo.Pal{I: "#3A2A1C", A: "#F7A072", B: "#6E7B35", P: "#FCEEDC"}, "keep", 112, 140},
	{"p7", "Sello postal", "Besley", "Sello de correos dentado: la carta coronada ya va franqueada.", logo.Pal{I: "#1E2A44", A: "#E2A321", B: "#C63A2B", P: "#F4ECDE"}, "keep", 92, 128},
	{"p8", "Dibujo", "Gluten", "Trazada a mano, como la carta que escribe un niño.", logo.Pal{I: "#2D4E9C", A: "#F7C843", B: "#E94B3C", P: "#FFFDF6"}, "ink", 116, 140},
}

func rev(c logo.Pal, mode string) logo.Pal {
	switch mode {
	case "swap":
		c.I, c.P = c.P, c.I
	case "ink":
		c.I = c.P
	}
	return c
}

func label(x, y float64, t, col string) string {
	return fmt.Sprintf(`<text x="%s" y="%s" font-family="Helvetica" font-size="15" fill="%s">%s</text>`, hand.Num(x, 6), hand.Num(y, 6), col, t)
}

func main() {
	wmPath := flag.String("wordmarks", "brand/tools/wordmarks.json", "cached outlined wordmarks")
	out := flag.String("out", "brand/logo/explorations/proposals-v2", "output folder")
	flag.Parse()
	WM, err := logo.LoadWordmarks(*wmPath)
	must(err)
	n2 := func(v float64) string { return hand.Num(v, 6) }

	horiz := func(k, sym, col string, h, cy float64) (string, float64, float64) {
		t, ww := logo.Wm(WM[k], col, 292, cy, h)
		return sym + t, 292 + ww + 8, 256
	}
	stacked := func(k, sym, col string, h float64) (string, float64, float64) {
		ww := WM[k].W * (h * .82) / WM[k].H
		W := math.Max(256, ww+16)
		t, _ := logo.Wm(WM[k], col, (W-ww)/2, 256+34+h*.41, h*.82)
		return fmt.Sprintf(`<g transform="translate(%s 0)">%s</g>`, hand.F((W-256)/2, 1), sym) + t, W, 256 + 40 + h*.82
	}

	var over []string
	for i, pr := range props {
		n := i + 1
		c := pr.pal
		cr := rev(c, pr.rmode)
		dir := filepath.Join(*out, fmt.Sprintf("%02d-%s", n, pr.key))
		must(os.MkdirAll(dir, 0o755))
		sym, symr := logo.Symbol(pr.key, c), logo.Symbol(pr.key, cr)
		H, Hw, Hh := horiz(pr.key, sym, c.I, pr.wh, pr.wcy)
		HR, _, _ := horiz(pr.key, symr, c.P, pr.wh, pr.wcy)
		ST, Sw, Sh := stacked(pr.key, sym, c.I, pr.wh)
		MB, _, _ := horiz(pr.key, logo.Symbol(pr.key, logo.Mono("#111111", "#FFFFFF")), "#111111", pr.wh, pr.wcy)
		MW, _, _ := horiz(pr.key, logo.Symbol(pr.key, logo.Mono("#FFFFFF", c.I)), "#FFFFFF", pr.wh, pr.wcy)
		icon := fmt.Sprintf(`<rect width="256" height="256" rx="56" fill="%s"/><g transform="translate(128 128) scale(.74) translate(-128 -128)">%s</g>`, c.I, symr)
		for _, f := range []struct {
			name, inner string
			w, h        float64
		}{{"symbol", sym, 256, 256}, {"symbol-reversed", symr, 256, 256}, {"horizontal", H, Hw, Hh}, {"horizontal-reversed", HR, Hw, Hh},
			{"stacked", ST, Sw, Sh}, {"mono-black", MB, Hw, Hh}, {"mono-white", MW, Hw, Hh}, {"app-icon", icon, 256, 256}} {
			write(filepath.Join(dir, f.name+".svg"), logo.Svgf(f.inner, f.w, f.h))
		}
		g := []string{
			`<rect width="1600" height="1000" fill="#ECEAE6"/>`,
			fmt.Sprintf(`<text x="40" y="62" font-family="Helvetica" font-weight="bold" font-size="34" fill="#1d1b19">%02d · %s</text>`, n, pr.name),
			fmt.Sprintf(`<text x="40" y="92" font-family="Helvetica" font-size="18" fill="#5d5952">Tipografía: %s (OFL) · %s</text>`, pr.font, pr.idea),
		}
		for j, sw := range []struct{ nm, col string }{{"Tinta", c.I}, {"Acento", c.A}, {"Acento 2", c.B}, {"Papel", c.P}} {
			x := float64(1000 + j*140)
			g = append(g, fmt.Sprintf(`<rect x="%s" y="34" width="40" height="40" rx="8" fill="%s" stroke="#cfcac2"/>%s%s`, n2(x), sw.col, label(x+48, 52, sw.nm, "#333"), label(x+48, 70, sw.col, "#6b6760")))
		}
		P := logo.Place
		add := func(f string, a ...any) { g = append(g, fmt.Sprintf(f, a...)) }
		add(`<rect x="40" y="112" width="760" height="380" rx="16" fill="%s"/>%s%s`, c.P, P(H, Hw, Hh, 90, 162, 660, 280), label(60, 476, "Horizontal", "#6b6760"))
		add(`<rect x="820" y="112" width="740" height="380" rx="16" fill="%s"/>%s%s`, c.I, P(HR, Hw, Hh, 870, 162, 640, 280), label(840, 476, "Invertida", c.P))
		add(`<rect x="40" y="512" width="370" height="450" rx="16" fill="#FFFFFF"/>%s%s`, P(ST, Sw, Sh, 70, 552, 310, 350), label(60, 946, "Apilada", "#6b6760"))
		add(`<rect x="430" y="512" width="370" height="450" rx="16" fill="%s"/>%s%s`, c.P, P(sym, 256, 256, 485, 572, 260, 300), label(450, 946, "Símbolo", "#6b6760"))
		add(`<rect x="820" y="512" width="370" height="217" rx="16" fill="#FFFFFF"/>%s%s`, P(MB, Hw, Hh, 850, 552, 310, 130), label(840, 714, "Una tinta · negro", "#6b6760"))
		add(`<rect x="820" y="745" width="370" height="217" rx="16" fill="%s"/>%s%s`, c.I, P(MW, Hw, Hh, 850, 785, 310, 130), label(840, 946, "Una tinta · blanco", c.P))
		add(`<rect x="1210" y="512" width="350" height="450" rx="16" fill="#FFFFFF"/>%s%s`, P(icon, 256, 256, 1240, 542, 140, 140), label(1240, 706, "Icono de app", "#6b6760"))
		add(`<circle cx="1480" cy="612" r="58" fill="%s"/>%s%s`, c.I, P(symr, 256, 256, 1442, 574, 76, 76), label(1428, 706, "Avatar", "#6b6760"))
		for _, s := range []struct{ sz, x float64 }{{48, 1240}, {32, 1310}, {16, 1364}} {
			// Python prints 780-sz/2-4 as a float (752.0), the others as ints.
			add(`<rect x="%s" y="%s" width="%s" height="%s" rx="6" fill="%s"/>%s`, n2(s.x-4), hand.Repr(780-s.sz/2-4), n2(s.sz+8), n2(s.sz+8), c.P, P(sym, 256, 256, s.x, 780-s.sz/2, s.sz, s.sz))
		}
		g = append(g, label(1240, 840, "Favicon 48 · 32 · 16 px", "#6b6760"))
		add(`<rect x="1240" y="866" width="290" height="44" rx="10" fill="#F3F1EC"/>%s<text x="1286" y="894" font-family="Helvetica" font-size="15" fill="#333">Familista · Vuestras cartas</text>`, P(sym, 256, 256, 1252, 876, 24, 24))
		writePNG(filepath.Join(dir, "sheet"), fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1600" height="1000" viewBox="0 0 1600 1000">%s</svg>`, strings.Join(g, "")))
		col, row := (n-1)%2, (n-1)/2
		X, Y := float64(40+col*770), float64(110+row*220)
		over = append(over, fmt.Sprintf(`<rect x="%s" y="%s" width="750" height="200" rx="16" fill="%s"/>%s<text x="%s" y="%s" font-family="Helvetica" font-size="15" fill="#6b6760">%02d · %s · %s</text>`,
			n2(X), n2(Y), c.P, P(H, Hw, Hh, X+50, Y+34, 650, 130), n2(X+20), n2(Y+188), n, pr.name, pr.font))
	}
	write(filepath.Join(*out, "00-overview.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="1580" height="1000" viewBox="0 0 1580 1000"><rect width="1580" height="1000" fill="#ECEAE6"/><text x="40" y="70" font-family="Helvetica" font-weight="bold" font-size="34" fill="#1d1b19">Familista · 8 propuestas</text>`+strings.Join(over, "")+`</svg>`)
}

func write(path, s string) { must(os.WriteFile(path, []byte(s), 0o644)) }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// writePNG writes base.svg and rasterises it to base.png with rsvg-convert.
func writePNG(base, s string) {
	write(base+".svg", s)
	must(hand.Rsvg(base+".svg", base+".png"))
}
