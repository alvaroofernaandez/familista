package main

import (
	"math"

	h "github.com/alvaroofernaandez/familista/brand/tools/hand"
)

// screen is one wallpaper: where content may sit (safe), how loud the decoration
// is (calm multiplies the theme opacities) and the CSS background-position.
type screen struct {
	name     string
	concept  string
	position string
	calm     float64
	desk     rect
	mob      rect
	draw     func(d *doc)
}

func (s screen) safe(f format) rect {
	if f.name == "desktop" {
		return s.desk
	}
	return s.mob
}

func (d *doc) isDesk() bool { return d.f.name == "desktop" }

// sky sprinkles the faint far layer everywhere outside the safe zone.
func (d *doc) sky(count int, minD float64, extra ...rect) {
	avoid := append([]rect{d.s.safe(d.f).grow(24 * d.f.k)}, extra...)
	d.scatter([]string{"so", "sp", "dt", "sp", "so", "st"}, count, minD, avoid, d.s.name+"/"+d.f.name, .7, 1.05)
}

var screens = []screen{
	{
		name:     "acceso",
		concept:  "Noche de Reyes: las cartas vuelan en un arco punteado hasta la ventana encendida de casa, con luna, estrellas y las tres coronas en la colina; el centro queda en calma para el formulario.",
		position: "center center",
		calm:     1,
		desk:     rect{620, 130, 680, 800},
		mob:      rect{60, 560, 960, 1360},
		draw: func(d *doc) {
			if d.isDesk() {
				d.horizon(990, 14, "acceso")
				d.trail(pts(330, 940, 250, 700, 380, 300, 700, 90, 1180, 70, 1480, 190, 1560, 520, 1585, 860))
				d.put(true, "en", 300, 430, 1.25, -28)
				d.put(true, "en", 960, 66, 1.1, 4)
				d.put(true, "en", 1545, 640, 1.15, 22)
				d.put(true, "hs", 1690, 905, 1.15, 0)
				d.put(true, "mn", 1760, 170, 1.6, -18)
				d.put(true, "st", 1480, 330, .9, 8)
				d.put(true, "st", 140, 170, 1.1, -6)
				d.put(true, "st", 520, 150, .7, 12)
				for i, x := range []float64{170, 255, 340} {
					d.put(true, "cr", x, 1008-float64(i%2)*10, 1.1, float64(i-1)*8)
				}
				d.put(true, "tf", 1120, 1010, 1, 0)
				d.put(true, "tf", 1860, 1000, .8, 0)
				d.sky(46, 70, rect{0, 970, 1920, 110})
				return
			}
			d.horizon(2150, 22, "acceso-m")
			d.trail(pts(-20, 470, 260, 410, 560, 300, 820, 330, 980, 170))
			d.put(true, "en", 330, 390, 1, -16)
			d.put(true, "en", 720, 300, .85, 10)
			d.put(true, "mn", 870, 140, 1.05, -18)
			d.put(true, "st", 150, 180, .8, -8)
			d.put(true, "st", 520, 120, .6, 10)
			d.put(true, "hs", 820, 2090, .75, 0)
			for i, x := range []float64{130, 250, 370} {
				d.put(true, "cr", x, 2180-float64(i%2)*14, .75, float64(i-1)*8)
			}
			d.sky(30, 60, rect{0, 2120, 1080, 220})
		},
	},
	{
		name:     "inicio",
		concept:  "Guirnalda de cuerda con estrellas, coronas, cartas y regalos colgando del borde superior, y un lazo y un regalo en las esquinas de abajo; el resto es papel limpio.",
		position: "center top",
		calm:     .9,
		desk:     rect{140, 200, 1640, 800},
		mob:      rect{48, 440, 984, 1720},
		draw: func(d *doc) {
			k := d.f.k
			span := 400.0
			sag := 70.0
			top := 18.0
			if !d.isDesk() {
				span, sag, top = 380, 150, 20
			}
			items := []string{"st", "cr", "en", "st", "gf", "st", "cr", "en"}
			n := int(math.Ceil((d.f.W+span)/span)) + 1
			x0 := -span / 2
			for i := 0; i < n; i++ {
				a, b := x0+float64(i)*span, x0+float64(i+1)*span
				m := (a + b) / 2
				d.stroke(line(swag(a, b, top, sag), "ga"+d.f.name+string(rune('a'+i)), .8*k, 30*k), "")
				id := items[i%len(items)]
				hang := 30 * k
				d.strokeW(line(pts(m, top+sag, m, top+sag+hang-motifs[id].r*.6*k), "gt"+d.f.name+string(rune('a'+i)), .3*k, 8*k), 2.2*k, "")
				d.put(true, id, m, top+sag+hang, 1.15, float64((i%3)-1)*7)
				d.put(true, "dt", a, top, 1.5, 0)
			}
			if d.isDesk() {
				d.put(true, "bw", 80, 1020, 1.1, -12)
				d.ribbon(110, 1046, 560, 1058, 9)
				d.put(true, "gf", 1830, 1010, 1.3, 6)
				d.put(true, "st", 1720, 1052, .7, -10)
				d.scatter([]string{"sp", "dt", "so"}, 10, 120, []rect{d.s.desk.grow(20), {0, 0, 1920, 200}}, "inicio-desk", .8, 1)
				return
			}
			d.put(true, "bw", 120, 2240, .8, -12)
			d.ribbon(190, 2268, 660, 2290, 16)
			d.put(true, "gf", 940, 2250, .75, 6)
			d.put(true, "st", 740, 2290, .5, -10)
			d.scatter([]string{"sp", "dt", "so"}, 6, 90, []rect{d.s.mob.grow(20), {0, 0, 1080, 440}}, "inicio-mob", .7, .9)
		},
	},
	{
		name:     "carta",
		concept:  "Hoja de carta: renglones muy tenues, doble margen en lacre y garabatos en los márgenes (corona, lápiz, estrellas, rizo de cinta) con un sello de lacre en la esquina.",
		position: "left top",
		calm:     .85,
		desk:     rect{320, 110, 1280, 890},
		mob:      rect{108, 360, 924, 1800},
		draw: func(d *doc) {
			k := d.f.k
			gap := 48.0
			if !d.isDesk() {
				gap = 40 * k
			}
			if d.t.paper > 0 {
				rl := line(pts(-10, 0, d.f.W+10, 0), "rule"+d.f.name, .9*k, 160*k)
				d.defs["rl"], d.raw["rl"] = true, path(rl, "")
				d.paper.WriteString(`<g opacity="` + h.Num(d.t.paper, 2) + `" stroke-width="` + n(1.6*k) + `">`)
				for y := gap * 2.5; y < d.f.H; y += gap {
					d.paper.WriteString(`<use href="#rl" y="` + n(y) + `"/>`)
				}
				d.paper.WriteString("</g>")
			}
			mx := 252.0
			if !d.isDesk() {
				mx = 84
			}
			mcol := accent(d.t)
			op := ".4"
			if d.t.hc {
				op = "1"
			}
			ml := line(pts(mx, -10, mx, d.f.H+10), "m1"+d.f.name, .8*k, 60*k) + line(pts(mx+8*k, -10, mx+8*k, d.f.H+10), "m2"+d.f.name, .8*k, 60*k)
			d.near.WriteString(path(ml, ` stroke="`+mcol+`" stroke-width="`+n(1.8*k)+`" opacity="`+op+`"`))
			if d.isDesk() {
				d.put(true, "cr", 125, 210, 1.3, -10)
				d.put(true, "st", 70, 360, .8, 12)
				d.put(true, "sp", 190, 410, 1, 0)
				d.put(true, "cu", 130, 560, 1, -8)
				d.put(true, "pn", 130, 820, 1.4, -35)
				d.put(true, "dt", 60, 960, 1, 0)
				d.put(true, "sl", 1790, 160, 1.7, 0)
				d.put(true, "st", 1700, 420, .9, -8)
				d.put(true, "sp", 1850, 560, 1, 0)
				d.put(true, "en", 1770, 870, 1.2, 10)
				d.put(true, "so", 1680, 1010, .9, 0)
				d.put(true, "dt", 1880, 720, 1, 0)
				return
			}
			d.put(true, "sl", 920, 180, .9, 0)
			d.put(true, "cr", 300, 190, .75, -10)
			d.put(true, "st", 560, 250, .5, 12)
			d.put(true, "sp", 680, 120, .6, 0)
			d.put(true, "pn", 360, 2250, .8, -12)
			d.put(true, "cu", 760, 2260, .6, -6)
			d.put(true, "st", 980, 2220, .5, 10)
			d.put(true, "dt", 600, 2300, .8, 0)
		},
	},
	{
		name:     "invitacion",
		concept:  "Llega una carta: sobre volando con su estela punteada hacia una puerta entreabierta con luz cálida, felpudo y maceta; bienvenida en el umbral.",
		position: "center bottom",
		calm:     1,
		desk:     rect{600, 120, 720, 800},
		mob:      rect{60, 480, 960, 1100},
		draw: func(d *doc) {
			if d.isDesk() {
				d.trail(pts(-20, 150, 150, 240, 280, 380, 400, 600, 470, 860, 700, 1010, 1100, 1030, 1430, 1000))
				d.put(true, "en", 360, 520, 1.6, 22)
				d.put(true, "st", 180, 110, 1, -8)
				d.put(true, "sp", 90, 300, 1, 0)
				d.put(true, "sp", 520, 70, .9, 0)
				d.doorstep(1640, 985, 1)
				d.sky(22, 110, rect{1380, 520, 540, 560}, rect{0, 940, 1920, 140})
				return
			}
			d.trail(pts(-20, 120, 220, 200, 420, 330, 640, 400))
			d.put(true, "en", 700, 410, .9, 18)
			d.put(true, "st", 200, 330, .55, -8)
			d.put(true, "sp", 900, 160, .6, 0)
			d.doorstep(560, 2180, 1.3)
			d.sky(16, 70, rect{240, 1800, 700, 540})
		},
	},
	{
		name:     "ajustes",
		concept:  "Casi nada: una corona pequeña con dos estrellas y una estela corta en la esquina inferior derecha, y un destello arriba a la izquierda.",
		position: "right bottom",
		calm:     .7,
		desk:     rect{100, 90, 1640, 860},
		mob:      rect{48, 200, 984, 1900},
		draw: func(d *doc) {
			if d.isDesk() {
				d.trail(pts(1600, 1060, 1690, 1030, 1760, 990))
				d.put(true, "cr", 1835, 985, 1.2, 10)
				d.put(true, "st", 1770, 1040, .7, -10)
				d.put(true, "sp", 1880, 890, .9, 0)
				d.put(true, "dt", 1810, 900, 1, 0)
				d.put(true, "sp", 50, 50, .9, 0)
				d.put(true, "dt", 70, 20, .9, 0)
				return
			}
			d.trail(pts(560, 2300, 700, 2250, 800, 2190))
			d.put(true, "cr", 930, 2190, .8, 10)
			d.put(true, "st", 860, 2290, .5, -10)
			d.put(true, "sp", 1030, 2140, .55, 0)
			d.put(true, "sp", 40, 90, .6, 0)
		},
	},
	{
		name:     "vacio",
		concept:  "Paisaje tranquilo de los estados vacíos: horizonte con hierba, una estela punteada con un bucle que se pierde en el cielo y el avión de papel posado en el suelo.",
		position: "center bottom",
		calm:     .9,
		desk:     rect{560, 140, 800, 720},
		mob:      rect{60, 440, 960, 1500},
		draw: func(d *doc) {
			if d.isDesk() {
				d.horizon(945, 10, "vacio")
				d.trail(append(loop(80, 440, 480, 800, 64), pts(700, 890, 1150, 902, 1560, 900)...))
				d.put(true, "st", 300, 200, .9, 10)
				d.put(true, "pl", 1620, 915, 1.5, -6)
				d.put(true, "tf", 380, 948, 1.1, 0)
				d.put(true, "tf", 1250, 942, .9, 0)
				d.put(true, "tf", 1810, 935, 1, 0)
				d.put(true, "sp", 1500, 200, 1, 0)
				d.put(true, "so", 1700, 360, 1, 10)
				d.sky(16, 140, rect{0, 900, 1920, 180})
				return
			}
			d.horizon(2120, 16, "vacio-m")
			d.trail(loop(-20, 400, 800, 130, 105))
			d.put(true, "st", 820, 130, .55, 10)
			d.put(true, "pl", 760, 2080, .9, -6)
			d.put(true, "tf", 200, 2125, .7, 0)
			d.put(true, "tf", 470, 2115, .6, 0)
			d.put(true, "sp", 140, 230, .6, 0)
			d.sky(12, 100, rect{0, 2050, 1080, 290})
		},
	},
}

// loop is a trail from (x0,y0) to (x1,y1) with one small loop in the middle.
// The loop is one clean circle of radius r sitting on the trail at its midpoint.
func loop(x0, y0, x1, y1, r float64) []h.Pt {
	mx, my := (x0+x1)/2, (y0+y1)/2
	ang := math.Atan2(y1-y0, x1-x0)
	ux, uy := math.Cos(ang), math.Sin(ang)
	nx, ny := uy, -ux // left of travel when going up-right
	out := []h.Pt{P(x0, y0), P(x0+(mx-x0)*.5+nx*r*.3, y0+(my-y0)*.5+ny*r*.3)}
	cx, cy := mx+nx*r, my+ny*r
	start := math.Atan2(my-cy, mx-cx)
	for i := 0; i <= 8; i++ {
		a := start - 2*math.Pi*float64(i)/8
		out = append(out, P(cx+r*math.Cos(a)+ux*r*1.3*float64(i)/8, cy+r*math.Sin(a)+uy*r*1.3*float64(i)/8))
	}
	return append(out, P(mx+(x1-mx)*.5+ux*r*1.6, my+(y1-my)*.5+uy*r*1.6), P(x1, y1))
}

// swag is one hanging span of a garland from a to b, pinned at y top.
func swag(a, b, top, sag float64) []h.Pt {
	var p []h.Pt
	for i := 0; i <= 8; i++ {
		t := float64(i) / 8
		p = append(p, P(a+(b-a)*t, top+sag*4*t*(1-t)))
	}
	return p
}

// ribbon is a loose wavy ribbon end running from (x0, y0) to (x1, y1).
func (d *doc) ribbon(x0, y0, x1, y1, amp float64) {
	var p []h.Pt
	for i := 0; i <= 12; i++ {
		t := float64(i) / 12
		p = append(p, P(x0+(x1-x0)*t, y0+(y1-y0)*t+amp*d.f.k*math.Sin(t*3*math.Pi)*(1-t*.4)))
	}
	d.strokeW(h.Catmull(p, false, 1), 3*d.f.k, ` stroke="`+accent(d.t)+`"`)
}

// doorstep draws a floor line, an ajar door with warm light, a mat and a plant;
// (x, y) is the foot of the door, s its scale (door about 400 px tall at 1).
func (d *doc) doorstep(x, y, s float64) {
	k := d.f.k
	X := func(v float64) float64 { return x + v*s }
	Y := func(v float64) float64 { return y + v*s }
	// Warm light spilling on the floor; brighter at night so it reads as lamplight, not as a muddy block.
	if !d.t.hc {
		glow, lo, hi := d.t.gold, ".22", ".28"
		if d.t.name == "dark" {
			glow, lo, hi = "#B08212", "", "1" // corona.600, opaque: alpha gold over Noche turns olive
		}
		if lo != "" { // no floor spill at night: it reads as a brown stain
			d.base.WriteString(path(shape(pts(X(-40), Y(0), X(40), Y(0), X(160), Y(60), X(-120), Y(60)), "light", 1, 30), fill(d.t.gold)+` opacity="`+lo+`"`))
		}
		d.base.WriteString(path(shape(pts(X(-90), Y(-380), X(90), Y(-380), X(90), Y(0), X(-90), Y(0)), "glow", 1, 40), fill(glow)+` opacity="`+hi+`"`))
	}
	sws := ` stroke-width="` + n(sw*s) + `"`
	// Floor.
	d.strokeW(line(pts(X(-420), Y(4), d.f.W+20, Y(0)), "floor", 1.2*s, 40*s), sw*s, "")
	// Frame.
	d.strokeW(line(pts(X(-104), Y(2), X(-104), Y(-400), X(104), Y(-400), X(104), Y(2)), "frame", 1.2*s, 30*s), sw*s, "")
	// Open door leaf, hinged on the left, swung towards us.
	d.near.WriteString(path(shape(pts(X(-96), Y(-392), X(-24), Y(-360), X(-24), Y(40), X(-96), Y(0)), "leaf", 1.2*s, 30*s), fill(d.t.body)+sws))
	d.near.WriteString(path(h.Blob(X(-36), Y(-170), 5*s, 6, .8, h.SeedOf("wp/knob"), 1), fill(d.t.gold)+sws))
	// Star over the door.
	d.put(true, "st", X(0), Y(-430), 1.2*s/k, 0)
	// Mat with fringe.
	mat := shape(pts(X(-70), Y(30), X(70), Y(30), X(84), Y(62), X(-84), Y(62)), "mat", 1*s, 20*s)
	d.near.WriteString(path(mat, fill(d.t.red)+sws))
	fr := ""
	for i := 0; i < 7; i++ {
		fx := -72 + float64(i)*24
		fr += line(pts(X(fx), Y(64), X(fx+1), Y(76)), "fr"+string(rune('a'+i)), .4*s, 6*s)
	}
	d.near.WriteString(path(fr, ` stroke-width="`+n(2.4*s)+`"`))
	// Plant and a little gift waiting by the door.
	d.put(true, "pt", X(190), Y(-30), 1.6*s/k, 0)
	d.put(true, "gf", X(-190), Y(-26), 1*s/k, -6)
}
