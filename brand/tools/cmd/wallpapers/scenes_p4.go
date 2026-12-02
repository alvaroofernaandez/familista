package main

import (
	"math"

	h "github.com/alvaroofernaandez/familista/brand/tools/hand"
)

// heartPts is a heart outline centred on (cx, cy), about 2*s wide.
func heartPts(cx, cy, s float64) []h.Pt {
	var p []h.Pt
	for i := 0; i < 16; i++ {
		a := 2 * math.Pi * float64(i) / 16
		x := 16 * math.Pow(math.Sin(a), 3)
		y := 13*math.Cos(a) - 5*math.Cos(2*a) - 2*math.Cos(3*a) - math.Cos(4*a)
		p = append(p, P(cx+x*s/16, cy-y*s/16))
	}
	return p
}

// bubble is a rounded speech bubble body with its tail on the left (dir -1) or right (1).
func bubble(dir float64) []h.Pt {
	return pts(-34, -22, 34, -22, 34, 14, dir*10+0, 14, dir*20, 30, dir*4, 14, -34, 14)
}

func init() {
	for id, m := range map[string]motif{
		// Heart.
		"hr": {18, func(t theme) string { return path(shape(heartPts(0, 0, 16), "hr", .4, 5), fill(t.red)) }},
		// Paper doll in a red / gold dress; the chain draws the joined hands.
		"fa": {52, func(t theme) string { return doll(t, t.red, "fa") }},
		"fb": {52, func(t theme) string { return doll(t, t.gold, "fb") }},
		// Polaroid with a star for a picture.
		"po": {44, func(t theme) string {
			return path(shape(pts(-30, -36, 30, -36, 30, 38, -30, 38), "po", .6, 6), fill(t.body)) +
				path(shape(pts(-24, -30, 24, -30, 24, 14, -24, 14), "poi", .4, 5), "") +
				path(shape(h.StarPts(0, -8, 12, 5.2, 5, -90), "pos", .3, 3.5), fill(t.gold)) +
				path(line(pts(-16, 27, 14, 26), "pol", .3, 5), "")
		}},
		// Star badge with two ribbon tails.
		"bd": {40, func(t theme) string {
			return path(shape(pts(-16, 14, -26, 44, -14, 38, -6, 46, 0, 18), "bdl", .4, 4), fill(t.red)) +
				path(shape(pts(16, 14, 26, 44, 14, 38, 6, 46, 0, 18), "bdr", .4, 4), fill(t.red)) +
				path(h.Blob(0, -4, 26, 12, 1.4, h.SeedOf("wp/bd"), 1), fill(t.gold)) +
				path(shape(h.StarPts(0, -4, 15, 6.6, 5, -90), "bds", .4, 4), fill(t.body))
		}},
		// Speech bubble with three dots; bubble with a heart.
		"bb": {38, func(t theme) string {
			s := path(shape(bubble(-1), "bb", .6, 6), fill(t.body))
			for i, x := range []float64{-16, 0, 16} {
				s += path(h.Blob(x, -4, 3.2, 6, .6, h.SeedOf("wp/bbd"+string(rune('a'+i))), 1), fill(t.gold)+` stroke-width="2"`)
			}
			return s
		}},
		"b2": {38, func(t theme) string {
			return path(shape(bubble(1), "b2", .6, 6), fill(t.gold)) +
				path(shape(heartPts(0, -4, 11), "b2h", .3, 4), fill(t.red)+` stroke-width="2.5"`)
		}},
		// Lightbulb with rays.
		"lb": {46, func(t theme) string {
			s := path(h.Blob(0, -10, 22, 12, 1.2, h.SeedOf("wp/lb"), 1), fill(t.gold)) +
				path(shape(pts(-9, 12, 9, 12, 9, 26, -9, 26), "lbb", .3, 5), fill(t.body)) +
				path(line(pts(-9, 19, 9, 19), "lbl", .2, 5)+line(pts(-6, -4, 0, -12, 6, -4, 0, 12), "lbf", .3, 4), "")
			for i, a := range []float64{-150, -115, -65, -30} {
				c, sn := math.Cos(a*math.Pi/180), math.Sin(a*math.Pi/180)
				s += path(line(pts(c*29, -10+sn*29, c*40, -10+sn*40), "lbr"+string(rune('a'+i)), .3, 5), "")
			}
			return s
		}},
		// Birthday candle.
		"cd": {40, func(t theme) string {
			return path(shape(pts(-9, -10, 9, -10, 9, 34, -9, 34), "cd", .4, 5), fill(t.red)) +
				path(line(pts(-9, 2, 9, -4), "cds", .2, 5)+line(pts(-9, 16, 9, 10), "cds2", .2, 5), "") +
				path(line(pts(0, -10, 0, -18), "cdw", .2, 4), "") +
				path(h.Ellipse(0, -29, 6, 10, h.SeedOf("wp/cdf"), 0, .3, 10, 1), fill(t.gold))
		}},
		// Calendar page with rings, a header and a ringed day.
		"ca": {44, func(t theme) string {
			s := path(shape(pts(-32, -30, 32, -30, 32, 34, -32, 34), "ca", .6, 6), fill(t.body)) +
				path(shape(pts(-32, -30, 32, -30, 32, -16, -32, -16), "cah", .4, 6), fill(t.red)) +
				path(line(pts(-16, -38, -16, -24), "car1", .2, 5)+line(pts(16, -38, 16, -24), "car2", .2, 5), "") +
				path(h.Blob(8, 14, 9, 8, 1, h.SeedOf("wp/cad"), 1), fill(t.gold))
			for i := 0; i < 6; i++ {
				x, y := -18+float64(i%3)*18, -4+float64(i/3)*18
				if i == 4 {
					continue
				}
				s += path(line(pts(x-4, y, x+4, y), "cam"+string(rune('a'+i)), .2, 4), "")
			}
			return s
		}},
		// Confetti: gold strip, red triangle.
		"cf": {10, func(t theme) string {
			return path(shape(pts(-8, -3, 8, -3, 8, 3, -8, 3), "cf", .3, 4), fill(t.gold))
		}},
		"cg": {10, func(t theme) string {
			return path(shape(pts(-7, 6, 0, -7, 7, 6), "cg", .3, 4), fill(t.red))
		}},
	} {
		motifs[id] = m
	}
	screens = append(screens, screen{
		name:     "familia",
		concept:  "Una cadena de muñecos de papel cogidos de la mano entre dos casas, con corazones que flotan y una guirnalda de corazones arriba; el centro queda libre para las tarjetas.",
		position: "center bottom",
		calm:     .9,
		desk:     rect{140, 110, 1640, 740},
		mob:      rect{48, 330, 984, 1760},
		draw: func(d *doc) {
			if d.isDesk() {
				d.chain(8, 470, 1450, 975, .95)
				d.put(true, "hs", 230, 960, 1.2, 0)
				d.put(true, "hs", 1700, 960, 1.2, 0)
				d.bunting(0, 1920, 14, 34, 10, "hr")
				d.put(true, "st", 80, 400, .9, -8)
				d.put(true, "hr", 1860, 330, 1.2, 14)
				d.put(true, "hr", 70, 620, 1, -12)
				d.sky(34, 90, rect{0, 880, 1920, 200})
				return
			}
			d.chain(5, 160, 920, 2215, .55)
			d.put(true, "hs", 200, 200, .55, 0)
			d.bunting(380, 1100, 40, 90, 6, "hr")
			d.put(true, "hr", 900, 280, .8, 12)
			d.put(true, "st", 480, 2290, .5, 6)
			d.sky(22, 70, rect{0, 2120, 1080, 220})
		},
	}, screen{
		name:     "perfil",
		concept:  "Polaroids inclinadas con una estrella por foto, una insignia de estrella con lazo y una cinta ondulada al pie; todo en los márgenes, el centro queda libre.",
		position: "center top",
		calm:     .9,
		desk:     rect{300, 120, 1320, 840},
		mob:      rect{48, 380, 984, 1560},
		draw: func(d *doc) {
			if d.isDesk() {
				d.put(true, "po", 150, 190, 1.5, -10)
				d.put(true, "po", 110, 520, 1.2, 8)
				d.put(true, "po", 170, 810, 1.35, -6)
				d.put(true, "bd", 1780, 200, 1.7, 8)
				d.put(true, "po", 1800, 540, 1.3, 9)
				d.put(true, "po", 1740, 840, 1.2, -8)
				d.ribbon(300, 1040, 1620, 1034, 9)
				d.put(true, "st", 220, 1000, .8, 8)
				d.put(true, "st", 1700, 1010, .7, -10)
				d.sky(30, 90, rect{0, 1000, 1920, 80})
				return
			}
			d.put(true, "po", 200, 210, .9, -10)
			d.put(true, "po", 540, 130, .65, 7)
			d.put(true, "bd", 860, 200, .85, 8)
			d.put(true, "po", 190, 2150, .9, -8)
			d.put(true, "bd", 560, 2170, .7, -6)
			d.put(true, "po", 880, 2140, .85, 7)
			d.ribbon(60, 2300, 1020, 2290, 14)
			d.sky(22, 70, rect{0, 2280, 1080, 60})
		},
	}, screen{
		name:     "sugerencias",
		concept:  "Globos de diálogo con puntos y corazones, bombillas encendidas y un sobre con su estela; ideas que van y vienen por los márgenes.",
		position: "center top",
		calm:     .9,
		desk:     rect{240, 110, 1440, 840},
		mob:      rect{48, 360, 984, 1700},
		draw: func(d *doc) {
			if d.isDesk() {
				d.put(true, "lb", 130, 240, 1.8, -8)
				d.put(true, "bb", 110, 620, 1.4, -6)
				d.put(true, "b2", 150, 880, 1.2, 6)
				d.put(true, "b2", 1790, 200, 1.5, 8)
				d.put(true, "en", 1790, 560, 1.5, 10)
				d.put(true, "lb", 1770, 860, 1.5, 6)
				d.trail(pts(400, 1035, 700, 1005, 1100, 1040, 1500, 1010))
				d.put(true, "bb", 1000, 1020, .8, 0)
				d.sky(30, 90, rect{0, 970, 1920, 110})
				return
			}
			d.put(true, "lb", 200, 180, .85, -8)
			d.put(true, "bb", 560, 150, .7, 5)
			d.put(true, "b2", 880, 210, .7, 8)
			d.put(true, "en", 190, 2200, .8, -8)
			d.put(true, "bb", 560, 2220, .75, -4)
			d.put(true, "lb", 890, 2190, .7, 6)
			d.trail(pts(60, 2315, 400, 2285, 760, 2318, 1040, 2290))
			d.sky(20, 70, rect{0, 2250, 1080, 90})
		},
	}, screen{
		name:     "ocasiones",
		concept:  "Páginas de calendario, velas de cumpleaños, regalos y coronas en los lados, con confeti por todo el borde; el centro queda libre.",
		position: "center top",
		calm:     .9,
		desk:     rect{240, 110, 1440, 840},
		mob:      rect{48, 360, 984, 1700},
		draw: func(d *doc) {
			if d.isDesk() {
				d.put(true, "ca", 130, 210, 1.6, -6)
				d.put(true, "cd", 80, 540, 1.5, 0)
				d.put(true, "cd", 180, 565, 1.2, 4)
				d.put(true, "cr", 140, 860, 1.5, -8)
				d.put(true, "cr", 1780, 190, 1.6, 8)
				d.put(true, "ca", 1800, 540, 1.5, 7)
				d.put(true, "gf", 1790, 930, 1.5, 6)
				d.put(true, "cd", 1850, 730, 1.3, -3)
				d.confetti(46, 1920, 1080)
				return
			}
			d.put(true, "ca", 200, 200, .85, -6)
			d.put(true, "cr", 560, 150, .7, 6)
			d.put(true, "cd", 860, 200, .8, 0)
			d.put(true, "cd", 960, 215, .65, 4)
			d.put(true, "gf", 200, 2190, .75, -6)
			d.put(true, "ca", 560, 2200, .7, 5)
			d.put(true, "cr", 890, 2190, .7, 8)
			d.confetti(32, 1080, 2340)
		},
	})
}

// doll is a paper doll: round head, dress in colour c, two stub legs.
func doll(t theme, c, seed string) string {
	return path(h.Blob(0, -40, 13, 10, 1, h.SeedOf("wp/"+seed+"h"), 1), fill(t.body)) +
		path(shape(pts(-12, -24, 12, -24, 22, 28, -22, 28), seed, .6, 6), fill(c)) +
		path(line(pts(-8, 28, -8, 46), seed+"l", .3, 5)+line(pts(8, 28, 8, 46), seed+"m", .3, 5), "")
}

// chain draws n paper dolls from x0 to x1 standing on y (centre of the row),
// scale s, with their hands joined by arcs and a heart over some joins.
func (d *doc) chain(count int, x0, x1, y, s float64) {
	k := d.f.k
	for i := 0; i < count; i++ {
		x := x0 + (x1-x0)*float64(i)/float64(count-1)
		id := []string{"fa", "fb"}[i%2]
		d.put(true, id, x, y, s, 0)
		if i == count-1 {
			break
		}
		nx := x0 + (x1-x0)*float64(i+1)/float64(count-1)
		hy := y - 6*s*k
		a, b := x+20*s*k, nx-20*s*k
		d.strokeW(line(pts(a, hy, (a+b)/2, hy+8*s*k, b, hy), "arm"+d.f.name+string(rune('a'+i)), .5*k, 14*k), 3*k, "")
		if i%2 == 1 {
			d.put(true, "hr", (a+b)/2, hy-70*s*k, .75*s/.95, 0)
		}
	}
}

// bunting hangs motif id from a string sagging between x0 and x1 at the top.
func (d *doc) bunting(x0, x1, top, sag float64, count int, id string) {
	k := d.f.k
	d.stroke(line(swag(x0, x1, top, sag), "bun"+d.f.name, .8*k, 30*k), "")
	for i := 1; i < count; i++ {
		t := float64(i) / float64(count)
		x, y := x0+(x1-x0)*t, top+sag*4*t*(1-t)
		d.put(true, id, x, y+22*k, .9, float64((i%3)-1)*8)
	}
}

// confetti scatters strips, triangles and dots over the borders only.
func (d *doc) confetti(count int, w, hh float64) {
	d.scatter([]string{"cf", "cg", "dt", "sp", "so", "cf", "cg", "st"}, count, 55, []rect{d.s.safe(d.f).grow(30 * d.f.k)}, d.s.name+"/"+d.f.name, .8, 1.2)
}
