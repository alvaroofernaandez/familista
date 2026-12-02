// Package hand holds the seeded hand-drawn stroke helpers shared by every brand
// generator (logo, icons, illustrations, patterns, stickers, wallpapers).
// Same input, same bytes: there is no runtime randomness.
package hand

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	Ink   = "#2D4E9C"
	Crown = "#F7C843"
	Seal  = "#E94B3C"
	Paper = "#FFFDF6"
	Night = "#1B2540"
)

type Pt struct{ X, Y float64 }

// SeedOf is a stable integer seed from a name.
func SeedOf(name string) int {
	s := 0
	for i, c := range []rune(name) {
		s += (i + 1) * int(c)
	}
	return s * 7919 % 100003
}

// Num formats like Python's f"{v:.{nd}f}".rstrip("0").rstrip(".").
func Num(v float64, nd int) string {
	s := strconv.FormatFloat(v, 'f', nd, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

// Catmull turns points into a Catmull-Rom spline as an SVG path.
func Catmull(pts []Pt, closed bool, nd int) string {
	n := len(pts)
	var b strings.Builder
	fmt.Fprintf(&b, "M%s %s", Num(pts[0].X, nd), Num(pts[0].Y, nd))
	segs := n - 1
	if closed {
		segs = n
	}
	for i := range segs {
		p0 := pts[i]
		if closed || i > 0 {
			p0 = pts[(i-1+n)%n]
		}
		p1, p2 := pts[i], pts[(i+1)%n]
		p3 := p2
		if closed || i+2 < n {
			p3 = pts[(i+2)%n]
		}
		c1 := Pt{p1.X + (p2.X-p0.X)/6, p1.Y + (p2.Y-p0.Y)/6}
		c2 := Pt{p2.X - (p3.X-p1.X)/6, p2.Y - (p3.Y-p1.Y)/6}
		fmt.Fprintf(&b, " C%s %s %s %s %s %s", Num(c1.X, nd), Num(c1.Y, nd), Num(c2.X, nd), Num(c2.Y, nd), Num(p2.X, nd), Num(p2.Y, nd))
	}
	if closed {
		b.WriteString(" Z")
	}
	return b.String()
}

func Blob(cx, cy, r float64, n int, v float64, seed int, nd int) string {
	R := NewRand(seed)
	pts := make([]Pt, n)
	for i := range pts {
		// Same draw order as the Python tuple: radius, angle for x, then for y.
		rx := r + R.Uniform(-v, v)
		ax := 2 * math.Pi * (float64(i) + R.Uniform(-.15, .15)) / float64(n)
		ry := r + R.Uniform(-v, v)
		ay := 2 * math.Pi * (float64(i) + R.Uniform(-.15, .15)) / float64(n)
		pts[i] = Pt{cx + rx*math.Cos(ax), cy + ry*math.Sin(ay)}
	}
	return Catmull(pts, true, nd)
}

func Wobbly(pts []Pt, seed int, amp float64, sub int, nd int) string {
	R := NewRand(seed)
	var out []Pt
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		for k := range sub {
			t := float64(k) / float64(sub)
			x := a.X + (b.X-a.X)*t + R.Uniform(-amp, amp)
			y := a.Y + (b.Y-a.Y)*t + R.Uniform(-amp, amp)
			out = append(out, Pt{x, y})
		}
	}
	out = append(out, pts[len(pts)-1])
	return Catmull(out, false, nd)
}

func subdivide(pts []Pt, closed bool, step float64) []Pt {
	seq := pts
	if closed {
		seq = append(append([]Pt{}, pts...), pts[0])
	}
	var out []Pt
	for i := 0; i+1 < len(seq); i++ {
		a, b := seq[i], seq[i+1]
		n := max(1, int(math.RoundToEven(math.Hypot(b.X-a.X, b.Y-a.Y)/step)))
		for k := range n {
			out = append(out, Pt{a.X + (b.X-a.X)*float64(k)/float64(n), a.Y + (b.Y-a.Y)*float64(k)/float64(n)})
		}
	}
	if !closed {
		out = append(out, pts[len(pts)-1])
	}
	return out
}

// Line is an open hand stroke through pts; the ends overshoot by over along the stroke.
// Python defaults: amp .2, step 3.5, over .35, nd 2.
func Line(pts []Pt, seed int, amp, step, over float64, nd int) string {
	pts = append([]Pt{}, pts...)
	if over != 0 {
		n := len(pts)
		for _, ij := range [][2]int{{0, 1}, {n - 1, n - 2}} {
			i, j := ij[0], ij[1]
			dx, dy := pts[i].X-pts[j].X, pts[i].Y-pts[j].Y
			L := math.Hypot(dx, dy)
			if L == 0 {
				L = 1
			}
			pts[i] = Pt{pts[i].X + dx/L*over, pts[i].Y + dy/L*over}
		}
	}
	sp := subdivide(pts, false, step)
	R := NewRand(seed)
	for k := 1; k < len(sp)-1; k++ {
		x := sp[k].X + R.Uniform(-amp, amp)
		y := sp[k].Y + R.Uniform(-amp, amp)
		sp[k] = Pt{x, y}
	}
	return Catmull(sp, false, nd)
}

// Shape is a closed hand-drawn outline through the corner points.
// Python defaults: amp .2, step 3.5, nd 2.
func Shape(pts []Pt, seed int, amp, step float64, nd int) string {
	R := NewRand(seed)
	sp := subdivide(pts, true, step)
	for k := range sp {
		x := sp[k].X + R.Uniform(-amp, amp)
		y := sp[k].Y + R.Uniform(-amp, amp)
		sp[k] = Pt{x, y}
	}
	return Catmull(sp, true, nd)
}

// Ellipse: Python defaults rot 0, var .15, n 10, nd 2.
func Ellipse(cx, cy, rx, ry float64, seed int, rot, v float64, n, nd int) string {
	R := NewRand(seed)
	c, s := math.Cos(rot*(math.Pi/180)), math.Sin(rot*(math.Pi/180))
	pts := make([]Pt, n)
	for i := range pts {
		a := 2 * math.Pi * (float64(i) + R.Uniform(-.1, .1)) / float64(n)
		k := 1 + R.Uniform(-v, v)/math.Max(rx, ry)
		x, y := rx*k*math.Cos(a), ry*k*math.Sin(a)
		pts[i] = Pt{cx + x*c - y*s, cy + x*s + y*c}
	}
	return Catmull(pts, true, nd)
}

// StarPts: Python defaults n 5, rot -90.
func StarPts(cx, cy, R, r float64, n int, rot float64) []Pt {
	pts := make([]Pt, 2*n)
	for i := range pts {
		rad := r
		if i%2 == 0 {
			rad = R
		}
		a := (rot + float64(i)*180/float64(n)) * (math.Pi / 180) // math.radians multiplies by pi/180
		pts[i] = Pt{cx + rad*math.Cos(a), cy + rad*math.Sin(a)}
	}
	return pts
}
