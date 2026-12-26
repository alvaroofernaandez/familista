// Command icons generates the Familista hand-drawn icons, the sprite and the contact sheet.
//
// Run from the repo root: go run ./brand/tools/cmd/icons   (PNG via rsvg-convert)
// Add an icon: write a function over *ctx, register it in icons. Each item is
// (kind, path) built with the helpers below; the seed is derived from the icon name and
// the item index, so existing icons never change when you add one.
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
)

const fill = ".18" // fill-opacity for meaning-carrying fills

type pt = hand.Pt

func p(x, y float64) pt { return pt{X: x, Y: y} }

type item struct{ kind, d string }

type ctx struct {
	seed, i int
	items   []item
}

func newCtx(name string) *ctx { return &ctx{seed: hand.SeedOf(name)} }

func (c *ctx) nx() int { c.i++; return c.seed + c.i*31 }

// L is an open stroke through pts (over .35, amp .2 unless stated).
func (c *ctx) L(pts ...pt) { c.Lo(.35, .2, pts...) }

func (c *ctx) Lo(over, amp float64, pts ...pt) {
	c.items = append(c.items, item{"s", hand.Line(pts, c.nx(), amp, 3.5, over, 2)})
}

// S is a closed outline; fill adds the .18 tint.
func (c *ctx) S(f bool, pts ...pt) {
	k := "s"
	if f {
		k = "f"
	}
	c.items = append(c.items, item{k, hand.Shape(pts, c.nx(), .2, 3.5, 2)})
}

func (c *ctx) C(cx, cy, r float64, f bool) { c.E(cx, cy, r, r, 0, f) }

func (c *ctx) E(cx, cy, rx, ry, rot float64, f bool) {
	k := "s"
	if f {
		k = "f"
	}
	c.items = append(c.items, item{k, hand.Ellipse(cx, cy, rx, ry, c.nx(), rot, .18, 10, 2)})
}

func (c *ctx) D(cx, cy, r float64) {
	c.items = append(c.items, item{"dot", hand.Ellipse(cx, cy, r, r, c.nx(), 0, .1, 7, 2)})
}

func (c *ctx) star(cx, cy, R, r float64, f bool) { c.S(f, hand.StarPts(cx, cy, R, r, 5, -90)...) }

func bow(c *ctx, cx, cy, k float64, tails bool) {
	q := func(x, y float64) pt { return p(cx+x*k, cy+y*k) }
	c.S(true, q(0, 0), q(-5, -4.6), q(-8.4, -2.6), q(-8, 1.2), q(-4.5, 3.2))
	c.S(true, q(0, 0), q(5, -4.6), q(8.4, -2.6), q(8, 1.2), q(4.5, 3.2))
	c.D(cx, cy, 1.2*k+.3)
	if tails {
		c.L(q(-1, 2), q(-3.5, 9.5))
		c.L(q(1, 2), q(3.5, 9.5))
	}
}

type icon struct {
	name string
	fn   func(c *ctx)
}

var icons = []icon{
	{"carta", func(c *ctx) {
		c.S(true, p(3.5, 6), p(20.5, 6), p(20.5, 18.5), p(3.5, 18.5))
		c.L(p(4.5, 7.5), p(12, 13.5), p(19.5, 7.5))
	}},
	{"corona", func(c *ctx) {
		c.S(true, p(4, 18.5), p(3.5, 8), p(8.5, 12.5), p(12, 5.5), p(15.5, 12.5), p(20.5, 8), p(20, 18.5))
	}},
	{"regalo", regalo},
	{"deseo-estrella", func(c *ctx) { c.star(12, 12.6, 9.6, 4.3, true) }},
	{"enlace", func(c *ctx) { c.E(8.8, 15.2, 5.6, 2.9, -45, false); c.E(15.2, 8.8, 5.6, 2.9, -45, false) }},
	{"nota", func(c *ctx) {
		c.S(true, p(4.5, 3.5), p(19.5, 3.5), p(19.5, 14.5), p(13.5, 20.5), p(4.5, 20.5))
		c.L(p(19.5, 14.5), p(13.5, 14.5), p(13.5, 20.5))
		c.L(p(8, 8.5), p(16, 8.5))
		c.L(p(8, 12.5), p(11, 12.5))
	}},
	{"familia", func(c *ctx) {
		c.C(7, 7, 2.8, true)
		c.C(17, 7, 2.8, true)
		c.L(p(3, 18.5), p(3.8, 14.8), p(7, 13.4), p(9.6, 14.4))
		c.L(p(14.4, 14.4), p(17, 13.4), p(20.2, 14.8), p(21, 18.5))
		c.C(12, 16.2, 2.2, true)
	}},
	{"persona", func(c *ctx) {
		c.C(12, 8, 3.6, true)
		c.L(p(4.5, 20.5), p(5.5, 16), p(12, 14), p(18.5, 16), p(19.5, 20.5))
	}},
	{"perfil-gestionado", func(c *ctx) {
		c.C(9.5, 9, 3.3, true)
		c.L(p(3.5, 20.5), p(4.5, 16.2), p(9.5, 14.6), p(14.5, 16.2), p(15.5, 20.5))
		c.L(p(15.8, 14.5), p(18.2, 10.8))
		c.C(19, 9, 1.9, true)
	}},
	{"anadir", func(c *ctx) { c.L(p(12, 5), p(12, 19)); c.L(p(5, 12), p(19, 12)) }},
	{"editar", func(c *ctx) {
		c.S(true, p(4, 20), p(5.2, 15.2), p(15.6, 4.8), p(19.4, 8.6), p(8.8, 19))
		c.L(p(13, 7.5), p(16.5, 11))
	}},
	{"borrar", func(c *ctx) {
		c.L(p(4, 6.5), p(20, 6.5))
		c.L(p(9.5, 6.5), p(9.5, 4), p(14.5, 4), p(14.5, 6.5))
		c.S(true, p(6, 7.5), p(18, 7.5), p(17, 20.5), p(7, 20.5))
		c.L(p(10.3, 11), p(10.3, 17))
		c.L(p(13.7, 11), p(13.7, 17))
	}},
	{"compartir", func(c *ctx) {
		c.L(p(5, 13), p(5, 20), p(19, 20), p(19, 13))
		c.L(p(12, 15), p(12, 3.8))
		c.L(p(8, 7.8), p(12, 3.8), p(16, 7.8))
	}},
	{"invitar", func(c *ctx) {
		c.C(9.5, 8.2, 3.4, true)
		c.L(p(3, 20.5), p(4, 16), p(9.5, 14.4), p(14, 15.4))
		c.L(p(18.5, 5.5), p(18.5, 12))
		c.L(p(15.3, 8.7), p(21.7, 8.7))
	}},
	{"reservar", func(c *ctx) { bow(c, 12, 8.6, 1, true) }},
	{"reservado", reservado},
	{"sorpresa", func(c *ctx) {
		c.L(p(3, 10), p(7, 14.6), p(12, 16.2), p(17, 14.6), p(21, 10))
		c.L(p(6.6, 15.4), p(5.2, 18.4))
		c.L(p(12, 16.6), p(12, 20))
		c.L(p(17.4, 15.4), p(18.8, 18.4))
	}},
	{"ocasion", func(c *ctx) {
		c.S(true, p(3.5, 5.5), p(20.5, 5.5), p(20.5, 20.5), p(3.5, 20.5))
		c.L(p(3.5, 10), p(20.5, 10))
		c.L(p(8, 3), p(8, 7))
		c.L(p(16, 3), p(16, 7))
		c.star(12, 15.4, 3.9, 1.8, true)
	}},
	{"ajustes", func(c *ctx) {
		for _, r := range [][2]float64{{6, 9}, {12, 15}, {18, 11}} {
			y, k := r[0], r[1]
			c.Lo(0, .2, p(4, y), p(k-2.2, y))
			c.Lo(0, .2, p(k+2.2, y), p(20, y))
			c.C(k, y, 1.9, true)
		}
	}},
	{"sugerencia", func(c *ctx) {
		c.S(true, p(3.5, 4.5), p(20.5, 4.5), p(20.5, 16), p(10.5, 16), p(6, 20.5), p(6, 16), p(3.5, 16))
		c.Lo(.1, .2, p(12, 6.8), p(12, 13.2))
		c.Lo(.1, .2, p(8.8, 10), p(15.2, 10))
	}},
	{"salir", func(c *ctx) {
		c.L(p(9, 4), p(4.5, 4), p(4.5, 20), p(9, 20))
		c.L(p(9, 12), p(20, 12))
		c.L(p(16, 8), p(20, 12), p(16, 16))
	}},
	{"buscar", func(c *ctx) { c.C(10.5, 10.5, 6, true); c.L(p(15, 15), p(20.5, 20.5)) }},
	{"cerrar", func(c *ctx) { c.L(p(6, 6), p(18, 18)); c.L(p(18, 6), p(6, 18)) }},
	{"menu", func(c *ctx) {
		c.L(p(4, 6.5), p(20, 6.5))
		c.L(p(4, 12), p(20, 12))
		c.L(p(4, 17.5), p(14, 17.5))
	}},
	{"info", func(c *ctx) {
		c.C(12, 12, 9, true)
		c.L(p(12, 11), p(12, 16.8))
		c.D(12, 7.6, 1.2)
	}},
	{"exito", func(c *ctx) {
		c.C(12, 12, 9, true)
		c.L(p(7.6, 12.4), p(10.6, 15.4), p(16.6, 8.8))
	}},
	{"aviso", func(c *ctx) {
		c.S(true, p(12, 3.8), p(21, 19.6), p(3, 19.6))
		c.L(p(12, 9.6), p(12, 14.4))
		c.D(12, 17.2, 1.1)
	}},
	{"peligro", func(c *ctx) {
		c.S(true, p(8.2, 3.5), p(15.8, 3.5), p(20.5, 8.2), p(20.5, 15.8), p(15.8, 20.5), p(8.2, 20.5), p(3.5, 15.8), p(3.5, 8.2))
		c.L(p(12, 7.8), p(12, 13.2))
		c.D(12, 16.4, 1.2)
	}},
	{"admin", func(c *ctx) {
		c.S(true, p(12, 3.5), p(19.5, 6), p(19, 13.5), p(12, 20.5), p(5, 13.5), p(4.5, 6))
		c.L(p(8.6, 11.6), p(11, 14), p(15.6, 9))
	}},
	{"recibida", func(c *ctx) {
		c.S(true, p(3.5, 13), p(6.5, 5), p(17.5, 5), p(20.5, 13), p(20.5, 19.5), p(3.5, 19.5))
		c.L(p(3.5, 13), p(8.5, 13), p(9.8, 16), p(14.2, 16), p(15.5, 13), p(20.5, 13))
	}},
	{"ojo", func(c *ctx) {
		c.S(true, p(2.8, 12), p(7.5, 6.6), p(16.5, 6.6), p(21.2, 12), p(16.5, 17.4), p(7.5, 17.4))
		c.C(12, 12, 2.6, false)
	}},
	{"reloj", func(c *ctx) {
		c.C(12, 12, 9, true)
		c.L(p(12, 6.8), p(12, 12), p(15.8, 14.2))
	}},
	{"subir", func(c *ctx) { c.L(p(12, 19.5), p(12, 5)); c.L(p(6.5, 10.5), p(12, 5), p(17.5, 10.5)) }},
	{"bajar", func(c *ctx) { c.L(p(12, 4.5), p(12, 19)); c.L(p(6.5, 13.5), p(12, 19), p(17.5, 13.5)) }},
	{"mas", func(c *ctx) { c.D(5, 12, 1.7); c.D(12, 12, 1.7); c.D(19, 12, 1.7) }},
	{"ordenar", func(c *ctx) {
		c.L(p(7.5, 19.5), p(7.5, 5))
		c.L(p(3.8, 8.8), p(7.5, 5), p(11.2, 8.8))
		c.L(p(16.5, 4.5), p(16.5, 19))
		c.L(p(12.8, 15.2), p(16.5, 19), p(20.2, 15.2))
	}},
	{"tarta", func(c *ctx) {
		c.S(true, p(4, 12), p(20, 12), p(20, 20.5), p(4, 20.5))
		c.L(p(4, 15.4), p(8, 17.2), p(12, 15.4), p(16, 17.2), p(20, 15.4))
		c.L(p(12, 12), p(12, 7.6))
		c.S(true, p(12, 2.8), p(13.7, 5.2), p(12, 6.8), p(10.3, 5.2))
	}},
	{"camiseta", func(c *ctx) {
		c.S(true, p(8.4, 4), p(10.4, 6), p(13.6, 6), p(15.6, 4), p(21, 8), p(18.6, 11.6), p(17, 10.6), p(17, 20.5), p(7, 20.5), p(7, 10.6), p(5.4, 11.6), p(3, 8))
	}},
	{"pantalon", func(c *ctx) {
		c.S(true, p(6.5, 3.5), p(17.5, 3.5), p(19, 20.5), p(14, 20.5), p(12, 10.5), p(10, 20.5), p(5, 20.5))
		c.L(p(6.6, 7), p(17.4, 7))
	}},
	{"zapatilla", func(c *ctx) {
		c.S(true, p(3.5, 7.5), p(8, 9.4), p(10.6, 7), p(14.6, 12), p(20, 13.6), p(20.8, 18), p(3.5, 18))
		c.L(p(3.6, 15.2), p(20.4, 15.2))
		c.L(p(10.4, 11.2), p(12.4, 9.6))
	}},
	{"corazon", func(c *ctx) {
		c.S(true, p(12, 20), p(4.6, 13), p(3.6, 8.6), p(6, 5.2), p(9.6, 5.4), p(12, 8.4), p(14.4, 5.4), p(18, 5.2), p(20.4, 8.6), p(19.4, 13))
	}},
	{"tienda", func(c *ctx) {
		c.S(true, p(5, 8.5), p(19, 8.5), p(20.2, 20.5), p(3.8, 20.5))
		c.L(p(8.4, 11.5), p(8.6, 6), p(12, 3.6), p(15.4, 6), p(15.6, 11.5))
	}},
}

func regalo(c *ctx) {
	c.S(true, p(4.5, 11.5), p(19.5, 11.5), p(19.5, 20.5), p(4.5, 20.5))
	c.S(false, p(3, 8), p(21, 8), p(21, 11.5), p(3, 11.5))
	c.L(p(12, 8), p(12, 20.5))
	c.L(p(12, 8), p(8, 3.8), p(6.3, 5.8), p(12, 8))
	c.L(p(12, 8), p(16, 3.8), p(17.7, 5.8), p(12, 8))
}

// reservado: a gift box (lid, bow) with a big check on its body, no vertical ribbon.
// "Someone already took this gift". Not reservar (bare bow) and not regalo (ribbon through the box).
func reservado(c *ctx) {
	c.S(false, p(3, 7.5), p(21, 7.5), p(21, 10.5), p(3, 10.5))
	c.S(true, p(4.5, 10.5), p(19.5, 10.5), p(19.5, 21), p(4.5, 21))
	c.L(p(12, 7.5), p(8.6, 3.8), p(7, 5.6), p(12, 7.5))
	c.L(p(12, 7.5), p(15.4, 3.8), p(17, 5.6), p(12, 7.5))
	c.L(p(7.8, 15.6), p(10.8, 18.4), p(16.4, 13))
}

func body(ic icon) string {
	c := newCtx(ic.name)
	ic.fn(c)
	var b strings.Builder
	for _, it := range c.items {
		switch it.kind {
		case "s":
			fmt.Fprintf(&b, `<path d="%s"/>`, it.d)
		case "f":
			fmt.Fprintf(&b, `<path d="%s" fill="currentColor" fill-opacity="%s"/>`, it.d, fill)
		default:
			fmt.Fprintf(&b, `<path d="%s" fill="currentColor" stroke-width="1"/>`, it.d)
		}
	}
	return b.String()
}

const g = `fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"`

func main() {
	root := flag.String("out", "brand/icons", "output folder")
	flag.Parse()
	must(os.MkdirAll(filepath.Join(*root, "svg"), 0o755))
	var sym []string
	for _, ic := range icons {
		b := body(ic)
		write(filepath.Join(*root, "svg", ic.name+".svg"), fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" %s>%s</svg>`+"\n", g, b))
		sym = append(sym, fmt.Sprintf(`<symbol id="i-%s" viewBox="0 0 24 24" %s>%s</symbol>`, ic.name, g, b))
	}
	write(filepath.Join(*root, "sprite.svg"), `<svg xmlns="http://www.w3.org/2000/svg" style="display:none">`+strings.Join(sym, "\n")+"</svg>\n")
	sheet(*root)
}

func sheet(root string) {
	const cw, ch, cols = 232, 128, 6
	rows := int(math.Ceil(float64(len(icons)) / cols))
	var parts []string
	type theme struct{ bg, fg, tx, title string }
	for half, t := range []theme{{hand.Paper, hand.Ink, "#6b6760", "Tinta sobre Papel"}, {hand.Night, hand.Paper, "#aeb6cc", "Papel sobre tinta oscura"}} {
		y0 := half * (rows*ch + 40)
		parts = append(parts,
			fmt.Sprintf(`<rect x="0" y="%d" width="%d" height="%d" fill="%s"/>`, y0, cols*cw, rows*ch+40, t.bg),
			fmt.Sprintf(`<text x="16" y="%d" font-family="Helvetica" font-size="15" font-weight="bold" fill="%s">%s · 16 / 20 / 24 / 48 px</text>`, y0+26, t.fg, t.title))
		for i, ic := range icons {
			x, y := (i%cols)*cw, y0+40+(i/cols)*ch
			b := body(ic)
			cx := x + 14
			parts = append(parts, fmt.Sprintf(`<text x="%d" y="%d" font-family="Helvetica" font-size="12" fill="%s">%s</text>`, x+14, y+18, t.tx, ic.name))
			for _, s := range []int{16, 20, 24, 48} {
				parts = append(parts, fmt.Sprintf(`<svg x="%d" y="%s" width="%d" height="%d" viewBox="0 0 24 24" color="%s" %s>%s</svg>`,
					cx, hand.F(float64(y+34)+float64(48-s)/2, 0), s, s, t.fg, g, b))
				cx += s + 14
			}
		}
	}
	h := 2 * (rows*ch + 40)
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">%s</svg>`, cols*cw, h, cols*cw, h, strings.Join(parts, ""))
	tmp := filepath.Join(root, ".sheet.svg")
	write(tmp, svg)
	must(hand.Rsvg(tmp, filepath.Join(root, "icons-sheet.png")))
	must(os.Remove(tmp))
}

func write(path, s string) { must(os.WriteFile(path, []byte(s), 0o644)) }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
