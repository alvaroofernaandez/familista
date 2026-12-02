// Command board builds the three presentation boards (cover, mockups, specs) of the logo
// kit from the kit SVG masters and renders them to PNG with rsvg-convert.
//
// Run from the repo root, after the kit command:
//
//	go run ./brand/tools/cmd/board -kit brand/logo/kit
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/alvaroofernaandez/familista/brand/tools/hand"
)

const I, A, B, P = "#2D4E9C", "#F7C843", "#E94B3C", "#FFFDF6"

var (
	kit string
	sz  map[string][2]int
	// Coordinates are Python ints or floats and print differently (38 vs 38.0), so the
	// helpers take any and format by dynamic type.
)

// num formats a Python int (38) or float (38.0) by dynamic type, so the helpers take any.
func num(v any) string {
	switch t := v.(type) {
	case int:
		return fmt.Sprint(t)
	case float64:
		return hand.Repr(t)
	}
	panic(fmt.Sprintf("num: %T", v))
}

func fv(v any) float64 {
	switch t := v.(type) {
	case int:
		return float64(t)
	case float64:
		return t
	}
	panic(fmt.Sprintf("fv: %T", v))
}

func inner(n string) string {
	b, err := os.ReadFile(filepath.Join(kit, "svg", n+".svg"))
	must(err)
	s := string(b)
	if strings.HasPrefix(s, "<svg") {
		_, s, _ = strings.Cut(s, ">")
	}
	return strings.TrimSuffix(s, "</svg>")
}

func put(n string, x, y, mw, mh any, align string) string {
	w, h := float64(sz[n][0]), float64(sz[n][1])
	fx, fy, fw, fh := fv(x), fv(y), fv(mw), fv(mh)
	s := min(fw/w, fh/h)
	W, H := w*s, h*s
	ox := fx
	if align != "left" {
		ox = fx + (fw-W)/2
	}
	return fmt.Sprintf(`<svg x="%s" y="%s" width="%s" height="%s" viewBox="0 0 %d %d">%s</svg>`,
		hand.F(ox, 1), hand.F(fy+(fh-H)/2, 1), hand.F(W, 1), hand.F(H, 1), sz[n][0], sz[n][1], inner(n))
}

// txt is the Python T(): size, colour, weight and anchor with their defaults when empty/zero.
type txt struct {
	size           int
	col, w, anchor string
}

func T(x, y any, t string, o txt) string {
	if o.size == 0 {
		o.size = 18
	}
	if o.col == "" {
		o.col = "#2b2b2b"
	}
	if o.w == "" {
		o.w = "normal"
	}
	if o.anchor == "" {
		o.anchor = "start"
	}
	return fmt.Sprintf(`<text x="%s" y="%s" font-family="Helvetica" font-size="%d" font-weight="%s" fill="%s" text-anchor="%s">%s</text>`,
		num(x), num(y), o.size, o.w, o.col, o.anchor, t)
}

func card(x, y, w, h int, fill, label string) string {
	if fill == "" {
		fill = "#FFFFFF"
	}
	s := fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" rx="20" fill="%s"/>`, x, y, w, h, fill)
	if label != "" {
		s += T(x+24, y+h-22, label, txt{16, "#77736b", "", ""})
	}
	return s
}

func slide(body, bg string) string {
	if bg == "" {
		bg = "#ECEAE6"
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1920" height="1080" viewBox="0 0 1920 1080"><rect width="1920" height="1080" fill="%s"/>%s</svg>`, bg, body)
}

func main() {
	flag.StringVar(&kit, "kit", "brand/logo/kit", "kit folder")
	noPNG := flag.Bool("no-png", false, "write the SVGs only")
	flag.Parse()
	raw, err := os.ReadFile(filepath.Join(kit, "svg", "_sizes.json"))
	must(err)
	must(json.Unmarshal(raw, &sz))
	raw, err = os.ReadFile(filepath.Join(kit, "board", "_meta.json"))
	must(err)
	var meta struct {
		Contrast map[string]float64
		Cmyk     map[string]string
		Rgb      map[string][3]int
	}
	must(json.Unmarshal(raw, &meta))
	lbl := map[string]string{"Crown yellow on Paper": "Corona sobre Papel", "Paper on Seal red": "Papel sobre Lacre", "Seal red on Paper": "Lacre sobre Papel",
		"Ink on Crown yellow": "Tinta sobre Corona", "Paper on Ink": "Papel sobre Tinta", "Ink on Paper": "Tinta sobre Papel"}
	contrastOrder := []string{"Ink on Paper", "Paper on Ink", "Ink on Crown yellow", "Seal red on Paper", "Paper on Seal red", "Crown yellow on Paper"}

	type board struct{ name, svg string }
	var out []board

	// 1 · cover
	out = append(out, board{"01-cover", slide(put("stacked", 660, 230, 600, 520, "mid")+
		T(960, 840, "La carta de toda la familia", txt{34, I, "bold", "middle"})+
		T(960, 1020, "Familista · Identidad de marca · v1 · diciembre 2026", txt{18, "#8a857c", "", "middle"}), P)})

	// 2 · mockups
	g := []string{T(80, 92, "En contexto", txt{40, "#1d1b19", "bold", ""})}
	X := []int{80, 680, 1280}
	Y := []int{140, 600}
	const W, H = 560, 420
	add := func(s ...string) { g = append(g, strings.Join(s, "")) }
	f := fmt.Sprintf
	// a) browser tab
	x, y := X[0], Y[0]
	add(card(x, y, W, H, "", "Pestaña del navegador · favicon"))
	add(f(`<rect x="%d" y="%d" width="%d" height="250" rx="14" fill="#DEE1E6"/><path d="M%d %d V%d Q%d %d %d %d H%d Q%d %d %d %d V%d Z" fill="#FFFFFF"/>`,
		x+30, y+40, W-60, x+50, y+100, y+66, x+50, y+54, x+62, y+54, x+290, x+302, y+54, x+302, y+66, y+100),
		put("symbol-small", x+66, y+64, 26, 26, "mid"), T(x+102, y+84, "Familista · La carta de Lucía", txt{15, "#222", "", ""}),
		f(`<rect x="%d" y="%d" width="%d" height="52" fill="#FFFFFF"/><rect x="%d" y="%d" width="%d" height="32" rx="16" fill="#F1F3F4"/>`, x+30, y+100, W-60, x+50, y+110, W-100),
		T(x+70, y+132, "familista.alvarofernandez.dev/lucia", txt{15, "#444", "", ""}),
		f(`<rect x="%d" y="%d" width="%d" height="138" fill="%s"/>`, x+30, y+152, W-60, P), put("horizontal", x+60, y+180, 220, 80, "left"))
	// b) phone home screen
	x, y = X[1], Y[0]
	add(card(x, y, W, H, "", "Pantalla de inicio · icono de app"))
	add(f(`<rect x="%d" y="%d" width="220" height="330" rx="34" fill="#22252B"/><rect x="%d" y="%d" width="200" height="310" rx="26" fill="#9FB3C8"/>`, x+170, y+30, x+180, y+40))
	for i := 0; i < 12; i++ {
		cx, cy := x+196+(i%4)*44, y+70+(i/4)*62
		if i == 5 {
			add(put("app-icon", cx, cy, 36, 36, "mid"))
		} else {
			add(f(`<rect x="%d" y="%d" width="36" height="36" rx="9" fill="#FFFFFF" fill-opacity=".55"/>`, cx, cy))
		}
	}
	add(T(x+284, y+180, "Familista", txt{10, "#FFFFFF", "", "middle"}))
	// c) app screen
	x, y = X[2], Y[0]
	add(card(x, y, W, H, "", "Cabecera de la app · lista"))
	add(f(`<rect x="%d" y="%d" width="%d" height="320" rx="16" fill="%s" stroke="#E7E1D4"/>`, x+30, y+30, W-60, P), put("horizontal", x+50, y+46, 170, 50, "left"),
		f(`<circle cx="%d" cy="%d" r="16" fill="%s"/>`, x+W-66, y+71, A), T(x+W-66, y+77, "L", txt{16, I, "bold", "middle"}),
		T(x+50, y+140, "La carta de Lucía", txt{24, I, "bold", ""}))
	for i, it := range [][2]string{{"Bici con cesta", "decathlon.es"}, {"Puzle de 1000 piezas", "Nota: de paisajes"}, {"Botas de lluvia amarillas", "Talla 34"}} {
		yy := y + 160 + i*58
		add(f(`<rect x="%d" y="%d" width="%d" height="48" rx="12" fill="#FFFFFF" stroke="#EDE7DA"/><circle cx="%d" cy="%d" r="6" fill="%s"/>`, x+50, yy, W-100, x+74, yy+24, B),
			T(x+92, yy+22, it[0], txt{16, "#222", "bold", ""}), T(x+92, yy+40, it[1], txt{13, "#7a756c", "", ""}))
	}
	// d) real envelope
	x, y = X[0], Y[1]
	add(card(x, y, W, H, "#E9E4DA", "Sobre impreso · campaña de Reyes"))
	add(f(`<g transform="rotate(-4 %d %d)"><rect x="%d" y="%d" width="420" height="260" rx="6" fill="%s" stroke="#DCD3C3"/>`, x+280, y+190, x+70, y+60, P),
		f(`<path d="M%d %d L%d %d L%d %d" fill="none" stroke="#E6DDCC" stroke-width="3"/>`, x+70, y+60, x+280, y+200, x+490, y+60),
		f(`<rect x="%d" y="%d" width="70" height="80" fill="%s"/>`, x+404, y+76, I), put("symbol-reversed", x+410, y+84, 58, 64, "mid"),
		T(x+100, y+250, "Para: Sus Majestades de Oriente", txt{17, I, "bold", ""}), T(x+100, y+276, "De: toda la familia, vía familista", txt{15, "#55606f", "", ""}), "</g>")
	// e) share card
	x, y = X[1], Y[1]
	add(card(x, y, W, H, "", "Vista previa del enlace de invitación"))
	add(f(`<rect x="%d" y="%d" width="440" height="300" rx="16" fill="#E7F6DE"/><rect x="%d" y="%d" width="400" height="150" rx="10" fill="%s"/>`, x+60, y+36, x+80, y+52, I),
		put("horizontal-reversed", x+110, y+82, 340, 90, "mid"), f(`<rect x="%d" y="%d" width="400" height="82" fill="#F4FAF0"/>`, x+80, y+202),
		T(x+96, y+232, "Únete a la familia García en Familista", txt{17, "#1d1b19", "bold", ""}), T(x+96, y+258, "Escribe tu carta y mira la de los demás.", txt{14, "#555", "", ""}),
		T(x+96, y+278, "familista.alvarofernandez.dev", txt{12, "#7a756c", "", ""}), T(x+470, y+320, "12:04 ✓✓", txt{12, "#6e8a62", "", "end"}))
	// f) avatar + sizes
	x, y = X[2], Y[1]
	add(card(x, y, W, H, "", "Avatar social · tamaños mínimos"))
	add(f(`<circle cx="%d" cy="%d" r="80" fill="%s"/>`, x+130, y+150, I), put("symbol-reversed", x+80, y+98, 100, 100, "mid"),
		T(x+240, y+140, "familista", txt{26, "#1d1b19", "bold", ""}), T(x+240, y+168, "@familista · cartas a los Reyes en familia", txt{15, "#6b6760", "", ""}))
	for _, s := range [][2]int{{64, 60}, {48, 150}, {32, 222}, {24, 278}, {16, 326}} {
		size, dx := s[0], s[1]
		n := "symbol"
		if size <= 48 {
			n = "symbol-small"
		}
		half := float64(size) / 2
		add(put(n, x+dx, float64(y+290)-half, size, size, "mid"), T(float64(x+dx)+half, y+340, fmt.Sprint(size), txt{12, "#8a857c", "", "middle"}))
	}
	out = append(out, board{"02-mockups", slide(strings.Join(g, ""), "")})

	// 3 · specs
	g = []string{T(80, 92, "Uso del logo", txt{40, "#1d1b19", "bold", ""})}
	add(card(80, 130, 900, 420, "", "Área de respeto: x = altura de la corona, por los cuatro lados"))
	w, h := float64(sz["horizontal"][0]), float64(sz["horizontal"][1])
	s := 560 / w
	lx, ly := 250, 250
	xx := 60 * s
	add(f(`<rect x="%s" y="%s" width="%s" height="%s" fill="none" stroke="%s" stroke-dasharray="8 6" stroke-width="2"/>`,
		hand.F(float64(lx)-xx, 0), hand.F(float64(ly)-xx, 0), hand.F(560+2*xx, 0), hand.F(h*s+2*xx, 0), B),
		put("horizontal", lx, ly, 560, h*s, "mid"),
		T(float64(lx)-xx/2, float64(ly)+h*s/2+6, "x", txt{20, B, "bold", "middle"}), T(lx+280, float64(ly)-xx/2+7, "x", txt{20, B, "bold", "middle"}))
	add(card(1000, 130, 840, 420, "", "Tamaños mínimos"))
	for i, it := range []struct {
		n, lab string
		mw     int
	}{{"horizontal", "Horizontal · 120 px / 30 mm", 120}, {"stacked", "Apilada · 72 px / 20 mm", 72}, {"symbol", "Símbolo · 49 px o más", 56}, {"symbol-small", "Corte pequeño · 16–48 px", 32}} {
		yy := 180 + i*88
		add(put(it.n, 1040, yy, it.mw, 64, "left"), T(1220, yy+38, it.lab, txt{18, "#333", "", ""}))
	}
	add(card(80, 570, 1180, 450, "", "Colores · contraste WCAG medido"))
	for i, c := range []struct{ n, hx, k string }{{"Tinta", I, "I"}, {"Corona", A, "A"}, {"Lacre", B, "B"}, {"Papel", P, "P"}} {
		xx2 := 110 + i*285
		r := meta.Rgb[c.k]
		add(f(`<rect x="%d" y="600" width="255" height="150" rx="14" fill="%s" stroke="#DDD6C8"/>`, xx2, c.hx), T(xx2, 782, c.n, txt{20, "#1d1b19", "bold", ""}),
			T(xx2, 806, "HEX "+c.hx, txt{15, "#444", "", ""}), T(xx2, 828, f("RGB %d %d %d", r[0], r[1], r[2]), txt{15, "#444", "", ""}),
			T(xx2, 850, "CMYK ≈ "+meta.Cmyk[c.k], txt{15, "#444", "", ""}))
	}
	cy := 890
	for _, k := range contrastOrder {
		v := meta.Contrast[k]
		ok := "nunca para texto"
		if v >= 4.5 {
			ok = "AA texto"
		} else if v >= 3 {
			ok = "solo gráficos / texto ≥ 24 px"
		}
		px, py := 110, cy
		if cy >= 960 {
			px, py = 640, cy-90
		}
		add(T(px, py, f("%s: %s:1 · %s", lbl[k], hand.Repr(v), ok), txt{15, "#333", "", ""}))
		cy += 30
	}
	add(card(1280, 570, 560, 450, "", "No hacer"))
	for i, bd := range []struct {
		lab    string
		filter bool
		none   bool
		tr     string
	}{{"deformar", false, false, `transform="scale(1.5 .7)"`}, {"recolorear", true, false, ""}, {"girar", false, false, `transform="rotate(-18 128 128)"`}, {"fondo sin contraste", false, true, ""}} {
		bx, by := 1310+(i%2)*260, 600+(i/2)*190
		fill := "#F6F3EC"
		if bd.none {
			fill = A
		}
		bg := f(`<rect x="%d" y="%d" width="240" height="160" rx="12" fill="%s"/>`, bx, by, fill)
		sym := inner("symbol")
		if !bd.none && !bd.filter {
			sym = fmt.Sprintf(`<g %s>%s</g>`, bd.tr, sym)
		}
		if bd.filter {
			sym = strings.ReplaceAll(strings.ReplaceAll(sym, I, "#3FA35B"), A, "#C77DFF")
		}
		add(bg, f(`<svg x="%d" y="%d" width="100" height="100" viewBox="0 0 256 256" overflow="visible">%s</svg>`, bx+70, by+20, sym),
			f(`<path d="M%d %d l22 22 m0 -22 l-22 22" stroke="%s" stroke-width="5" stroke-linecap="round"/>`, bx+206, by+12, B), T(bx+14, by+148, bd.lab, txt{14, "#333", "", ""}))
	}
	out = append(out, board{"03-specs", slide(strings.Join(g, ""), "")})

	for _, b := range out {
		svg := filepath.Join(kit, "board", b.name+".svg")
		must(os.WriteFile(svg, []byte(b.svg), 0o644))
		if !*noPNG {
			must(hand.Rsvg(svg, filepath.Join(kit, "board", b.name+".png")))
		}
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
