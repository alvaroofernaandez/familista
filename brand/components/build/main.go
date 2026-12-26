// Command build assembles brand/components/index.html from index.src.html.
//
// Run from the repository root: go run ./brand/components/build
//
// Placeholders in the source:
//
//	{{tokens}}      web/static/css/tokens.css with every font inlined as a data URI
//	{{components}}  web/static/css/components.css with its icons inlined
//	{{sprite}}      brand/icons/sprite.svg
//	{{wallpapers}}  CSS custom properties --wp-<screen> per theme (mobile art, data URIs)
//	{{i:name}}      icon from the sprite
//	{{scene:name}}  animated drawing from web/src/scenes
//	{{data:path}}   data URI of a repository file (mime from the extension)
package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return v
}

func dataURI(path string) string {
	mime := map[string]string{".svg": "image/svg+xml", ".woff2": "font/woff2", ".png": "image/png"}[filepath.Ext(path)]
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(must(os.ReadFile(path)))
}

func read(path string) string { return string(must(os.ReadFile(path))) }

var fontURL = regexp.MustCompile(`url\("\.\./fonts/([^"]+)"\)`)

func tokens() string {
	css := read("web/static/css/tokens.css")
	return fontURL.ReplaceAllStringFunc(css, func(m string) string {
		name := fontURL.FindStringSubmatch(m)[1]
		return `url("` + dataURI("web/static/fonts/"+name) + `")`
	})
}

var iconURL = regexp.MustCompile(`url\("\.\./icons/([^"]+)"\)`)

func components() string {
	return iconURL.ReplaceAllStringFunc(read("web/static/css/components.css"), func(m string) string {
		return `url("` + dataURI("web/static/icons/"+iconURL.FindStringSubmatch(m)[1]) + `")`
	})
}

func wallpapers() string {
	screens := []string{"acceso", "inicio", "carta", "invitacion", "ajustes"}
	var light, dark, hc, none strings.Builder
	for _, s := range screens {
		f := func(theme string) string {
			return fmt.Sprintf("--wp-%s: url(\"%s\");\n", s, dataURI("brand/wallpapers/"+s+"-"+theme+"-mobile.svg"))
		}
		light.WriteString(f("light"))
		dark.WriteString(f("dark"))
		hc.WriteString(f("hc"))
		fmt.Fprintf(&none, "--wp-%s: none; ", s)
	}
	var b strings.Builder
	fmt.Fprintf(&b, ":root {\n%s}\n", light.String())
	fmt.Fprintf(&b, "[data-theme=\"dark\"] {\n%s}\n", dark.String())
	fmt.Fprintf(&b, "@media (prefers-color-scheme: dark) { [data-theme=\"system\"] {\n%s} }\n", dark.String())
	fmt.Fprintf(&b, "[data-contrast=\"more\"] {\n%s}\n", hc.String())
	fmt.Fprintf(&b, "[data-theme=\"dark\"][data-contrast=\"more\"] { %s}\n", none.String())
	fmt.Fprintf(&b, "@media (prefers-color-scheme: dark) { [data-theme=\"system\"][data-contrast=\"more\"] { %s} }\n", none.String())
	return b.String()
}

var iconRef = regexp.MustCompile(`\{\{i:([a-z-]+)\}\}`)

var sceneRef = regexp.MustCompile(`\{\{scene:([a-z-]+)\}\}`)

var dataRef = regexp.MustCompile(`\{\{data:([^}]+)\}\}`)

func main() {
	src := read("brand/components/index.src.html")
	src = dataRef.ReplaceAllStringFunc(src, func(m string) string { return dataURI(dataRef.FindStringSubmatch(m)[1]) })
	src = sceneRef.ReplaceAllStringFunc(src, func(m string) string {
		name := sceneRef.FindStringSubmatch(m)[1]
		return `<svg class="scene scene--` + name + `" viewBox="0 0 320 240" width="320" height="240" aria-hidden="true">` + read("web/src/scenes/"+name+".svg") + `</svg>`
	})
	src = iconRef.ReplaceAllString(src, `<svg class="icon" aria-hidden="true"><use href="#i-$1"/></svg>`)
	r := strings.NewReplacer(
		"{{tokens}}", tokens(),
		"{{components}}", components(),
		"{{sprite}}", read("brand/icons/sprite.svg"),
		"{{wallpapers}}", wallpapers(),
	)
	out := r.Replace(src)
	if err := os.WriteFile("brand/components/index.html", []byte(out), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("brand/components/index.html %d KB\n", len(out)/1024)
}
