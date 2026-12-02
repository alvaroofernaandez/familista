// Package scene holds the SVG canvas and the hand-drawn drawing helpers shared by the
// brand image generators (cmd/readme, cmd/social): embedded brand assets, stickers,
// icons, letters, faces, text in Gluten, and rasterising with rsvg-convert + oxipng.
package scene

import (
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/alvaroofernaandez/familista/brand/tools/hand"
)

const (
	Ink   = hand.Ink
	Crown = hand.Crown
	Seal  = hand.Seal
	Paper = hand.Paper
	Night = hand.Night

	// Soft tints of the palette over Paper, used for the blobs behind each scene.
	CrownTint = "#FCEBB8"
	SealTint  = "#FAD3CC"
	InkTint   = "#DCE3F2"
	Skin      = "#FBE3CF"
	Shadow    = "#2D4E9C"
	Gray      = "#C9CED9"
	White     = "#FFFFFF"
	fontStack = "Gluten"
)

// Root is the repository Root, where brand/ assets are loaded from.
var Root = "."

// ---------------------------------------------------------------------------
// Canvas

type Canvas struct {
	W, H int
	// Bg is the canvas ground (Paper by default); Square drops the rounded corners.
	Bg     string
	Square bool
	b      strings.Builder
	defs   strings.Builder
	n      int // embed counter, used to keep ids unique
}

func NewCanvas(w, h int) *Canvas { return &Canvas{W: w, H: h, Bg: Paper} }

func (c *Canvas) Add(format string, a ...any) { fmt.Fprintf(&c.b, format, a...) }

func (c *Canvas) Svg() string {
	var o strings.Builder
	fmt.Fprintf(&o, `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="%d" height="%d" viewBox="0 0 %d %d">`, c.W, c.H, c.W, c.H)
	fmt.Fprintf(&o, `<defs><clipPath id="card"><rect width="%d" height="%d" rx="%d"/></clipPath>%s</defs>`, c.W, c.H, c.radius(), c.defs.String())
	fmt.Fprintf(&o, `<rect width="%d" height="%d" rx="%d" fill="%s"/>`, c.W, c.H, c.radius(), c.Bg)
	fmt.Fprintf(&o, `<g clip-path="url(#card)">%s</g>`, c.b.String())
	o.WriteString(`</svg>`)
	return o.String()
}

// radius keeps the rounded corners the same apparent size once GitHub scales the
// image to the column width.
func (c *Canvas) radius() int {
	if c.Square {
		return 0
	}
	return c.W / 26
}

func N(v float64) string { return hand.Num(v, 2) }

// ---------------------------------------------------------------------------
// Assets

var (
	reRoot = regexp.MustCompile(`(?s)^.*?<svg([^>]*)>(.*)</svg>\s*$`)
	reVB   = regexp.MustCompile(`viewBox="([^"]+)"`)
	// reRootDrop matches Root attributes that belong to the outer <svg> only.
	reRootDrop = regexp.MustCompile(`\s(xmlns(:\w+)?|viewBox|width|height|version)="[^"]*"`)
)

type asset struct {
	vb   [4]float64
	body string
}

var cache = map[string]asset{}

func load(rel string) asset {
	if a, ok := cache[rel]; ok {
		return a
	}
	raw, err := os.ReadFile(filepath.Join(Root, rel))
	if err != nil {
		log.Fatal(err)
	}
	m := reRoot.FindStringSubmatch(string(raw))
	if m == nil {
		log.Fatalf("%s: no <svg> Root", rel)
	}
	v := reVB.FindStringSubmatch(m[1])
	if v == nil {
		log.Fatalf("%s: no viewBox", rel)
	}
	var a asset
	fmt.Sscanf(v[1], "%g %g %g %g", &a.vb[0], &a.vb[1], &a.vb[2], &a.vb[3])
	// Presentation attributes on the Root (fill, stroke, currentColor…) must
	// survive the unwrapping, so they move onto a group.
	attrs := reRootDrop.ReplaceAllString(m[1], "")
	a.body = "<g" + attrs + ">" + m[2] + "</g>"
	cache[rel] = a
	return a
}

// scoped renames every id in body so an asset can be embedded more than once.
func (c *Canvas) Scoped(body string) string {
	c.n++
	p := fmt.Sprintf("e%d-", c.n)
	r := strings.NewReplacer(`id="`, `id="`+p, `href="#`, `href="#`+p, `url(#`, `url(#`+p)
	return r.Replace(body)
}

// place draws an asset with its top-left corner at (x, y), w wide, rotated by
// rot degrees around its centre. extra is added to the nested <svg> (e.g. a
// color for currentColor icons). It returns the drawn height.
func (c *Canvas) Place(rel string, x, y, w, rot float64, extra string) float64 {
	a := load(rel)
	h := w * a.vb[3] / a.vb[2]
	c.Add(`<g transform="rotate(%s %s %s)"><svg x="%s" y="%s" width="%s" height="%s" viewBox="%s %s %s %s" overflow="visible" %s>%s</svg></g>`,
		N(rot), N(x+w/2), N(y+h/2), N(x), N(y), N(w), N(h),
		N(a.vb[0]), N(a.vb[1]), N(a.vb[2]), N(a.vb[3]), extra, c.Scoped(a.body))
	return h
}

// centred places an asset by its centre.
func (c *Canvas) Centred(rel string, cx, cy, w, rot float64) {
	a := load(rel)
	h := w * a.vb[3] / a.vb[2]
	c.Place(rel, cx-w/2, cy-h/2, w, rot, "")
}

func (c *Canvas) Sticker(name string, cx, cy, w, rot float64) {
	c.Centred("brand/stickers/"+name+".svg", cx, cy, w, rot)
}

func (c *Canvas) Illustration(name string, cx, cy, w float64) {
	c.Centred("brand/illustrations/"+name+".svg", cx, cy, w, 0)
}

// icon draws a currentColor line icon centred on (cx, cy).
func (c *Canvas) Icon(name string, cx, cy, size float64, color string) {
	c.Place("brand/icons/svg/"+name+".svg", cx-size/2, cy-size/2, size, 0, `color="`+color+`" style="color:`+color+`"`)
}

// ---------------------------------------------------------------------------
// Drawing helpers

// Esc escapes text for SVG.
func Esc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func (c *Canvas) Text(x, y, size float64, weight int, anchor, fill, s string) {
	c.Add(`<text x="%s" y="%s" font-family="%s" font-size="%s" font-weight="%d" text-anchor="%s" fill="%s">%s</text>`,
		N(x), N(y), fontStack, N(size), weight, anchor, fill, Esc(s))
}

func (c *Canvas) Path(d, fill, stroke string, sw float64, attrs string) {
	c.Add(`<path d="%s" fill="%s" stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round" %s/>`, d, fill, stroke, N(sw), attrs)
}

func Rect(x, y, w, h float64) []hand.Pt {
	return []hand.Pt{{X: x, Y: y}, {X: x + w, Y: y}, {X: x + w, Y: y + h}, {X: x, Y: y + h}}
}

// box is a hand-drawn rectangle.
func (c *Canvas) Box(x, y, w, h float64, seed int, fill, stroke string, sw float64) {
	c.Path(hand.Shape(Rect(x, y, w, h), seed, 1.6, 22, 2), fill, stroke, sw, "")
}

// blob is the soft tinted shape that sits behind a scene.
func (c *Canvas) Blob(cx, cy, r float64, seed int, fill string) {
	c.Path(hand.Blob(cx, cy, r, 9, r*.07, seed, 2), fill, "none", 0, "")
}

// ground is the faint Shadow ellipse the brand illustrations stand on.
func (c *Canvas) Ground(cx, cy, rx float64) {
	c.Add(`<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="%s" opacity=".12"/>`, N(cx), N(cy), N(rx), N(rx*.09), Shadow)
}

// sparkle is the little hand-drawn "+" of the illustrations.
func (c *Canvas) Sparkle(cx, cy, s float64, color string) {
	seed := int(cx*7+cy*13) % 9973
	c.Path(hand.Line([]hand.Pt{{X: cx - s, Y: cy}, {X: cx + s, Y: cy}}, seed, .6, 4, 0, 2), "none", color, s*.42, "")
	c.Path(hand.Line([]hand.Pt{{X: cx, Y: cy - s}, {X: cx, Y: cy + s}}, seed+1, .6, 4, 0, 2), "none", color, s*.42, "")
}

func (c *Canvas) Star(cx, cy, r, rot float64, fill string, sw float64) {
	c.Path(hand.Shape(hand.StarPts(cx, cy, r, r*.48, 5, -90+rot), int(cx+cy), r*.04, r*.25, 2), fill, Ink, sw, "")
}

func (c *Canvas) Dot(cx, cy, r float64, color string) {
	c.Add(`<circle cx="%s" cy="%s" r="%s" fill="%s"/>`, N(cx), N(cy), N(r), color)
}

// underline is a Corona brush stroke under a title.
func (c *Canvas) Underline(cx, y, w float64, seed int) {
	c.Path(hand.Wobbly([]hand.Pt{{X: cx - w/2, Y: y + 4}, {X: cx, Y: y - 3}, {X: cx + w/2, Y: y + 2}}, seed, 2.5, 4, 2), "none", Crown, 16, `opacity=".9"`)
}

// title draws a card title in Gluten with a Crown-yellow swash under it.
func (c *Canvas) Title(s string, cx, y, size float64, seed int) {
	// Gluten Bold averages about 0.56 em per character; shrink long titles so
	// they keep a generous margin inside the card.
	maxW := float64(c.W) * .8
	if w := float64(len([]rune(s))) * size * .56; w > maxW {
		size *= maxW / w
	}
	w := float64(len([]rune(s))) * size * .5
	c.Underline(cx, y+size*.2, w*.92, seed)
	c.Text(cx, y, size, 700, "middle", Ink, s)
}

// wishList draws a letter with one row per Wish: icon, text and (optionally) a
// red "reserved" stamp. It is the core visual of the product.
type Wish struct {
	Icon, Label string
	Reserved    bool
}

func (c *Canvas) Letter(x, y, w, h float64, seed int, rot float64, heading string, wishes []Wish, rowH, fs float64) {
	c.Add(`<g transform="rotate(%s %s %s)">`, N(rot), N(x+w/2), N(y+h/2))
	c.Add(`<rect x="%s" y="%s" width="%s" height="%s" rx="10" fill="%s" opacity=".12"/>`, N(x+14), N(y+18), N(w), N(h), Shadow)
	c.Box(x, y, w, h, seed, Paper, Ink, 7)
	top := y + 46
	if heading != "" {
		c.Text(x+w/2, y+fs*1.55, fs*1.05, 700, "middle", Ink, heading)
		c.Path(hand.Wobbly([]hand.Pt{{X: x + w*.22, Y: y + fs*2.05}, {X: x + w*.78, Y: y + fs*2.05}}, seed+3, 1.5, 4, 2), "none", Crown, 9, "")
		top = y + fs*2.6
	}
	for i, it := range wishes {
		cy := top + rowH*(float64(i)+.5)
		ix := x + 34 + fs*.55
		c.Icon(it.Icon, ix, cy, fs*1.15, Ink)
		if it.Label != "" {
			c.Text(ix+fs*.95, cy+fs*.36, fs, 500, "start", Ink, it.Label)
		} else {
			lw := w*.55 - float64(i%2)*w*.12
			c.Path(hand.Line([]hand.Pt{{X: ix + fs*.95, Y: cy}, {X: ix + fs*.95 + lw, Y: cy}}, seed+i, .9, 6, 0, 2), "none", Ink, 7, `opacity=".85"`)
		}
		if it.Reserved {
			c.Stamp(x+w-fs*2.1, cy, fs, seed+i)
		}
	}
	c.Add(`</g>`)
}

// stamp is the red wax-Seal "reserved" mark: a ribbon icon on a Lacre disc.
func (c *Canvas) Stamp(cx, cy, fs float64, seed int) {
	r := fs * .85
	c.Path(hand.Blob(cx, cy, r, 10, r*.08, seed, 2), Seal, Seal, 4, "")
	c.Icon("reservado", cx, cy, r*1.25, Paper)
}

// face draws a round character: kind is "nino", "abuela", "abuelo", "madre",
// "padre" or "dormido" (eyes closed, for the list owner).
func (c *Canvas) Face(cx, cy, r float64, kind, hair string, seed int) {
	sw := r * .075
	// hair behind the head
	switch kind {
	case "abuela":
		c.Path(hand.Blob(cx, cy-r*.98, r*.38, 8, r*.03, seed+5, 2), hair, Ink, sw, "")
	case "madre":
		c.Path(hand.Shape([]hand.Pt{{X: cx - r*1.05, Y: cy - r*.2}, {X: cx - r*.9, Y: cy + r*.95}, {X: cx + r*.9, Y: cy + r*.95}, {X: cx + r*1.05, Y: cy - r*.2}, {X: cx, Y: cy - r*1.1}}, seed+6, r*.02, r*.25, 2), hair, Ink, sw, "")
	}
	c.Path(hand.Ellipse(cx, cy, r, r*.98, seed, 0, r*.04, 12, 2), Skin, Ink, sw, "")
	// hair on top
	switch kind {
	case "nino", "dormido":
		c.Path(hand.Wobbly([]hand.Pt{{X: cx - r*.9, Y: cy - r*.35}, {X: cx - r*.5, Y: cy - r*.95}, {X: cx + r*.35, Y: cy - r*.98}, {X: cx + r*.92, Y: cy - r*.3}}, seed+1, r*.02, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", N(cx+r*.4), N(cy-r*.55), N(cx-r*.1), N(cy-r*.75), N(cx-r*.9), N(cy-r*.35)), hair, Ink, sw, "")
	case "padre":
		c.Path(hand.Wobbly([]hand.Pt{{X: cx - r*.95, Y: cy - r*.2}, {X: cx - r*.6, Y: cy - r*.92}, {X: cx + r*.6, Y: cy - r*.92}, {X: cx + r*.95, Y: cy - r*.2}}, seed+1, r*.02, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", N(cx+r*.5), N(cy-r*.62), N(cx-r*.5), N(cy-r*.62), N(cx-r*.95), N(cy-r*.2)), hair, Ink, sw, "")
	case "abuela", "abuelo":
		c.Path(hand.Wobbly([]hand.Pt{{X: cx - r*.98, Y: cy - r*.05}, {X: cx - r*.75, Y: cy - r*.8}, {X: cx - r*.2, Y: cy - r*.95}}, seed+1, r*.02, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", N(cx-r*.5), N(cy-r*.6), N(cx-r*.75), N(cy-r*.3), N(cx-r*.98), N(cy-r*.05)), hair, Ink, sw, "")
		c.Path(hand.Wobbly([]hand.Pt{{X: cx + r*.98, Y: cy - r*.05}, {X: cx + r*.75, Y: cy - r*.8}, {X: cx + r*.2, Y: cy - r*.95}}, seed+2, r*.02, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", N(cx+r*.5), N(cy-r*.6), N(cx+r*.75), N(cy-r*.3), N(cx+r*.98), N(cy-r*.05)), hair, Ink, sw, "")
	case "madre":
		c.Path(hand.Wobbly([]hand.Pt{{X: cx - r*.92, Y: cy - r*.1}, {X: cx - r*.5, Y: cy - r*.9}, {X: cx + r*.5, Y: cy - r*.92}, {X: cx + r*.92, Y: cy - r*.1}}, seed+1, r*.02, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", N(cx+r*.4), N(cy-r*.5), N(cx-r*.1), N(cy-r*.7), N(cx-r*.92), N(cy-r*.1)), hair, Ink, sw, "")
	}
	ey := cy + r*.08
	ex := r * .36
	if kind == "dormido" {
		for _, s := range []float64{-1, 1} {
			c.Path(hand.Wobbly([]hand.Pt{{X: cx + s*ex - r*.15, Y: ey - r*.02}, {X: cx + s*ex, Y: ey + r*.1}, {X: cx + s*ex + r*.15, Y: ey - r*.02}}, seed+int(s)+9, r*.005, 3, 2), "none", Ink, sw*.9, "")
		}
	} else {
		c.Dot(cx-ex, ey, r*.085, Ink)
		c.Dot(cx+ex, ey, r*.085, Ink)
	}
	if kind == "abuela" || kind == "abuelo" {
		for _, s := range []float64{-1, 1} {
			c.Path(hand.Ellipse(cx+s*ex, ey, r*.23, r*.21, seed+int(s)+20, 0, r*.01, 10, 2), "none", Ink, sw*.7, "")
		}
		c.Path(hand.Line([]hand.Pt{{X: cx - ex + r*.23, Y: ey - r*.03}, {X: cx + ex - r*.23, Y: ey - r*.03}}, seed+30, .3, 4, 0, 2), "none", Ink, sw*.7, "")
	}
	// cheeks
	c.Add(`<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="%s" opacity=".35"/>`, N(cx-r*.58), N(ey+r*.28), N(r*.15), N(r*.1), Seal)
	c.Add(`<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="%s" opacity=".35"/>`, N(cx+r*.58), N(ey+r*.28), N(r*.15), N(r*.1), Seal)
	if kind == "abuelo" {
		c.Path(hand.Wobbly([]hand.Pt{{X: cx - r*.32, Y: ey + r*.42}, {X: cx, Y: ey + r*.3}, {X: cx + r*.32, Y: ey + r*.42}}, seed+40, r*.01, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", N(cx+r*.1), N(ey+r*.5), N(cx-r*.1), N(ey+r*.5), N(cx-r*.32), N(ey+r*.42)), hair, Ink, sw*.8, "")
		return
	}
	// smile
	c.Path(hand.Wobbly([]hand.Pt{{X: cx - r*.25, Y: ey + r*.32}, {X: cx, Y: ey + r*.48}, {X: cx + r*.25, Y: ey + r*.32}}, seed+50, r*.01, 3, 2), "none", Ink, sw*.9, "")
}

// arrow is a dotted hand-drawn path with an arrow head at its end.
func (c *Canvas) Arrow(pts []hand.Pt, seed int, color string, sw float64, head bool) {
	c.Path(hand.Wobbly(pts, seed, 3, 3, 2), "none", color, sw, fmt.Sprintf(`stroke-dasharray="%s %s"`, N(sw*.2), N(sw*2.4)))
	if !head {
		return
	}
	a, b := pts[len(pts)-2], pts[len(pts)-1]
	ang := math.Atan2(b.Y-a.Y, b.X-a.X)
	L := sw * 4.5
	p1 := hand.Pt{X: b.X - L*math.Cos(ang-.5), Y: b.Y - L*math.Sin(ang-.5)}
	p2 := hand.Pt{X: b.X - L*math.Cos(ang+.5), Y: b.Y - L*math.Sin(ang+.5)}
	c.Path(hand.Line([]hand.Pt{p1, b, p2}, seed+1, .5, 5, 0, 2), "none", color, sw, "")
}

// starField scatters the brand star pattern, faded out where content sits.
func (c *Canvas) StarField(scale, opacity float64, holeCX, holeCY, holeRX, holeRY float64) {
	a := load("brand/patterns/estrellas.svg")
	body := strings.Replace(a.body, `<rect width="240" height="240" fill="#FFFDF6"/>`, "", 1)
	t := 240 * scale
	fmt.Fprintf(&c.defs, `<pattern id="stars" width="%s" height="%s" patternUnits="userSpaceOnUse"><svg width="%s" height="%s" viewBox="0 0 240 240">%s</svg></pattern>`,
		N(t), N(t), N(t), N(t), c.Scoped(body))
	// A Paper ellipse that fades to transparent clears the pattern behind the content.
	fmt.Fprintf(&c.defs, `<radialGradient id="hole"><stop offset=".62" stop-color="%s"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>`, Paper, Paper)
	c.Add(`<rect width="%d" height="%d" fill="url(#stars)" opacity="%s"/>`, c.W, c.H, N(opacity))
	c.Add(`<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="url(#hole)"/>`, N(holeCX), N(holeCY), N(holeRX), N(holeRY))
}

// Fontconfig returns an environment in which rsvg-convert only knows the repo fonts,
// so a missing font can never fall back silently to a system face.
func Fontconfig() []string {
	dir, err := os.MkdirTemp("", "familista-fc")
	if err != nil {
		log.Fatal(err)
	}
	fonts, _ := filepath.Abs(filepath.Join(Root, "brand/fonts"))
	conf := filepath.Join(dir, "fonts.conf")
	xml := fmt.Sprintf(`<?xml version="1.0"?><!DOCTYPE fontconfig SYSTEM "fonts.dtd"><fontconfig><dir>%s</dir><cachedir>%s</cachedir></fontconfig>`, fonts, filepath.Join(dir, "cache"))
	if err := os.WriteFile(conf, []byte(xml), 0o644); err != nil {
		log.Fatal(err)
	}
	return append(os.Environ(), "FONTCONFIG_FILE="+conf, "PANGOCAIRO_BACKEND=fc")
}

// Rasterise writes png from svg with rsvg-convert (env from Fontconfig) and optimises
// it with oxipng when installed. extra holds additional rsvg-convert flags.
func Rasterise(env []string, svg, png string, extra ...string) error {
	cmd := exec.Command("rsvg-convert", append(append([]string{}, extra...), svg, "-o", png)...)
	cmd.Env = env
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("rsvg-convert %s: %v: %s", svg, err, b)
	}
	if _, err := exec.LookPath("oxipng"); err == nil {
		if b, err := exec.Command("oxipng", "-o", "4", "--strip", "safe", "-q", png).CombinedOutput(); err != nil {
			return fmt.Errorf("oxipng %s: %v: %s", png, err, b)
		}
	}
	return nil
}
