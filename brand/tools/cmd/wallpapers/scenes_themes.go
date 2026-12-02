package main

import (
	"math"

	h "github.com/alvaroofernaandez/familista/brand/tools/hand"
)

// Theme wallpapers (navidad and the occasion themes) are one set per theme with a
// generic, conservative safe zone so they fit any app screen.
var (
	themeDesk = rect{220, 130, 1480, 820}
	themeMob  = rect{54, 400, 972, 1780}
)

// qmark is a hand-drawn question mark centred on the origin, about 30 px tall.
func qmark(seed string, c string) string {
	return path(h.Catmull(pts(-7, -9, -5, -15, 2, -17, 8, -12, 6, -5, 0, 0, 0, 5), false, 1), ` stroke="`+c+`" stroke-width="3.2"`) +
		path(h.Blob(0, 12, 2.4, 6, .5, h.SeedOf("wp/"+seed), 1), fill(c)+` stroke="none"`)
}

func init() {
	for id, m := range map[string]motif{
		// Christmas tree with baubles and a star.
		"tr": {58, func(t theme) string {
			s := path(shape(pts(-6, 40, 6, 40, 6, 54, -6, 54), "trt", .3, 4), fill(t.red)) +
				path(shape(pts(-34, 40, 0, 8, 34, 40), "tr1", .5, 6), fill(t.body)) +
				path(shape(pts(-27, 18, 0, -16, 27, 18), "tr2", .5, 6), fill(t.body)) +
				path(shape(pts(-20, -4, 0, -36, 20, -4), "tr3", .5, 6), fill(t.body)) +
				path(shape(h.StarPts(0, -44, 9, 4, 5, -90), "trs", .3, 3), fill(t.gold))
			for i, b := range [][3]float64{{-14, 33, 0}, {14, 30, 1}, {-5, 10, 1}, {9, 8, 0}, {0, -14, 0}} {
				c := t.red
				if b[2] == 1 {
					c = t.gold
				}
				s += path(h.Blob(b[0], b[1], 3.6, 6, .5, h.SeedOf("wp/trb"+string(rune('a'+i))), 1), fill(c)+` stroke-width="2"`)
			}
			return s
		}},
		// Bauble with its cap and a highlight.
		"bl": {18, func(t theme) string {
			return path(line(pts(0, -16, 0, -10), "blh", .2, 4), "") +
				path(shape(pts(-4, -12, 4, -12, 4, -8, -4, -8), "blc", .2, 3), fill(t.gold)) +
				path(h.Blob(0, 2, 11, 10, 1, h.SeedOf("wp/bl"), 1), fill(t.red)) +
				path(line(pts(-6, -2, -3, -5), "blg", .2, 3), ` stroke-width="2"`)
		}},
		// Holly: two leaves and three berries.
		"ho": {20, func(t theme) string {
			return path(h.Ellipse(-9, -3, 11, 5, h.SeedOf("wp/ho1"), 25, .4, 10, 1), fill(t.body)) +
				path(h.Ellipse(9, -3, 11, 5, h.SeedOf("wp/ho2"), -25, .4, 10, 1), fill(t.body)) +
				path(h.Blob(-3, 5, 4, 6, .6, h.SeedOf("wp/hob1"), 1), fill(t.red)+` stroke-width="2"`) +
				path(h.Blob(4, 4, 4, 6, .6, h.SeedOf("wp/hob2"), 1), fill(t.red)+` stroke-width="2"`) +
				path(h.Blob(0, 11, 4, 6, .6, h.SeedOf("wp/hob3"), 1), fill(t.red)+` stroke-width="2"`)
		}},
		// Snowflake.
		"sn": {13, func(t theme) string {
			s := ""
			for i := 0; i < 3; i++ {
				a := float64(i) * math.Pi / 3
				c, sn := math.Cos(a)*12, math.Sin(a)*12
				s += line(pts(-c, -sn, c, sn), "sn"+string(rune('a'+i)), .3, 4)
			}
			return path(s, "")
		}},
		// Gift tag with its string.
		"tg": {24, func(t theme) string {
			return path(shape(pts(-14, -8, 8, -8, 16, 0, 8, 8, -14, 8), "tg", .4, 5), fill(t.gold)) +
				path(h.Blob(8, 0, 2, 6, .4, h.SeedOf("wp/tgh"), 1), fill(t.body)+` stroke-width="2"`) +
				path(h.Catmull(pts(10, -1, 20, -14, 12, -22, 4, -20), false, 1), ` stroke="`+accent(t)+`" stroke-width="2.4"`) +
				path(line(pts(-9, 0, 1, 0), "tgl", .2, 4), ` stroke-width="2"`)
		}},
		// Candy cane.
		"cc": {26, func(t theme) string {
			var p []h.Pt
			for i := 0; i <= 8; i++ {
				a := math.Pi + math.Pi*float64(i)/8
				p = append(p, P(-9+9*math.Cos(a)+9, -18+9*math.Sin(a)))
			}
			p = append([]h.Pt{P(9, 24), P(9, 6)}, p...)
			c := h.Catmull(p, false, 1)
			return path(c, ` stroke="`+accent(t)+`" stroke-width="8"`) + path(c, ` stroke="`+t.body+`" stroke-width="3" stroke-dasharray="3 7"`)
		}},
		// Birthday cake with a candle.
		"ck": {40, func(t theme) string {
			return path(shape(pts(-34, 14, 34, 14, 34, 32, -34, 32), "ckb", .5, 6), fill(t.red)) +
				path(shape(pts(-24, -8, 24, -8, 24, 14, -24, 14), "ckt", .5, 6), fill(t.gold)) +
				path(line(pts(-24, 2, -14, 8, -4, 2, 6, 8, 16, 2, 24, 6), "ckw", .3, 5), "") +
				path(line(pts(0, -8, 0, -18), "ckc", .2, 4), "") +
				path(h.Ellipse(0, -26, 5, 8, h.SeedOf("wp/ckf"), 0, .3, 9, 1), fill(t.gold)) +
				path(line(pts(-40, 34, 40, 34), "ckp", .3, 6), "")
		}},
		// Balloon in red and in gold, each with its string.
		"ba": {36, func(t theme) string { return balloon(t, t.red, "ba") }},
		"bg": {36, func(t theme) string { return balloon(t, t.gold, "bg") }},
		// Two interlocked wedding rings.
		"rg": {26, func(t theme) string {
			return path(h.Blob(-9, 2, 14, 10, .7, h.SeedOf("wp/rg1"), 1), ` stroke-width="4.5"`) +
				path(h.Blob(9, 2, 14, 10, .7, h.SeedOf("wp/rg2"), 1), ` stroke="`+t.gold+`" stroke-width="4.5"`) +
				path(shape(pts(0, -20, 4, -15, 0, -10, -4, -15), "rgd", .2, 3), fill(t.red)+` stroke-width="2"`)
		}},
		// Wedding bell with a bow.
		"be": {26, func(t theme) string {
			return path(shape(pts(-6, -18, 6, -18, 10, -6, 18, 10, 20, 14, -20, 14, -18, 10, -10, -6), "be", .5, 6), fill(t.gold)) +
				path(h.Blob(0, 20, 4, 6, .5, h.SeedOf("wp/bec"), 1), fill(t.red)+` stroke-width="2"`) +
				path(h.Ellipse(-6, -22, 6, 3.4, h.SeedOf("wp/beb1"), 20, .3, 9, 1), fill(t.red)+` stroke-width="2"`) +
				path(h.Ellipse(6, -22, 6, 3.4, h.SeedOf("wp/beb2"), -20, .3, 9, 1), fill(t.red)+` stroke-width="2"`)
		}},
		// Five-petal flower.
		"fw": {24, func(t theme) string {
			s := ""
			for i := 0; i < 5; i++ {
				a := float64(i)*2*math.Pi/5 - math.Pi/2
				s += path(h.Ellipse(math.Cos(a)*12, math.Sin(a)*12, 10, 6, h.SeedOf("wp/fw"+string(rune('a'+i))), a*180/math.Pi, .3, 9, 1), fill(t.body))
			}
			return s + path(h.Blob(0, 0, 6, 7, .6, h.SeedOf("wp/fwc"), 1), fill(t.gold))
		}},
		// Baby rattle.
		"ra": {38, func(t theme) string {
			return path(line(pts(-4, 6, -24, 30), "rah", .4, 6), ` stroke-width="5"`) +
				path(h.Blob(-26, 33, 5, 7, .6, h.SeedOf("wp/rae"), 1), fill(t.gold)+` stroke-width="2.5"`) +
				path(h.Blob(6, -6, 20, 10, 1.2, h.SeedOf("wp/rab"), 1), fill(t.red)) +
				path(h.Blob(6, -6, 9, 8, .8, h.SeedOf("wp/rai"), 1), fill(t.gold)+` stroke-width="2.5"`)
		}},
		// Soft cloud.
		"cl": {36, func(t theme) string {
			return path(h.Catmull(pts(-30, 12, -34, 0, -22, -8, -14, -18, 0, -14, 6, -22, 20, -14, 24, -4, 34, 2, 30, 12), true, 1), fill(t.body))
		}},
		// Little sock with a striped cuff.
		"sk": {30, func(t theme) string {
			return path(shape(pts(-10, -26, 10, -26, 10, 8, 24, 14, 24, 28, -10, 28), "sk", .5, 6), fill(t.red)) +
				path(shape(pts(-12, -30, 12, -30, 12, -20, -12, -20), "skc", .3, 5), fill(t.body)) +
				path(line(pts(-9, -8, 9, -8), "sks", .2, 5)+line(pts(-9, 2, 9, 2), "sks2", .2, 5), ` stroke-width="2.4"`)
		}},
		// Question mark (secret santa).
		"qm": {18, func(t theme) string { return qmark("qm", accent(t)) }},
		// Envelope and gift box that hide a question mark.
		"eq": {31, func(t theme) string {
			return path(shape(pts(-26, -17, 26, -17, 26, 17, -26, 17), "eq", .6, 5), fill(t.body)) +
				path(line(pts(-24, -15, 0, 3, 24, -15), "eqf", .5, 5), "") +
				`<g transform="translate(0 6) scale(.6)">` + qmark("eqm", accent(t)) + `</g>`
		}},
		"mb": {30, func(t theme) string {
			return path(shape(pts(-22, -14, 22, -14, 22, 24, -22, 24), "mb", .5, 6), fill(t.gold)) +
				path(shape(pts(-25, -22, 25, -22, 25, -12, -25, -12), "mbl", .5, 6), fill(t.gold)) +
				`<g transform="translate(0 6) scale(.7)">` + qmark("mbm", accent(t)) + `</g>`
		}},
	} {
		motifs[id] = m
	}
}

func balloon(t theme, c, seed string) string {
	return path(h.Catmull(pts(0, 14, -4, 24, 4, 32, 0, 42), false, 1), ` stroke-width="2.4"`) +
		path(shape(pts(-3, 12, 3, 12, 0, 17), seed+"k", .2, 3), fill(c)+` stroke-width="2"`) +
		path(h.Ellipse(0, -6, 15, 19, h.SeedOf("wp/"+seed), 0, .6, 12, 1), fill(c)) +
		path(line(pts(-7, -12, -5, -6), seed+"g", .2, 3), ` stroke-width="2"`)
}

func themeScene(name, concept string, draw func(d *doc)) screen {
	return screen{name: name, concept: concept, position: "center top", calm: 1, desk: themeDesk, mob: themeMob, draw: draw}
}

var themeScreens = []screen{
	themeScene("navidad", "Navidad (1 dic - 6 ene): un abeto con bolas y estrella en la esquina de abajo (protagonista) y una tira de luces que cruza el borde de arriba; regalo y bastón al otro lado, acebo y copos de nieve sueltos.", drawNavidad),
	themeScene("cumpleanos", "Cumpleaños: globos que suben desde la tarta (protagonista, esquina de abajo), banderines arriba a la derecha, un regalo y confeti en racimos.", drawCumpleanos),
	themeScene("boda", "Boda: una cinta cruza el borde de arriba hasta un lazo del que cuelga una campana (protagonista); anillos, flores y corazones abajo.", drawBoda),
	themeScene("bebe", "Bebé: un móvil de cuna cuelga de arriba con la luna (protagonista), una estrella y una nube; una brisa punteada, nubes y sonajero abajo.", drawBebe),
	themeScene("amigo-invisible", "Amigo invisible: sobres con interrogación viajan por una estela desde un regalo hasta la caja misteriosa (protagonista); interrogaciones sueltas.", drawAmigoInvisible),
}

func drawNavidad(d *doc) {
	if d.isDesk() {
		d.hill(-60, 600, 140, 1010, "navidad")
		d.px("tr", 95, 950, 122, -3)
		d.lights(pts(-20, 8, 300, 60, 650, 86, 1000, 64, 1300, 18, 1420, -14), 10, "navidad")
		d.px("ho", 60, 60, 36, 10)
		d.px("gf", 1830, 1000, 52, 6)
		d.px("cc", 1850, 800, 36, -12)
		d.accents(1810, 330, 130, 4, []string{"sn", "sn", "sp", "dt"}, "nieve")
		d.accents(110, 560, 110, 3, []string{"sn", "so", "sn"}, "arbol")
		return
	}
	d.lights(pts(-20, 60, 250, 170, 520, 150, 790, 130), 8, "navidad")
	d.px("tr", 870, 238, 64, 3)
	d.px("gf", 200, 2268, 32, -6)
	d.px("ho", 420, 2290, 18, 10)
	d.accents(170, 310, 120, 3, []string{"sn", "sn", "dt"}, "nieve")
	d.accents(760, 2280, 90, 2, []string{"sn", "sp"}, "suelo")
}

func drawCumpleanos(d *doc) {
	if d.isDesk() {
		d.px("ck", 110, 985, 104, -3)
		// Balloons rise from the cake: their strings gather at its candle.
		for _, s := range [][]float64{{120, 880, 150, 800, 125, 722}, {105, 880, 55, 680, 98, 452}, {130, 880, 190, 560, 172, 380, 158, 206}} {
			d.strokeW(h.Catmull(pts(s...), false, 1), 2.2, "")
		}
		d.px("ba", 125, 640, 70, -4)
		d.px("bg", 98, 380, 56, 6)
		d.px("ba", 158, 170, 30, -10)
		d.pennants(pts(1080, 16, 1440, 92, 1780, 44, 1940, 70), 8, "cumpleanos")
		d.px("gf", 1820, 990, 58, 6)
		d.accents(300, 960, 90, 4, []string{"cf", "cg", "dt", "cf"}, "tarta")
		d.accents(1800, 260, 110, 4, []string{"cg", "cf", "sp", "cf"}, "banderas")
		return
	}
	d.px("ba", 860, 200, 70, 8)
	d.px("bg", 610, 140, 40, -6)
	d.px("ba", 420, 90, 22, 4)
	d.pennants(pts(-20, 60, 160, 170, 330, 140), 4, "cumpleanos")
	d.px("ck", 200, 2265, 30, -3)
	d.px("gf", 880, 2270, 26, 6)
	d.accents(560, 2270, 110, 3, []string{"cf", "cg", "dt"}, "tarta")
	d.accents(300, 300, 100, 3, []string{"cg", "cf", "sp"}, "globos")
}

func drawBoda(d *doc) {
	if d.isDesk() {
		d.ribbonAlong(pts(-20, 50, 450, 95, 950, 45, 1450, 90, 1770, 70), 7, 4, "boda")
		d.px("bw", 1805, 76, 40, 0)
		d.hang(1810, 108, 222)
		d.px("be", 1810, 300, 95, 4)
		d.px("rg", 110, 960, 66, -8)
		d.px("fw", 1830, 900, 50, 10)
		d.px("fw", 175, 790, 26, -12)
		d.accents(300, 1000, 90, 3, []string{"hr", "sp", "dt"}, "anillos")
		d.accents(1760, 520, 90, 3, []string{"hr", "so", "sp"}, "campana")
		return
	}
	d.ribbonAlong(pts(-20, 60, 300, 130, 600, 80, 760, 110), 6, 2.5, "boda")
	d.px("bw", 820, 100, 26, 0)
	d.hang(830, 140, 164)
	d.px("be", 830, 270, 52, 4)
	d.px("rg", 200, 2265, 30, -8)
	d.px("fw", 880, 2270, 24, 10)
	d.accents(560, 2275, 90, 2, []string{"hr", "sp"}, "anillos")
	d.accents(300, 280, 100, 3, []string{"hr", "so", "dt"}, "cinta")
}

func drawBebe(d *doc) {
	if d.isDesk() {
		d.hang(1800, -10, 86)
		d.stroke(line(pts(1712, 100, 1800, 84, 1892, 98), "bar"+d.f.name, .6, 20), "")
		d.hang(1722, 100, 194)
		d.hang(1800, 88, 284)
		d.hang(1884, 98, 190)
		d.px("st", 1735, 220, 26, -8)
		d.px("mn", 1805, 360, 76, 10)
		d.px("cl", 1876, 214, 30, 0)
		d.trail(pts(-20, 300, 120, 160, 400, 70, 900, 45, 1400, 70, 1690, 30))
		d.px("cl", 130, 975, 54, 0)
		d.px("cl", 330, 1045, 28, 0)
		d.px("ra", 1830, 980, 48, 14)
		d.accents(1760, 560, 100, 3, []string{"so", "sp", "dt"}, "luna")
		d.accents(500, 1030, 80, 2, []string{"so", "dt"}, "nubes")
		return
	}
	d.hang(800, -10, 80)
	d.stroke(line(pts(600, 104, 800, 84, 1000, 100), "bar"+d.f.name, 1.2, 40), "")
	d.hang(620, 104, 170)
	d.hang(800, 86, 150)
	d.hang(980, 100, 150)
	d.px("st", 620, 220, 22, -8)
	d.px("mn", 800, 265, 54, 10)
	d.px("cl", 980, 200, 24, 0)
	d.trail(pts(-20, 300, 200, 170, 420, 110, 580, 104))
	d.px("cl", 200, 2270, 30, 0)
	d.px("sk", 900, 2270, 26, -10)
	d.accents(560, 2280, 90, 2, []string{"so", "dt"}, "nubes")
}

func drawAmigoInvisible(d *doc) {
	if d.isDesk() {
		d.px("gf", 110, 110, 55, -8)
		path := pts(200, 70, 600, 50, 1100, 90, 1550, 50, 1830, 160, 1860, 480, 1810, 820)
		d.trail(path)
		d.on(path, .3, "eq", 44, -4, true)
		d.on(path, .76, "eq", 30, 8, true)
		d.px("mb", 1810, 975, 100, 6)
		d.accents(1620, 1010, 100, 3, []string{"qm", "sp", "qm"}, "caja")
		d.accents(1450, 140, 110, 2, []string{"qm", "dt"}, "camino")
		return
	}
	d.px("gf", 170, 170, 34, -8)
	path := pts(260, 140, 450, 300, 650, 180, 760, 240)
	d.trail(path)
	d.on(path, .45, "eq", 24, -4, true)
	d.px("mb", 880, 230, 60, 6)
	d.px("eq", 200, 2265, 26, 8)
	d.accents(700, 2270, 110, 3, []string{"qm", "sp", "qm"}, "suelo")
}

// allScreens is the ten app screens followed by the theme wallpapers.
func allScreens() []screen { return append(append([]screen{}, screens...), themeScreens...) }
