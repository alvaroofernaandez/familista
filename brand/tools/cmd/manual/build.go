package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/alvaroofernaandez/familista/brand/tools/tokens"
)

//go:embed manual.tmpl
var tmplSrc string

//go:embed manual.css
var manualCSS string

// Step is one swatch of a colour scale.
type Step struct {
	N, Hex string
	Dark   bool // true when the label needs white text
	Anchor string
}

// Scale is a colour family from 50 to 950.
type Scale struct {
	Name  string
	Steps []Step
}

// Email is a previewed template.
type Email struct {
	Label, Subject     string
	Light, Dark, Plain template.URL
}

// Data is what the template renders.
type Data struct {
	CSS        template.CSS // tokens.css + components.css with fonts inlined, then the manual's own CSS
	Sprite     template.HTML
	Scales     []Scale
	Icons      []string
	CompLight  []template.URL
	CompDark   []template.URL
	Emails     []Email
	PatternCSS template.CSS
	Social     []SocialImage
	Wallpapers []Wallpaper
	Illus      []Illus
}

// SocialImage is one sharing image.
type SocialImage struct{ Name, Size, Use string }

// Wallpaper is one screen background with its three themes.
type Wallpaper struct{ Name, What, Safe, Position string }

// Illus is one illustration.
type Illus struct{ Name, Where string }

type builder struct{ root string }

func (b builder) read(rel string) string {
	s, err := os.ReadFile(filepath.Join(b.root, rel))
	if err != nil {
		panic(err)
	}
	return string(s)
}

var mimes = map[string]string{".svg": "image/svg+xml", ".woff2": "font/woff2", ".png": "image/png"}

func (b builder) uri(rel string) template.URL {
	return template.URL("data:" + mimes[filepath.Ext(rel)] + ";base64," + base64.StdEncoding.EncodeToString([]byte(b.read(rel))))
}

func (b builder) cssURI(rel string) string { return string(b.uri(rel)) }

var fontURL = regexp.MustCompile(`url\("\.\./fonts/([^"]+)"\)`)

func (b builder) css() string {
	t := fontURL.ReplaceAllStringFunc(b.read(tokens.CSSPath), func(m string) string {
		return `url("` + b.cssURI("web/static/fonts/"+fontURL.FindStringSubmatch(m)[1]) + `")`
	})
	return t + "\n" + b.read("web/static/css/components.css") + "\n" + manualCSS
}

func (b builder) scales(t *tokens.Tokens) []Scale {
	anchors := map[string]string{"tinta-700": "Tinta", "corona-400": "Corona", "lacre-500": "Lacre", "arena-50": "Papel"}
	var out []Scale
	for _, name := range []string{"tinta", "corona", "lacre", "arena", "acebo", "ciruela"} {
		sc := Scale{Name: name}
		for _, n := range t.VisibleKeys("color", name) {
			hex, err := t.Hex("color", name, n)
			if err != nil {
				panic(err)
			}
			sc.Steps = append(sc.Steps, Step{N: n, Hex: hex,
				Dark: tokens.Contrast(hex, "#FFFFFF") > tokens.Contrast(hex, "#132652"), Anchor: anchors[name+"-"+n]})
		}
		out = append(out, sc)
	}
	return out
}

func (b builder) shots(prefix string) []template.URL {
	m, _ := filepath.Glob(filepath.Join(b.root, "brand/manual/shots", prefix+"*.png"))
	sort.Strings(m)
	var out []template.URL
	for _, f := range m {
		rel, _ := filepath.Rel(b.root, f)
		out = append(out, b.uri(rel))
	}
	return out
}

var subjectRe = regexp.MustCompile(`(?m)^Asunto: (.*)$`)

var emailLabels = []struct{ File, Label string }{
	{"welcome", "Bienvenida"},
	{"family_invite", "Invitación a la familia"},
	{"member_joined", "Nueva persona en la familia"},
	{"reservation_confirmation", "Confirmación de reserva"},
	{"reserved_wish_removed", "Deseo reservado que se quita"},
	{"occasion_reminder", "Recordatorio de ocasión"},
	{"suggestion_received", "Sugerencia recibida"},
	{"suggestion_shipped", "Sugerencia ya disponible"},
	{"verification_code", "Código de verificación"},
	{"magic_link", "Enlace de entrada"},
}

func (b builder) emails() []Email {
	var out []Email
	for _, e := range emailLabels {
		em := Email{Label: e.Label}
		if m := subjectRe.FindStringSubmatch(b.read("brand/emails/preview/" + e.File + ".txt")); m != nil {
			em.Subject = m[1]
		}
		if s := b.shots("email-" + e.File + "-light"); len(s) > 0 {
			em.Light = s[0]
		}
		if s := b.shots("email-" + e.File + "-dark"); len(s) > 0 {
			em.Dark = s[0]
		}
		out = append(out, em)
	}
	return out
}

// Build renders the whole manual and returns the HTML.
func Build(root string) (string, error) {
	b := builder{root}
	t, _, err := tokens.Load()
	if err != nil {
		// tokens.Load searches from the working directory; fall back to the given root.
		f, ferr := os.Open(filepath.Join(root, "brand/tokens/tokens.json"))
		if ferr != nil {
			return "", err
		}
		defer f.Close()
		if t, err = tokens.Parse(f); err != nil {
			return "", err
		}
	}
	var icons []string
	files, _ := filepath.Glob(filepath.Join(root, "brand/icons/svg/*.svg"))
	for _, f := range files {
		icons = append(icons, strings.TrimSuffix(filepath.Base(f), ".svg"))
	}
	d := Data{
		CSS:       template.CSS(b.css()),
		Sprite:    template.HTML(b.read("brand/icons/sprite.svg")),
		Scales:    b.scales(t),
		Icons:     icons,
		CompLight: b.shots("gallery-light"),
		CompDark:  b.shots("gallery-dark"),
		Emails:    b.emails(),
		PatternCSS: template.CSS(fmt.Sprintf(".pat-light{background-image:url(%q)}.pat-dark{background-image:url(%q)}",
			b.cssURI("brand/patterns/estrellas.svg"), b.cssURI("brand/patterns/estrellas-dark.svg"))),
		Social: []SocialImage{
			{"og-default", "1200 × 630", "Vista previa por defecto de cualquier página"},
			{"og-invitacion", "1200 × 630", "Ejemplo de «Te han invitado a la familia Ruiz»"},
			{"og-carta", "1200 × 630", "Ejemplo de «La carta de Lucía»"},
			{"lanzamiento-1080x1080", "1080 × 1080", "Publicación cuadrada"},
			{"lanzamiento-1080x1920", "1080 × 1920", "Historia o vídeo vertical (fondo noche)"},
			{"lanzamiento-1600x900", "1600 × 900", "Cabecera o presentación horizontal"},
			{"landing-escritorio", "1440 × 900", "Maqueta de la portada en ordenador"},
			{"landing-movil", "390 × 844", "Maqueta de la portada en móvil"},
		},
		Wallpapers: []Wallpaper{
			{"acceso", "Entrar y crear cuenta. Noche de Reyes: las cartas vuelan desde las tres coronas hasta la ventana de casa", "620, 130, 680 × 800", "center center"},
			{"inicio", "Casa de la familia. Guirnalda arriba; lazo y regalo en las esquinas de abajo", "140, 200, 1640 × 800", "center top"},
			{"carta", "Carta de una persona. Renglones tenues, doble margen en lacre y garabatos", "320, 110, 1280 × 890", "left top"},
			{"invitacion", "Invitar y unirse. Un sobre llega a una puerta entreabierta con luz", "600, 120, 720 × 800", "center bottom"},
			{"ajustes", "Ajustes. Solo una corona pequeña en la esquina", "100, 90, 1640 × 860", "right bottom"},
			{"vacio", "404, sin conexión y páginas vacías. Horizonte, estela y avión de papel posado", "560, 140, 800 × 720", "center bottom"},
		},
		Illus: []Illus{
			{"sin-deseos", "Tu carta aún no tiene deseos. Acción: añadir el primero"},
			{"sin-familia", "No perteneces a ninguna familia. Acción: crear o unirse a una"},
			{"invitacion-caducada", "Enlace de invitación caducado o ya usado. Acción: pedir otro"},
			{"no-encontrado", "La página o la carta no existe. Acción: volver al inicio"},
			{"sin-conexion", "Sin conexión. Acción: volver a intentarlo"},
			{"todo-reservado", "Carta completa: celebración neutra para quien tiene la carta. No revela nada de reservas"},
		},
	}
	funcs := template.FuncMap{
		"img": func(rel string) template.URL { return b.uri(rel) },
		"illu": func(n string, dark bool) template.URL {
			return b.uri("brand/illustrations/" + n + suffix(dark) + ".svg")
		},
		"wp": func(n, theme, f string) template.URL {
			return b.uri("brand/wallpapers/" + n + "-" + theme + "-" + f + ".svg")
		},
		"sticker": func(n string) template.URL { return b.uri("brand/stickers/" + n + ".svg") },
		"social":  func(n string) template.URL { return b.uri("brand/social/" + n + ".png") },
		"kit":     func(n string) template.URL { return b.uri("brand/logo/kit/svg/" + n + ".svg") },
		"list":    func(a ...any) []any { return a },
		"seq": func(n int) []int {
			s := make([]int, n)
			for i := range s {
				s[i] = i
			}
			return s
		},
	}
	tpl, err := template.New("manual").Funcs(funcs).Parse(tmplSrc)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, d); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func suffix(dark bool) string {
	if dark {
		return "-dark"
	}
	return ""
}
