// Package logo holds what the logo generators (build2 explorations and the kit) share:
// the eight symbol drawings, the outlined wordmark placement and the SVG framing helpers.
// Output is byte-for-byte what the original Python tools wrote.
package logo

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/alvaroofernaandez/familista/brand/tools/hand"
)

// Pal is a four-colour palette: Ink, Accent, Accent 2, Paper.
type Pal struct{ I, A, B, P string }

// Wordmark is one outlined wordmark as cached in wordmarks.json.
type Wordmark struct {
	Font string  `json:"font"`
	Text string  `json:"text"`
	D    string  `json:"d"`
	X0   float64 `json:"x0"`
	Y0   float64 `json:"y0"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
}

func LoadWordmarks(path string) (map[string]Wordmark, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := map[string]Wordmark{}
	return m, json.Unmarshal(b, &m)
}

const RJ = `stroke-linejoin="round" stroke-linecap="round"`

// fl is Python's str() of a number that is integral in the source (38 -> "38", 3.5 -> "3.5").
func fl(v float64) string { return hand.Num(v, 12) }

func f1(v float64) string { return hand.F(v, 1) }

func catmull(pts []hand.Pt, closed bool) string {
	n := len(pts)
	d := fmt.Sprintf("M%s %s", f1(pts[0].X), f1(pts[0].Y))
	segs := n - 1
	if closed {
		segs = n
	}
	for i := 0; i < segs; i++ {
		p0 := pts[i]
		if closed || i > 0 {
			p0 = pts[(i-1+n)%n]
		}
		p1, p2 := pts[i], pts[(i+1)%n]
		p3 := p2
		if closed || i+2 < n {
			p3 = pts[(i+2)%n]
		}
		c1 := hand.Pt{X: p1.X + (p2.X-p0.X)/6, Y: p1.Y + (p2.Y-p0.Y)/6}
		c2 := hand.Pt{X: p2.X - (p3.X-p1.X)/6, Y: p2.Y - (p3.Y-p1.Y)/6}
		d += fmt.Sprintf(" C%s %s %s %s %s %s", f1(c1.X), f1(c1.Y), f1(c2.X), f1(c2.Y), f1(p2.X), f1(p2.Y))
	}
	if closed {
		d += " Z"
	}
	return d
}

// blob seeds with seed (an int).
func blob(cx, cy, r float64, n int, v float64, seed int) string {
	return blobR(cx, cy, r, n, v, hand.NewRand(seed))
}

func blobR(cx, cy, r float64, n int, v float64, R *hand.Rand) string {
	pts := make([]hand.Pt, n)
	for i := range pts {
		rx := r + R.Uniform(-v, v)
		ax := 2 * math.Pi * (float64(i) + R.Uniform(-.15, .15)) / float64(n)
		ry := r + R.Uniform(-v, v)
		ay := 2 * math.Pi * (float64(i) + R.Uniform(-.15, .15)) / float64(n)
		pts[i] = hand.Pt{X: cx + rx*math.Cos(ax), Y: cy + ry*math.Sin(ay)}
	}
	return catmull(pts, true)
}

func wobbly(pts []hand.Pt, seed int, amp float64, sub int) string {
	R := hand.NewRand(seed)
	var out []hand.Pt
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		for k := 0; k < sub; k++ {
			t := float64(k) / float64(sub)
			x := a.X + (b.X-a.X)*t + R.Uniform(-amp, amp)
			y := a.Y + (b.Y-a.Y)*t + R.Uniform(-amp, amp)
			out = append(out, hand.Pt{X: x, Y: y})
		}
	}
	out = append(out, pts[len(pts)-1])
	return catmull(out, false)
}

// pyFloatHash is CPython's hash(float) for a finite positive float: random.Random(float)
// seeds from that hash, and the s8 pearls seed with a jittered float coordinate.
func pyFloatHash(v float64) int {
	const bits = 61
	const mod = uint64(1)<<bits - 1
	m, e := math.Frexp(v)
	var x uint64
	for m != 0 {
		x = ((x << 28) & mod) | x>>(bits-28)
		m *= 268435456
		e -= 28
		y := uint64(m)
		m -= float64(y)
		x += y
		if x >= mod {
			x -= mod
		}
	}
	if e >= 0 {
		e %= bits
	} else {
		e = bits - 1 - ((-1 - e) % bits)
	}
	x = ((x << uint(e)) & mod) | x>>uint(bits-e)
	return int(x)
}

func stamp(x, y, w, h, r float64, nx, ny int) string {
	d := fmt.Sprintf("M%s %s", fl(x), fl(y))
	for i := 0; i < nx; i++ {
		cx := x + w*(float64(i)+.5)/float64(nx)
		d += fmt.Sprintf(" L%s %s A%s %s 0 0 0 %s %s", f1(cx-r), fl(y), fl(r), fl(r), f1(cx+r), fl(y))
	}
	d += fmt.Sprintf(" L%s %s", fl(x+w), fl(y))
	for i := 0; i < ny; i++ {
		cy := y + h*(float64(i)+.5)/float64(ny)
		d += fmt.Sprintf(" L%s %s A%s %s 0 0 0 %s %s", fl(x+w), f1(cy-r), fl(r), fl(r), fl(x+w), f1(cy+r))
	}
	d += fmt.Sprintf(" L%s %s", fl(x+w), fl(y+h))
	for i := 0; i < nx; i++ {
		cx := x + w - w*(float64(i)+.5)/float64(nx)
		d += fmt.Sprintf(" L%s %s A%s %s 0 0 0 %s %s", f1(cx+r), fl(y+h), fl(r), fl(r), f1(cx-r), fl(y+h))
	}
	d += fmt.Sprintf(" L%s %s", fl(x), fl(y+h))
	for i := 0; i < ny; i++ {
		cy := y + h - h*(float64(i)+.5)/float64(ny)
		d += fmt.Sprintf(" L%s %s A%s %s 0 0 0 %s %s", fl(x), f1(cy+r), fl(r), fl(r), fl(x), f1(cy-r))
	}
	return d + " Z"
}

// Symbols returns the eight symbol drawings in order p1..p8.
func Symbol(k string, c Pal) string {
	switch k {
	case "p1":
		return s1(c)
	case "p2":
		return s2(c)
	case "p3":
		return s3(c)
	case "p4":
		return s4(c)
	case "p5":
		return s5(c)
	case "p6":
		return s6(c)
	case "p7":
		return s7(c)
	}
	return S8(c)
}

func s1(c Pal) string {
	return fmt.Sprintf(`<path fill="%[1]s" stroke="%[1]s" stroke-width="18" %[5]s d="M46 120 L60 62 L96 96 L128 50 L160 96 L196 62 L210 120 Z"/>`+
		`<g fill="%[1]s"><circle cx="60" cy="56" r="17"/><circle cx="128" cy="42" r="19"/><circle cx="196" cy="56" r="17"/></g>`+
		`<rect x="26" y="108" width="204" height="122" rx="30" fill="%[2]s"/>`+
		`<path d="M56 132 L128 182 L200 132" fill="none" stroke="%[3]s" stroke-width="16" %[5]s/>`, c.A, c.I, c.P, c.B, RJ)
}

func s2(c Pal) string {
	return fmt.Sprintf(`<path fill="%[1]s" fill-rule="evenodd" d="M44 62 H212 Q228 62 228 78 V194 Q228 210 212 210 H44 Q28 210 28 194 V78 Q28 62 44 62 Z M50 72 Q44 72 44 78 V194 Q44 200 50 200 H206 Q212 200 212 194 V78 Q212 72 206 72 Z"/>`+
		`<path d="M48 80 L128 142 L208 80" fill="none" stroke="%[1]s" stroke-width="9" %[5]s/>`+
		`<path fill="%[2]s" d="%[6]s"/>`+
		`<path fill="%[3]s" stroke="%[3]s" stroke-width="5" %[5]s d="M104 162 L108 134 L119 147 L128 128 L137 147 L148 134 L152 162 Z"/>`,
		c.I, c.B, c.P, c.A, RJ, blob(128, 150, 42, 11, 3.5, 7))
}

func s3(c Pal) string {
	return `<g transform="translate(30 0) skewX(-11)">` +
		fmt.Sprintf(`<g transform="rotate(10 168 90)"><path fill="%[1]s" stroke="%[1]s" stroke-width="14" %[5]s d="M118 112 L126 60 L150 86 L170 50 L190 86 L214 60 L222 112 Z"/><g fill="%[2]s"><circle cx="126" cy="52" r="11"/><circle cx="170" cy="41" r="12"/><circle cx="214" cy="52" r="11"/></g></g>`+
			`<rect x="28" y="102" width="188" height="120" rx="16" fill="%[2]s"/>`+
			`<path d="M50 124 L122 174 L194 124" fill="none" stroke="%[3]s" stroke-width="15" %[5]s/></g>`, c.A, c.B, c.P, c.I, RJ)
}

func s4(c Pal) string {
	return fmt.Sprintf(`<path fill="%[2]s" d="M36 112 V60 L82 92 L128 38 L174 92 L220 60 V112 Z"/>`+
		`<rect x="36" y="124" width="184" height="96" fill="%[1]s"/>`+
		`<path fill="%[4]s" stroke="%[3]s" stroke-width="7" stroke-linejoin="miter" d="M36 124 L128 190 L220 124 Z"/>`, c.I, c.B, c.P, c.A)
}

func s5(c Pal) string {
	return fmt.Sprintf(`<path fill="%[2]s" d="%[6]s"/>`+
		`<circle cx="128" cy="128" r="93" fill="none" stroke="%[3]s" stroke-width="3"/>`+
		`<path fill="%[3]s" stroke="%[3]s" stroke-width="8" %[5]s d="M78 108 L88 74 L107 92 L128 62 L149 92 L168 74 L178 108 Z"/>`+
		`<rect x="72" y="118" width="112" height="68" rx="9" fill="none" stroke="%[3]s" stroke-width="10"/>`+
		`<path d="M82 128 L128 160 L174 128" fill="none" stroke="%[3]s" stroke-width="10" %[5]s/>`,
		c.I, c.B, c.P, c.A, RJ, blob(128, 128, 114, 13, 6, 3))
}

func s6(c Pal) string {
	crown := `d="M50 112 L62 62 L96 94 L128 52 L160 94 L194 62 L206 112 Z"`
	tips := `<circle cx="62" cy="56" r="14"/><circle cx="128" cy="46" r="15"/><circle cx="194" cy="56" r="14"/>`
	env := `<rect x="38" y="104" width="180" height="112" rx="34"/>`
	sil := func(col, w string) string {
		return fmt.Sprintf(`<g fill="%[1]s" stroke="%[1]s" stroke-width="%[2]s" %[3]s><path %[4]s/>%[5]s%[6]s</g>`, col, w, RJ, crown, tips, env)
	}
	return `<g transform="translate(128 134) scale(.86) translate(-128 -134)">` + sil(c.I, "44") + sil(c.P, "26") +
		fmt.Sprintf(`<path fill="%[1]s" stroke="%[1]s" stroke-width="12" %[2]s %[3]s/><g fill="%[1]s">%[4]s</g>`, c.A, RJ, crown, tips) +
		fmt.Sprintf(`<g fill="%s">%s</g><path d="M66 128 L128 172 L190 128" fill="none" stroke="%s" stroke-width="14" %s/></g>`, c.B, env, c.P, RJ)
}

func s7(c Pal) string {
	return fmt.Sprintf(`<path fill="%[2]s" d="%[6]s"/>`+
		`<rect x="54" y="44" width="148" height="168" fill="%[3]s"/>`+
		`<path fill="%[4]s" stroke="%[4]s" stroke-width="8" %[5]s d="M78 116 L88 76 L108 98 L128 64 L148 98 L168 76 L178 116 Z"/>`+
		`<rect x="72" y="122" width="112" height="70" rx="5" fill="%[1]s"/>`+
		`<path d="M84 134 L128 164 L172 134" fill="none" stroke="%[3]s" stroke-width="8" %[5]s/>`,
		c.I, c.B, c.P, c.A, RJ, stamp(38, 28, 180, 200, 7, 8, 9))
}

// S8 is the hand-drawn symbol used by the logo kit.
func S8(c Pal) string {
	R := hand.NewRand(11)
	base := [][2]float64{{54, 100}, {66, 52}, {98, 84}, {130, 38}, {160, 82}, {194, 48}, {204, 98}}
	cr := make([]hand.Pt, len(base))
	for i, p := range base {
		cr[i] = hand.Pt{X: p[0] + R.Uniform(-2.5, 2.5), Y: p[1] + R.Uniform(-2.5, 2.5)}
	}
	var seg []string
	for _, p := range cr {
		seg = append(seg, f1(p.X)+" "+f1(p.Y))
	}
	crown := "M" + strings.Join(seg, " L") + " Z"
	env := wobbly([]hand.Pt{{X: 42, Y: 108}, {X: 218, Y: 104}, {X: 222, Y: 214}, {X: 36, Y: 218}, {X: 40, Y: 108}, {X: 60, Y: 106}}, 5, 1.8, 4)
	fold := wobbly([]hand.Pt{{X: 48, Y: 118}, {X: 128, Y: 172}, {X: 212, Y: 112}}, 9, 1.6, 4)
	s := fmt.Sprintf(`<path fill="%[1]s" stroke="%[2]s" stroke-width="9" %[5]s d="%[6]s"/>`+
		`<path fill="%[4]s" fill-opacity="0" d="M0 0"/>`+
		`<path d="%[7]s" fill="none" stroke="%[2]s" stroke-width="11" %[5]s/>`+
		`<path d="%[8]s" fill="none" stroke="%[2]s" stroke-width="10" %[5]s/>`,
		c.A, c.I, c.B, c.P, RJ, crown, env, fold)
	for _, i := range []int{1, 3, 5} {
		p := cr[i]
		s += fmt.Sprintf(`<path fill="%s" d="%s"/>`, c.B, blobR(p.X, p.Y-9, 10, 7, 1.2, hand.NewRand(pyFloatHash(p.X))))
	}
	return s
}

// Wm places an outlined wordmark with its left edge at x, centred on cy, h tall.
func Wm(W Wordmark, color string, x, cy, h float64) (string, float64) {
	s := h / W.H
	return fmt.Sprintf(`<path fill="%s" transform="translate(%s %s) scale(%s)" d="%s"/>`,
		color, hand.F(x-W.X0*s, 2), hand.F(cy-(W.Y0+W.H/2)*s, 2), hand.F(s, 5), W.D), W.W * s
}

func Svgf(inner string, w, h float64) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s">%s</svg>`, hand.F(w, 0), hand.F(h, 0), inner)
}

func Place(inner string, w, h, x, y, mw, mh float64) string {
	s := math.Min(mw/w, mh/h)
	W, H := w*s, h*s
	return fmt.Sprintf(`<svg x="%s" y="%s" width="%s" height="%s" viewBox="0 0 %s %s">%s</svg>`,
		hand.F(x+(mw-W)/2, 1), hand.F(y+(mh-H)/2, 1), hand.F(W, 1), hand.F(H, 1), hand.F(w, 0), hand.F(h, 0), inner)
}

func Mono(col, bg string) Pal { return Pal{col, col, col, bg} }
