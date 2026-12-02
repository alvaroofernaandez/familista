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
	"math"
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
		"card-deseos": card("Deseos con detalle", 707, crownTint, func(c *canvas) {
			c.Ground(600, 740, 300)
			letter(c, 330, 250, 400, 470, 71, -3, "", []wish{
				{"enlace", "", false}, {"nota", "", false}, {"regalo", "", false}, {"deseo-estrella", "", false},
			}, 105, 48)
			chip(c, 850, 400, 150, 80, 72, "12 €")
			heart(c, 880, 560, 38, seal, 73)
			c.Sticker("estrella", 880, 280, 120, 12)
			c.Sticker("corona", 290, 640, 130, -12)
			c.Sparkle(960, 640, 13, ink)
			c.Sparkle(250, 340, 13, ink)
			c.Dot(800, 700, 7, seal)
		}),
		"card-amigo": card("Amigo invisible en vivo", 808, inkTint, func(c *canvas) {
			c.Ground(600, 745, 320)
			c.Sticker("regalo", 600, 540, 250, 4)
			c.Text(600, 400, 120, 700, "middle", ink, "?")
			c.Face(290, 380, 78, "madre", seal, 81)
			c.Face(910, 380, 78, "padre", ink, 82)
			c.Face(300, 620, 70, "dormido", crown, 83)
			c.Face(900, 620, 70, "abuela", gray, 84)
			c.Arrow([]hand.Pt{{X: 400, Y: 400}, {X: 480, Y: 350}, {X: 530, Y: 350}}, 85, ink, 9, true)
			c.Arrow([]hand.Pt{{X: 800, Y: 400}, {X: 720, Y: 350}, {X: 670, Y: 350}}, 86, ink, 9, true)
			c.Arrow([]hand.Pt{{X: 400, Y: 640}, {X: 440, Y: 680}, {X: 480, Y: 680}}, 87, ink, 9, true)
			c.Arrow([]hand.Pt{{X: 800, Y: 640}, {X: 760, Y: 680}, {X: 720, Y: 680}}, 88, ink, 9, true)
			c.Sparkle(600, 280, 14, ink)
			c.Sparkle(150, 500, 12, ink)
			c.Dot(1040, 500, 7, seal)
		}),
		"card-temas": card("Una ocasión, su tema", 909, sealTint, func(c *canvas) {
			c.Ground(600, 745, 320)
			c.Sticker("estrella", 340, 360, 210, -12)
			balloon(c, 600, 290, 80, seal, 91)
			rings(c, 860, 400, 68, 92)
			c.Face(360, 620, 92, "nino", seal, 93)
			c.Sticker("regalo", 640, 640, 190, 4)
			c.Sticker("corona", 880, 640, 170, 10)
			c.Sparkle(190, 500, 13, ink)
			c.Sparkle(1020, 540, 13, ink)
			c.Dot(500, 500, 6, seal)
		}),
		"card-invitar": card("Invitar y entrar fácil", 1010, crownTint, func(c *canvas) {
			c.Ground(600, 745, 300)
			envelope(c, 330, 380, 400, 270, 101)
			c.Illustration("sin-familia", 880, 590, 300)
			c.Icon("enlace", 880, 350, 110, ink)
			c.Sticker("corona", 300, 650, 130, -10)
			c.Arrow([]hand.Pt{{X: 640, Y: 360}, {X: 740, Y: 300}, {X: 810, Y: 320}}, 102, ink, 9, true)
			c.Sparkle(210, 330, 13, ink)
			c.Sparkle(1010, 440, 12, ink)
			c.Dot(560, 700, 7, seal)
		}),
		"card-avisos": card("Avisos por correo", 1111, inkTint, func(c *canvas) {
			c.Ground(600, 745, 320)
			envelope(c, 200, 440, 400, 270, 111)
			calendar(c, 680, 360, 240, 280, 112)
			bell(c, 1030, 310, 60, 113)
			c.Sticker("estrella", 300, 680, 120, -10)
			c.Sparkle(640, 270, 13, ink)
			c.Sparkle(1030, 520, 13, ink)
			c.Dot(830, 700, 7, seal)
		}),
		"card-perfil": card("Tu perfil y tu portada", 1212, crownTint, func(c *canvas) {
			c.Ground(600, 745, 320)
			frame(c, 340, 250, 330, 420, 121)
			c.Face(505, 470, 105, "nino", seal, 122)
			tshirt(c, 880, 480, 95, 123)
			heart(c, 820, 290, 34, seal, 124)
			heart(c, 960, 340, 24, seal, 125)
			c.Sticker("corona", 270, 640, 130, -10)
			c.Sparkle(750, 640, 13, ink)
			c.Dot(240, 330, 7, seal)
		}),
		"card-estilo": card("A tu estilo, también en el móvil", 1313, sealTint, func(c *canvas) {
			c.Ground(600, 745, 320)
			phone(c, 400, 235, 260, 490, 131)
			moon(c, 820, 330, 58)
			sun(c, 985, 440, 36)
			for i, col := range []string{seal, crown, ink} {
				c.Path(hand.Ellipse(790+float64(i)*95, 560, 38, 38, 132+i, 0, 1, 10, 2), col, ink, 7, "")
			}
			c.Sticker("estrella", 300, 360, 120, -12)
			c.Sparkle(960, 300, 13, ink)
			c.Sparkle(260, 620, 13, ink)
			c.Dot(820, 680, 7, seal)
		}),
		"card-datos": card("Tus datos, tuyos", 1414, inkTint, func(c *canvas) {
			c.Ground(600, 745, 300)
			padlock(c, 450, 480, 120, 141)
			bubble(c, 830, 380, 260, 170, 142)
			c.Icon("salir", 1000, 640, 100, ink)
			c.Sticker("estrella", 280, 650, 120, -10)
			c.Sparkle(260, 330, 13, ink)
			c.Sparkle(1060, 330, 13, ink)
			c.Dot(640, 690, 7, seal)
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

// chip is a small price label.
func chip(c *canvas, x, y, w, h float64, seed int, label string) {
	c.Box(x, y, w, h, seed, crown, ink, 6)
	c.Text(x+w/2, y+h*.7, h*.6, 700, "middle", ink, label)
}

// envelope is a closed letter with a seal on its flap.
func envelope(c *canvas, x, y, w, h float64, seed int) {
	c.Add(`<rect x="%s" y="%s" width="%s" height="%s" rx="10" fill="%s" opacity=".12"/>`, n(x+14), n(y+18), n(w), n(h), scene.Shadow)
	c.Box(x, y, w, h, seed, paper, ink, 7)
	c.Path(hand.Wobbly([]hand.Pt{{X: x + 6, Y: y + 8}, {X: x + w/2, Y: y + h*.58}, {X: x + w - 6, Y: y + 8}}, seed+1, 2, 4, 2), "none", ink, 7, "")
	c.Path(hand.Wobbly([]hand.Pt{{X: x + 8, Y: y + h - 8}, {X: x + w*.36, Y: y + h*.5}}, seed+2, 1, 3, 2), "none", ink, 6, "")
	c.Path(hand.Wobbly([]hand.Pt{{X: x + w - 8, Y: y + h - 8}, {X: x + w*.64, Y: y + h*.5}}, seed+3, 1, 3, 2), "none", ink, 6, "")
	c.Path(hand.Ellipse(x+w/2, y+h*.58, 34, 34, seed+4, 0, 1, 10, 2), seal, ink, 6, "")
}

// phone is a handheld outline showing a tiny letter.
func phone(c *canvas, x, y, w, h float64, seed int) {
	c.Add(`<rect x="%s" y="%s" width="%s" height="%s" rx="40" fill="%s" opacity=".12"/>`, n(x+14), n(y+18), n(w), n(h), scene.Shadow)
	c.Add(`<rect x="%s" y="%s" width="%s" height="%s" rx="40" fill="%s" stroke="%s" stroke-width="8"/>`, n(x), n(y), n(w), n(h), ink, ink)
	c.Box(x+16, y+50, w-32, h-100, seed, paper, ink, 5)
	c.Path(hand.Line([]hand.Pt{{X: x + w/2 - 28, Y: y + 25}, {X: x + w/2 + 28, Y: y + 25}}, seed+1, .3, 3, 0, 2), "none", paper, 6, "")
	c.Icon("deseo-estrella", x+60, y+130, 56, ink)
	c.Icon("enlace", x+60, y+215, 56, ink)
	c.Icon("regalo", x+60, y+300, 56, ink)
	for i, lw := range []float64{100, 80, 100} {
		ly := y + 130 + float64(i)*85
		c.Path(hand.Line([]hand.Pt{{X: x + 110, Y: ly}, {X: x + 110 + lw, Y: ly}}, seed+2+i, .6, 5, 0, 2), "none", ink, 7, `opacity=".85"`)
	}
	c.Star(x+w/2, y+h-95, 22, 8, crown, 5)
}

// moon is a crescent.
func moon(c *canvas, cx, cy, r float64) {
	c.Path(fmt.Sprintf("M%s %s A%s %s 0 1 0 %s %s A%s %s 0 1 1 %s %s Z",
		n(cx+r*.2), n(cy-r), n(r), n(r), n(cx+r*.9), n(cy+r*.45), n(r*.8), n(r*.8), n(cx+r*.2), n(cy-r)), crown, ink, 7, "")
}

// sun is a disc with rays.
func sun(c *canvas, cx, cy, r float64) {
	for k := 0; k < 8; k++ {
		a := float64(k) * math.Pi / 4
		c.Path(hand.Line([]hand.Pt{{X: cx + math.Cos(a)*r*1.4, Y: cy + math.Sin(a)*r*1.4}, {X: cx + math.Cos(a)*r*1.9, Y: cy + math.Sin(a)*r*1.9}}, 150+k, .3, 3, 0, 2), "none", ink, 7, "")
	}
	c.Path(hand.Ellipse(cx, cy, r, r, 160, 0, 1, 12, 2), crown, ink, 7, "")
}

// rings are two wedding bands.
func rings(c *canvas, cx, cy, r float64, seed int) {
	c.Path(hand.Ellipse(cx-r*.6, cy, r, r, seed, 0, 1, 12, 2), "none", crown, 16, "")
	c.Path(hand.Ellipse(cx-r*.6, cy, r, r, seed, 0, 1, 12, 2), "none", ink, 4, "")
	c.Path(hand.Ellipse(cx+r*.6, cy, r, r, seed+1, 0, 1, 12, 2), "none", crown, 16, "")
	c.Path(hand.Ellipse(cx+r*.6, cy, r, r, seed+1, 0, 1, 12, 2), "none", ink, 4, "")
	c.Path(hand.Shape([]hand.Pt{{X: cx, Y: cy - r*1.5}, {X: cx + r*.3, Y: cy - r*1.15}, {X: cx, Y: cy - r*.8}, {X: cx - r*.3, Y: cy - r*1.15}}, seed+2, .5, 6, 2), paper, ink, 5, "")
}

// frame is a hung photo frame.
func frame(c *canvas, x, y, w, h float64, seed int) {
	c.Add(`<rect x="%s" y="%s" width="%s" height="%s" rx="10" fill="%s" opacity=".12"/>`, n(x+14), n(y+18), n(w), n(h), scene.Shadow)
	c.Box(x, y, w, h, seed, crown, ink, 8)
	c.Box(x+30, y+30, w-60, h-60, seed+1, paper, ink, 6)
}

// tshirt is a size-tagged T-shirt.
func tshirt(c *canvas, cx, cy, s float64, seed int) {
	pts := []hand.Pt{
		{X: cx - s*.45, Y: cy - s*.8}, {X: cx - s*1.15, Y: cy - s*.4}, {X: cx - s*.9, Y: cy - s*.05}, {X: cx - s*.6, Y: cy - s*.2},
		{X: cx - s*.6, Y: cy + s*.85}, {X: cx + s*.6, Y: cy + s*.85}, {X: cx + s*.6, Y: cy - s*.2}, {X: cx + s*.9, Y: cy - s*.05},
		{X: cx + s*1.15, Y: cy - s*.4}, {X: cx + s*.45, Y: cy - s*.8}, {X: cx, Y: cy - s*.55},
	}
	c.Path(hand.Shape(pts, seed, s*.02, 8, 2), seal, ink, 7, "")
	c.Text(cx, cy+s*.4, s*.8, 700, "middle", paper, "M")
}

// padlock is a closed padlock with a star keyhole.
func padlock(c *canvas, cx, cy, s float64, seed int) {
	c.Path(fmt.Sprintf("M%s %s L%s %s A%s %s 0 0 1 %s %s L%s %s", n(cx-s*.6), n(cy-s*.1), n(cx-s*.6), n(cy-s*.8), n(s*.6), n(s*.7), n(cx+s*.6), n(cy-s*.8), n(cx+s*.6), n(cy-s*.1)), "none", ink, 18, "")
	c.Add(`<rect x="%s" y="%s" width="%s" height="%s" rx="10" fill="%s" opacity=".12"/>`, n(cx-s+14), n(cy-s*.1+18), n(s*2), n(s*1.7), scene.Shadow)
	c.Box(cx-s, cy-s*.1, s*2, s*1.7, seed, crown, ink, 8)
	c.Star(cx, cy+s*.7, s*.35, 0, paper, 6)
}

// bubble is a speech bubble with the suggestion icon.
func bubble(c *canvas, x, y, w, h float64, seed int) {
	pts := []hand.Pt{{X: x, Y: y}, {X: x + w, Y: y}, {X: x + w, Y: y + h}, {X: x + w*.45, Y: y + h}, {X: x + w*.25, Y: y + h + 60}, {X: x + w*.25, Y: y + h}, {X: x, Y: y + h}}
	c.Path(hand.Shape(pts, seed, 1.5, 20, 2), paper, ink, 7, "")
	c.Star(x+w*.22, y+h/2, 34, 8, crown, 6)
	for i, lw := range []float64{w * .4, w * .3} {
		ly := y + h*.36 + float64(i)*h*.28
		c.Path(hand.Line([]hand.Pt{{X: x + w*.4, Y: ly}, {X: x + w*.4 + lw, Y: ly}}, seed+2+i, .6, 5, 0, 2), "none", ink, 8, `opacity=".85"`)
	}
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
