// Command readme composes the illustrated images of the project README from the
// brand assets (logo kit, stickers, illustrations, icons, star pattern) and writes
// them as SVG and PNG into docs/readme/.
//
//	go run ./brand/tools/cmd/readme            # from the repository root
//
// Text is outlined from Gluten (brand/fonts) with harfbuzz, so the SVGs need no font. rsvg-convert is pointed at a private
// fontconfig file that only knows the repo fonts, with Pango forced onto its
// fontconfig backend, so a missing font can never fall back silently to a system
// face. PNGs are optimised with oxipng when it is installed. Drawing helpers live
// in brand/tools/scene.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/alvaroofernaandez/familista/brand/tools/hand"
	"github.com/alvaroofernaandez/familista/brand/tools/scene"
)

const (
	ink       = scene.Ink
	crown     = scene.Crown
	seal      = scene.Seal
	paper     = scene.Paper
	crownTint = scene.CrownTint
	sealTint  = scene.SealTint
	inkTint   = scene.InkTint
	gray      = scene.Gray
	white     = scene.White
)

type (
	canvas = scene.Canvas
)

var n = scene.N

// wish is one row of a letter: icon, text and an optional "reservado" stamp.
type wish struct {
	icon, label string
	reserved    bool
}

func letter(c *canvas, x, y, w, h float64, seed int, rot float64, heading string, wishes []wish, rowH, fs float64) {
	rows := make([]scene.Wish, len(wishes))
	for i, w := range wishes {
		rows[i] = scene.Wish{Icon: w.icon, Label: w.label, Reserved: w.reserved}
	}
	c.Letter(x, y, w, h, seed, rot, heading, rows, rowH, fs)
}

func newCanvas(w, h int) *canvas { return scene.NewCanvas(w, h) }

func rect(x, y, w, h float64) []hand.Pt { return scene.Rect(x, y, w, h) }

// ---------------------------------------------------------------------------
// Images

func hero() *canvas {
	c := newCanvas(2400, 1000)
	c.StarField(1.3, .5, 1200, 500, 900, 470)
	c.Place("brand/logo/kit/svg/horizontal.svg", 1200-500, 250, 1000, 0, "")
	// The tagline is set in two runs that meet at split, so the swash can sit
	// exactly under "de toda la familia".
	const size, split = 66.0, 1205.0
	c.Underline(split+20+318, 678, 600, 7)
	c.Text(split, 660, size, 600, "end", ink, "La carta de deseos")
	c.Text(split+20, 660, size, 600, "start", ink, "de toda la familia")
	// stickers, left
	c.Sticker("estrella", 250, 230, 170, -14)
	c.Sticker("carta", 470, 470, 190, 10)
	c.Sticker("camello", 250, 740, 300, -6)
	// stickers, right
	c.Sticker("corona", 2150, 240, 210, 12)
	c.Sticker("regalo", 1940, 480, 190, -8)
	c.Sticker("roscon", 2150, 760, 270, 8)
	for _, p := range [][2]float64{{640, 230}, {1780, 200}, {660, 830}, {1760, 840}, {100, 480}, {2310, 520}} {
		c.Sparkle(p[0], p[1], 15, ink)
	}
	c.Dot(1150, 880, 8, seal)
	c.Dot(1290, 140, 7, seal)
	return c
}

type cardFn func(c *canvas)

func card(title string, seed int, tint string, scene cardFn) *canvas {
	c := newCanvas(1200, 800)
	c.Blob(600, 480, 270, seed, tint)
	scene(c)
	c.Title(title, 600, 130, 72, seed)
	return c
}

func cards() map[string]*canvas {
	return map[string]*canvas{
		"card-carta": card("Tu carta", 101, crownTint, func(c *canvas) {
			c.Ground(600, 735, 260)
			letter(c, 400, 250, 400, 470, 31, -3, "", []wish{
				{"deseo-estrella", "", false}, {"enlace", "", false}, {"nota", "", false}, {"regalo", "", false},
			}, 105, 48)
			c.Sticker("corona", 810, 270, 170, 14)
			c.Sticker("estrella", 330, 640, 150, -12)
			c.Sparkle(260, 330, 14, ink)
			c.Sparkle(930, 560, 12, ink)
			c.Dot(890, 440, 7, seal)
			c.Dot(300, 470, 6, seal)
		}),
		"card-familia": card("La familia la ve", 202, inkTint, func(c *canvas) {
			c.Ground(600, 735, 300)
			letter(c, 460, 300, 280, 360, 32, 2, "", []wish{
				{"deseo-estrella", "", false}, {"deseo-estrella", "", false}, {"deseo-estrella", "", false},
			}, 105, 44)
			c.Face(300, 380, 82, "madre", seal, 5)
			c.Face(260, 590, 70, "nino", crown, 6)
			c.Face(910, 400, 82, "padre", ink, 7)
			c.Face(940, 610, 70, "abuela", gray, 8)
			c.Sparkle(600, 240, 14, ink)
			c.Dot(420, 270, 7, seal)
			c.Dot(800, 700, 6, seal)
		}),
		"card-sorpresa": card("Sin chafar la sorpresa", 303, sealTint, func(c *canvas) {
			c.Ground(600, 740, 300)
			c.Face(390, 470, 130, "dormido", crown, 9)
			c.Sticker("regalo", 790, 520, 330, 6)
			c.Stamp(900, 380, 62, 41)
			c.Sparkle(560, 300, 14, ink)
			c.Sparkle(990, 640, 12, ink)
			c.Star(240, 650, 22, 8, crown, 5)
			c.Dot(640, 660, 7, seal)
		}),
		"card-perfiles": card("Peques y abuelos", 404, crownTint, func(c *canvas) {
			c.Ground(600, 735, 330)
			c.Face(330, 500, 120, "abuela", gray, 12)
			c.Face(870, 500, 120, "abuelo", white, 13)
			c.Face(600, 560, 95, "nino", seal, 14)
			c.Sticker("corona", 600, 405, 120, -4)
			c.Sparkle(470, 300, 14, ink)
			c.Sparkle(1010, 330, 12, ink)
			c.Dot(190, 360, 7, seal)
			c.Dot(740, 320, 6, seal)
		}),
		"card-ocasiones": card("Ocasiones y recordatorios", 505, inkTint, func(c *canvas) {
			c.Ground(600, 740, 320)
			calendar(c, 430, 250, 340, 380, 51)
			c.Sticker("roscon", 800, 610, 230, 8)
			balloon(c, 290, 360, 72, seal, 52)
			balloon(c, 210, 440, 58, crown, 53)
			bell(c, 930, 340, 64, 54)
			c.Sparkle(990, 460, 14, ink)
			c.Dot(380, 690, 7, seal)
		}),
		"card-gratis": card("Gratis para cada familia", 606, sealTint, func(c *canvas) {
			c.Ground(600, 740, 300)
			tag(c, 600, 480, 61)
			c.Sticker("corona", 300, 640, 170, -10)
			c.Sticker("estrella", 880, 640, 150, 12)
			heart(c, 900, 330, 34, seal, 62)
			heart(c, 250, 330, 26, seal, 63)
			c.Sparkle(990, 470, 14, ink)
			c.Sparkle(220, 520, 12, ink)
		}),
	}
}

func calendar(c *canvas, x, y, w, h float64, seed int) {
	c.Add(`<rect x="%s" y="%s" width="%s" height="%s" rx="10" fill="%s" opacity=".12"/>`, n(x+14), n(y+18), n(w), n(h), scene.Shadow)
	c.Box(x, y, w, h, seed, paper, ink, 7)
	c.Path(hand.Shape(rect(x, y, w, h*.26), seed+1, 1.4, 22, 2), seal, ink, 7, "")
	for _, rx := range []float64{x + w*.28, x + w*.72} {
		c.Path(hand.Line([]hand.Pt{{X: rx, Y: y - 26}, {X: rx, Y: y + 22}}, seed+int(rx), .4, 5, 0, 2), "none", ink, 12, "")
	}
	c.Text(x+w/2, y+h*.19, 46, 700, "middle", paper, "enero")
	c.Text(x+w/2, y+h*.8, 190, 700, "middle", ink, "6")
	c.Star(x+w*.82, y+h*.42, 22, 12, crown, 5)
}

func balloon(c *canvas, cx, cy, r float64, fill string, seed int) {
	c.Path(hand.Wobbly([]hand.Pt{{X: cx, Y: cy + r*1.18}, {X: cx - r*.2, Y: cy + r*1.8}, {X: cx + r*.1, Y: cy + r*2.4}, {X: cx - r*.1, Y: cy + r*3}}, seed, 1, 3, 2), "none", ink, 5, "")
	c.Path(hand.Ellipse(cx, cy, r*.86, r*1.1, seed, 0, r*.04, 12, 2), fill, ink, 7, "")
	c.Path(hand.Shape([]hand.Pt{{X: cx - r*.16, Y: cy + r*1.25}, {X: cx + r*.16, Y: cy + r*1.25}, {X: cx, Y: cy + r*1.08}}, seed+1, .5, 6, 2), fill, ink, 6, "")
	c.Add(`<path d="M%s %s q%s %s %s %s" fill="none" stroke="%s" stroke-width="8" stroke-linecap="round" opacity=".7"/>`,
		n(cx-r*.45), n(cy-r*.2), n(r*.05), n(-r*.4), n(r*.35), n(-r*.55), paper)
}

// bell is the reminder: a Corona bell with ringing marks.
func bell(c *canvas, cx, cy, s float64, seed int) {
	c.Add(`<g transform="rotate(14 %s %s)">`, n(cx), n(cy))
	body := []hand.Pt{
		{X: cx - s*.95, Y: cy + s*.75}, {X: cx - s*.7, Y: cy + s*.45}, {X: cx - s*.65, Y: cy - s*.2},
		{X: cx - s*.4, Y: cy - s*.75}, {X: cx, Y: cy - s*.9}, {X: cx + s*.4, Y: cy - s*.75},
		{X: cx + s*.65, Y: cy - s*.2}, {X: cx + s*.7, Y: cy + s*.45}, {X: cx + s*.95, Y: cy + s*.75},
	}
	c.Path(hand.Catmull(body, true, 2), crown, ink, 7, "")
	c.Path(hand.Ellipse(cx, cy+s*.95, s*.2, s*.18, seed, 0, 1, 8, 2), seal, ink, 6, "")
	c.Path(hand.Ellipse(cx, cy-s*1.02, s*.12, s*.12, seed+1, 0, .5, 8, 2), crown, ink, 6, "")
	c.Add(`</g>`)
	for _, sgn := range []float64{-1, 1} {
		for k, r := range []float64{1.35, 1.7} {
			x0, x1 := cx+sgn*s*r, cx+sgn*s*(r+.12)
			c.Path(hand.Line([]hand.Pt{{X: x0, Y: cy - s*.45 + float64(k)*s*.05}, {X: x1, Y: cy - s*.75 + float64(k)*s*.05}}, seed+k, .4, 5, 0, 2), "none", ink, 6, "")
		}
	}
}

func heart(c *canvas, cx, cy, s float64, fill string, seed int) {
	d := fmt.Sprintf("M%s %s C%s %s %s %s %s %s C%s %s %s %s %s %s Z",
		n(cx), n(cy+s), n(cx-s*1.6), n(cy), n(cx-s*.8), n(cy-s*1.2), n(cx), n(cy-s*.45),
		n(cx+s*.8), n(cy-s*1.2), n(cx+s*1.6), n(cy), n(cx), n(cy+s))
	_ = seed
	c.Path(d, fill, ink, s*.18, "")
}

// tag is a hanging price tag that reads "0 €".
func tag(c *canvas, cx, cy float64, seed int) {
	c.Add(`<g transform="rotate(-8 %s %s)">`, n(cx), n(cy))
	w, h := 400.0, 250.0
	x, y := cx-w/2+30, cy-h/2
	pts := []hand.Pt{{X: x, Y: y}, {X: x + w, Y: y}, {X: x + w, Y: y + h}, {X: x, Y: y + h}, {X: x - 70, Y: y + h/2}}
	c.Path(hand.Shape([]hand.Pt{{X: x + 14, Y: y + 18}, {X: x + w + 14, Y: y + 18}, {X: x + w + 14, Y: y + h + 18}, {X: x + 14, Y: y + h + 18}, {X: x - 56, Y: y + h/2 + 18}}, seed+9, 1, 22, 2), scene.Shadow, "none", 0, `opacity=".12"`)
	c.Path(hand.Shape(pts, seed, 1.5, 22, 2), crown, ink, 8, "")
	c.Path(hand.Ellipse(x-10, y+h/2, 20, 20, seed+1, 0, 1, 10, 2), paper, ink, 7, "")
	c.Path(hand.Wobbly([]hand.Pt{{X: x - 10, Y: y + h/2}, {X: x - 90, Y: y + h/2 - 90}, {X: x - 170, Y: y + h/2 - 110}}, seed+2, 3, 3, 2), "none", ink, 6, "")
	c.Text(x+w/2+5, y+h/2+62, 180, 700, "middle", ink, "0 €")
	c.Add(`</g>`)
}

func pasos() *canvas {
	c := newCanvas(2400, 900)
	xs := []float64{430, 1200, 1970}
	cy := 400.0
	tints := []string{crownTint, inkTint, sealTint}
	labels := []string{"Crea tu familia", "Escribe tu carta", "Reservad en secreto"}
	// path between the stations
	c.Arrow([]hand.Pt{{X: xs[0] + 270, Y: cy - 20}, {X: (xs[0] + xs[1]) / 2, Y: cy - 140}, {X: xs[1] - 275, Y: cy - 30}}, 71, ink, 12, true)
	c.Arrow([]hand.Pt{{X: xs[1] + 270, Y: cy - 20}, {X: (xs[1] + xs[2]) / 2, Y: cy - 140}, {X: xs[2] - 275, Y: cy - 30}}, 72, ink, 12, true)
	for i, x := range xs {
		c.Blob(x, cy, 245, 80+i, tints[i])
	}
	// 1: the family house with its people
	c.Illustration("sin-familia", xs[0], cy-10, 500)
	// 2: the letter
	letter(c, xs[1]-150, cy-185, 300, 360, 33, -3, "", []wish{
		{"deseo-estrella", "", false}, {"enlace", "", false}, {"nota", "", false},
	}, 100, 46)
	c.Sticker("corona", xs[1]+150, cy-170, 150, 14)
	// 3: the gift, reserved quietly
	c.Sticker("regalo", xs[2]+10, cy+10, 330, -4)
	c.Stamp(xs[2]+130, cy-110, 60, 44)
	c.Face(xs[2]-160, cy+120, 70, "dormido", crown, 45)
	for i, x := range xs {
		bx, by := x-205, cy-205
		c.Path(hand.Blob(bx, by, 52, 9, 3, 90+i, 2), crown, ink, 7, "")
		c.Text(bx, by+24, 66, 700, "middle", ink, fmt.Sprint(i+1))
		c.Text(x, 785, 60, 700, "middle", ink, labels[i])
	}
	c.Sparkle(820, 560, 16, ink)
	c.Sparkle(1590, 580, 16, ink)
	c.Sparkle(120, 150, 14, ink)
	c.Sparkle(2300, 200, 14, ink)
	c.Dot(2290, 640, 8, seal)
	c.Dot(100, 660, 8, seal)
	return c
}

func sorpresa() *canvas {
	c := newCanvas(2400, 900)
	ws := func(res bool) []wish {
		return []wish{
			{"deseo-estrella", "Bici roja", res},
			{"deseo-estrella", "Cuentos de dragones", false},
			{"deseo-estrella", "Patines", res},
		}
	}
	// Two mirrored letters: the same wishes, seen by the owner (no marks) and
	// by the family (red "reserved" seals). Headings sit centred above each
	// letter and the people peek over its outer top corner.
	const lw, lh, ly = 640.0, 390.0, 330.0
	lx, rx := 250.0, 2400-250-lw
	// left: the owner, eyes closed
	c.Blob(lx+lw/2, 520, 390, 121, crownTint)
	c.Text(lx+lw/2, 220, 60, 700, "middle", ink, "Lo que ves tú")
	c.Underline(lx+lw/2, 244, 300, 126)
	letter(c, lx, ly, lw, lh, 34, -1.5, "", ws(false), 112, 46)
	c.Face(lx-30, ly+15, 82, "dormido", crown, 122)
	// right: the family, eyes wide open
	c.Blob(rx+lw/2, 520, 390, 123, sealTint)
	c.Text(rx+lw/2, 220, 60, 700, "middle", ink, "Lo que ve la familia")
	c.Underline(rx+lw/2, 244, 460, 127)
	letter(c, rx, ly, lw, lh, 35, 1.5, "", ws(true), 112, 46)
	c.Face(rx+lw+40, ly+30, 82, "madre", seal, 124)
	c.Face(rx+lw+135, ly+140, 58, "nino", crown, 125)
	// the hush in the middle
	c.Sticker("estrella", 1200, 520, 160, -8)
	c.Sparkle(1200, 330, 16, ink)
	c.Sparkle(1180, 740, 14, ink)
	c.Dot(110, 150, 8, seal)
	c.Dot(2290, 820, 8, seal)
	c.Sparkle(2300, 150, 14, ink)
	c.Sparkle(100, 780, 14, ink)
	return c
}

func main() {
	flag.StringVar(&scene.Root, "root", ".", "repository root")
	flag.Parse()
	out := filepath.Join(scene.Root, "docs/readme")
	if err := os.MkdirAll(out, 0o755); err != nil {
		log.Fatal(err)
	}
	env := scene.Fontconfig()
	images := cards()
	images["hero"] = hero()
	images["como-funciona"] = pasos()
	images["sorpresa"] = sorpresa()
	for name, c := range images {
		svg := filepath.Join(out, name+".svg")
		png := filepath.Join(out, name+".png")
		if err := os.WriteFile(svg, []byte(c.Svg()), 0o644); err != nil {
			log.Fatal(err)
		}
		if err := scene.Rasterise(env, svg, png); err != nil {
			log.Fatal(err)
		}
		fmt.Println("wrote", png)
	}
}
