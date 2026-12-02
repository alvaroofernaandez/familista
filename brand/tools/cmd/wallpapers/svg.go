package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"

	h "github.com/alvaroofernaandez/familista/brand/tools/hand"
	"github.com/alvaroofernaandez/familista/brand/tools/tokens"
)

// theme is one colour variant. body fills paper objects (envelopes, house walls);
// far and near are the opacities of the background scatter and the focal motifs.
type theme struct {
	name                          string
	ground, line, gold, red, body string
	far, near, paper              float64
	hc                            bool
}

var themes = buildThemes()

// grounds reads the light and dark backgrounds from brand/tokens, the single source of truth.
func grounds() (light, dark string) {
	tk, _, err := tokens.Load()
	if err == nil {
		var l, d string
		if l, err = tk.Hex("theme", "light", "bg"); err == nil {
			if d, err = tk.Hex("theme", "dark", "bg"); err == nil {
				return l, d
			}
		}
	}
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
	return
}

func buildThemes() []theme {
	light, dark := grounds()
	return []theme{
		{"light", light, h.Ink, h.Crown, h.Seal, h.Paper, .34, .8, .07, false},
		{"dark", dark, h.Paper, h.Crown, h.Seal, h.Ink, .42, .74, .06, false},
		// High contrast: outlines only, edges only, almost off.
		{"hc", light, h.Ink, "none", "none", "none", 0, .16, 0, true},
	}
}

// format: k scales every motif so that a phone canvas (1080 device px wide, about
// 400 CSS px) shows strokes of the same CSS weight as the desktop one.
type format struct {
	name    string
	W, H, k float64
}

var formats = []format{{"desktop", 1920, 1080, 1}, {"mobile", 1080, 2340, 2.4}}

type rect struct{ X, Y, W, H float64 }

func (r rect) hitsCircle(x, y, rad float64) bool {
	cx := math.Max(r.X, math.Min(x, r.X+r.W))
	cy := math.Max(r.Y, math.Min(y, r.Y+r.H))
	return math.Hypot(x-cx, y-cy) < rad
}

func (r rect) grow(m float64) rect { return rect{r.X - m, r.Y - m, r.W + 2*m, r.H + 2*m} }

type placement struct {
	id      string
	x, y, r float64
	near    bool
}

const sw = 3.5 // base stroke width at desktop scale

func n(v float64) string { return h.Num(v, 1) }

func P(x, y float64) h.Pt { return h.Pt{X: x, Y: y} }

func pts(xy ...float64) []h.Pt {
	out := make([]h.Pt, 0, len(xy)/2)
	for i := 0; i+1 < len(xy); i += 2 {
		out = append(out, P(xy[i], xy[i+1]))
	}
	return out
}

func line(p []h.Pt, seed string, amp, step float64) string {
	return h.Line(p, h.SeedOf("wp/"+seed), amp, step, .35, 1)
}

func shape(p []h.Pt, seed string, amp, step float64) string {
	return h.Shape(p, h.SeedOf("wp/"+seed), amp, step, 1)
}

func path(d, attrs string) string { return `<path d="` + d + `"` + attrs + `/>` }

func fill(c string) string { return ` fill="` + c + `"` }

// accent is the red of a stroke-only accent, or the line colour in high contrast.
func accent(t theme) string {
	if t.hc {
		return t.line
	}
	return t.red
}

type motif struct {
	r    float64 // bounding radius at scale 1
	draw func(t theme) string
}

var motifs = map[string]motif{
	// Filled five-point star.
	"st": {16, func(t theme) string {
		return path(shape(h.StarPts(0, 0, 15, 6.6, 5, -90), "st", .6, 4), fill(t.gold))
	}},
	// Small outline star.
	"so": {11, func(t theme) string {
		return path(shape(h.StarPts(0, 0, 10, 4.4, 5, -90), "so", .4, 3.5), "")
	}},
	// Sparkle cross.
	"sp": {9, func(t theme) string {
		return path(line(pts(-8, 0, 8, 0), "sp1", .4, 4)+line(pts(0, -8, 0, 8), "sp2", .4, 4), "")
	}},
	// Seal-red dot.
	"dt": {5, func(t theme) string {
		return path(h.Blob(0, 0, 3.6, 6, .8, h.SeedOf("wp/dt"), 1), fill(t.red)+` stroke="none"`)
	}},
	// Crown with three red jewels.
	"cr": {22, func(t theme) string {
		s := path(shape(pts(-19, 11, -20, -7, -10, 2, 0, -13, 10, 2, 20, -7, 19, 11), "cr", .6, 4), fill(t.gold))
		for i, x := range []float64{-20, 0, 20} {
			y := -10.5
			if x == 0 {
				y = -16.5
			}
			s += path(h.Blob(x, y, 2.6, 6, .5, h.SeedOf(fmt.Sprintf("wp/crj%d", i)), 1), fill(t.red)+` stroke-width="2"`)
		}
		return s
	}},
	// Envelope with a wax seal.
	"en": {31, func(t theme) string {
		return path(shape(pts(-26, -17, 26, -17, 26, 17, -26, 17), "en", .6, 5), fill(t.body)) +
			path(line(pts(-24, -15, 0, 4, 24, -15), "enf", .5, 5), "") +
			path(h.Blob(0, 5, 5, 7, .8, h.SeedOf("wp/ens"), 1), fill(t.red)+` stroke-width="2.5"`)
	}},
	// Gift box with ribbon and bow.
	"gf": {28, func(t theme) string {
		return path(shape(pts(-19, -8, 19, -8, 19, 18, -19, 18), "gfb", .5, 5), fill(t.red)) +
			path(shape(pts(-22, -15, 22, -15, 22, -7, -22, -7), "gfl", .5, 5), fill(t.red)) +
			path(shape(pts(-3.5, -15, 3.5, -15, 3.5, 18, -3.5, 18), "gfr", .3, 5), fill(t.gold)) +
			path(h.Ellipse(-8, -20, 7.5, 4.5, h.SeedOf("wp/gfe1"), -25, .3, 10, 1), fill(t.gold)) +
			path(h.Ellipse(8, -20, 7.5, 4.5, h.SeedOf("wp/gfe2"), 25, .3, 10, 1), fill(t.gold))
	}},
	// Crescent moon.
	"mn": {32, func(t theme) string {
		var p []h.Pt
		for i := 0; i <= 8; i++ { // outer arc, left half
			a := math.Pi/2 + math.Pi*float64(i)/8
			p = append(p, P(30*math.Cos(a), 30*math.Sin(a)))
		}
		for i := 7; i >= 1; i-- { // inner arc back
			a := math.Pi/2 + math.Pi*float64(i)/8
			p = append(p, P(11*math.Cos(a), 27*math.Sin(a)))
		}
		return path(shape(p, "mn", .5, 6), fill(t.gold))
	}},
	// House with a lit window and a crown on the roof (as in sin-familia).
	"hs": {80, func(t theme) string {
		return path(shape(pts(26, -36, 26, -58, 40, -58, 40, -24), "hsc", .6, 5), fill(t.body)) +
			path(shape(pts(-52, -12, 52, -12, 52, 58, -52, 58), "hsb", .8, 6), fill(t.body)) +
			path(shape(pts(-66, -10, 0, -60, 66, -10), "hsr", .8, 6), fill(t.red)) +
			path(shape(pts(-36, 6, -8, 6, -8, 32, -36, 32), "hsw", .5, 5), fill(t.gold)) +
			path(line(pts(-22, 6, -22, 32), "hsw1", .3, 5)+line(pts(-36, 19, -8, 19), "hsw2", .3, 5), "") +
			path(line(pts(12, 58, 12, 30, 23, 20, 34, 30, 34, 58), "hsd", .4, 5), "") +
			path(shape(pts(-11, -58, -12, -70, -5, -64, 0, -74, 5, -64, 12, -70, 11, -58), "hsk", .3, 3), fill(t.gold)+` stroke-width="2.5"`)
	}},
	// Paper plane.
	"pl": {34, func(t theme) string {
		return path(shape(pts(-32, 4, 32, -10, -6, 16), "pl", .5, 6), fill(t.body)) +
			path(line(pts(32, -10, -4, 7, -6, 16), "plf", .4, 5), "")
	}},
	// Pencil.
	"pn": {40, func(t theme) string {
		return path(shape(pts(-28, -6, 22, -6, 22, 6, -28, 6), "pnb", .4, 5), fill(t.red)) +
			path(shape(pts(22, -6, 36, 0, 22, 6), "pnt", .3, 4), fill(t.body)) +
			path(shape(pts(-28, -6, -36, -6, -36, 6, -28, 6), "pne", .3, 4), fill(t.gold))
	}},
	// Ribbon curl.
	"cu": {30, func(t theme) string {
		var p []h.Pt
		for i := 0; i <= 44; i++ {
			t := float64(i) / 44
			a := t * 5 * math.Pi
			p = append(p, P(-30+60*t-12*math.Sin(a), 11*math.Cos(a)*(1-t*.3)))
		}
		return path(h.Catmull(p, false, 1), ` stroke="`+accent(t)+`" stroke-width="3"`)
	}},
	// Wax seal stamp with a crown imprint.
	"sl": {26, func(t theme) string {
		imprint := t.ground
		if t.hc {
			imprint = t.line
		}
		return path(h.Blob(0, 0, 21, 11, 1.6, h.SeedOf("wp/sl"), 1), fill(t.red)) +
			path(line(pts(-9, 6, -10, -4, -4, 1, 0, -7, 4, 1, 10, -4, 9, 6, -9, 6), "slc", .3, 4), ` stroke="`+imprint+`" stroke-width="2.5"`)
	}},
	// Grass tuft.
	"tf": {14, func(t theme) string {
		return path(line(pts(-8, 0, -11, -10), "tf1", .3, 4)+line(pts(0, 0, 0, -14), "tf2", .3, 4)+line(pts(8, 0, 11, -10), "tf3", .3, 4), "")
	}},
	// Ribbon bow with tails.
	"bw": {40, func(t theme) string {
		return path(line(pts(-2, 2, -10, 20, -20, 34), "bwt1", .6, 5)+line(pts(2, 2, 12, 22, 18, 36), "bwt2", .6, 5), "") +
			path(h.Ellipse(-16, -6, 16, 9, h.SeedOf("wp/bwl"), 20, .5, 12, 1), fill(t.red)) +
			path(h.Ellipse(16, -6, 16, 9, h.SeedOf("wp/bwr"), -20, .5, 12, 1), fill(t.red)) +
			path(h.Blob(0, -2, 6, 7, 1, h.SeedOf("wp/bwk"), 1), fill(t.gold))
	}},
	// Potted plant (outline leaves, no green in the palette).
	"pt": {44, func(t theme) string {
		return path(line(pts(0, 0, 0, -44), "ptst", .5, 5), "") +
			path(h.Ellipse(-13, -30, 13, 6, h.SeedOf("wp/pt1"), -35, .4, 10, 1), fill(t.body)) +
			path(h.Ellipse(13, -40, 13, 6, h.SeedOf("wp/pt2"), 35, .4, 10, 1), fill(t.body)) +
			path(h.Ellipse(-10, -52, 10, 5, h.SeedOf("wp/pt3"), -50, .4, 10, 1), fill(t.body)) +
			path(shape(pts(-20, 0, 20, 0, 15, 30, -15, 30), "ptp", .5, 5), fill(t.red))
	}},
}

type doc struct {
	t               theme
	f               format
	s               screen
	defs            map[string]bool
	raw             map[string]string // ad-hoc defs (id -> content)
	base, far, near strings.Builder
	paper           strings.Builder
	placed          []placement
}

// put places motif id centred at (x, y); s is relative to the format scale k.
func (d *doc) put(near bool, id string, x, y, s, rot float64) {
	m, ok := motifs[id]
	if !ok {
		panic("unknown motif " + id)
	}
	sc := s * d.f.k
	d.placed = append(d.placed, placement{id, x, y, m.r * sc, near})
	if d.t.hc && (!near || id == "dt") {
		return
	}
	d.defs[id] = true
	b := &d.far
	if near {
		b = &d.near
	}
	tr := "translate(" + n(x) + " " + n(y) + ")"
	if rot != 0 {
		tr += "rotate(" + n(rot) + ")"
	}
	if sc != 1 {
		tr += "scale(" + h.Num(sc, 2) + ")"
	}
	fmt.Fprintf(b, `<use href="#%s" transform="%s"/>`, id, tr)
}

// stroke draws a free path in the near layer with the format stroke weight.
func (d *doc) stroke(dd string, extra string) { d.strokeW(dd, sw*d.f.k, extra) }

func (d *doc) strokeW(dd string, w float64, extra string) {
	d.near.WriteString(path(dd, ` stroke-width="`+n(w)+`"`+extra))
}

// trail is a dotted flight path through the given points.
func (d *doc) trail(p []h.Pt) {
	k := d.f.k
	d.near.WriteString(path(h.Catmull(p, false, 1), fmt.Sprintf(` stroke-width="%s" stroke-dasharray="0 %s" opacity=".72"`, n(3.8*k), n(15*k))))
}

// ground draws a gentle horizon at y with a faint tint below it.
func (d *doc) horizon(y, amp float64, seed string) {
	W, H := d.f.W, d.f.H
	R := h.NewRand(h.SeedOf("wp/hz/" + seed))
	var p []h.Pt
	steps := 7
	for i := 0; i <= steps; i++ {
		x := -20 + (W+40)*float64(i)/float64(steps)
		p = append(p, P(x, y+amp*math.Sin(float64(i)*1.3+R.Uniform(0, 1))))
	}
	c := h.Catmull(p, false, 1)
	soft := h.Ink
	if d.t.name == "dark" {
		soft = h.Paper
	}
	if !d.t.hc {
		d.base.WriteString(path(c+" L"+n(W+20)+" "+n(H+20)+" L-20 "+n(H+20)+" Z", fill(soft)+` stroke="none" opacity=".035"`))
	}
	d.stroke(line(p, "hzl/"+seed, 1.5*d.f.k, 40*d.f.k), "")
}

// scatter sprinkles small motifs over the canvas, keeping out of avoid.
func (d *doc) scatter(ids []string, count int, minD float64, avoid []rect, seed string, smin, smax float64) {
	R := h.NewRand(h.SeedOf("wp/sc/" + seed))
	minD *= d.f.k
	placed := 0
	for try := 0; try < 6000 && placed < count; try++ {
		x := R.Uniform(10, d.f.W-10)
		y := R.Uniform(10, d.f.H-10)
		id := ids[int(R.Uniform(0, float64(len(ids))))%len(ids)]
		s := R.Uniform(smin, smax)
		rot := math.Round(R.Uniform(-25, 25))
		r := motifs[id].r * s * d.f.k
		// Thin out towards the content: full density only 260 px (CSS) away.
		safe := d.s.safe(d.f)
		dist := math.Hypot(math.Max(0, math.Max(safe.X-x, x-safe.X-safe.W)), math.Max(0, math.Max(safe.Y-y, y-safe.Y-safe.H)))
		keep := R.Float() < math.Max(.12, math.Min(1, dist/(260*d.f.k)))
		ok := keep
		for _, a := range avoid {
			if a.hitsCircle(x, y, r) {
				ok = false
				break
			}
		}
		for _, p := range d.placed {
			if ok && math.Hypot(p.x-x, p.y-y) < minD+p.r {
				ok = false
			}
		}
		if ok {
			d.put(false, id, x, y, s, rot)
			placed++
		}
	}
}

func (d *doc) svg() string {
	t, f := d.t, d.f
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" width="%s" height="%s" preserveAspectRatio="xMidYMid slice">`, n(f.W), n(f.H), n(f.W), n(f.H))
	ids := make([]string, 0, len(d.defs))
	for id := range d.defs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if len(ids) > 0 {
		b.WriteString("<defs>")
		for _, id := range ids {
			body, ok := d.raw[id]
			if !ok {
				body = motifs[id].draw(t)
			}
			fmt.Fprintf(&b, `<g id="%s">%s</g>`, id, body)
		}
		b.WriteString("</defs>")
	}
	fmt.Fprintf(&b, `<rect width="%s" height="%s" fill="%s"/>`, n(f.W), n(f.H), t.ground)
	b.WriteString(d.base.String())
	fmt.Fprintf(&b, `<g fill="none" stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round">`, t.line, n(sw))
	if d.paper.Len() > 0 {
		b.WriteString(d.paper.String())
	}
	if d.far.Len() > 0 && t.far > 0 {
		fmt.Fprintf(&b, `<g opacity="%s">%s</g>`, h.Num(t.far*d.s.calm, 2), d.far.String())
	}
	if d.near.Len() > 0 {
		fmt.Fprintf(&b, `<g opacity="%s">%s</g>`, h.Num(t.near*d.s.calm, 2), d.near.String())
	}
	b.WriteString("</g></svg>\n")
	return b.String()
}

func render(s screen, t theme, f format) (string, []placement) {
	d := &doc{t: t, f: f, s: s, defs: map[string]bool{}, raw: map[string]string{}}
	s.draw(d)
	if set, ok := frames[s.name]; ok {
		d.frame(set)
	}
	return d.svg(), d.placed
}
