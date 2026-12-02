package main

import (
	"math"

	h "github.com/alvaroofernaandez/familista/brand/tools/hand"
)

// Small texture motifs shared by every frame: hatching, a wave, a sprig and a ring.
func init() {
	for id, m := range map[string]motif{
		// Three short hatching ticks.
		"hh": {9, func(t theme) string {
			return path(line(pts(-7, 5, -3, -5), "hh1", .3, 4)+line(pts(-1, 6, 3, -6), "hh2", .3, 4)+line(pts(5, 5, 9, -5), "hh3", .3, 4), "")
		}},
		// Short wave.
		"wv": {14, func(t theme) string {
			var p []h.Pt
			for i := 0; i <= 10; i++ {
				x := -13 + 26*float64(i)/10
				p = append(p, P(x, 3.5*math.Sin(float64(i)*1.25)))
			}
			return path(h.Catmull(p, false, 1), "")
		}},
		// Sprig with three outline leaves (no green in the palette).
		"lf": {20, func(t theme) string {
			return path(line(pts(0, 14, 1, -14), "lfs", .4, 5), "") +
				path(h.Ellipse(-7, -2, 7, 3.4, h.SeedOf("wp/lf1"), -40, .3, 9, 1), fill(t.body)) +
				path(h.Ellipse(7, -8, 7, 3.4, h.SeedOf("wp/lf2"), 40, .3, 9, 1), fill(t.body)) +
				path(h.Ellipse(-5, -15, 6, 3, h.SeedOf("wp/lf3"), -50, .3, 9, 1), fill(t.body))
		}},
		// Small ring.
		"rn": {7, func(t theme) string {
			return path(h.Blob(0, 0, 5, 8, .7, h.SeedOf("wp/rn"), 1), "")
		}},
	} {
		motifs[id] = m
	}
}

// frameSet lists the motifs of a frame by role: big ones sit at the outer edge,
// mid ones a little further in, small texture closest to the content.
type frameSet struct{ big, mid, small []string }

// frames is the detail each screen hangs around its content, in the spirit of its scene.
var frames = map[string]frameSet{
	"acceso":      {[]string{"st", "mn", "cr", "en"}, []string{"st", "so", "en"}, []string{"sp", "so", "hh", "rn", "dt"}},
	"inicio":      {[]string{"gf", "cr", "en", "st"}, []string{"st", "so", "cr"}, []string{"sp", "so", "dt", "wv", "hh"}},
	"carta":       {[]string{"pn", "cr", "en", "sl"}, []string{"st", "cu", "so"}, []string{"sp", "wv", "hh", "dt"}},
	"invitacion":  {[]string{"en", "pt", "st", "gf"}, []string{"st", "lf", "so"}, []string{"sp", "lf", "tf", "hh", "dt"}},
	"ajustes":     {[]string{"cr", "st"}, []string{"so", "st", "lf"}, []string{"sp", "dt", "rn", "hh"}},
	"vacio":       {[]string{"pl", "st"}, []string{"so", "lf", "st"}, []string{"tf", "sp", "hh", "wv", "dt"}},
	"familia":     {[]string{"hr", "fa", "fb", "st"}, []string{"hr", "so", "lf"}, []string{"dt", "sp", "hh", "rn"}},
	"perfil":      {[]string{"po", "bd", "st"}, []string{"st", "so", "cu"}, []string{"sp", "wv", "hh", "dt"}},
	"sugerencias": {[]string{"lb", "bb", "b2", "en"}, []string{"st", "so", "lb"}, []string{"sp", "dt", "rn", "hh"}},
	"ocasiones":   {[]string{"ca", "cd", "gf", "cr"}, []string{"cf", "cg", "st"}, []string{"cf", "cg", "dt", "sp", "hh"}},
}

// ridge is a smooth, seeded curve in [0, 1] over a coordinate u (canvas px) along an
// edge of length length: the irregular depth and the clusters of a frame.
func ridge(R *h.Rand, length float64) func(u float64) float64 {
	var f, p [3]float64
	amp := [3]float64{.5, .3, .2}
	for i, base := range []float64{1.6, 4.2, 9} {
		f[i] = base * R.Uniform(.8, 1.25) * 2 * math.Pi / length
		p[i] = R.Uniform(0, 2*math.Pi)
	}
	return func(u float64) float64 {
		v := 0.0
		for i := range f {
			v += amp[i] * math.Sin(f[i]*u+p[i])
		}
		return .5 + .5*v
	}
}

// edgeOf is the canvas edge nearest to (x, y): 0 top, 1 right, 2 bottom, 3 left, the
// distance to it, the coordinate along it and the length of that edge.
func edgeOf(x, y, W, H float64) (side int, dist, u, length float64) {
	dist, side = y, 0
	if W-x < dist {
		dist, side = W-x, 1
	}
	if H-y < dist {
		dist, side = H-y, 2
	}
	if x < dist {
		dist, side = x, 3
	}
	if side == 0 || side == 2 {
		return side, dist, x, W
	}
	return side, dist, y, H
}

// margin is the room between a canvas edge and the safe zone.
func margin(side int, safe rect, W, H float64) float64 {
	switch side {
	case 0:
		return safe.Y
	case 1:
		return W - safe.X - safe.W
	case 2:
		return H - safe.Y - safe.H
	}
	return safe.X
}

// frame hangs the screen's detail around the safe zone as an irregular band: it
// reaches a different depth along each edge, has clusters and gaps, is bigger and
// denser at the canvas edge and smaller and sparser towards the content, and a
// motif is shrunk to fit whatever room is left, so none ever touches the safe zone.
func (d *doc) frame(set frameSet) {
	W, H, k := d.f.W, d.f.H, d.f.k
	safe := d.s.safe(d.f)
	R := h.NewRand(h.SeedOf("wp/frame/" + d.s.name + "/" + d.f.name))
	var depth, cluster [4]func(float64) float64
	for i := range depth {
		length := W
		if i%2 == 1 {
			length = H
		}
		depth[i], cluster[i] = ridge(R, length), ridge(R, length)
	}
	const tries, limit = 16000, 190
	placed := 0
	for try := 0; try < tries && placed < limit; try++ {
		x, y := R.Uniform(6, W-6), R.Uniform(6, H-6)
		side, e, u, _ := edgeOf(x, y, W, H)
		m := margin(side, safe, W, H)
		if m < 20 {
			continue
		}
		depthHere := m * (.3 + .7*depth[side](u))
		q := e / depthHere // 0 at the canvas edge, 1 at the inner limit of the band
		c := cluster[side](u)
		if q >= 1 || c < .22 { // beyond the band, or a gap
			continue
		}
		if R.Float() > (.25+.75*c)*math.Pow(1-q, .6) {
			continue
		}
		role := set.small
		scale := R.Uniform(.55, .9)
		switch {
		case q < .38:
			role, scale = set.big, R.Uniform(1.05, 1.5)
		case q < .7:
			role, scale = set.mid, R.Uniform(.75, 1.1)
		}
		id := role[int(R.Uniform(0, float64(len(role))))%len(role)]
		mo := motifs[id]
		// Shrink to the room left to the content.
		cx := math.Max(safe.X, math.Min(x, safe.X+safe.W))
		cy := math.Max(safe.Y, math.Min(y, safe.Y+safe.H))
		room := math.Hypot(x-cx, y-cy) - 6
		scale = math.Min(scale, room/(mo.r*k))
		if scale < .4 {
			continue
		}
		r := mo.r * scale * k
		ok := true
		for _, p := range d.placed {
			if math.Hypot(p.x-x, p.y-y) < (r+p.r)*.9+4*k {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		d.put(q < .7, id, x, y, scale, math.Round(R.Uniform(-25, 25)))
		placed++
	}
}
