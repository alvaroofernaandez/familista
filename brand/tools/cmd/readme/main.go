// Command readme composes the illustrated images of the project README from the
// brand assets (logo kit, stickers, illustrations, icons, star pattern) and writes
// them as SVG and PNG into docs/readme/.
//
//	go run ./brand/tools/cmd/readme            # from the repository root
//
// Text is set in Gluten (brand/fonts). rsvg-convert is pointed at a private
// fontconfig file that only knows the repo fonts, with Pango forced onto its
// fontconfig backend, so a missing font can never fall back silently to a system
// face. PNGs are optimised with oxipng when it is installed.
package main

import (
	"flag"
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
	ink   = hand.Ink
	crown = hand.Crown
	seal  = hand.Seal
	paper = hand.Paper
	night = hand.Night

	// Soft tints of the palette over Paper, used for the blobs behind each scene.
	crownTint = "#FCEBB8"
	sealTint  = "#FAD3CC"
	inkTint   = "#DCE3F2"
	skin      = "#FBE3CF"
	shadow    = "#2D4E9C"
	gray      = "#C9CED9"
	white     = "#FFFFFF"
	fontStack = "Gluten"
)

var root string

// ---------------------------------------------------------------------------
// Canvas

type canvas struct {
	w, h int
	b    strings.Builder
	defs strings.Builder
	n    int // embed counter, used to keep ids unique
}

func newCanvas(w, h int) *canvas { return &canvas{w: w, h: h} }

func (c *canvas) add(format string, a ...any) { fmt.Fprintf(&c.b, format, a...) }

func (c *canvas) svg() string {
	var o strings.Builder
	fmt.Fprintf(&o, `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="%d" height="%d" viewBox="0 0 %d %d">`, c.w, c.h, c.w, c.h)
	fmt.Fprintf(&o, `<defs><clipPath id="card"><rect width="%d" height="%d" rx="%d"/></clipPath>%s</defs>`, c.w, c.h, radius(c.w), c.defs.String())
	fmt.Fprintf(&o, `<rect width="%d" height="%d" rx="%d" fill="%s"/>`, c.w, c.h, radius(c.w), paper)
	fmt.Fprintf(&o, `<g clip-path="url(#card)">%s</g>`, c.b.String())
	o.WriteString(`</svg>`)
	return o.String()
}

// radius keeps the rounded corners the same apparent size once GitHub scales the
// image to the column width.
func radius(w int) int { return w / 26 }

func n(v float64) string { return hand.Num(v, 2) }

// ---------------------------------------------------------------------------
// Assets

var (
	reRoot = regexp.MustCompile(`(?s)^.*?<svg([^>]*)>(.*)</svg>\s*$`)
	reVB   = regexp.MustCompile(`viewBox="([^"]+)"`)
	// reRootDrop matches root attributes that belong to the outer <svg> only.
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
	raw, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		log.Fatal(err)
	}
	m := reRoot.FindStringSubmatch(string(raw))
	if m == nil {
		log.Fatalf("%s: no <svg> root", rel)
	}
	v := reVB.FindStringSubmatch(m[1])
	if v == nil {
		log.Fatalf("%s: no viewBox", rel)
	}
	var a asset
	fmt.Sscanf(v[1], "%g %g %g %g", &a.vb[0], &a.vb[1], &a.vb[2], &a.vb[3])
	// Presentation attributes on the root (fill, stroke, currentColor…) must
	// survive the unwrapping, so they move onto a group.
	attrs := reRootDrop.ReplaceAllString(m[1], "")
	a.body = "<g" + attrs + ">" + m[2] + "</g>"
	cache[rel] = a
	return a
}

// scoped renames every id in body so an asset can be embedded more than once.
func (c *canvas) scoped(body string) string {
	c.n++
	p := fmt.Sprintf("e%d-", c.n)
	r := strings.NewReplacer(`id="`, `id="`+p, `href="#`, `href="#`+p, `url(#`, `url(#`+p)
	return r.Replace(body)
}

// place draws an asset with its top-left corner at (x, y), w wide, rotated by
// rot degrees around its centre. extra is added to the nested <svg> (e.g. a
// color for currentColor icons). It returns the drawn height.
func (c *canvas) place(rel string, x, y, w, rot float64, extra string) float64 {
	a := load(rel)
	h := w * a.vb[3] / a.vb[2]
	c.add(`<g transform="rotate(%s %s %s)"><svg x="%s" y="%s" width="%s" height="%s" viewBox="%s %s %s %s" overflow="visible" %s>%s</svg></g>`,
		n(rot), n(x+w/2), n(y+h/2), n(x), n(y), n(w), n(h),
		n(a.vb[0]), n(a.vb[1]), n(a.vb[2]), n(a.vb[3]), extra, c.scoped(a.body))
	return h
}

// centred places an asset by its centre.
func (c *canvas) centred(rel string, cx, cy, w, rot float64) {
	a := load(rel)
	h := w * a.vb[3] / a.vb[2]
	c.place(rel, cx-w/2, cy-h/2, w, rot, "")
}

func (c *canvas) sticker(name string, cx, cy, w, rot float64) {
	c.centred("brand/stickers/"+name+".svg", cx, cy, w, rot)
}

func (c *canvas) illustration(name string, cx, cy, w float64) {
	c.centred("brand/illustrations/"+name+".svg", cx, cy, w, 0)
}

// icon draws a currentColor line icon centred on (cx, cy).
func (c *canvas) icon(name string, cx, cy, size float64, color string) {
	c.place("brand/icons/svg/"+name+".svg", cx-size/2, cy-size/2, size, 0, `color="`+color+`" style="color:`+color+`"`)
}

// ---------------------------------------------------------------------------
// Drawing helpers

func esc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func (c *canvas) text(x, y, size float64, weight int, anchor, fill, s string) {
	c.add(`<text x="%s" y="%s" font-family="%s" font-size="%s" font-weight="%d" text-anchor="%s" fill="%s">%s</text>`,
		n(x), n(y), fontStack, n(size), weight, anchor, fill, esc(s))
}

func (c *canvas) path(d, fill, stroke string, sw float64, attrs string) {
	c.add(`<path d="%s" fill="%s" stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round" %s/>`, d, fill, stroke, n(sw), attrs)
}

func rect(x, y, w, h float64) []hand.Pt {
	return []hand.Pt{{X: x, Y: y}, {X: x + w, Y: y}, {X: x + w, Y: y + h}, {X: x, Y: y + h}}
}

// box is a hand-drawn rectangle.
func (c *canvas) box(x, y, w, h float64, seed int, fill, stroke string, sw float64) {
	c.path(hand.Shape(rect(x, y, w, h), seed, 1.6, 22, 2), fill, stroke, sw, "")
}

// blob is the soft tinted shape that sits behind a scene.
func (c *canvas) blob(cx, cy, r float64, seed int, fill string) {
	c.path(hand.Blob(cx, cy, r, 9, r*.07, seed, 2), fill, "none", 0, "")
}

// ground is the faint shadow ellipse the brand illustrations stand on.
func (c *canvas) ground(cx, cy, rx float64) {
	c.add(`<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="%s" opacity=".12"/>`, n(cx), n(cy), n(rx), n(rx*.09), shadow)
}

// sparkle is the little hand-drawn "+" of the illustrations.
func (c *canvas) sparkle(cx, cy, s float64, color string) {
	seed := int(cx*7+cy*13) % 9973
	c.path(hand.Line([]hand.Pt{{X: cx - s, Y: cy}, {X: cx + s, Y: cy}}, seed, .6, 4, 0, 2), "none", color, s*.42, "")
	c.path(hand.Line([]hand.Pt{{X: cx, Y: cy - s}, {X: cx, Y: cy + s}}, seed+1, .6, 4, 0, 2), "none", color, s*.42, "")
}

func (c *canvas) star(cx, cy, r, rot float64, fill string, sw float64) {
	c.path(hand.Shape(hand.StarPts(cx, cy, r, r*.48, 5, -90+rot), int(cx+cy), r*.04, r*.25, 2), fill, ink, sw, "")
}

func (c *canvas) dot(cx, cy, r float64, color string) {
	c.add(`<circle cx="%s" cy="%s" r="%s" fill="%s"/>`, n(cx), n(cy), n(r), color)
}

// underline is a Corona brush stroke under a title.
func (c *canvas) underline(cx, y, w float64, seed int) {
	c.path(hand.Wobbly([]hand.Pt{{X: cx - w/2, Y: y + 4}, {X: cx, Y: y - 3}, {X: cx + w/2, Y: y + 2}}, seed, 2.5, 4, 2), "none", crown, 16, `opacity=".9"`)
}

// title draws a card title in Gluten with a crown-yellow swash under it.
func (c *canvas) title(s string, cx, y, size float64, seed int) {
	// Gluten Bold averages about 0.56 em per character; shrink long titles so
	// they keep a generous margin inside the card.
	maxW := float64(c.w) * .8
	if w := float64(len([]rune(s))) * size * .56; w > maxW {
		size *= maxW / w
	}
	w := float64(len([]rune(s))) * size * .5
	c.underline(cx, y+size*.2, w*.92, seed)
	c.text(cx, y, size, 700, "middle", ink, s)
}

// wishList draws a letter with one row per wish: icon, text and (optionally) a
// red "reserved" stamp. It is the core visual of the product.
type wish struct {
	icon, label string
	reserved    bool
}

func (c *canvas) letter(x, y, w, h float64, seed int, rot float64, heading string, wishes []wish, rowH, fs float64) {
	c.add(`<g transform="rotate(%s %s %s)">`, n(rot), n(x+w/2), n(y+h/2))
	c.add(`<rect x="%s" y="%s" width="%s" height="%s" rx="10" fill="%s" opacity=".12"/>`, n(x+14), n(y+18), n(w), n(h), shadow)
	c.box(x, y, w, h, seed, paper, ink, 7)
	top := y + 46
	if heading != "" {
		c.text(x+w/2, y+fs*1.55, fs*1.05, 700, "middle", ink, heading)
		c.path(hand.Wobbly([]hand.Pt{{X: x + w*.22, Y: y + fs*2.05}, {X: x + w*.78, Y: y + fs*2.05}}, seed+3, 1.5, 4, 2), "none", crown, 9, "")
		top = y + fs*2.6
	}
	for i, it := range wishes {
		cy := top + rowH*(float64(i)+.5)
		ix := x + 34 + fs*.55
		c.icon(it.icon, ix, cy, fs*1.15, ink)
		if it.label != "" {
			c.text(ix+fs*.95, cy+fs*.36, fs, 500, "start", ink, it.label)
		} else {
			lw := w*.55 - float64(i%2)*w*.12
			c.path(hand.Line([]hand.Pt{{X: ix + fs*.95, Y: cy}, {X: ix + fs*.95 + lw, Y: cy}}, seed+i, .9, 6, 0, 2), "none", ink, 7, `opacity=".85"`)
		}
		if it.reserved {
			c.stamp(x+w-fs*2.1, cy, fs, seed+i)
		}
	}
	c.add(`</g>`)
}

// stamp is the red wax-seal "reserved" mark: a ribbon icon on a Lacre disc.
func (c *canvas) stamp(cx, cy, fs float64, seed int) {
	r := fs * .85
	c.path(hand.Blob(cx, cy, r, 10, r*.08, seed, 2), seal, seal, 4, "")
	c.icon("reservado", cx, cy, r*1.25, paper)
}

// face draws a round character: kind is "nino", "abuela", "abuelo", "madre",
// "padre" or "dormido" (eyes closed, for the list owner).
func (c *canvas) face(cx, cy, r float64, kind, hair string, seed int) {
	sw := r * .075
	// hair behind the head
	switch kind {
	case "abuela":
		c.path(hand.Blob(cx, cy-r*.98, r*.38, 8, r*.03, seed+5, 2), hair, ink, sw, "")
	case "madre":
		c.path(hand.Shape([]hand.Pt{{X: cx - r*1.05, Y: cy - r*.2}, {X: cx - r*.9, Y: cy + r*.95}, {X: cx + r*.9, Y: cy + r*.95}, {X: cx + r*1.05, Y: cy - r*.2}, {X: cx, Y: cy - r*1.1}}, seed+6, r*.02, r*.25, 2), hair, ink, sw, "")
	}
	c.path(hand.Ellipse(cx, cy, r, r*.98, seed, 0, r*.04, 12, 2), skin, ink, sw, "")
	// hair on top
	switch kind {
	case "nino", "dormido":
		c.path(hand.Wobbly([]hand.Pt{{X: cx - r*.9, Y: cy - r*.35}, {X: cx - r*.5, Y: cy - r*.95}, {X: cx + r*.35, Y: cy - r*.98}, {X: cx + r*.92, Y: cy - r*.3}}, seed+1, r*.02, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", n(cx+r*.4), n(cy-r*.55), n(cx-r*.1), n(cy-r*.75), n(cx-r*.9), n(cy-r*.35)), hair, ink, sw, "")
	case "padre":
		c.path(hand.Wobbly([]hand.Pt{{X: cx - r*.95, Y: cy - r*.2}, {X: cx - r*.6, Y: cy - r*.92}, {X: cx + r*.6, Y: cy - r*.92}, {X: cx + r*.95, Y: cy - r*.2}}, seed+1, r*.02, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", n(cx+r*.5), n(cy-r*.62), n(cx-r*.5), n(cy-r*.62), n(cx-r*.95), n(cy-r*.2)), hair, ink, sw, "")
	case "abuela", "abuelo":
		c.path(hand.Wobbly([]hand.Pt{{X: cx - r*.98, Y: cy - r*.05}, {X: cx - r*.75, Y: cy - r*.8}, {X: cx - r*.2, Y: cy - r*.95}}, seed+1, r*.02, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", n(cx-r*.5), n(cy-r*.6), n(cx-r*.75), n(cy-r*.3), n(cx-r*.98), n(cy-r*.05)), hair, ink, sw, "")
		c.path(hand.Wobbly([]hand.Pt{{X: cx + r*.98, Y: cy - r*.05}, {X: cx + r*.75, Y: cy - r*.8}, {X: cx + r*.2, Y: cy - r*.95}}, seed+2, r*.02, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", n(cx+r*.5), n(cy-r*.6), n(cx+r*.75), n(cy-r*.3), n(cx+r*.98), n(cy-r*.05)), hair, ink, sw, "")
	case "madre":
		c.path(hand.Wobbly([]hand.Pt{{X: cx - r*.92, Y: cy - r*.1}, {X: cx - r*.5, Y: cy - r*.9}, {X: cx + r*.5, Y: cy - r*.92}, {X: cx + r*.92, Y: cy - r*.1}}, seed+1, r*.02, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", n(cx+r*.4), n(cy-r*.5), n(cx-r*.1), n(cy-r*.7), n(cx-r*.92), n(cy-r*.1)), hair, ink, sw, "")
	}
	ey := cy + r*.08
	ex := r * .36
	if kind == "dormido" {
		for _, s := range []float64{-1, 1} {
			c.path(hand.Wobbly([]hand.Pt{{X: cx + s*ex - r*.15, Y: ey - r*.02}, {X: cx + s*ex, Y: ey + r*.1}, {X: cx + s*ex + r*.15, Y: ey - r*.02}}, seed+int(s)+9, r*.005, 3, 2), "none", ink, sw*.9, "")
		}
	} else {
		c.dot(cx-ex, ey, r*.085, ink)
		c.dot(cx+ex, ey, r*.085, ink)
	}
	if kind == "abuela" || kind == "abuelo" {
		for _, s := range []float64{-1, 1} {
			c.path(hand.Ellipse(cx+s*ex, ey, r*.23, r*.21, seed+int(s)+20, 0, r*.01, 10, 2), "none", ink, sw*.7, "")
		}
		c.path(hand.Line([]hand.Pt{{X: cx - ex + r*.23, Y: ey - r*.03}, {X: cx + ex - r*.23, Y: ey - r*.03}}, seed+30, .3, 4, 0, 2), "none", ink, sw*.7, "")
	}
	// cheeks
	c.add(`<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="%s" opacity=".35"/>`, n(cx-r*.58), n(ey+r*.28), n(r*.15), n(r*.1), seal)
	c.add(`<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="%s" opacity=".35"/>`, n(cx+r*.58), n(ey+r*.28), n(r*.15), n(r*.1), seal)
	if kind == "abuelo" {
		c.path(hand.Wobbly([]hand.Pt{{X: cx - r*.32, Y: ey + r*.42}, {X: cx, Y: ey + r*.3}, {X: cx + r*.32, Y: ey + r*.42}}, seed+40, r*.01, 3, 2)+
			fmt.Sprintf(" C%s %s %s %s %s %s", n(cx+r*.1), n(ey+r*.5), n(cx-r*.1), n(ey+r*.5), n(cx-r*.32), n(ey+r*.42)), hair, ink, sw*.8, "")
		return
	}
	// smile
	c.path(hand.Wobbly([]hand.Pt{{X: cx - r*.25, Y: ey + r*.32}, {X: cx, Y: ey + r*.48}, {X: cx + r*.25, Y: ey + r*.32}}, seed+50, r*.01, 3, 2), "none", ink, sw*.9, "")
}

// arrow is a dotted hand-drawn path with an arrow head at its end.
func (c *canvas) arrow(pts []hand.Pt, seed int, color string, sw float64, head bool) {
	c.path(hand.Wobbly(pts, seed, 3, 3, 2), "none", color, sw, fmt.Sprintf(`stroke-dasharray="%s %s"`, n(sw*.2), n(sw*2.4)))
	if !head {
		return
	}
	a, b := pts[len(pts)-2], pts[len(pts)-1]
	ang := math.Atan2(b.Y-a.Y, b.X-a.X)
	L := sw * 4.5
	p1 := hand.Pt{X: b.X - L*math.Cos(ang-.5), Y: b.Y - L*math.Sin(ang-.5)}
	p2 := hand.Pt{X: b.X - L*math.Cos(ang+.5), Y: b.Y - L*math.Sin(ang+.5)}
	c.path(hand.Line([]hand.Pt{p1, b, p2}, seed+1, .5, 5, 0, 2), "none", color, sw, "")
}

// starField scatters the brand star pattern, faded out where content sits.
func (c *canvas) starField(scale, opacity float64, holeCX, holeCY, holeRX, holeRY float64) {
	a := load("brand/patterns/estrellas.svg")
	body := strings.Replace(a.body, `<rect width="240" height="240" fill="#FFFDF6"/>`, "", 1)
	t := 240 * scale
	fmt.Fprintf(&c.defs, `<pattern id="stars" width="%s" height="%s" patternUnits="userSpaceOnUse"><svg width="%s" height="%s" viewBox="0 0 240 240">%s</svg></pattern>`,
		n(t), n(t), n(t), n(t), c.scoped(body))
	// A Paper ellipse that fades to transparent clears the pattern behind the content.
	fmt.Fprintf(&c.defs, `<radialGradient id="hole"><stop offset=".62" stop-color="%s"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>`, paper, paper)
	c.add(`<rect width="%d" height="%d" fill="url(#stars)" opacity="%s"/>`, c.w, c.h, n(opacity))
	c.add(`<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="url(#hole)"/>`, n(holeCX), n(holeCY), n(holeRX), n(holeRY))
}

// ---------------------------------------------------------------------------
// Images

func hero() *canvas {
	c := newCanvas(2400, 1000)
	c.starField(1.3, .5, 1200, 500, 900, 470)
	c.place("brand/logo/kit/svg/horizontal.svg", 1200-500, 250, 1000, 0, "")
	// The tagline is set in two runs that meet at split, so the swash can sit
	// exactly under "de toda la familia".
	const size, split = 66.0, 1205.0
	c.underline(split+20+318, 678, 600, 7)
	c.text(split, 660, size, 600, "end", ink, "La carta de deseos")
	c.text(split+20, 660, size, 600, "start", ink, "de toda la familia")
	// stickers, left
	c.sticker("estrella", 250, 230, 170, -14)
	c.sticker("carta", 470, 470, 190, 10)
	c.sticker("camello", 250, 740, 300, -6)
	// stickers, right
	c.sticker("corona", 2150, 240, 210, 12)
	c.sticker("regalo", 1940, 480, 190, -8)
	c.sticker("roscon", 2150, 760, 270, 8)
	for _, p := range [][2]float64{{640, 230}, {1780, 200}, {660, 830}, {1760, 840}, {100, 480}, {2310, 520}} {
		c.sparkle(p[0], p[1], 15, ink)
	}
	c.dot(1150, 880, 8, seal)
	c.dot(1290, 140, 7, seal)
	return c
}

type cardFn func(c *canvas)

func card(title string, seed int, tint string, scene cardFn) *canvas {
	c := newCanvas(1200, 800)
	c.blob(600, 480, 270, seed, tint)
	scene(c)
	c.title(title, 600, 130, 72, seed)
	return c
}

func cards() map[string]*canvas {
	return map[string]*canvas{
		"card-carta": card("Tu carta", 101, crownTint, func(c *canvas) {
			c.ground(600, 735, 260)
			c.letter(400, 250, 400, 470, 31, -3, "", []wish{
				{"deseo-estrella", "", false}, {"enlace", "", false}, {"nota", "", false}, {"regalo", "", false},
			}, 105, 48)
			c.sticker("corona", 810, 270, 170, 14)
			c.sticker("estrella", 330, 640, 150, -12)
			c.sparkle(260, 330, 14, ink)
			c.sparkle(930, 560, 12, ink)
			c.dot(890, 440, 7, seal)
			c.dot(300, 470, 6, seal)
		}),
		"card-familia": card("La familia la ve", 202, inkTint, func(c *canvas) {
			c.ground(600, 735, 300)
			c.letter(460, 300, 280, 360, 32, 2, "", []wish{
				{"deseo-estrella", "", false}, {"deseo-estrella", "", false}, {"deseo-estrella", "", false},
			}, 105, 44)
			c.face(300, 380, 82, "madre", seal, 5)
			c.face(260, 590, 70, "nino", crown, 6)
			c.face(910, 400, 82, "padre", ink, 7)
			c.face(940, 610, 70, "abuela", gray, 8)
			c.sparkle(600, 240, 14, ink)
			c.dot(420, 270, 7, seal)
			c.dot(800, 700, 6, seal)
		}),
		"card-sorpresa": card("Sin chafar la sorpresa", 303, sealTint, func(c *canvas) {
			c.ground(600, 740, 300)
			c.face(390, 470, 130, "dormido", crown, 9)
			c.sticker("regalo", 790, 520, 330, 6)
			c.stamp(900, 380, 62, 41)
			c.sparkle(560, 300, 14, ink)
			c.sparkle(990, 640, 12, ink)
			c.star(240, 650, 22, 8, crown, 5)
			c.dot(640, 660, 7, seal)
		}),
		"card-perfiles": card("Peques y abuelos", 404, crownTint, func(c *canvas) {
			c.ground(600, 735, 330)
			c.face(330, 500, 120, "abuela", gray, 12)
			c.face(870, 500, 120, "abuelo", white, 13)
			c.face(600, 560, 95, "nino", seal, 14)
			c.sticker("corona", 600, 405, 120, -4)
			c.sparkle(470, 300, 14, ink)
			c.sparkle(1010, 330, 12, ink)
			c.dot(190, 360, 7, seal)
			c.dot(740, 320, 6, seal)
		}),
		"card-ocasiones": card("Ocasiones y recordatorios", 505, inkTint, func(c *canvas) {
			c.ground(600, 740, 320)
			calendar(c, 430, 250, 340, 380, 51)
			c.sticker("roscon", 800, 610, 230, 8)
			balloon(c, 290, 360, 72, seal, 52)
			balloon(c, 210, 440, 58, crown, 53)
			bell(c, 930, 340, 64, 54)
			c.sparkle(990, 460, 14, ink)
			c.dot(380, 690, 7, seal)
		}),
		"card-gratis": card("Gratis para cada familia", 606, sealTint, func(c *canvas) {
			c.ground(600, 740, 300)
			tag(c, 600, 480, 61)
			c.sticker("corona", 300, 640, 170, -10)
			c.sticker("estrella", 880, 640, 150, 12)
			heart(c, 900, 330, 34, seal, 62)
			heart(c, 250, 330, 26, seal, 63)
			c.sparkle(990, 470, 14, ink)
			c.sparkle(220, 520, 12, ink)
		}),
	}
}

func calendar(c *canvas, x, y, w, h float64, seed int) {
	c.add(`<rect x="%s" y="%s" width="%s" height="%s" rx="10" fill="%s" opacity=".12"/>`, n(x+14), n(y+18), n(w), n(h), shadow)
	c.box(x, y, w, h, seed, paper, ink, 7)
	c.path(hand.Shape(rect(x, y, w, h*.26), seed+1, 1.4, 22, 2), seal, ink, 7, "")
	for _, rx := range []float64{x + w*.28, x + w*.72} {
		c.path(hand.Line([]hand.Pt{{X: rx, Y: y - 26}, {X: rx, Y: y + 22}}, seed+int(rx), .4, 5, 0, 2), "none", ink, 12, "")
	}
	c.text(x+w/2, y+h*.19, 46, 700, "middle", paper, "enero")
	c.text(x+w/2, y+h*.8, 190, 700, "middle", ink, "6")
	c.star(x+w*.82, y+h*.42, 22, 12, crown, 5)
}

func balloon(c *canvas, cx, cy, r float64, fill string, seed int) {
	c.path(hand.Wobbly([]hand.Pt{{X: cx, Y: cy + r*1.18}, {X: cx - r*.2, Y: cy + r*1.8}, {X: cx + r*.1, Y: cy + r*2.4}, {X: cx - r*.1, Y: cy + r*3}}, seed, 1, 3, 2), "none", ink, 5, "")
	c.path(hand.Ellipse(cx, cy, r*.86, r*1.1, seed, 0, r*.04, 12, 2), fill, ink, 7, "")
	c.path(hand.Shape([]hand.Pt{{X: cx - r*.16, Y: cy + r*1.25}, {X: cx + r*.16, Y: cy + r*1.25}, {X: cx, Y: cy + r*1.08}}, seed+1, .5, 6, 2), fill, ink, 6, "")
	c.add(`<path d="M%s %s q%s %s %s %s" fill="none" stroke="%s" stroke-width="8" stroke-linecap="round" opacity=".7"/>`,
		n(cx-r*.45), n(cy-r*.2), n(r*.05), n(-r*.4), n(r*.35), n(-r*.55), paper)
}

// bell is the reminder: a Corona bell with ringing marks.
func bell(c *canvas, cx, cy, s float64, seed int) {
	c.add(`<g transform="rotate(14 %s %s)">`, n(cx), n(cy))
	body := []hand.Pt{
		{X: cx - s*.95, Y: cy + s*.75}, {X: cx - s*.7, Y: cy + s*.45}, {X: cx - s*.65, Y: cy - s*.2},
		{X: cx - s*.4, Y: cy - s*.75}, {X: cx, Y: cy - s*.9}, {X: cx + s*.4, Y: cy - s*.75},
		{X: cx + s*.65, Y: cy - s*.2}, {X: cx + s*.7, Y: cy + s*.45}, {X: cx + s*.95, Y: cy + s*.75},
	}
	c.path(hand.Catmull(body, true, 2), crown, ink, 7, "")
	c.path(hand.Ellipse(cx, cy+s*.95, s*.2, s*.18, seed, 0, 1, 8, 2), seal, ink, 6, "")
	c.path(hand.Ellipse(cx, cy-s*1.02, s*.12, s*.12, seed+1, 0, .5, 8, 2), crown, ink, 6, "")
	c.add(`</g>`)
	for _, sgn := range []float64{-1, 1} {
		for k, r := range []float64{1.35, 1.7} {
			x0, x1 := cx+sgn*s*r, cx+sgn*s*(r+.12)
			c.path(hand.Line([]hand.Pt{{X: x0, Y: cy - s*.45 + float64(k)*s*.05}, {X: x1, Y: cy - s*.75 + float64(k)*s*.05}}, seed+k, .4, 5, 0, 2), "none", ink, 6, "")
		}
	}
}

func heart(c *canvas, cx, cy, s float64, fill string, seed int) {
	d := fmt.Sprintf("M%s %s C%s %s %s %s %s %s C%s %s %s %s %s %s Z",
		n(cx), n(cy+s), n(cx-s*1.6), n(cy), n(cx-s*.8), n(cy-s*1.2), n(cx), n(cy-s*.45),
		n(cx+s*.8), n(cy-s*1.2), n(cx+s*1.6), n(cy), n(cx), n(cy+s))
	_ = seed
	c.path(d, fill, ink, s*.18, "")
}

// tag is a hanging price tag that reads "0 €".
func tag(c *canvas, cx, cy float64, seed int) {
	c.add(`<g transform="rotate(-8 %s %s)">`, n(cx), n(cy))
	w, h := 400.0, 250.0
	x, y := cx-w/2+30, cy-h/2
	pts := []hand.Pt{{X: x, Y: y}, {X: x + w, Y: y}, {X: x + w, Y: y + h}, {X: x, Y: y + h}, {X: x - 70, Y: y + h/2}}
	c.path(hand.Shape([]hand.Pt{{X: x + 14, Y: y + 18}, {X: x + w + 14, Y: y + 18}, {X: x + w + 14, Y: y + h + 18}, {X: x + 14, Y: y + h + 18}, {X: x - 56, Y: y + h/2 + 18}}, seed+9, 1, 22, 2), shadow, "none", 0, `opacity=".12"`)
	c.path(hand.Shape(pts, seed, 1.5, 22, 2), crown, ink, 8, "")
	c.path(hand.Ellipse(x-10, y+h/2, 20, 20, seed+1, 0, 1, 10, 2), paper, ink, 7, "")
	c.path(hand.Wobbly([]hand.Pt{{X: x - 10, Y: y + h/2}, {X: x - 90, Y: y + h/2 - 90}, {X: x - 170, Y: y + h/2 - 110}}, seed+2, 3, 3, 2), "none", ink, 6, "")
	c.text(x+w/2+5, y+h/2+62, 180, 700, "middle", ink, "0 €")
	c.add(`</g>`)
}

func pasos() *canvas {
	c := newCanvas(2400, 900)
	xs := []float64{430, 1200, 1970}
	cy := 400.0
	tints := []string{crownTint, inkTint, sealTint}
	labels := []string{"Crea tu familia", "Escribe tu carta", "Reservad en secreto"}
	// path between the stations
	c.arrow([]hand.Pt{{X: xs[0] + 270, Y: cy - 20}, {X: (xs[0] + xs[1]) / 2, Y: cy - 140}, {X: xs[1] - 275, Y: cy - 30}}, 71, ink, 12, true)
	c.arrow([]hand.Pt{{X: xs[1] + 270, Y: cy - 20}, {X: (xs[1] + xs[2]) / 2, Y: cy - 140}, {X: xs[2] - 275, Y: cy - 30}}, 72, ink, 12, true)
	for i, x := range xs {
		c.blob(x, cy, 245, 80+i, tints[i])
	}
	// 1: the family house with its people
	c.illustration("sin-familia", xs[0], cy-10, 500)
	// 2: the letter
	c.letter(xs[1]-150, cy-185, 300, 360, 33, -3, "", []wish{
		{"deseo-estrella", "", false}, {"enlace", "", false}, {"nota", "", false},
	}, 100, 46)
	c.sticker("corona", xs[1]+150, cy-170, 150, 14)
	// 3: the gift, reserved quietly
	c.sticker("regalo", xs[2]+10, cy+10, 330, -4)
	c.stamp(xs[2]+130, cy-110, 60, 44)
	c.face(xs[2]-160, cy+120, 70, "dormido", crown, 45)
	for i, x := range xs {
		bx, by := x-205, cy-205
		c.path(hand.Blob(bx, by, 52, 9, 3, 90+i, 2), crown, ink, 7, "")
		c.text(bx, by+24, 66, 700, "middle", ink, fmt.Sprint(i+1))
		c.text(x, 785, 60, 700, "middle", ink, labels[i])
	}
	c.sparkle(820, 560, 16, ink)
	c.sparkle(1590, 580, 16, ink)
	c.sparkle(120, 150, 14, ink)
	c.sparkle(2300, 200, 14, ink)
	c.dot(2290, 640, 8, seal)
	c.dot(100, 660, 8, seal)
	return c
}

func sorpresa() *canvas {
	c := newCanvas(2400, 900)
	ws := func(res bool) []wish {
		return []wish{
			{"deseo-estrella", "Bici roja", res},
			{"deseo-estrella", "Cuentos de dragones", false},
			{"deseo-estrella", "Patines", res},
		}
	}
	// Two mirrored letters: the same wishes, seen by the owner (no marks) and
	// by the family (red "reserved" seals). Headings sit centred above each
	// letter and the people peek over its outer top corner.
	const lw, lh, ly = 640.0, 390.0, 330.0
	lx, rx := 250.0, 2400-250-lw
	// left: the owner, eyes closed
	c.blob(lx+lw/2, 520, 390, 121, crownTint)
	c.text(lx+lw/2, 220, 60, 700, "middle", ink, "Lo que ves tú")
	c.underline(lx+lw/2, 244, 300, 126)
	c.letter(lx, ly, lw, lh, 34, -1.5, "", ws(false), 112, 46)
	c.face(lx-30, ly+15, 82, "dormido", crown, 122)
	// right: the family, eyes wide open
	c.blob(rx+lw/2, 520, 390, 123, sealTint)
	c.text(rx+lw/2, 220, 60, 700, "middle", ink, "Lo que ve la familia")
	c.underline(rx+lw/2, 244, 460, 127)
	c.letter(rx, ly, lw, lh, 35, 1.5, "", ws(true), 112, 46)
	c.face(rx+lw+40, ly+30, 82, "madre", seal, 124)
	c.face(rx+lw+135, ly+140, 58, "nino", crown, 125)
	// the hush in the middle
	c.sticker("estrella", 1200, 520, 160, -8)
	c.sparkle(1200, 330, 16, ink)
	c.sparkle(1180, 740, 14, ink)
	c.dot(110, 150, 8, seal)
	c.dot(2290, 820, 8, seal)
	c.sparkle(2300, 150, 14, ink)
	c.sparkle(100, 780, 14, ink)
	return c
}

// ---------------------------------------------------------------------------
// Output

func fontconfig() []string {
	dir, err := os.MkdirTemp("", "familista-readme-fc")
	if err != nil {
		log.Fatal(err)
	}
	fonts, _ := filepath.Abs(filepath.Join(root, "brand/fonts"))
	conf := filepath.Join(dir, "fonts.conf")
	xml := fmt.Sprintf(`<?xml version="1.0"?><!DOCTYPE fontconfig SYSTEM "fonts.dtd"><fontconfig><dir>%s</dir><cachedir>%s</cachedir></fontconfig>`, fonts, filepath.Join(dir, "cache"))
	if err := os.WriteFile(conf, []byte(xml), 0o644); err != nil {
		log.Fatal(err)
	}
	return append(os.Environ(), "FONTCONFIG_FILE="+conf, "PANGOCAIRO_BACKEND=fc")
}

func main() {
	flag.StringVar(&root, "root", ".", "repository root")
	flag.Parse()
	out := filepath.Join(root, "docs/readme")
	if err := os.MkdirAll(out, 0o755); err != nil {
		log.Fatal(err)
	}
	env := fontconfig()
	images := cards()
	images["hero"] = hero()
	images["como-funciona"] = pasos()
	images["sorpresa"] = sorpresa()
	_, haveOxi := exec.LookPath("oxipng")
	for name, c := range images {
		svg := filepath.Join(out, name+".svg")
		png := filepath.Join(out, name+".png")
		if err := os.WriteFile(svg, []byte(c.svg()), 0o644); err != nil {
			log.Fatal(err)
		}
		cmd := exec.Command("rsvg-convert", svg, "-o", png)
		cmd.Env = env
		if b, err := cmd.CombinedOutput(); err != nil {
			log.Fatalf("rsvg-convert %s: %v: %s", name, err, b)
		}
		if haveOxi == nil {
			if b, err := exec.Command("oxipng", "-o", "4", "--strip", "safe", "-q", png).CombinedOutput(); err != nil {
				log.Fatalf("oxipng %s: %v: %s", name, err, b)
			}
		}
		fmt.Println("wrote", png)
	}
}
