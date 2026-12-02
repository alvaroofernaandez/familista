// Command wordmarks outlines the wordmark of every logo proposal with harfbuzz and writes
// them as SVG path data (wordmarks.json, read by build2 and kit).
//
// Run from the repo root:
//
//	go run ./brand/tools/cmd/wordmarks -fonts brand/fonts -out brand/tools/wordmarks.json
//
// It needs hb-shape and hb-vector (brew install harfbuzz). Shaping and outlines come from
// harfbuzz at the requested variation (kerning on); letter-spacing (track) is applied here
// by placing each glyph from its shaped advance. A spec is skipped, and its existing entry
// in -out kept, when its font file is not in -fonts (only Gluten ships in this repo).
//
// harfbuzz computes outlines in float32 and prints 6 decimals, so a regeneration differs
// from the committed cache (made with fontTools in float64) by about 1e-6 font units: the
// shapes are identical but the digits are not. Treat the committed wordmarks.json as the
// canonical asset and regenerate it only when the wordmark itself changes.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/alvaroofernaandez/familista/brand/tools/hand"
)

type spec struct {
	key, font, text string
	axes            map[string]int
	track           int
}

var specs = []spec{
	{"p1", "Caprasimo-Regular", "Familista", nil, 0},
	{"p2", "Piazzolla", "Familista", map[string]int{"wght": 640, "opsz": 72}, 0},
	{"p3", "Shrikhand-Regular", "Familista", nil, 0},
	{"p4", "FamiljenGrotesk", "familista", map[string]int{"wght": 700}, -20},
	{"p5", "Gloock-Regular", "Familista", nil, 0},
	{"p6", "Corben-Bold", "familista", nil, 0},
	{"p7", "Besley", "FAMILISTA", map[string]int{"wght": 800}, 70},
	{"p8", "Gluten", "familista", map[string]int{"wght": 640, "slnt": 0}, 0},
}

type seg struct {
	cmd byte
	p   [2]hand.Pt // control, end (quadratic) or end only (M, L)
}

var tok = regexp.MustCompile(`[MLQZ]|-?\d+(?:\.\d+)?`)

// outline parses hb-vector path data (font units, y up).
func outline(d string) []seg {
	ts := tok.FindAllString(d, -1)
	num := func(i int) float64 { v, _ := strconv.ParseFloat(ts[i], 64); return v }
	var out []seg
	for i := 0; i < len(ts); {
		switch c := ts[i][0]; c {
		case 'M', 'L':
			out = append(out, seg{c, [2]hand.Pt{{}, {X: num(i + 1), Y: num(i + 2)}}})
			i += 3
		case 'Q':
			out = append(out, seg{c, [2]hand.Pt{{X: num(i + 1), Y: num(i + 2)}, {X: num(i + 3), Y: num(i + 4)}}})
			i += 5
		case 'Z':
			out = append(out, seg{c, [2]hand.Pt{}})
			i++
		default:
			log.Fatalf("unexpected token %q in path data", ts[i])
		}
	}
	return out
}

func run(name string, args ...string) []byte {
	b, err := exec.Command(name, args...).Output()
	if err != nil {
		log.Fatalf("%s %v: %v", name, args, err)
	}
	return b
}

func variations(axes map[string]int) []string {
	if len(axes) == 0 {
		return nil
	}
	var kv []string
	for k, v := range axes {
		kv = append(kv, fmt.Sprintf("%s=%d", k, v))
	}
	sort.Strings(kv)
	return []string{"--variations=" + strings.Join(kv, ",")}
}

var pathRe = regexp.MustCompile(`<path d="([^"]*)"`)

func build(fontPath string, s spec) (d string, x0, y0, w, h float64) {
	va := variations(s.axes)
	var gl []struct {
		Cl, Ax, Dx, Dy int
	}
	shape := append([]string{fontPath, "--features=kern", "--output-format=json"}, va...)
	must(json.Unmarshal(run("hb-shape", append(shape, s.text)...), &gl))
	runes := []rune(s.text)
	var b strings.Builder
	xmin, ymin, xmax, ymax := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	grow := func(p hand.Pt) {
		xmin, xmax = math.Min(xmin, p.X), math.Max(xmax, p.X)
		ymin, ymax = math.Min(ymin, p.Y), math.Max(ymax, p.Y)
	}
	x := 0
	for _, g := range gl {
		args := append([]string{fontPath, "--precision=6", "--background=none"}, va...)
		m := pathRe.FindSubmatch(run("hb-vector", append(args, string(runes[g.Cl]))...))
		if m != nil {
			// y flips: fontTools drew with (1, 0, 0, -1, x + dx, -dy).
			tr := func(p hand.Pt) hand.Pt { return hand.Pt{X: p.X + float64(x+g.Dx), Y: -p.Y - float64(g.Dy)} }
			var cur hand.Pt
			for _, sg := range outline(string(m[1])) {
				switch sg.cmd {
				case 'M', 'L':
					cur = tr(sg.p[1])
					grow(cur)
					fmt.Fprintf(&b, "%c%s %s", sg.cmd, hand.Plain(cur.X), hand.Plain(cur.Y))
				case 'Q':
					c, e := tr(sg.p[0]), tr(sg.p[1])
					quadBounds(cur, c, e, grow)
					fmt.Fprintf(&b, "Q%s %s %s %s", hand.Plain(c.X), hand.Plain(c.Y), hand.Plain(e.X), hand.Plain(e.Y))
					cur = e
				case 'Z':
					b.WriteByte('Z')
				}
			}
		}
		x += g.Ax + s.track
	}
	return b.String(), xmin, ymin, xmax - xmin, ymax - ymin
}

// quadBounds grows the bounds by the true extent of a quadratic curve, not its control point.
func quadBounds(p0, p1, p2 hand.Pt, grow func(hand.Pt)) {
	grow(p0)
	grow(p2)
	at := func(t float64) hand.Pt {
		u := 1 - t
		return hand.Pt{X: u*u*p0.X + 2*u*t*p1.X + t*t*p2.X, Y: u*u*p0.Y + 2*u*t*p1.Y + t*t*p2.Y}
	}
	for _, ax := range [][3]float64{{p0.X, p1.X, p2.X}, {p0.Y, p1.Y, p2.Y}} {
		if den := ax[0] - 2*ax[1] + ax[2]; den != 0 {
			if t := (ax[0] - ax[1]) / den; t > 0 && t < 1 {
				grow(at(t))
			}
		}
	}
}

func main() {
	fonts := flag.String("fonts", "brand/fonts", "folder with the font files")
	out := flag.String("out", "brand/tools/wordmarks.json", "wordmarks JSON; entries not rebuilt are kept")
	flag.Parse()
	old := map[string]json.RawMessage{}
	if b, err := os.ReadFile(*out); err == nil {
		must(json.Unmarshal(b, &old))
	}
	for _, s := range specs {
		path := ""
		for _, n := range []string{s.font + ".ttf", s.font + "-Variable.ttf"} {
			if _, err := os.Stat(filepath.Join(*fonts, n)); err == nil {
				path = filepath.Join(*fonts, n)
				break
			}
		}
		if path == "" {
			fmt.Fprintf(os.Stderr, "skip %s: %s.ttf not in %s\n", s.key, s.font, *fonts)
			continue
		}
		d, x0, y0, w, h := build(path, s)
		var e bytes.Buffer
		fmt.Fprintf(&e, `{"font": %q, "text": %q, "d": %q, "x0": %s, "y0": %s, "w": %s, "h": %s}`, s.font, s.text, d, hand.Plain(x0), hand.Plain(y0), hand.Plain(w), hand.Plain(h))
		old[s.key] = e.Bytes()
		fmt.Println(s.key, s.font, s.text, math.Round(w), math.Round(h))
	}
	keys := make([]string, 0, len(old))
	for k := range old {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var o strings.Builder
	o.WriteString("{")
	for i, k := range keys {
		if i > 0 {
			o.WriteString(", ")
		}
		fmt.Fprintf(&o, "%q: %s", k, old[k])
	}
	o.WriteString("}")
	must(os.WriteFile(*out, []byte(o.String()), 0o644))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
