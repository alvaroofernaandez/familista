package main

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/alvaroofernaandez/familista/brand/tools/tokens"
)

var chapterHeadings = []string{
	"Propósito, valores y voz",
	"Logotipo",
	"Color",
	"Tipografía",
	"Iconos",
	"Ilustraciones, patrón y pegatinas",
	"Fondos de pantalla",
	"Componentes y pantallas",
	"Personalización",
	"Correos",
	"Redes sociales y vista previa",
	"Lista de aprobación y errores comunes",
	"Licencia y derechos",
}

func buildManual(t *testing.T) string {
	t.Helper()
	root, err := tokens.Root()
	if err != nil {
		t.Fatal(err)
	}
	html, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	return html
}

func TestManualHasEveryChapterHeading(t *testing.T) {
	html := buildManual(t)
	for i, h := range chapterHeadings {
		want := "<h1>" + h + "</h1>"
		if !strings.Contains(html, want) {
			t.Errorf("chapter %d: missing %s", i+1, want)
		}
	}
	for _, id := range []string{"portada", "indice"} {
		if !strings.Contains(html, `id="`+id+`"`) {
			t.Errorf("missing section %q", id)
		}
	}
	for n := 1; n <= len(chapterHeadings); n++ {
		if !regexp.MustCompile(`<section class="chapter" id="c` + strconv.Itoa(n) + `">`).MatchString(html) {
			t.Errorf("missing section c%d", n)
		}
	}
}

func TestManualHasNoTemplateResidue(t *testing.T) {
	html := buildManual(t)
	for _, bad := range []string{"{{", "}}", "<no value>", "%!", "ZgotmplZ", "<nil>"} {
		if i := strings.Index(html, bad); i >= 0 {
			lo := max(0, i-60)
			t.Errorf("found %q near: %s", bad, html[lo:min(len(html), i+60)])
		}
	}
}

func TestManualIsSelfContained(t *testing.T) {
	html := buildManual(t)
	if m := regexp.MustCompile(`(?:src|href)="(?:\.|/|https?:)[^"]*"`).FindString(html); m != "" {
		t.Errorf("external reference: %s", m)
	}
	if strings.Contains(html, `url("../fonts/`) {
		t.Error("font left as a relative URL")
	}
	if !strings.Contains(html, "font/woff2;base64") {
		t.Error("fonts are not inlined")
	}
}
