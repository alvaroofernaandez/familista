package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	h "github.com/alvaroofernaandez/familista/brand/tools/hand"
)

// ui holds the app surface colours from brand/tokens for each wallpaper theme.
type ui struct{ surface, border, text, muted, button, buttonText string }

var uis = map[string]ui{
	"light": {"#FFFFFF", "#D8D4CA", "#132652", "#D8D4CA", h.Ink, h.Paper},
	"dark":  {"#132652", "#203976", "#F8F4EC", "#4567AC", h.Crown, themes[1].ground},
	"hc":    {"#FFFFFF", "#081431", "#081431", "#7B7770", "#081431", "#FFFFFF"},
}

const (
	headFont = `font-family="Gluten, sans-serif" font-weight="600"`
	bodyFont = `font-family="Helvetica, Arial, sans-serif" font-weight="700"`
)

type mockup struct {
	b  strings.Builder
	c  ui
	u  float64 // CSS px to canvas units
	th theme
}

func (m *mockup) card(x, y, w, hh float64) {
	fmt.Fprintf(&m.b, `<rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="%s" stroke="%s" stroke-width="%s"/>`,
		n(x), n(y), n(w), n(hh), n(16*m.u), m.c.surface, m.c.border, n(1.5*m.u))
}

func (m *mockup) bar(x, y, w float64) {
	fmt.Fprintf(&m.b, `<rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="%s"/>`, n(x), n(y), n(w), n(10*m.u), n(5*m.u), m.c.muted)
}

func (m *mockup) text(x, y, size float64, anchor, font, col, s string) {
	fmt.Fprintf(&m.b, `<text x="%s" y="%s" font-size="%s" text-anchor="%s" %s fill="%s">%s</text>`, n(x), n(y), n(size*m.u), anchor, font, col, s)
}

func (m *mockup) button(x, y, w float64, label string) {
	fmt.Fprintf(&m.b, `<rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="%s"/>`, n(x), n(y), n(w), n(44*m.u), n(22*m.u), m.c.button)
	m.text(x+w/2, y+28*m.u, 16, "middle", bodyFont, m.c.buttonText, label)
}

func (m *mockup) input(x, y, w float64) {
	m.bar(x, y, 90*m.u)
	fmt.Fprintf(&m.b, `<rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="none" stroke="%s" stroke-width="%s"/>`,
		n(x), n(y+18*m.u), n(w), n(44*m.u), n(10*m.u), m.c.border, n(1.5*m.u))
}

// mock draws, in canvas units, the kind of UI each screen holds inside its safe zone.
func mock(s screen, t theme, f format, illu string) string {
	m := &mockup{c: uis[t.name], th: t, u: 1}
	if f.name == "mobile" {
		m.u = 2.4
	}
	u := m.u
	r := s.safe(f)
	cx := r.X + r.W/2
	center := func(w, hh float64) (float64, float64) { return cx - w/2, r.Y + (r.H-hh)/2 }
	switch s.name {
	case "acceso", "invitacion":
		w, hh := 420*u, 470*u
		if f.name == "mobile" {
			w = r.W - 32*u
		}
		x, y := center(w, hh)
		m.card(x, y, w, hh)
		p := 32 * u
		title, btn := "Familista", "Entrar"
		if s.name == "invitacion" {
			title, btn = "Te esperan en casa", "Unirme a la familia"
		}
		m.text(cx, y+70*u, 30, "middle", headFont, m.c.text, title)
		m.bar(cx-110*u, y+100*u, 220*u)
		m.input(x+p, y+150*u, w-2*p)
		m.input(x+p, y+240*u, w-2*p)
		m.button(x+p, y+hh-80*u, w-2*p, btn)
	case "inicio", "carta", "ajustes", "familia", "perfil", "sugerencias", "ocasiones", "navidad", "cumpleanos", "boda", "bebe", "amigo-invisible":
		p := 24 * u
		title := map[string]string{"inicio": "Nuestra familia", "carta": "La carta de Lucía", "ajustes": "Ajustes", "familia": "Tu familia", "perfil": "Tu perfil", "sugerencias": "Sugerencias", "ocasiones": "Ocasiones", "navidad": "Felices fiestas", "cumpleanos": "Tu cumpleaños", "boda": "La boda", "bebe": "Ya viene el bebé", "amigo-invisible": "Amigo invisible"}[s.name]
		m.text(r.X+p, r.Y+56*u, 36, "start", headFont, m.c.text, title)
		m.bar(r.X+p, r.Y+80*u, 260*u)
		y := r.Y + 120*u
		cols, rows, ch := 3, 2, 180*u
		switch {
		case s.name == "carta":
			cols, rows, ch = 1, 5, 84*u
		case s.name == "ajustes":
			cols, rows, ch = 1, 1, 330*u
		}
		if f.name == "mobile" && s.name == "inicio" {
			cols, rows, ch = 1, 4, 140*u
		}
		if f.name == "mobile" && s.name == "carta" {
			rows = 6
		}
		g := 16 * u
		cw := (r.W - 2*p - float64(cols-1)*g) / float64(cols)
		if s.name != "inicio" && f.name == "desktop" {
			cw = 900
		}
		for i := 0; i < rows*cols; i++ {
			x := r.X + p + float64(i%cols)*(cw+g)
			yy := y + float64(i/cols)*(ch+g)
			if yy+ch > r.Y+r.H {
				break
			}
			m.card(x, yy, cw, ch)
			switch s.name {
			case "inicio":
				fmt.Fprintf(&m.b, `<circle cx="%s" cy="%s" r="%s" fill="%s"/>`, n(x+52*u), n(yy+56*u), n(28*u), t.gold)
				m.text(x+96*u, yy+64*u, 20, "start", bodyFont, m.c.text, []string{"Mamá", "Papá", "Lucía", "Abuela", "Tío Juan", "Pablo"}[i%6])
				m.bar(x+24*u, yy+108*u, cw*.6)
				m.bar(x+24*u, yy+132*u, cw*.4)
			case "carta":
				m.text(x+24*u, yy+38*u, 18, "start", bodyFont, m.c.text, []string{"Bufanda de lana", "Un libro de cuentos", "Puzle de 1000 piezas", "Taza con su nombre", "Calcetines de rayas", "Entradas al teatro"}[i%6])
				m.bar(x+24*u, yy+56*u, cw*.45)
			case "ajustes":
				for j := 0; j < 5; j++ {
					ry := yy + 30*u + float64(j)*60*u
					m.text(x+24*u, ry+12*u, 17, "start", bodyFont, m.c.text, []string{"Nombre", "Tema", "Contraste alto", "Avisos", "Salir de la familia"}[j])
					m.bar(x+cw-140*u, ry, 110*u)
				}
			}
		}
	case "vacio":
		iw, ih := 320*u, 240*u
		x, y := center(iw, ih+200*u)
		fmt.Fprintf(&m.b, `<image href="%s" x="%s" y="%s" width="%s" height="%s"/>`, illu, n(x), n(y), n(iw), n(ih))
		m.text(cx, y+ih+48*u, 28, "middle", headFont, m.c.text, "Esta página se ha perdido")
		m.bar(cx-150*u, y+ih+72*u, 300*u)
		m.button(cx-120*u, y+ih+110*u, 240*u, "Volver al inicio")
	}
	// The content-safe zone, dashed, so reviewers can see it.
	fmt.Fprintf(&m.b, `<rect x="%s" y="%s" width="%s" height="%s" fill="none" stroke="%s" stroke-width="%s" stroke-dasharray="%s" opacity=".7"/>`,
		n(r.X), n(r.Y), n(r.W), n(r.H), h.Seal, n(2*u), n(12*u))
	return m.b.String()
}

// writeSheet lays out every wallpaper with its mock UI and renders the PNG.
func writeSheet(tmp, out string) {
	brand := filepath.Dir(filepath.Clean(out))
	for _, v := range []string{"no-encontrado.svg", "no-encontrado-dark.svg"} {
		data, err := os.ReadFile(filepath.Join(brand, "illustrations", v))
		must(err)
		must(os.WriteFile(filepath.Join(tmp, v), data, 0o644))
	}
	const (
		dw, dh = 576.0, 324.0
		mw     = 150.0
		gap    = 24.0
		left   = 40.0
		head   = 110.0
		rowH   = 28 + dh + 40
	)
	W := left*2 + 3*dw + 3*mw + 5*gap
	H := head + float64(len(allScreens()))*rowH
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s">`, n(W), n(H), n(W), n(H))
	fmt.Fprintf(&b, `<rect width="100%%" height="100%%" fill="#ECE7DE"/>`)
	fmt.Fprintf(&b, `<text x="%s" y="58" font-size="34" %s fill="%s">Familista · fondos de pantalla</text>`, n(left), headFont, h.Night)
	fmt.Fprintf(&b, `<text x="%s" y="90" font-size="16" %s fill="#5E5A54">claro · oscuro · alto contraste, escritorio 1920×1080 y móvil 1080×2340 · línea discontinua en lacre = zona segura · tarjetas = UI simulada</text>`, n(left), bodyFont)
	for i, s := range allScreens() {
		y := head + float64(i)*rowH
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="20" %s fill="%s">%s</text>`, n(left), n(y+20), bodyFont, h.Night, s.name)
		x := left
		for _, f := range formats {
			tw, sc := dw, dw/f.W
			if f.name == "mobile" {
				tw, sc = mw, mw/f.W
			}
			th := f.H * sc
			for _, t := range themes {
				illu := "no-encontrado.svg"
				if t.name == "dark" {
					illu = "no-encontrado-dark.svg"
				}
				name := fileName(s, t, f)
				id := "c" + strings.ReplaceAll(name, "-", "")
				ty := y + 28
				fmt.Fprintf(&b, `<clipPath id="%s"><rect x="%s" y="%s" width="%s" height="%s" rx="8"/></clipPath><g clip-path="url(#%s)">`, id, n(x), n(ty), n(tw), n(th), id)
				fmt.Fprintf(&b, `<image href="%s.png" x="%s" y="%s" width="%s" height="%s" preserveAspectRatio="none"/>`, name, n(x), n(ty), n(tw), n(th))
				fmt.Fprintf(&b, `<g transform="translate(%s %s) scale(%s)">%s</g></g>`, n(x), n(ty), h.Num(sc, 5), mock(s, t, f, illu))
				fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="8" fill="none" stroke="#BBB7AE"/>`, n(x), n(ty), n(tw), n(th))
				fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="12" %s fill="#7B7770">%s</text>`, n(x), n(ty+th+16), bodyFont, t.name)
				x += tw + gap
			}
		}
	}
	b.WriteString("</svg>\n")
	sheetSVG := filepath.Join(tmp, "sheet.svg")
	must(os.WriteFile(sheetSVG, []byte(b.String()), 0o644))
	fonts, err := filepath.Abs(filepath.Join(brand, "fonts"))
	must(err)
	conf := filepath.Join(tmp, "fonts.conf")
	must(os.WriteFile(conf, []byte(`<?xml version="1.0"?><!DOCTYPE fontconfig SYSTEM "fonts.dtd"><fontconfig><dir>`+fonts+`</dir><include ignore_missing="yes">/opt/homebrew/etc/fonts/fonts.conf</include><include ignore_missing="yes">/etc/fonts/fonts.conf</include></fontconfig>`), 0o644))
	png := filepath.Join(out, "wallpapers-sheet.png")
	cmd := exec.Command("rsvg-convert", "-o", png, sheetSVG)
	// Effective where Pango uses fontconfig (Linux); on macOS Pango uses CoreText and falls back to sans.
	cmd.Env = append(os.Environ(), "FONTCONFIG_FILE="+conf)
	cmd.Stderr = os.Stderr
	must(cmd.Run())
	run("oxipng", "-o", "3", "--strip", "safe", "-q", png)
}
