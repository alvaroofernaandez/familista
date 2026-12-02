// Command illustrations generates the empty-state illustrations, the seasonal pattern tile,
// the stickers and the contact sheet.
//
// Run from the repo root: go run ./brand/tools/cmd/illustrations   (PNG via rsvg-convert)
// Everything is seeded (hand.SeedOf): same input, same bytes. Illustrations are transparent,
// with a "-dark" variant (strokes Papel, paper objects Tinta) so they sit on both themes.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/alvaroofernaandez/familista/brand/tools/hand"
)

type pt = hand.Pt

// pl builds points from x,y pairs.
func pl(v ...float64) []pt {
	out := make([]pt, 0, len(v)/2)
	for i := 0; i+1 < len(v); i += 2 {
		out = append(out, pt{X: v[i], Y: v[i+1]})
	}
	return out
}

func rad(a float64) float64 { return a * (math.Pi / 180) }

// fl formats like Python's str() of a float that may be integral (3 -> "3", 3.5 -> "3.5").
func fl(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

type theme struct {
	ink, paper, crown, seal, soft string
	softop                        float64
}

var themes = []struct {
	suf string
	t   theme
}{
	{"", theme{hand.Ink, hand.Paper, hand.Crown, hand.Seal, hand.Ink, .12}},
	{"-dark", theme{hand.Paper, hand.Ink, hand.Crown, hand.Seal, hand.Paper, .12}},
}

// o carries the optional keyword arguments of the Python helpers (zero value = default).
type o struct {
	Fill, Stroke, Extra string
	SW, Op, Amp, Step   float64
	Rot, RY             float64
}

type scene struct {
	t       theme
	seed, i int
	sw      float64
	out     []string
}

func newScene(name string, t theme, sw float64) *scene {
	return &scene{t: t, seed: hand.SeedOf(name), sw: sw}
}

func (s *scene) nx() int { s.i++; return s.seed + s.i*37 }

func def(v, d float64) float64 {
	if v == 0 {
		return d
	}
	return v
}

func (s *scene) add(d string, k o) {
	fill := k.Fill
	if fill == "" {
		fill = "none"
	}
	st := k.Stroke
	if st == "" {
		st = s.t.ink
	}
	b := fmt.Sprintf(`<path d="%s" fill="%s"`, d, fill)
	if st != "none" {
		b += fmt.Sprintf(` stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"`, st, fl(def(k.SW, s.sw)))
	}
	if k.Op != 0 {
		b += fmt.Sprintf(` opacity="%s"`, fl(k.Op))
	}
	if k.Extra != "" {
		b += " " + k.Extra
	}
	s.out = append(s.out, b+"/>")
}

func (s *scene) poly(pts []pt, k o) {
	s.add(hand.Shape(pts, s.nx(), def(k.Amp, 1.1), def(k.Step, 14), 2), k)
}

func (s *scene) lnOver(pts []pt, over float64, k o) {
	s.add(hand.Line(pts, s.nx(), def(k.Amp, .9), def(k.Step, 12), over, 2), k)
}

func (s *scene) ln(pts []pt, k o)  { s.lnOver(pts, 2, k) }
func (s *scene) ln0(pts []pt, k o) { s.lnOver(pts, 0, k) }

func (s *scene) circ(cx, cy, r float64, k o) {
	ry := k.RY
	if ry == 0 {
		ry = r
	}
	s.add(hand.Ellipse(cx, cy, r, ry, s.nx(), k.Rot, 1.6, 11, 2), k)
}

func (s *scene) star(cx, cy, R, r float64, k o) {
	if k.Fill == "" {
		k.Fill = s.t.crown
	}
	k.Amp, k.Step = .5, 9
	if k.SW == 0 {
		k.SW = 3.5
	}
	s.poly(hand.StarPts(cx, cy, R, r, 5, -90), k)
}

func (s *scene) sparkle(cx, cy, r float64, k o) {
	k.SW, k.Amp = 3.5, .2
	s.ln0(pl(cx, cy-r, cx, cy+r), k)
	s.ln0(pl(cx-r, cy, cx+r, cy), k)
}

func (s *scene) soft(d string) {
	s.add(d, o{Fill: s.t.soft, Stroke: "none", Op: s.t.softop})
}

func (s *scene) shadow(cx, cy, rx, ry float64) {
	s.soft(hand.Ellipse(cx, cy, rx, ry, s.nx(), 0, 3, 10, 2))
}

func (s *scene) g(tf string, fn func()) {
	s.out = append(s.out, fmt.Sprintf(`<g transform="%s">`, tf))
	fn()
	s.out = append(s.out, "</g>")
}

func (s *scene) pop(n int) { s.out = s.out[:len(s.out)-n] }

func (s *scene) svg(w, h int) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d">%s</svg>`+"\n", w, h, w, h, strings.Join(s.out, ""))
}

func crownShape(s *scene, cx, cy, w, h, sw float64) {
	x0, x1, y1, y0 := cx-w/2, cx+w/2, cy+h/2, cy-h/2
	s.poly(pl(x0, y1, x0+.03*w, y0+.35*h, x0+.27*w, y0+.62*h, cx, y0, x1-.27*w, y0+.62*h, x1-.03*w, y0+.35*h, x1, y1),
		o{Fill: s.t.crown, Amp: .5, Step: 8, SW: sw})
}

func envelope(s *scene, x, y, w, h float64, flap bool, fill string) {
	if fill == "" {
		fill = s.t.paper
	}
	s.poly(pl(x, y, x+w, y, x+w, y+h, x, y+h), o{Fill: fill})
	if flap {
		s.ln(pl(x+3, y+4, x+w/2, y+h*.58, x+w-3, y+4), o{SW: 4})
	}
}

func sinDeseos(s *scene) {
	t := s.t
	s.shadow(160, 208, 104, 9)
	s.poly(pl(72, 124, 160, 62, 248, 124), o{Fill: t.crown})
	s.poly(pl(96, 132, 98, 82, 222, 80, 224, 132), o{Fill: t.paper, Amp: 1.4})
	for _, r := range [][2]float64{{100, 200}, {118, 176}} {
		s.ln(pl(120, r[0], r[1], r[0]), o{SW: 3, Op: .4, Extra: `stroke-dasharray="1 9"`})
	}
	envelope(s, 72, 124, 176, 78, true, "")
	s.pop(2)
	s.poly(pl(72, 124, 248, 124, 248, 202, 72, 202), o{Fill: t.paper})
	s.ln(pl(76, 128, 160, 178, 244, 128), o{SW: 4})
	s.poly(pl(270, 206, 276, 174, 294, 120, 306, 126, 284, 178), o{Fill: t.seal, Amp: .8}) // pencil
	s.poly(pl(270, 206, 276, 174, 284, 178), o{Fill: t.paper, Amp: .4, SW: 3.5})
	s.sparkle(58, 70, 8, o{})
	s.star(262, 70, 11, 5, o{})
	s.sparkle(40, 140, 5, o{})
	s.circ(282, 92, 3.5, o{Fill: t.seal, SW: 2.5})
}

func sinFamilia(s *scene) {
	t := s.t
	s.shadow(160, 210, 126, 9)
	s.circ(64, 188, 22, o{RY: 20, Fill: t.soft, Stroke: t.ink, Extra: `fill-opacity=".14"`})
	s.ln(pl(64, 210, 64, 196), o{SW: 4})
	s.circ(256, 186, 22, o{RY: 20, Fill: t.soft, Stroke: t.ink, Extra: `fill-opacity=".14"`})
	s.ln(pl(256, 210, 256, 194), o{SW: 4})
	s.poly(pl(190, 86, 190, 52, 208, 52, 208, 100), o{Fill: t.paper})
	s.poly(pl(102, 116, 218, 116, 218, 208, 102, 208), o{Fill: t.paper})
	s.poly(pl(88, 122, 160, 60, 232, 122), o{Fill: t.seal})
	crownShape(s, 160, 46, 36, 24, 3.5)
	s.poly(pl(146, 208, 146, 166, 152, 154, 160, 150, 168, 154, 174, 166, 174, 208), o{Fill: t.paper})
	s.circ(167, 184, 2.4, o{Fill: t.ink, Stroke: "none"})
	for _, x := range []float64{123, 197} {
		s.circ(x, 160, 12, o{Fill: t.crown, SW: 4})
		s.ln0(pl(x, 150, x, 170), o{SW: 3})
		s.ln0(pl(x-10, 160, x+10, 160), o{SW: 3})
	}
	s.ln(pl(160, 214, 152, 226, 170, 236), o{SW: 3.5, Op: .5, Extra: `stroke-dasharray="1 9"`})
	s.sparkle(40, 80, 7, o{})
	s.star(280, 96, 9, 4, o{})
}

func invitacionCaducada(s *scene) {
	t := s.t
	s.shadow(150, 214, 104, 8)
	s.g("rotate(-6 140 140)", func() {
		envelope(s, 54, 84, 176, 112, true, "")
		s.circ(142, 148, 15, o{Fill: t.seal, SW: 4})
		s.ln0(pl(137, 140, 143, 148, 136, 156), o{SW: 3, Amp: .3})
	})
	s.circ(236, 164, 38, o{Fill: t.crown, SW: 5.5})
	s.circ(236, 164, 29, o{Fill: t.paper, SW: 3})
	s.ln0(pl(236, 164, 236, 144), o{SW: 5, Amp: .3})
	s.ln0(pl(236, 164, 250, 172), o{SW: 5, Amp: .3})
	s.circ(236, 164, 3, o{Fill: t.ink, Stroke: "none"})
	for _, d := range [][2]float64{{0, -23}, {23, 0}, {0, 23}, {-23, 0}} {
		s.circ(236+d[0], 164+d[1], 1.6, o{Fill: t.ink, Stroke: "none"})
	}
	for _, v := range [][3]float64{{46, 60, 4}, {78, 40, 3}, {270, 70, 4}, {24, 110, 3}} {
		s.circ(v[0], v[1], v[2], o{Fill: t.seal, SW: 2.5})
	}
	s.sparkle(100, 52, 6, o{})
}

func noEncontrado(s *scene) {
	t := s.t
	s.shadow(160, 218, 118, 7)
	s.g("translate(190 108) rotate(24)", func() {
		envelope(s, -52, -34, 104, 68, true, "")
		s.ln0(pl(-30, 44, -14, 52), o{SW: 3})
	})
	for _, pts := range [][]pt{
		pl(20, 84, 62, 78, 104, 86, 132, 78, 146, 66, 136, 58, 128, 68),
		pl(10, 118, 58, 112, 100, 120, 122, 114),
		pl(34, 148, 78, 144, 112, 150, 130, 142, 140, 130, 132, 124),
	} {
		s.ln(pts, o{SW: 4.5, Amp: .8})
	}
	s.ln(pl(26, 198, 60, 176, 92, 160, 120, 152), o{SW: 3.5, Op: .5, Extra: `stroke-dasharray="1 10"`})
	for _, x := range []float64{232, 244, 256} {
		s.ln0(pl(x, 214, x+3, 202), o{SW: 3.5, Amp: .2})
	}
	s.star(76, 44, 11, 5, o{})
	s.sparkle(268, 52, 7, o{})
	s.circ(280, 150, 4, o{Fill: t.seal, SW: 2.5})
	s.sparkle(30, 190, 5, o{})
}

func sinConexion(s *scene) {
	t := s.t
	s.shadow(168, 208, 112, 8)
	s.poly(pl(58, 152, 264, 166, 128, 178), o{Fill: t.paper, Amp: .7})
	s.poly(pl(128, 178, 264, 166, 140, 204), o{Fill: t.paper, Amp: .7})
	s.poly(pl(128, 178, 264, 166, 140, 204), o{Fill: t.soft, Stroke: "none", Op: .22})
	s.ln(pl(60, 154, 128, 178, 140, 204), o{SW: 3.5, Amp: .4})
	s.ln(pl(30, 210, 86, 208), o{SW: 4})
	s.ln(pl(190, 212, 290, 210), o{SW: 4})
	for _, x := range []float64{44, 262} {
		s.ln0(pl(x, 210, x-5, 198), o{SW: 3.5, Amp: .2})
		s.ln0(pl(x, 210, x+1, 196), o{SW: 3.5, Amp: .2})
		s.ln0(pl(x, 210, x+7, 199), o{SW: 3.5, Amp: .2})
	}
	s.ln(pl(50, 40, 86, 74, 110, 112, 112, 138), o{SW: 3.5, Op: .55, Extra: `stroke-dasharray="1 10"`})
	for _, r := range []float64{26, 16} {
		var pts []pt
		for a := -135; a < -44; a += 22 {
			pts = append(pts, pt{X: 240 + r*math.Cos(rad(float64(a))), Y: 84 + r*math.Sin(rad(float64(a)))})
		}
		s.add(hand.Line(pts, s.nx(), .3, 8, 0, 2), o{SW: 4.5})
	}
	s.circ(240, 84, 3, o{Fill: t.ink, Stroke: "none"})
	s.ln(pl(212, 100, 270, 50), o{SW: 5.5, Stroke: t.seal, Amp: .3})
	s.star(70, 100, 10, 4.5, o{})
	s.circ(290, 120, 3.5, o{Fill: t.crown, SW: 2.5})
}

func cartaCompleta(s *scene) {
	t := s.t
	s.shadow(160, 214, 92, 8)
	s.g("rotate(-3 160 130)", func() {
		s.poly(pl(98, 62, 222, 62, 226, 202, 94, 202), o{Fill: t.paper, Amp: 1.4})
		for _, r := range [][2]float64{{96, 66}, {126, 50}, {156, 62}, {184, 38}} {
			s.star(120, r[0], 9, 4, o{Fill: t.crown})
			s.ln(pl(140, r[0], 140+r[1], r[0]), o{SW: 4.5})
		}
	})
	s.g("rotate(-8 160 52)", func() { crownShape(s, 160, 52, 72, 44, 5) })
	s.circ(125, 28, 6, o{Fill: t.seal, SW: 3})
	s.circ(160, 16, 7, o{Fill: t.seal, SW: 3})
	s.circ(195, 28, 6, o{Fill: t.seal, SW: 3})
	s.ln(pl(60, 70, 40, 100, 62, 124, 44, 154), o{SW: 4, Amp: .8, Stroke: t.seal})
	s.ln(pl(260, 66, 282, 98, 258, 124, 278, 152), o{SW: 4, Amp: .8, Stroke: t.crown})
	s.star(56, 190, 11, 5, o{})
	s.star(268, 188, 10, 4.5, o{})
	s.sparkle(84, 36, 6, o{})
	s.sparkle(244, 34, 6, o{})
	s.circ(46, 52, 3.5, o{Fill: t.crown, SW: 2.5})
	s.circ(280, 60, 3.5, o{Fill: t.seal, SW: 2.5})
}

var illu = []struct {
	name string
	fn   func(*scene)
}{
	{"sin-deseos", sinDeseos}, {"sin-familia", sinFamilia}, {"invitacion-caducada", invitacionCaducada},
	{"no-encontrado", noEncontrado}, {"sin-conexion", sinConexion}, {"todo-reservado", cartaCompleta},
}

func illustration(i int, t theme) string {
	s := newScene(illu[i].name, t, 5)
	illu[i].fn(s)
	return s.svg(320, 240)
}

// ---------- pattern ----------

func pattern(dark bool) (string, int) {
	ink, bg, op := hand.Ink, hand.Paper, "0.55"
	name := "estrellas"
	if dark {
		ink, bg, op, name = hand.Paper, hand.Night, "0.6", "estrellas-dark"
	}
	const T = 240
	s := newScene(name, theme{ink, bg, hand.Crown, hand.Seal, ink, .1}, 3)
	type motif struct{ key, d string }
	var motifs []motif
	mk := func(key string, fn func()) {
		s.out = nil
		fn()
		motifs = append(motifs, motif{key, strings.Join(s.out, "")})
	}
	mk("star", func() { s.poly(hand.StarPts(0, 0, 11, 5, 5, -90), o{Fill: hand.Crown, Amp: .4, Step: 8, SW: 3}) })
	mk("star2", func() { s.poly(hand.StarPts(0, 0, 8, 3.6, 5, -80), o{Amp: .4, Step: 8, SW: 3}) })
	mk("crown", func() { crownShape(s, 0, 0, 30, 20, 3) })
	mk("env", func() {
		s.poly(pl(-14, -9, 14, -9, 14, 9, -14, 9), o{Amp: .4, Step: 8, SW: 3})
		s.lnOver(pl(-12, -7, 0, 2, 12, -7), .5, o{SW: 3, Amp: .3, Step: 8})
	})
	mk("dot", func() { s.circ(0, 0, 3.4, o{Fill: hand.Seal, SW: 2}) })
	items := []struct {
		k    string
		x, y int
		r    int
	}{{"star", 38, 40, 0}, {"env", 140, 28, -12}, {"crown", 200, 88, 8}, {"star2", 96, 96, 14}, {"dot", 44, 124, 0},
		{"env", 52, 190, 10}, {"star", 150, 168, 20}, {"crown", 120, 222, -6}, {"dot", 214, 160, 0}, {"star2", 212, 218, -10}, {"dot", 172, 114, 0}}
	var uses strings.Builder
	for _, it := range items {
		for _, dx := range []int{-T, 0, T} {
			for _, dy := range []int{-T, 0, T} {
				if -22 < it.x+dx && it.x+dx < T+22 && -22 < it.y+dy && it.y+dy < T+22 {
					fmt.Fprintf(&uses, `<use href="#m-%s" transform="translate(%d %d) rotate(%d)"/>`, it.k, it.x+dx, it.y+dy, it.r)
				}
			}
		}
	}
	var defs strings.Builder
	for _, m := range motifs {
		fmt.Fprintf(&defs, `<g id="m-%s">%s</g>`, m.key, m.d)
	}
	return fmt.Sprintf(`<defs>%s</defs><rect width="%d" height="%d" fill="%s"/><g opacity="%s">%s</g>`, defs.String(), T, T, bg, op, uses.String()), T
}

func patternSVG(dark bool) string {
	inner, T := pattern(dark)
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d">%s</svg>`+"\n", T, T, T, T, inner)
}

// ---------- stickers ----------

const border = 7 // paper border

type sticker struct{ *scene }

var pathRe = regexp.MustCompile(`<path d="([^"]+)" fill="[^"]*"(?: stroke="[^"]*" stroke-width="([\d.]+)")?[^>]*/>`)

func (k sticker) svg(tf string) string {
	art := strings.Join(k.out, "")
	fat := func(extra float64, col, op string) string {
		return pathRe.ReplaceAllStringFunc(art, func(m string) string {
			g := pathRe.FindStringSubmatch(m)
			// Python: float(group) + extra is a float (25.0); a path without stroke adds to int 0 (19).
			w := fl(extra)
			if g[2] != "" {
				sw, _ := strconv.ParseFloat(g[2], 64)
				w = hand.Repr(sw + extra)
			}
			r := fmt.Sprintf(`<path d="%s" fill="%s" stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"`, g[1], col, col, w)
			if op != "" {
				r += fmt.Sprintf(` opacity="%s"`, op)
			}
			return r + "/>"
		})
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 160" width="160" height="160"><g transform="%s">%s%s%s</g></svg>`+"\n",
		tf, fat(2*border+5, hand.Ink, "0.22"), fat(2*border, hand.Paper, ""), art)
}

func stCorona(k sticker) {
	k.poly(pl(30, 116, 34, 62, 60, 90, 80, 46, 100, 90, 126, 62, 130, 116), o{Fill: hand.Crown, Amp: .5, Step: 10, Stroke: hand.Ink})
	k.poly(pl(30, 112, 130, 112, 128, 130, 32, 130), o{Fill: hand.Crown, Amp: .5, Step: 12})
	for _, v := range [][2]float64{{34, 56}, {80, 40}, {126, 56}} {
		k.circ(v[0], v[1], 7.5, o{Fill: hand.Seal, SW: 3})
	}
	k.circ(80, 121, 4.5, o{Fill: hand.Seal, SW: 2.5})
}

func stCarta(k sticker) {
	k.g("rotate(-8 80 84)", func() {
		k.poly(pl(28, 52, 132, 52, 132, 118, 28, 118), o{Fill: hand.Paper, Amp: .6})
		k.ln(pl(32, 56, 80, 92, 128, 56), o{SW: 5})
		k.circ(80, 94, 11, o{Fill: hand.Seal, SW: 4})
		k.star(80, 94, 5, 2.4, o{Fill: hand.Crown, SW: 1.5})
	})
	k.poly(pl(120, 36, 140, 38, 138, 58, 118, 56), o{Fill: hand.Crown, Amp: .3, Step: 8, SW: 3.5})
}

func stRegalo(k sticker) {
	k.poly(pl(40, 78, 120, 78, 120, 134, 40, 134), o{Fill: hand.Seal, Amp: .6})
	k.poly(pl(32, 62, 128, 62, 128, 80, 32, 80), o{Fill: hand.Seal, Amp: .6})
	k.poly(pl(72, 62, 88, 62, 88, 134, 72, 134), o{Fill: hand.Crown, Amp: .4, SW: 4})
	k.poly(pl(80, 62, 60, 38, 46, 48, 80, 62), o{Fill: hand.Crown, Amp: .4, Step: 8, SW: 4.5})
	k.poly(pl(80, 62, 100, 38, 114, 48, 80, 62), o{Fill: hand.Crown, Amp: .4, Step: 8, SW: 4.5})
}

func stEstrella(k sticker) {
	k.poly(hand.StarPts(80, 86, 56, 25, 5, -90), o{Fill: hand.Crown, Amp: .8, Step: 12, SW: 6})
	k.ln0(pl(66, 78, 72, 66), o{SW: 3.5, Amp: .2, Stroke: hand.Paper})
	k.circ(70, 92, 3, o{Fill: hand.Ink, Stroke: "none"})
	k.circ(90, 92, 3, o{Fill: hand.Ink, Stroke: "none"})
	k.ln0(pl(73, 102, 80, 107, 87, 102), o{SW: 3, Amp: .2})
}

func stCamello(k sticker) {
	k.ln(pl(44, 98, 30, 100, 26, 114), o{SW: 5}) // tail
	for _, v := range [][2]float64{{50, 142}, {68, 144}, {96, 144}, {112, 140}} {
		k.ln(pl(v[0], 106, v[0]-2, v[1]), o{SW: 7})
	}
	k.poly(pl(36, 92, 46, 76, 58, 56, 66, 68, 78, 74, 88, 52, 98, 72, 112, 82, 118, 96, 110, 110, 80, 112, 46, 108), o{Fill: hand.Crown, Amp: .6, Step: 9})
	k.ln0(pl(114, 84, 122, 64, 126, 44), o{SW: 11, Stroke: hand.Ink})
	k.ln0(pl(114, 84, 122, 64, 126, 44), o{SW: 2, Stroke: hand.Crown})
	k.poly(pl(116, 34, 134, 30, 150, 40, 146, 50, 126, 52), o{Fill: hand.Crown, Amp: .5, Step: 8, SW: 4.5})
	k.circ(135, 38, 2.2, o{Fill: hand.Ink, Stroke: "none"})
	k.ln(pl(122, 32, 120, 22), o{SW: 4})
	k.poly(pl(62, 86, 96, 84, 98, 112, 62, 114), o{Fill: hand.Seal, Amp: .4, Step: 8, SW: 4})
	k.ln0(pl(64, 94, 96, 92), o{SW: 3, Stroke: hand.Crown, Amp: .2})
	k.star(80, 103, 5, 2.4, o{Fill: hand.Crown, SW: 1.5})
}

func stRoscon(k sticker) {
	d := hand.Ellipse(80, 84, 58, 46, k.nx(), 0, 1.8, 12, 2)
	d += " " + hand.Ellipse(80, 86, 24, 17, k.nx(), 0, 1, 9, 2)
	k.add(d, o{Fill: hand.Crown, Extra: `fill-rule="evenodd"`})
	for _, v := range []struct {
		a int
		c string
	}{{200, hand.Seal}, {250, hand.Paper}, {300, hand.Seal}, {350, hand.Paper}, {40, hand.Seal}, {90, hand.Paper}, {140, hand.Seal}} {
		x, y := 80+41*math.Cos(rad(float64(v.a))), 85+31*math.Sin(rad(float64(v.a)))
		k.circ(x, y, 7, o{RY: 5, Rot: float64(v.a + 90), Fill: v.c, SW: 3})
	}
	for a := 0; a < 360; a += 36 {
		x, y := 80+41*math.Cos(rad(float64(a+18))), 85+31*math.Sin(rad(float64(a+18)))
		k.circ(x, y, 1.6, o{Fill: hand.Ink, Stroke: "none"})
	}
}

var stick = []struct {
	name string
	fn   func(sticker)
	rot  int
}{
	{"corona", stCorona, -4}, {"carta", stCarta, 0}, {"regalo", stRegalo, 4},
	{"estrella", stEstrella, -6}, {"camello", stCamello, 0}, {"roscon", stRoscon, 5},
}

func stickerSVG(i int) string {
	k := sticker{newScene("sticker-"+stick[i].name, themes[0].t, 6)}
	stick[i].fn(k)
	return k.svg(fmt.Sprintf("rotate(%d 80 80)", stick[i].rot))
}

// ---------- sheet ----------

func inside(svg string) string {
	_, rest, _ := strings.Cut(svg, ">")
	return rest[:strings.LastIndex(rest, "</svg>")]
}

func sheet(root string) {
	const W, pw = 2060, 1030
	var parts []string
	add := func(f string, a ...any) { parts = append(parts, fmt.Sprintf(f, a...)) }
	for half, c := range []struct{ suf, bg, fg, title string }{{"", hand.Paper, hand.Ink, "Luz"}, {"-dark", hand.Night, hand.Paper, "Oscuro"}} {
		x0 := half * pw
		add(`<rect x="%d" y="0" width="%d" height="1180" fill="%s"/>`, x0, pw, c.bg)
		add(`<text x="%d" y="34" font-family="Helvetica" font-size="16" font-weight="bold" fill="%s">%s · estados vacíos 320 × 240</text>`, x0+24, c.fg, c.title)
		for i := range illu {
			x, y := x0+24+(i%3)*330, 50+(i/3)*262
			add(`<svg x="%d" y="%d" width="320" height="240" viewBox="0 0 320 240">%s</svg>`, x, y, inside(illustration(i, themes[half].t)))
			add(`<text x="%d" y="%d" font-family="Helvetica" font-size="12" fill="%s" opacity=".6">%s%s</text>`, x+4, y+250, c.fg, illu[i].name, c.suf)
		}
		inner, T := pattern(half == 1)
		pid := fmt.Sprintf("p%d", half)
		inner = strings.ReplaceAll(strings.ReplaceAll(inner, `id="m-`, `id="`+pid+`m-`), "#m-", "#"+pid+"m-")
		add(`<defs><pattern id="%s" width="%d" height="%d" patternUnits="userSpaceOnUse" x="%d" y="590">%s</pattern></defs>`, pid, T, T, x0+24, inner)
		add(`<text x="%d" y="582" font-family="Helvetica" font-size="12" fill="%s" opacity=".6">estrellas%s</text>`, x0+24, c.fg, c.suf)
		add(`<rect x="%d" y="590" width="%d" height="240" fill="url(#%s)"/>`, x0+24, pw-48, pid)
		add(`<text x="%d" y="866" font-family="Helvetica" font-size="12" fill="%s" opacity=".6">pegatinas 160 × 160</text>`, x0+24, c.fg)
		for i := range stick {
			add(`<svg x="%d" y="876" width="160" height="160" viewBox="0 0 160 160">%s</svg>`, x0+24+i*166, inside(stickerSVG(i)))
		}
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="1060" viewBox="0 0 %d 1060">%s</svg>`, W, W, strings.Join(parts, ""))
	tmp := filepath.Join(root, "illustrations", ".sheet.svg")
	write(tmp, svg)
	must(hand.Rsvg(tmp, filepath.Join(root, "illustrations", "illustrations-sheet.png")))
	must(os.Remove(tmp))
}

func main() {
	root := flag.String("out", "brand", "brand folder")
	flag.Parse()
	for _, d := range []string{"illustrations", "patterns", "stickers"} {
		must(os.MkdirAll(filepath.Join(*root, d), 0o755))
	}
	for i, ic := range illu {
		for _, th := range themes {
			write(filepath.Join(*root, "illustrations", ic.name+th.suf+".svg"), illustration(i, th.t))
		}
	}
	write(filepath.Join(*root, "patterns", "estrellas.svg"), patternSVG(false))
	write(filepath.Join(*root, "patterns", "estrellas-dark.svg"), patternSVG(true))
	for i, st := range stick {
		write(filepath.Join(*root, "stickers", st.name+".svg"), stickerSVG(i))
	}
	sheet(*root)
}

func write(path, s string) { must(os.WriteFile(path, []byte(s), 0o644)) }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
