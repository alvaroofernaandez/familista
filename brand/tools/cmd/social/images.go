package main

import (
	"github.com/alvaroofernaandez/familista/brand/tools/hand"
	"github.com/alvaroofernaandez/familista/brand/tools/scene"
	"github.com/alvaroofernaandez/familista/brand/tools/tokens"
)

const (
	ink   = scene.Ink
	crown = scene.Crown
	seal  = scene.Seal
	paper = scene.Paper
)

// image is one output file: name without extension, canvas builder and PNG zoom.
type image struct {
	name  string
	zoom  int
	build func() *scene.Canvas
}

// Sample names of the example cards. The templates keep the placeholder.
const (
	sampleFamily = "Ruiz"
	samplePerson = "Lucía"
	placeholder  = "Nombre"
)

func images() []image {
	return []image{
		{"og-default", 1, ogDefault},
		{"og-invitacion", 1, func() *scene.Canvas { return ogInvite(sampleFamily, false) }},
		{"og-invitacion-plantilla", 1, func() *scene.Canvas { return ogInvite(placeholder, true) }},
		{"og-carta", 1, func() *scene.Canvas { return ogCarta(samplePerson, false) }},
		{"og-carta-plantilla", 1, func() *scene.Canvas { return ogCarta(placeholder, true) }},
		{"lanzamiento-1080x1080", 1, launchSquare},
		{"lanzamiento-1080x1920", 1, launchStory},
		{"lanzamiento-1600x900", 1, launchWide},
		{"landing-escritorio", 1, landingDesktop},
		{"landing-movil", 2, landingMobile},
	}
}

// darkGround is the dark background token, the single source of the night colour.
func darkGround() string {
	tk, _, err := tokens.Load()
	if err != nil {
		panic(err)
	}
	g, err := tk.Hex("theme", "dark", "bg")
	if err != nil {
		panic(err)
	}
	return g
}

func canvas(w, h int, bg string) *scene.Canvas {
	c := scene.NewCanvas(w, h)
	c.Bg, c.Square = bg, true
	return c
}

// fit shrinks size so that s (Gluten, about .56 em per character) stays within maxW.
func fit(s string, size, maxW float64) float64 {
	if w := float64(len([]rune(s))) * size * .56; w > maxW {
		return size * maxW / w
	}
	return size
}

// headline sets lines left, centre or right of x, lineH apart, starting at baseline y.
func headline(c *scene.Canvas, lines []string, x, y, size, lineH float64, anchor, fill string) {
	for i, l := range lines {
		c.Text(x, y+float64(i)*lineH, size, 700, anchor, fill, l)
	}
}

// button is a hand-drawn rounded call to action centred on (cx, cy).
func button(c *scene.Canvas, cx, cy, w, h, size float64, label string, primary bool, seed int, onDark bool) {
	x, y := cx-w/2, cy-h/2
	fill, stroke, txt := ink, ink, paper
	switch {
	case !primary && onDark:
		fill, stroke, txt = "none", paper, paper
	case !primary:
		fill, stroke, txt = "none", ink, ink
	case onDark:
		fill, stroke, txt = crown, crown, "#081431"
	}
	if primary {
		c.Add(`<rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="%s" opacity=".14"/>`, scene.N(x+5), scene.N(y+7), scene.N(w), scene.N(h), scene.N(h/2), "#000")
	}
	c.Path(hand.Shape(scene.Rect(x, y, w, h), seed, 1.2, 18, 2), fill, stroke, 4, "")
	c.Text(cx, cy+size*.34, size, 700, "middle", txt, label)
}

// wishes used by the letter in the cards.
var (
	wishesCarta = []scene.Wish{
		{Icon: "deseo-estrella", Label: "Bici roja"},
		{Icon: "regalo", Label: "Un libro"},
		{Icon: "enlace", Label: "Zapatillas"},
		{Icon: "nota", Label: "Puzle"},
	}
	wishesHero = []scene.Wish{
		{Icon: "deseo-estrella"}, {Icon: "regalo", Reserved: true}, {Icon: "enlace"}, {Icon: "nota", Reserved: true},
	}
)

// letterScaled draws a letter of visual width w, with the strokes of a letter w/s wide
// shrunk by s, so small mocks keep line weights in proportion.
func letterScaled(c *scene.Canvas, x, y, w, s, rot float64, seed int, ws []scene.Wish) {
	c.Add(`<g transform="translate(%s %s) scale(%s)">`, scene.N(x), scene.N(y), scene.N(s))
	letter(c, 0, 0, w/s, rot, seed, "", ws)
	c.Add(`</g>`)
}

// letter draws a letter w wide at (x, y) whose height follows the number of rows.
// It returns the height drawn.
func letter(c *scene.Canvas, x, y, w, rot float64, seed int, heading string, ws []scene.Wish) float64 {
	fs := w * .105
	row := fs * 2.2
	top := 46.0
	if heading != "" {
		top = fs * 2.6
	}
	h := top + float64(len(ws))*row + 26
	c.Letter(x, y, w, h, seed, rot, heading, ws, row, fs)
	return h
}

func sparkles(c *scene.Canvas, s float64, color string, pts ...[2]float64) {
	for _, p := range pts {
		c.Sparkle(p[0], p[1], s, color)
	}
}

// seed is stable per name, so the same name always gives the same bytes.
func seedOf(name string) int { return hand.SeedOf(name) }

// ---------------------------------------------------------------------------
// Open Graph, 1200 x 630

func ogDefault() *scene.Canvas {
	c := canvas(1200, 630, paper)
	c.Blob(930, 330, 260, 11, scene.CrownTint)
	c.Place("brand/logo/kit/svg/horizontal.svg", 70, 86, 560, 0, "")
	headline(c, []string{"La carta de deseos", "de toda la familia"}, 74, 330, 62, 76, "start", ink)
	c.Underline(74+250, 330+76+14, 470, 5)
	c.Text(74, 520, 28, 500, "start", ink, "Gratis y con la sorpresa bien guardada")
	letter(c, 760, 120, 330, 4, 31, "", wishesHero)
	c.Sticker("corona", 1085, 150, 150, 12)
	c.Sticker("regalo", 760, 500, 130, -10)
	c.Sticker("estrella", 1090, 500, 120, 14)
	sparkles(c, 13, ink, [2]float64{690, 90}, [2]float64{1130, 330}, [2]float64{660, 430})
	c.Dot(1110, 590, 7, seal)
	c.Dot(660, 40, 7, seal)
	return c
}

func ogInvite(name string, template bool) *scene.Canvas {
	c := canvas(1200, 630, darkGround())
	c.Blob(930, 330, 250, 21, "#132652")
	c.Place("brand/logo/kit/svg/horizontal-reversed.svg", 70, 56, 330, 0, "")
	c.Text(74, 250, 54, 600, "start", paper, "Te han invitado")
	c.Text(74, 318, 54, 600, "start", paper, "a la familia")
	size := fit(name, 120, 560)
	c.Underline(74+float64(len([]rune(name)))*size*.25, 428+size*.14, float64(len([]rune(name)))*size*.52, seedOf(name))
	nameText(c, 74, 428, size, "start", crown, name, template)
	c.Text(74, 540, 32, 500, "start", "#D3E2F7", "Entra y escribe tu carta")
	c.Illustration("sin-familia-dark", 900, 330, 470)
	c.Sticker("corona", 1100, 120, 130, 12)
	sparkles(c, 13, paper, [2]float64{690, 110}, [2]float64{1120, 520}, [2]float64{700, 520})
	c.Dot(1130, 250, 7, seal)
	return c
}

func ogCarta(name string, template bool) *scene.Canvas {
	c := canvas(1200, 630, paper)
	c.Blob(930, 320, 255, 41, scene.InkTint)
	c.Place("brand/logo/kit/svg/horizontal.svg", 70, 56, 330, 0, "")
	c.Text(74, 250, 54, 600, "start", ink, "La carta de")
	size := fit(name, 130, 560)
	c.Underline(74+float64(len([]rune(name)))*size*.25, 388+size*.14, float64(len([]rune(name)))*size*.52, seedOf(name))
	nameText(c, 74, 388, size, "start", ink, name, template)
	c.Text(74, 520, 32, 500, "start", ink, "Mira qué le haría ilusión")
	letter(c, 730, 80, 350, -4, seedOf(name), "", wishesCarta)
	c.Sticker("estrella", 1090, 130, 130, 14)
	c.Sticker("regalo", 760, 520, 120, -10)
	c.Sticker("corona", 1090, 500, 120, 8)
	sparkles(c, 13, ink, [2]float64{680, 80}, [2]float64{1130, 330})
	c.Dot(1140, 590, 7, seal)
	return c
}

// nameText sets the personalised name. In a template it stays live text with
// id="nombre" so a server can swap it before rasterising (the rasteriser needs
// Gluten); everywhere else it is outlined like the rest of the text.
func nameText(c *scene.Canvas, x, y, size float64, anchor, fill, name string, template bool) {
	if !template {
		c.Text(x, y, size, 700, anchor, fill, name)
		return
	}
	id := ` id="nombre"`
	c.Add(`<text%s x="%s" y="%s" font-family="Gluten" font-size="%s" font-weight="700" text-anchor="%s" fill="%s">%s</text>`,
		id, scene.N(x), scene.N(y), scene.N(size), anchor, fill, scene.Esc(name))
}

// ---------------------------------------------------------------------------
// Launch formats

func launchSquare() *scene.Canvas {
	c := canvas(1080, 1080, paper)
	c.Blob(540, 640, 400, 51, scene.CrownTint)
	c.Place("brand/logo/kit/svg/horizontal.svg", 540-260, 70, 520, 0, "")
	headline(c, []string{"Ya está aquí"}, 540, 330, 82, 0, "middle", ink)
	c.Underline(540, 345, 480, 3)
	c.Text(540, 410, 36, 500, "middle", ink, "La carta de deseos de toda la familia")
	letter(c, 340, 470, 400, -3, 61, "", wishesHero)
	c.Sticker("corona", 800, 560, 190, 14)
	c.Sticker("estrella", 240, 640, 160, -12)
	c.Sticker("regalo", 820, 880, 170, -8)
	c.Sticker("roscon", 250, 900, 190, 8)
	sparkles(c, 16, ink, [2]float64{140, 480}, [2]float64{950, 420}, [2]float64{540, 1040})
	c.Dot(100, 300, 8, seal)
	c.Dot(985, 700, 8, seal)
	return c
}

func launchStory() *scene.Canvas {
	c := canvas(1080, 1920, darkGround())
	c.Blob(540, 1010, 460, 71, "#132652")
	c.Place("brand/logo/kit/svg/stacked-reversed.svg", 540-190, 150, 380, 0, "")
	headline(c, []string{"La carta de deseos", "de toda la familia"}, 540, 640, 76, 96, "middle", paper)
	c.Underline(540, 752, 640, 9)
	c.Text(540, 830, 38, 500, "middle", "#D3E2F7", "Cada uno escribe la suya.")
	c.Text(540, 880, 38, 500, "middle", "#D3E2F7", "La familia reserva en secreto.")
	letter(c, 320, 960, 440, 3, 81, "", wishesHero)
	c.Sticker("corona", 830, 1050, 200, 12)
	c.Sticker("estrella", 220, 1120, 170, -14)
	c.Sticker("regalo", 800, 1450, 190, -8)
	c.Sticker("camello", 250, 1500, 280, -6)
	button(c, 540, 1740, 520, 110, 44, "Crea tu carta", true, 13, true)
	sparkles(c, 16, paper, [2]float64{110, 560}, [2]float64{980, 520}, [2]float64{110, 1360}, [2]float64{960, 1280})
	c.Dot(90, 860, 9, seal)
	c.Dot(1000, 880, 9, seal)
	return c
}

func launchWide() *scene.Canvas {
	c := canvas(1600, 900, paper)
	c.Blob(1180, 460, 380, 91, scene.CrownTint)
	c.Place("brand/logo/kit/svg/horizontal.svg", 110, 110, 560, 0, "")
	headline(c, []string{"Ya está aquí", "Familista"}, 114, 400, 88, 106, "start", ink)
	c.Underline(114+190, 400+106+14, 380, 4)
	c.Text(114, 700, 34, 500, "start", ink, "La carta de deseos de toda la familia")
	c.Text(114, 750, 34, 500, "start", ink, "Gratis y con la sorpresa bien guardada")
	letter(c, 960, 190, 420, 4, 101, "", wishesHero)
	c.Sticker("corona", 1420, 220, 200, 12)
	c.Sticker("regalo", 990, 770, 160, -10)
	c.Sticker("estrella", 1450, 700, 160, 14)
	sparkles(c, 15, ink, [2]float64{850, 140}, [2]float64{1520, 480}, [2]float64{860, 520})
	c.Dot(1540, 120, 8, seal)
	c.Dot(800, 820, 8, seal)
	return c
}

// ---------------------------------------------------------------------------
// Landing hero layouts

func landingDesktop() *scene.Canvas {
	c := canvas(1440, 900, paper)
	c.Blob(1090, 470, 340, 111, scene.CrownTint)
	// navigation
	c.Place("brand/logo/kit/svg/horizontal.svg", 80, 36, 230, 0, "")
	c.Text(810, 88, 24, 500, "start", ink, "Cómo funciona")
	c.Text(1030, 88, 24, 500, "start", ink, "Preguntas")
	button(c, 1300, 78, 150, 56, 24, "Entrar", false, 15, false)
	// hero copy
	headline(c, []string{"La carta de deseos", "de toda la familia"}, 84, 330, 70, 86, "start", ink)
	c.Underline(84+345, 330+86+14, 640, 6)
	c.Text(84, 548, 29, 500, "start", ink, "Cada uno escribe su carta y la familia")
	c.Text(84, 590, 29, 500, "start", ink, "reserva los regalos en secreto.")
	button(c, 84+160, 700, 320, 80, 30, "Crear mi carta", true, 17, false)
	button(c, 84+160+380, 700, 290, 80, 28, "Cómo funciona", false, 19, false)
	c.Text(84, 806, 24, 500, "start", "#5E7FBB", "Gratis · Para toda la familia · Sorpresa protegida")
	// scene
	letter(c, 890, 190, 370, 3, 121, "", wishesHero)
	c.Sticker("corona", 1300, 210, 190, 12)
	c.Sticker("regalo", 880, 700, 160, -10)
	c.Sticker("estrella", 1330, 700, 150, 14)
	c.Sticker("roscon", 1330, 460, 150, 8)
	sparkles(c, 14, ink, [2]float64{810, 220}, [2]float64{1400, 560}, [2]float64{820, 500})
	c.Dot(1390, 160, 7, seal)
	c.Dot(760, 840, 7, seal)
	return c
}

func landingMobile() *scene.Canvas {
	c := canvas(390, 844, paper)
	c.Blob(195, 640, 190, 131, scene.CrownTint)
	c.Place("brand/logo/kit/svg/horizontal.svg", 20, 22, 150, 0, "")
	c.Icon("menu", 350, 44, 30, ink)
	headline(c, []string{"La carta de deseos", "de toda la familia"}, 195, 150, 31, 40, "middle", ink)
	c.Underline(195, 150+42+10, 250, 7)
	c.Text(195, 262, 17, 500, "middle", ink, "Cada uno escribe su carta y la familia")
	c.Text(195, 286, 17, 500, "middle", ink, "reserva los regalos en secreto.")
	button(c, 195, 346, 330, 56, 20, "Crear mi carta", true, 23, false)
	button(c, 195, 422, 330, 52, 18, "Cómo funciona", false, 25, false)
	letterScaled(c, 85, 495, 220, .5, 3, 141, wishesHero)
	c.Sticker("corona", 300, 530, 80, 12)
	c.Sticker("estrella", 70, 600, 70, -14)
	c.Sticker("regalo", 305, 750, 72, -8)
	sparkles(c, 7, ink, [2]float64{40, 500}, [2]float64{350, 640}, [2]float64{50, 770})
	c.Dot(345, 480, 4, seal)
	return c
}
