package main

import (
	h "github.com/alvaroofernaandez/familista/brand/tools/hand"
)

// Composed scenes (F7) for the ten app screens. Each one has a hero on a strong
// point, two to four supporting motifs, a few accents in clusters and a line of
// movement (flight path, garland, ribbon, horizon) that frames the content.
// Radii passed to px / on are canvas px at desktop scale (times k on mobile).

var twinkle = []string{"st", "sp", "so", "dt"}

// acceso: Reyes night. Envelopes fly on a dotted arc from the three crowns,
// over the form, down to the lit window of the house (hero, lower right).
func drawAcceso(d *doc) {
	if d.isDesk() {
		d.hill(1060, 1940, 1640, 955, "acceso-casa")
		d.hill(40, 640, 300, 1000, "acceso-reyes")
		d.px("hs", 1650, 860, 132, 0)
		d.px("cr", 210, 985, 36, -8)
		d.px("cr", 320, 968, 29, 4)
		d.px("cr", 410, 985, 23, 10)
		path := pts(420, 950, 270, 760, 320, 470, 480, 210, 700, 72, 1080, 52, 1420, 130, 1560, 360, 1530, 610, 1580, 800)
		d.trail(path)
		d.on(path, .2, "en", 30, 10, true)
		d.on(path, .5, "en", 38, 0, true)
		d.on(path, .82, "en", 46, -10, true)
		d.px("mn", 1760, 170, 60, -18)
		d.px("st", 175, 640, 34, -6)
		d.accents(1680, 220, 150, 5, twinkle, "luna")
		d.accents(190, 590, 110, 3, []string{"sp", "dt", "so"}, "estrella")
		d.px("tf", 1480, 1010, 14, 0)
		d.px("tf", 1820, 990, 12, 0)
		return
	}
	d.hill(420, 1140, 830, 2262, "acceso-casa")
	d.hill(-80, 520, 160, 2300, "acceso-reyes")
	d.px("hs", 820, 2140, 66, 0)
	d.px("cr", 110, 2280, 22, -8)
	d.px("cr", 220, 2262, 17, 4)
	d.px("cr", 310, 2282, 14, 10)
	// The logo stands at 180-900 × 180-340: the letters fly over it, from the moon to the house.
	path := pts(230, 120, 430, 66, 700, 80, 930, 130, 1030, 340, 1048, 700, 1050, 1300, 1046, 1880, 990, 2030)
	d.trail(path)
	d.on(path, .09, "en", 24, -6, true)
	d.on(path, .235, "en", 36, 8, true)
	d.px("mn", 120, 130, 38, -18)
	d.accents(90, 330, 80, 2, twinkle, "luna")
	d.accents(150, 2160, 110, 2, []string{"sp", "dt"}, "reyes")
}

// inicio: the family crown (hero, top left) holds a line of pennants that
// swings across the top; a dotted path runs down the right to a gift.
func drawInicio(d *doc) {
	if d.isDesk() {
		d.px("cr", 90, 92, 78, -12)
		top := pts(165, 62, 450, 140, 760, 162, 1150, 120, 1500, 70, 1760, 40)
		d.pennants(top, 9, "inicio")
		d.trail(pts(1790, 80, 1860, 360, 1830, 640, 1862, 900))
		d.px("gf", 1850, 1010, 54, 6)
		d.px("bw", 1700, 1050, 30, -10)
		d.accents(250, 150, 120, 3, []string{"sp", "dt", "so"}, "corona")
		d.accents(1860, 620, 90, 2, []string{"st", "sp"}, "camino")
		return
	}
	d.px("cr", 170, 170, 62, -12)
	top := pts(330, 110, 560, 250, 820, 220, 1100, 110)
	d.pennants(top, 6, "inicio")
	d.ribbonAlong(pts(80, 2300, 380, 2270, 700, 2290), 7, 2, "inicio")
	d.px("gf", 900, 2255, 34, 6)
	d.accents(400, 330, 90, 2, []string{"sp", "dt"}, "corona")
	d.accents(760, 2230, 90, 2, []string{"st", "sp"}, "regalo")
}

// carta: a letter sheet. A big red pencil (hero, lower left) has just drawn the
// line that climbs the margin to a crown doodle; a wax seal closes the top right.
func drawCarta(d *doc) {
	cartaPaper(d)
	if d.isDesk() {
		d.px("pn", 150, 860, 120, -55)
		d.ribbonAlong(pts(215, 760, 270, 600, 170, 470, 230, 330, 160, 250), 9, 2.5, "carta")
		d.px("cr", 130, 170, 46, -10)
		d.px("sl", 1780, 180, 70, 8)
		d.px("en", 1790, 880, 46, 12)
		d.accents(200, 120, 90, 3, []string{"st", "sp", "dt"}, "corona")
		d.accents(1700, 330, 90, 2, []string{"sp", "so"}, "sello")
		return
	}
	d.px("pn", 240, 190, 64, -18)
	d.ribbonAlong(pts(380, 140, 560, 110, 760, 150), 8, 1.5, "carta")
	d.px("sl", 930, 180, 40, 8)
	d.px("en", 930, 2260, 28, 10)
	d.accents(620, 250, 80, 2, []string{"st", "dt"}, "renglon")
}

// invitacion: an envelope arrives on a dotted path to the open, lit door (hero).
func drawInvitacion(d *doc) {
	if d.isDesk() {
		d.trail(pts(-20, 150, 150, 240, 280, 380, 400, 600, 470, 860, 700, 1010, 1100, 1030, 1430, 1000))
		d.px("en", 360, 520, 50, 22)
		d.px("st", 180, 110, 30, -8)
		d.accents(140, 230, 110, 3, []string{"sp", "dt", "so"}, "cielo")
		d.doorstep(1640, 985, 1)
		return
	}
	d.trail(pts(-20, 120, 220, 200, 420, 330, 640, 400))
	d.px("en", 700, 400, 27, 18)
	d.px("st", 200, 120, 22, -8)
	d.accents(330, 200, 110, 2, []string{"sp", "dt"}, "cielo")
	d.doorstep(560, 2180, 1.3)
}

// ajustes: almost nothing. A crown in the lower right corner with a short trail.
func drawAjustes(d *doc) {
	if d.isDesk() {
		d.trail(pts(1340, 1060, 1520, 1040, 1680, 1060, 1770, 1010))
		d.px("cr", 1850, 1000, 60, 10)
		d.px("st", 1560, 1030, 18, -10)
		d.accents(1860, 880, 70, 2, []string{"sp", "dt"}, "corona")
		d.px("sp", 50, 50, 9, 0)
		return
	}
	d.trail(pts(380, 2320, 560, 2300, 720, 2320, 820, 2270))
	d.px("cr", 930, 2262, 56, 10)
	d.px("st", 600, 2300, 14, -10)
	d.px("sp", 40, 90, 9, 0)
}

// vacio: a calm landscape. A dotted trail loops in the sky and lands with the
// paper plane (hero) on the horizon.
func drawVacio(d *doc) {
	if d.isDesk() {
		d.horizon(945, 10, "vacio")
		path := append(loop(80, 440, 480, 800, 64), pts(700, 890, 1150, 902, 1500, 880)...)
		d.trail(path)
		d.px("pl", 1600, 862, 104, -10)
		d.px("st", 300, 200, 40, 10)
		d.px("so", 1760, 300, 22, -8)
		d.accents(1480, 790, 90, 2, []string{"sp", "dt"}, "aterriza")
		d.accents(230, 260, 110, 3, []string{"sp", "so", "dt"}, "cielo")
		d.px("tf", 380, 948, 18, 0)
		d.px("tf", 520, 950, 13, 0)
		d.px("tf", 1810, 935, 14, 0)
		d.px("tf", 1250, 942, 12, 0)
		return
	}
	d.horizon(2120, 16, "vacio-m")
	d.trail(append(loop(-20, 400, 700, 150, 105), pts(820, 170)...))
	d.px("pl", 780, 2090, 60, -10)
	d.px("st", 900, 150, 24, 10)
	d.accents(160, 2210, 100, 2, []string{"tf", "sp"}, "suelo")
}

// familia: paper dolls holding hands walk along the bottom towards the house
// (hero); a short garland of hearts hangs from the top left.
func drawFamilia(d *doc) {
	if d.isDesk() {
		d.hill(1300, 1960, 1720, 1000, "familia")
		d.px("hs", 1820, 965, 118, 0)
		d.chain(5, 420, 1560, 965, 1)
		d.bunting(-20, 980, 14, 50, 5, "hr")
		d.px("hr", 1830, 260, 40, 12)
		d.accents(1700, 330, 120, 3, []string{"sp", "dt", "so"}, "corazon")
		d.accents(200, 980, 100, 2, []string{"tf", "sp"}, "suelo")
		return
	}
	d.hill(700, 1140, 920, 2290, "familia")
	d.px("hs", 900, 2232, 53, 0)
	d.chain(3, 260, 640, 2235, .55)
	d.bunting(-20, 700, 20, 120, 4, "hr")
	d.px("hr", 900, 190, 36, 12)
	d.accents(780, 120, 110, 2, []string{"sp", "dt"}, "corazon")
}

// perfil: a big tilted polaroid (hero, lower left) with a ribbon running from it
// along the bottom to a star badge; a small polaroid pinned above.
func drawPerfil(d *doc) {
	if d.isDesk() {
		d.px("po", 165, 820, 125, -8)
		d.ribbonAlong(pts(300, 1040, 800, 1012, 1300, 1046, 1640, 1020, 1860, 1050), 8, 3, "perfil")
		d.px("bd", 1790, 320, 76, 8)
		d.px("po", 120, 320, 50, 10)
		d.accents(1720, 520, 100, 3, []string{"st", "sp", "dt"}, "insignia")
		d.accents(240, 160, 80, 2, []string{"sp", "so"}, "foto")
		return
	}
	d.px("po", 230, 2140, 70, -8)
	d.ribbonAlong(pts(400, 2300, 700, 2260, 1000, 2290, 1100, 2250), 7, 2, "perfil")
	d.px("bd", 870, 190, 50, 8)
	d.px("po", 200, 190, 30, 10)
	d.accents(560, 140, 110, 3, []string{"st", "sp", "dt"}, "insignia")
}

// sugerencias: an idea lights up (bulb, hero, top left) and travels as a dotted
// path down the left and along the bottom to the speech bubbles on the right.
func drawSugerencias(d *doc) {
	if d.isDesk() {
		d.px("lb", 125, 240, 98, -8)
		path := pts(130, 380, 90, 620, 160, 900, 420, 1030, 900, 1010, 1300, 1040, 1620, 1010, 1800, 870)
		d.trail(path)
		d.on(path, .3, "en", 34, 0, true)
		d.px("bb", 1790, 720, 62, -6)
		d.px("b2", 1800, 290, 48, 8)
		d.accents(250, 120, 90, 3, []string{"sp", "dt", "so"}, "idea")
		d.accents(1700, 460, 80, 2, []string{"sp", "dt"}, "charla")
		return
	}
	d.px("lb", 190, 180, 60, -8)
	path := pts(330, 180, 560, 290, 760, 210)
	d.trail(path)
	d.px("bb", 880, 210, 36, 6)
	d.px("b2", 890, 2230, 30, -6)
	d.trail(pts(120, 2300, 420, 2270, 760, 2300))
	d.accents(420, 110, 100, 2, []string{"sp", "dt"}, "idea")
}

// ocasiones: a big calendar page (hero, top left) lets loose a red streamer that
// waves across the top to a candle; a gift waits in the lower right.
func drawOcasiones(d *doc) {
	if d.isDesk() {
		d.px("ca", 130, 230, 100, -6)
		d.ribbonAlong(pts(250, 60, 700, 40, 1200, 84, 1600, 48, 1790, 120), 10, 4, "ocasiones")
		d.px("cd", 1830, 330, 62, 6)
		d.px("gf", 1810, 960, 58, -6)
		d.accents(1650, 140, 120, 4, []string{"cf", "cg", "dt", "cf"}, "fin")
		d.accents(300, 150, 90, 3, []string{"cg", "cf", "sp"}, "inicio")
		d.accents(1700, 1000, 90, 2, []string{"cf", "st"}, "regalo")
		return
	}
	d.px("ca", 210, 190, 62, -6)
	d.ribbonAlong(pts(360, 80, 600, 60, 820, 110, 1100, 70), 8, 2.5, "ocasiones")
	d.px("cd", 920, 250, 40, 6)
	d.px("gf", 900, 2250, 32, -6)
	d.accents(640, 220, 120, 4, []string{"cf", "cg", "dt", "cf"}, "fin")
	d.accents(620, 2270, 90, 2, []string{"cf", "cg"}, "regalo")
}

// cartaPaper draws the faint rules and the double red margin of a letter sheet.
func cartaPaper(d *doc) {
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
		mx = 98
	}
	op := ".4"
	if d.t.hc {
		op = "1"
	}
	ml := line(pts(mx, -10, mx, d.f.H+10), "m1"+d.f.name, .8*k, 60*k) + line(pts(mx+8*k, -10, mx+8*k, d.f.H+10), "m2"+d.f.name, .8*k, 60*k)
	d.near.WriteString(path(ml, ` stroke="`+accent(d.t)+`" stroke-width="`+n(1.8*k)+`" opacity="`+op+`"`))
}
