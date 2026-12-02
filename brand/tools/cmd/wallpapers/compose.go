package main

import (
	"fmt"
	"math"

	h "github.com/alvaroofernaandez/familista/brand/tools/hand"
)

// Composition helpers (F7): every wallpaper is a scene with one hero, a few
// supporting motifs, small accents and a line of movement that frames the content.

func init() {
	for id, m := range map[string]motif{
		// Sprig with three outline leaves (no green in the palette).
		"lf": {20, func(t theme) string {
			return path(line(pts(0, 14, 1, -14), "lfs", .4, 5), "") +
				path(h.Ellipse(-7, -2, 7, 3.4, h.SeedOf("wp/lf1"), -40, .3, 9, 1), fill(t.body)) +
				path(h.Ellipse(7, -8, 7, 3.4, h.SeedOf("wp/lf2"), 40, .3, 9, 1), fill(t.body)) +
				path(h.Ellipse(-5, -15, 6, 3, h.SeedOf("wp/lf3"), -50, .3, 9, 1), fill(t.body))
		}},
	} {
		motifs[id] = m
	}
}

// spline samples the Catmull-Rom curve through p (the same curve h.Catmull draws).
func spline(p []h.Pt, per int) []h.Pt {
	out := []h.Pt{p[0]}
	n := len(p)
	for i := 0; i+1 < n; i++ {
		p0, p1, p2, p3 := p[max(i-1, 0)], p[i], p[i+1], p[min(i+2, n-1)]
		c1 := P(p1.X+(p2.X-p0.X)/6, p1.Y+(p2.Y-p0.Y)/6)
		c2 := P(p2.X-(p3.X-p1.X)/6, p2.Y-(p3.Y-p1.Y)/6)
		for k := 1; k <= per; k++ {
			t := float64(k) / float64(per)
			u := 1 - t
			out = append(out, P(u*u*u*p1.X+3*u*u*t*c1.X+3*u*t*t*c2.X+t*t*t*p2.X,
				u*u*u*p1.Y+3*u*u*t*c1.Y+3*u*t*t*c2.Y+t*t*t*p2.Y))
		}
	}
	return out
}

// along is the point at arc-length fraction t of the curve through p and the
// direction of travel there, in degrees.
func along(p []h.Pt, t float64) (h.Pt, float64) {
	s := spline(p, 16)
	var total float64
	for i := 1; i < len(s); i++ {
		total += math.Hypot(s[i].X-s[i-1].X, s[i].Y-s[i-1].Y)
	}
	goal := total * math.Max(0, math.Min(1, t))
	for i := 1; i < len(s); i++ {
		l := math.Hypot(s[i].X-s[i-1].X, s[i].Y-s[i-1].Y)
		if goal <= l || i == len(s)-1 {
			f := 0.0
			if l > 0 {
				f = math.Min(1, goal/l)
			}
			a := math.Atan2(s[i].Y-s[i-1].Y, s[i].X-s[i-1].X) * 180 / math.Pi
			return P(s[i-1].X+(s[i].X-s[i-1].X)*f, s[i-1].Y+(s[i].Y-s[i-1].Y)*f), a
		}
		goal -= l
	}
	return s[len(s)-1], 0
}

// px puts motif id so that it spans a radius of r canvas px (r is given at
// desktop scale and multiplied by the format scale k).
func (d *doc) px(id string, x, y, r, rot float64) {
	d.put(true, id, x, y, r/motifs[id].r, rot)
}

// on puts motif id at fraction t of the curve p. With follow it leans a little
// with the curve (a third of its slope, as if carried by it) plus rot.
func (d *doc) on(p []h.Pt, t float64, id string, r, rot float64, follow bool) {
	q, a := along(p, t)
	for a > 90 {
		a -= 180
	}
	for a < -90 {
		a += 180
	}
	if !follow {
		a = 0
	}
	d.px(id, q.X, q.Y, r, a/3+rot)
}

// accents sprinkles a small cluster of tiny motifs around (x, y) within radius rad
// (canvas px), never on the safe zone. Clusters, not an even spread.
func (d *doc) accents(x, y, rad float64, count int, ids []string, seed string) {
	R := h.NewRand(h.SeedOf("wp/ac/" + d.s.name + d.f.name + seed))
	safe := d.s.safe(d.f).grow(10 * d.f.k)
	var here []h.Pt
	for try := 0; try < 400 && len(here) < count; try++ {
		a, rr := R.Uniform(0, 2*math.Pi), rad*math.Sqrt(R.Uniform(.05, 1))
		px, py := x+rr*math.Cos(a), y+rr*math.Sin(a)
		id := ids[len(here)%len(ids)]
		s := R.Uniform(.55, 1)
		r := motifs[id].r * s * d.f.k
		if px < r || py < r || px > d.f.W-r || py > d.f.H-r || safe.hitsCircle(px, py, r) {
			continue
		}
		ok := true
		for _, p := range d.placed {
			if math.Hypot(p.x-px, p.y-py) < p.r+r+14*d.f.k {
				ok = false
				break
			}
		}
		if ok {
			d.put(true, id, px, py, s, math.Round(R.Uniform(-20, 20)))
			here = append(here, P(px, py))
		}
	}
}

// lights is a string of fairy lights along p: a sagging cord and count bulbs
// alternating gold and red, hanging below the cord.
func (d *doc) lights(p []h.Pt, count int, seed string) {
	k := d.f.k
	d.strokeW(line(spline(p, 3), "lc/"+seed+d.f.name, .6*k, 26*k), 2.6*k, "")
	for i := 0; i < count; i++ {
		t := (float64(i) + .5) / float64(count)
		q, a := along(p, t)
		c := d.t.gold
		if i%3 == 1 {
			c = d.t.red
		}
		rot := a*.15 + float64(i%3-1)*10
		tr := fmt.Sprintf(` transform="translate(%s %s) rotate(%s) scale(%s)"`, n(q.X), n(q.Y), n(rot), h.Num(k, 2))
		bulb := path(shape(pts(-4, 0, 4, 0, 4, 7, -4, 7), "lk", .2, 3), fill(d.t.body)+` stroke-width="2"`) +
			path(h.Ellipse(0, 18, 7.5, 11, h.SeedOf(fmt.Sprintf("wp/lb%d", i%4)), 0, .3, 9, 1), fill(c)+` stroke-width="2.6"`)
		d.near.WriteString(`<g` + tr + `>` + bulb + `</g>`)
	}
}

// ribbonAlong is a loose ribbon in the accent colour following p with a gentle wave.
func (d *doc) ribbonAlong(p []h.Pt, amp float64, waves float64, seed string) {
	s := spline(p, 10)
	k := d.f.k
	out := make([]h.Pt, len(s))
	for i := range s {
		j := min(i+1, len(s)-1)
		jm := max(i-1, 0)
		dx, dy := s[j].X-s[jm].X, s[j].Y-s[jm].Y
		l := math.Max(1e-6, math.Hypot(dx, dy))
		t := float64(i) / float64(len(s)-1)
		w := amp * k * math.Sin(t*waves*2*math.Pi)
		out[i] = P(s[i].X-dy/l*w, s[i].Y+dx/l*w)
	}
	d.strokeW(h.Catmull(out, false, 1), 3.4*k, ` stroke="`+accent(d.t)+`"`)
}

// hill is a gentle mound from x0 to x1 resting on the bottom edge, peaking at
// height top (canvas y) over px, with a faint tint below it.
func (d *doc) hill(x0, x1, px, top float64, seed string) {
	W, H := d.f.W, d.f.H
	_ = W
	base := H + 10
	p := pts(x0, base, x0+(px-x0)*.35, top+(base-top)*.45, px, top, px+(x1-px)*.6, top+(base-top)*.4, x1, base)
	c := h.Catmull(p, false, 1)
	if !d.t.hc {
		soft := h.Ink
		if d.t.name == "dark" {
			soft = h.Paper
		}
		d.base.WriteString(path(c+" Z", fill(soft)+` stroke="none" opacity=".045"`))
	}
	d.stroke(line(spline(p, 4), "hill/"+seed+d.f.name, 1.2*d.f.k, 40*d.f.k), "")
}

// pennants hangs count little flags along p, alternating red and gold, from a cord.
func (d *doc) pennants(p []h.Pt, count int, seed string) {
	k := d.f.k
	d.strokeW(line(spline(p, 3), "pc/"+seed+d.f.name, .6*k, 26*k), 2.6*k, "")
	for i := 0; i < count; i++ {
		q, a := along(p, (float64(i)+.5)/float64(count))
		c := d.t.gold
		if i%2 == 0 {
			c = d.t.red
		}
		tr := fmt.Sprintf(` transform="translate(%s %s) rotate(%s) scale(%s)"`, n(q.X), n(q.Y), n(a*.8), h.Num(k, 2))
		d.near.WriteString(`<g` + tr + `>` + path(shape(pts(-13, 0, 13, 0, 0, 30), fmt.Sprintf("pf%d", i%5), .4, 5), fill(c)+` stroke-width="2.6"`) + `</g>`)
	}
}

// hangers draws thin strings from (x, top) down to each motif placed at the ends.
func (d *doc) hang(x, top, y float64) {
	d.strokeW(line(pts(x, top, x, y), fmt.Sprintf("hg%.0f", x)+d.f.name, .4*d.f.k, 20*d.f.k), 2*d.f.k, "")
}
