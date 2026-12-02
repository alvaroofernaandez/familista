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
	frames["navidad"] = frameSet{[]string{"tr", "gf", "cr", "ho", "cc"}, []string{"bl", "tg", "st", "ho"}, []string{"sn", "so", "sp", "dt", "hh", "bl"}}
	frames["cumpleanos"] = frameSet{[]string{"ck", "ba", "bg", "gf", "cd"}, []string{"ba", "bg", "cf", "cg", "st"}, []string{"cf", "cg", "dt", "sp", "hh", "wv"}}
	frames["boda"] = frameSet{[]string{"rg", "be", "fw", "hr"}, []string{"fw", "hr", "lf", "st"}, []string{"lf", "so", "sp", "rn", "dt", "hh"}}
	frames["bebe"] = frameSet{[]string{"cl", "ra", "sk", "mn", "st"}, []string{"cl", "hr", "st", "sk"}, []string{"so", "sp", "rn", "dt", "wv", "hh"}}
	frames["amigo-invisible"] = frameSet{[]string{"eq", "mb", "gf", "en"}, []string{"qm", "eq", "st"}, []string{"qm", "sp", "so", "dt", "hh", "rn"}}
}

func balloon(t theme, c, seed string) string {
	return path(h.Catmull(pts(0, 14, -4, 24, 4, 32, 0, 42), false, 1), ` stroke-width="2.4"`) +
		path(shape(pts(-3, 12, 3, 12, 0, 17), seed+"k", .2, 3), fill(c)+` stroke-width="2"`) +
		path(h.Ellipse(0, -6, 15, 19, h.SeedOf("wp/"+seed), 0, .6, 12, 1), fill(c)) +
		path(line(pts(-7, -12, -5, -6), seed+"g", .2, 3), ` stroke-width="2"`)
}

// hero puts motif id centred at (x, y) so that it spans a radius of rpx canvas pixels.
func (d *doc) hero(id string, x, y, rpx, rot float64) {
	d.put(true, id, x, y, rpx/(motifs[id].r*d.f.k), rot)
}

type heroAt struct {
	id           string
	x, y, r, rot float64
}

func themeScene(name, concept, bunting string, desk, mob []heroAt) screen {
	return screen{
		name: name, concept: concept, position: "center top", calm: 1,
		desk: themeDesk, mob: themeMob,
		draw: func(d *doc) {
			list := mob
			if d.isDesk() {
				list = desk
				d.bunting(0, 1920, 14, 34, 12, bunting)
			}
			for _, a := range list {
				d.hero(a.id, a.x, a.y, a.r, a.rot)
			}
		},
	}
}

var themeScreens = []screen{
	themeScene("navidad", "Navidad (1 dic - 6 ene): abetos con bolas, acebo, bastones, regalos y etiquetas, copos de nieve y las tres coronas de los Reyes al pie; guirnalda de bolas arriba.", "bl",
		[]heroAt{{"tr", 105, 880, 75, -4}, {"tr", 1815, 860, 80, 4}, {"gf", 105, 330, 40, -6}, {"cc", 105, 600, 45, -12}, {"ho", 1815, 340, 40, 8}, {"tg", 1815, 580, 40, 12}, {"cr", 780, 1018, 28, -6}, {"cr", 960, 1012, 30, 0}, {"cr", 1140, 1018, 28, 6}},
		[]heroAt{{"tr", 170, 250, 90, -4}, {"gf", 540, 270, 70, 4}, {"tr", 910, 250, 90, 4}, {"cr", 200, 2268, 55, -6}, {"cr", 540, 2262, 58, 0}, {"cr", 880, 2268, 55, 6}}),
	themeScene("cumpleanos", "Cumpleaños: tarta con vela, globos rojos y dorados, velas y regalos, con confeti; banderines arriba.", "cg",
		[]heroAt{{"ck", 105, 890, 70, -3}, {"ba", 105, 330, 52, -8}, {"bg", 170, 520, 46, 8}, {"ck", 1815, 880, 75, 3}, {"ba", 1815, 330, 52, 8}, {"bg", 1760, 560, 46, -6}, {"gf", 960, 1015, 36, 0}},
		[]heroAt{{"ba", 170, 250, 80, -8}, {"bg", 540, 230, 80, 4}, {"ba", 910, 250, 80, 8}, {"ck", 220, 2262, 62, -3}, {"gf", 600, 2268, 50, 4}, {"gf", 900, 2262, 50, -4}}),
	themeScene("boda", "Boda: anillos entrelazados, campanas con lazo, flores y corazones; guirnalda de corazones arriba.", "hr",
		[]heroAt{{"rg", 105, 880, 62, -6}, {"fw", 105, 330, 50, 8}, {"be", 1815, 340, 55, 6}, {"fw", 1815, 880, 52, -8}, {"hr", 150, 600, 36, -10}, {"hr", 1780, 610, 36, 10}},
		[]heroAt{{"be", 200, 250, 85, -6}, {"fw", 540, 260, 75, 4}, {"be", 880, 250, 85, 6}, {"rg", 250, 2262, 62, -4}, {"fw", 580, 2268, 52, 6}, {"hr", 880, 2262, 45, 8}}),
	themeScene("bebe", "Bebé: sonajero, nubes, calcetines y luna con estrellas; guirnalda de estrellas arriba.", "st",
		[]heroAt{{"cl", 105, 300, 70, 0}, {"sk", 105, 890, 56, -10}, {"ra", 1815, 320, 62, 12}, {"mn", 1815, 880, 52, 10}, {"cl", 1800, 600, 60, 0}, {"st", 130, 600, 34, -8}},
		[]heroAt{{"cl", 200, 250, 90, 0}, {"ra", 560, 270, 80, 10}, {"mn", 900, 250, 70, 10}, {"sk", 220, 2262, 55, -8}, {"cl", 600, 2262, 80, 0}, {"st", 900, 2262, 40, 6}}),
	themeScene("amigo-invisible", "Amigo invisible: sobres y cajas misteriosas con su interrogación, regalos envueltos y preguntas sueltas; guirnalda de sobres arriba.", "eq",
		[]heroAt{{"eq", 105, 330, 60, -8}, {"mb", 105, 880, 55, 6}, {"eq", 1815, 340, 60, 8}, {"mb", 1815, 880, 55, -6}, {"qm", 130, 600, 30, -8}, {"qm", 1790, 600, 30, 8}},
		[]heroAt{{"eq", 200, 250, 85, -8}, {"mb", 540, 260, 75, 4}, {"eq", 880, 250, 85, 8}, {"mb", 250, 2262, 60, -4}, {"qm", 560, 2262, 40, 6}, {"eq", 860, 2268, 62, 6}}),
}

// allScreens is the ten app screens followed by the theme wallpapers.
func allScreens() []screen { return append(append([]screen{}, screens...), themeScreens...) }
