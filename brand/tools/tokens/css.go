package tokens

import (
	"fmt"
	"regexp"
	"strings"
)

// Cascade design (all switches are data-attributes on <html>):
//   - Light + default accent (tinta) live on :root.
//   - Every rule that changes a theme/accent/contrast value is a plain attribute compound, so
//     specificity equals the number of attributes and source order breaks ties. Rules are emitted
//     light -> dark -> system (inside prefers-color-scheme), fewer attributes first, so a rule with
//     more attributes always wins and a dark rule always follows the light rules it must override.

// VarName is the CSS custom property name for a token path.
func VarName(path []string) string {
	at := func(i int) string {
		if i < len(path) {
			return path[i]
		}
		return ""
	}
	g, a, b, c := at(0), at(1), at(2), at(3)
	switch g {
	case "color":
		if a == "white" {
			return "--white"
		}
		return "--" + a + "-" + b
	case "theme":
		return "--" + b
	case "accent":
		return "--" + c
	case "space":
		return "--space-" + a
	case "radius":
		return "--radius-" + a
	case "borderWidth":
		return "--border-width-" + a
	case "shadow":
		return "--shadow-" + a
	case "duration", "reduced":
		return "--dur-" + a
	case "easing":
		return "--ease-" + a
	case "z":
		return "--z-" + a
	case "breakpoint":
		return "--bp-" + a
	case "focus":
		return "--focus-ring-" + b
	case "font":
		prefix, ok := map[string]string{"family": "--font-", "size": "--fs-", "lineHeight": "--leading-", "tracking": "--tracking-", "weight": "--weight-", "measure": "--measure-"}[a]
		if !ok {
			panic("no CSS name rule for font." + a)
		}
		return prefix + b
	case "textSize":
		return "--" + b + "-size"
	case "density", "headings", "readingFont":
		return "--" + b
	case "component":
		return "--" + a + "-" + b
	}
	panic("no CSS name rule for token group " + g)
}

var (
	literalGroups = map[string]bool{"color": true, "theme": true, "accent": true}
	refRe         = regexp.MustCompile(`^\{[^}]+\}$`)
	spaceRe       = regexp.MustCompile(`\s`)
)

func quote(n string) string {
	if spaceRe.MatchString(n) {
		return `"` + n + `"`
	}
	return n
}

func (t *Tokens) cssValue(path []string, value any, typ string) string {
	literal := literalGroups[path[0]]
	scalar := func(v any) string {
		s, ok := v.(string)
		if !ok || !refRe.MatchString(s) {
			return scalarString(v)
		}
		rp := strings.Split(s[1:len(s)-1], ".")
		target := t.Lookup(rp)
		if target == nil {
			panic(fmt.Sprintf("unresolved reference %s in %s", s, strings.Join(path, ".")))
		}
		tv, ok := target.M["$value"]
		if !ok {
			panic(fmt.Sprintf("unresolved reference %s in %s", s, strings.Join(path, ".")))
		}
		if literal {
			tt, _ := target.M["$type"].(string)
			return t.cssValue(rp, tv, tt)
		}
		return "var(" + VarName(rp) + ")"
	}
	switch typ {
	case "cubicBezier":
		parts := []string{}
		for _, n := range value.([]any) {
			parts = append(parts, scalarString(n))
		}
		return "cubic-bezier(" + strings.Join(parts, ", ") + ")"
	case "fontFamily":
		if arr, ok := value.([]any); ok {
			parts := []string{}
			for _, n := range arr {
				parts = append(parts, quote(n.(string)))
			}
			return strings.Join(parts, ", ")
		}
		return scalar(value)
	case "shadow":
		if s, ok := value.(string); ok {
			return scalar(s)
		}
		o := value.(*Obj)
		return fmt.Sprintf("%s %s %s %s %s", scalarString(o.M["offsetX"]), scalarString(o.M["offsetY"]), scalarString(o.M["blur"]), scalarString(o.M["spread"]), scalar(o.M["color"]))
	}
	return scalar(value)
}

func (t *Tokens) decl(l Leaf) string {
	return "  " + VarName(l.Path) + ": " + t.cssValue(l.Path, l.Value, l.Type) + ";"
}

func rule(selector string, lines []string, indent string) string {
	var b strings.Builder
	b.WriteString(indent + selector + " {\n")
	for _, l := range lines {
		b.WriteString(indent + l + "\n")
	}
	b.WriteString(indent + "}")
	return b.String()
}

type fontFace struct{ family, file, weight, style string }

var fontFaces = []fontFace{
	{"Gluten", "Gluten.woff2", "100 900", "normal"},
	{"Schibsted Grotesk", "SchibstedGrotesk.woff2", "400 900", "normal"},
	{"Schibsted Grotesk", "SchibstedGrotesk-Italic.woff2", "400 900", "italic"},
	{"Atkinson Hyperlegible Next", "AtkinsonHyperlegibleNext.woff2", "200 800", "normal"},
	{"Atkinson Hyperlegible Next", "AtkinsonHyperlegibleNext-Italic.woff2", "200 800", "italic"},
}

// FontURLPrefix is relative to web/static/css/tokens.css, so it works under any mount point.
const FontURLPrefix = "../fonts/"

// BuildCSS compiles the tokens to plain CSS custom properties.
func (t *Tokens) BuildCSS() string {
	leaves := t.Leaves()
	accents := t.Accents()
	defaultAccent := accents[0]
	q := func(pred func(p []string) bool) []Leaf {
		var out []Leaf
		for _, l := range leaves {
			if pred(l.Path) {
				out = append(out, l)
			}
		}
		return out
	}
	D := func(list []Leaf) []string {
		out := make([]string, 0, len(list))
		for _, l := range list {
			out = append(out, t.decl(l))
		}
		return out
	}
	cat := func(parts ...[]string) []string {
		var out []string
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	group := func(g string, sub ...string) []Leaf {
		return q(func(p []string) bool {
			if p[0] != g {
				return false
			}
			return len(sub) == 0 || p[1] == sub[0]
		})
	}
	themeLeaves := func(mode string) []Leaf { return group("theme", mode) }
	accentLeaves := func(a, mode string) []Leaf {
		return q(func(p []string) bool { return p[0] == "accent" && p[1] == a && p[2] == mode })
	}
	textSizes := group("textSize")

	var out []string
	out = append(out, "/* GENERATED by brand/tools/cmd/tokens from brand/tokens/tokens.json. Do not edit by hand. */\n")

	for _, f := range fontFaces {
		out = append(out, rule("@font-face", []string{
			`  font-family: "` + f.family + `";`,
			`  src: url("` + FontURLPrefix + f.file + `") format("woff2");`,
			"  font-weight: " + f.weight + ";",
			"  font-style: " + f.style + ";",
			"  font-display: swap;",
		}, ""))
	}

	staticGroups := map[string]bool{"space": true, "radius": true, "borderWidth": true, "shadow": true, "duration": true, "easing": true, "z": true, "breakpoint": true, "focus": true, "font": true, "component": true}
	var mSizes []Leaf
	for _, l := range textSizes {
		if l.Path[1] == "m" {
			mSizes = append(mSizes, l)
		}
	}
	out = append(out, rule(":root", cat(
		[]string{"  color-scheme: light;"},
		D(group("color")),
		D(themeLeaves("light")),
		D(accentLeaves(defaultAccent, "light")),
		D(q(func(p []string) bool { return staticGroups[p[0]] })),
		D(mSizes),
		D(group("density", "comfortable")),
		D(group("headings", "fancy")),
		D(group("readingFont", "standard")),
	), ""))

	attr := func(n, v string) string { return "[data-" + n + `="` + v + `"]` }
	for _, a := range accents {
		out = append(out, rule(attr("accent", a), D(accentLeaves(a, "light")), ""))
	}
	out = append(out, rule(attr("contrast", "more"), cat(D(themeLeaves("light-hc")), D(accentLeaves(defaultAccent, "light-hc"))), ""))
	for _, a := range accents {
		out = append(out, rule(attr("accent", a)+attr("contrast", "more"), D(accentLeaves(a, "light-hc")), ""))
	}

	darkBlock := func(sel, indent string) []string {
		var b []string
		b = append(b, rule(sel, cat([]string{"  color-scheme: dark;"}, D(themeLeaves("dark")), D(accentLeaves(defaultAccent, "dark"))), indent))
		for _, a := range accents {
			b = append(b, rule(sel+attr("accent", a), D(accentLeaves(a, "dark")), indent))
		}
		b = append(b, rule(sel+attr("contrast", "more"), cat(D(themeLeaves("dark-hc")), D(accentLeaves(defaultAccent, "dark-hc"))), indent))
		for _, a := range accents {
			b = append(b, rule(sel+attr("accent", a)+attr("contrast", "more"), D(accentLeaves(a, "dark-hc")), indent))
		}
		return b
	}
	out = append(out, darkBlock(attr("theme", "dark"), "")...)
	out = append(out, "@media (prefers-color-scheme: dark) {\n"+strings.Join(darkBlock(attr("theme", "system"), "  "), "\n")+"\n}")

	for _, l := range textSizes {
		out = append(out, rule(attr("text-size", l.Path[1]), []string{t.decl(l)}, ""))
	}
	out = append(out, rule(attr("density", "compact"), D(group("density", "compact")), ""))
	out = append(out, rule(attr("font", "easy"), D(group("readingFont", "easy")), ""))
	out = append(out, rule(attr("headings", "plain"), D(group("headings", "plain")), ""))
	reduced := D(group("reduced"))
	out = append(out, rule(attr("motion", "reduce"), reduced, ""))
	out = append(out, "@media (prefers-reduced-motion: reduce) {\n"+rule(":root", reduced, "  ")+"\n}")

	// Minimal base so any page that imports the tokens already reads as Familista.
	out = append(out, rule("html", []string{"  font-size: var(--root-size);", "  -webkit-text-size-adjust: 100%;"}, ""))
	out = append(out, rule("body", []string{
		"  margin: 0;",
		"  background: var(--bg);",
		"  color: var(--ink);",
		"  font-family: var(--font-body);",
		"  font-size: var(--fs-body);",
		"  line-height: var(--leading-body);",
	}, ""))
	out = append(out, rule(":where(h1, h2, h3, h4)", []string{
		"  font-family: var(--font-heading);",
		"  font-weight: var(--heading-weight);",
		"  letter-spacing: var(--heading-tracking);",
		"  text-wrap: balance;",
	}, ""))
	out = append(out, rule(":focus-visible", []string{
		"  outline: var(--focus-ring-width) solid var(--accent-ring);",
		"  outline-offset: var(--focus-ring-offset);",
	}, ""))

	return strings.Join(out, "\n\n") + "\n"
}
