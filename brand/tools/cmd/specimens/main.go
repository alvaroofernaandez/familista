// Command specimens builds the HTML sources of the colour and typography specimens from the
// generated tokens.css and tokens.json, then (with -png) renders PNGs with headless Brave at the
// measured page height and optimises them with oxipng.
//
//	go run ./brand/tools/cmd/specimens [-png]
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/alvaroofernaandez/familista/brand/tools/tokens"
)

const brave = "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"

var (
	tk   *tokens.Tokens
	root string
	css  string
)

func die(err error) {
	fmt.Fprintln(os.Stderr, "specimens:", err)
	os.Exit(1)
}

func main() {
	png := flag.Bool("png", false, "render PNGs with headless Brave and optimise with oxipng")
	flag.Parse()
	var err error
	if tk, root, err = tokens.Load(); err != nil {
		die(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, tokens.CSSPath))
	if err != nil {
		die(err)
	}
	css = strings.ReplaceAll(string(raw), `url("`+tokens.FontURLPrefix, `url("file://`+filepath.Join(root, "web/static/fonts")+"/")

	targets := []struct {
		base string
		fn   func() string
	}{
		{"brand/colour/colour-system", colourPage},
		{"brand/typography/type-system", typePage},
	}
	for _, t := range targets {
		html := filepath.Join(root, t.base+".html")
		if err := os.MkdirAll(filepath.Dir(html), 0o755); err != nil {
			die(err)
		}
		if err := os.WriteFile(html, []byte(t.fn()), 0o644); err != nil {
			die(err)
		}
		if !*png {
			fmt.Println("specimen:", t.base)
			continue
		}
		dom, err := runBrave("--window-size=1712,2000", "--dump-dom", "file://"+html)
		if err != nil {
			die(err)
		}
		h := 4000
		if m := regexp.MustCompile(`<title>H=(\d+)</title>`).FindStringSubmatch(dom); m != nil {
			h, _ = strconv.Atoi(m[1])
		}
		out := filepath.Join(root, t.base+".png")
		if _, err := runBrave("--window-size=1712,"+strconv.Itoa(h), "--screenshot="+out, "file://"+html); err != nil {
			die(err)
		}
		if b, err := exec.Command("oxipng", "-o", "4", "--strip", "safe", "--quiet", out).CombinedOutput(); err != nil {
			die(fmt.Errorf("oxipng: %v: %s", err, b))
		}
		fmt.Printf("specimen: %s (1712x%d)\n", t.base, h)
	}
}

func runBrave(args ...string) (string, error) {
	base := []string{"--headless=new", "--hide-scrollbars", "--force-device-scale-factor=1", "--virtual-time-budget=4000"}
	cmd := exec.Command(brave, append(base, args...)...)
	out, err := cmd.Output()
	return string(out), err
}

// ---- colour maths (shared WCAG formula) ----

func ratio(a, b string) float64 { return tokens.Contrast(a, b) }

func on(hex string) string {
	const dark, light = "#0D235D", "#FFFDF6"
	if ratio(hex, dark) >= ratio(hex, light) {
		return dark
	}
	return light
}

var refRe = regexp.MustCompile(`^\{(.+)\}$`)

func val(v any) string {
	s, _ := v.(string)
	if m := refRe.FindStringSubmatch(s); m != nil {
		return val(tk.Lookup(strings.Split(m[1], ".")).M["$value"])
	}
	return s
}

func resolveSet(mode, accent string) map[string]string {
	base := strings.TrimSuffix(mode, "-hc")
	out := map[string]string{}
	for _, m := range []string{base, mode} {
		for _, k := range tk.VisibleKeys("theme", m) {
			out[k] = val(tk.Lookup([]string{"theme", m, k}).M["$value"])
		}
	}
	for _, k := range tk.VisibleKeys("accent", accent, mode) {
		out[k] = val(tk.Lookup([]string{"accent", accent, mode, k}).M["$value"])
	}
	return out
}

func page(title, body, extra string) string {
	return `<!doctype html><html lang="es"><head><meta charset="utf-8"><title>` + title + `</title>
<style>` + css + `
*{box-sizing:border-box}
body{padding:48px 56px 64px;width:1712px}
.eyebrow{font:600 13px/1 var(--font-schibsted);letter-spacing:.14em;text-transform:uppercase;color:var(--ink-muted);margin:0 0 10px}
h1.title{font:600 56px/1.05 var(--font-gluten);margin:0 0 6px;color:var(--tinta-700)}
.sub{margin:0 0 36px;color:var(--ink-muted);max-width:70ch;font-size:17px}
h2.sec{font:600 28px/1.1 var(--font-gluten);margin:44px 0 16px;color:var(--ink)}
.small{font-size:13px;color:var(--ink-muted)}
` + extra + `</style></head><body>` + body + `<script>document.title='H='+document.documentElement.scrollHeight</script></body></html>`
}

func join[T any](xs []T, f func(T) string) string {
	var b strings.Builder
	for _, x := range xs {
		b.WriteString(f(x))
	}
	return b.String()
}

func fmt1(r float64) string { return strconv.FormatFloat(r, 'f', 1, 64) }

// ---------------- COLOUR ----------------

var scales = []struct{ name, role string }{
	{"tinta", "primary ink, text, links"},
	{"corona", "crown, highlights"},
	{"lacre", "seal, small accents"},
	{"arena", "warm neutral, paper and borders"},
	{"acebo", "success, accent"},
	{"ciruela", "accent"},
}

var themes = []string{"light", "dark", "light-hc", "dark-hc"}

const colourCSS = `
.scale{display:grid;grid-template-columns:200px repeat(11,1fr);gap:6px;align-items:stretch;margin-bottom:10px}
.scale .name{font:600 20px/1.1 var(--font-gluten);align-self:center}.scale .name small{display:block;font:400 12px/1.3 var(--font-schibsted);color:var(--ink-muted);margin-top:4px}
.sw{height:84px;border-radius:10px;padding:8px 8px;display:flex;flex-direction:column;justify-content:flex-end;font:600 12px/1.25 var(--font-schibsted);box-shadow:inset 0 0 0 1px #0D235D1A}
.sw span{font-weight:400;opacity:.9;font-size:11px;letter-spacing:.02em}
.brand{outline:3px solid #fff;outline-offset:-6px}
.row{display:grid;gap:20px}.r4{grid-template-columns:repeat(4,1fr)}
.panel{background:var(--bg);color:var(--ink);border-radius:18px;padding:22px;border:2px solid var(--border)}
.panel h3{font:600 22px/1.1 var(--font-gluten);margin:0 0 4px}.panel .tag{font-size:12px;color:var(--ink-muted);margin:0 0 14px}
.card{background:var(--surface);border:2px solid var(--border);border-radius:16px;padding:16px;box-shadow:var(--shadow-md);margin-bottom:12px}
.btn{display:inline-flex;align-items:center;height:40px;padding:0 16px;border-radius:12px;background:var(--accent);color:var(--accent-fg);font:600 15px var(--font-schibsted);border:2px solid transparent;margin-right:8px}
.btn.sec{background:var(--surface);color:var(--ink);border-color:var(--ink)}
.chip{display:inline-block;height:28px;line-height:28px;padding:0 12px;border-radius:99px;background:var(--accent-soft);color:var(--accent-soft-fg);font:600 13px var(--font-schibsted)}
.hl{display:inline-block;height:28px;line-height:28px;padding:0 12px;border-radius:99px;background:var(--highlight);color:var(--highlight-fg);font:600 13px var(--font-schibsted);margin-left:6px}
.input{height:40px;border:2px solid var(--border-strong);border-radius:12px;background:var(--surface);padding:0 12px;display:flex;align-items:center;color:var(--ink-muted);font-size:15px;margin:10px 0}
a.l{color:var(--accent-text);font-weight:600;text-decoration:underline;text-underline-offset:3px}
.dh{font:600 26px/1.1 var(--font-gluten);color:var(--accent-display);margin:2px 0 8px}
.alert{border:2px solid;border-radius:12px;padding:10px 12px;font-size:14px;margin-bottom:8px;font-weight:500}
.chips{display:flex;gap:4px;margin-top:10px}.chips i{flex:1;height:26px;border-radius:6px;box-shadow:inset 0 0 0 1px #8884}
.toast{background:var(--ink);color:var(--ink-inverse);border-radius:12px;padding:10px 14px;font-size:14px;box-shadow:var(--shadow-lg)}
.ratio{display:flex;height:64px;border-radius:14px;overflow:hidden;box-shadow:inset 0 0 0 2px #0D235D44}.ratio div{display:flex;align-items:center;justify-content:center;font:600 14px var(--font-schibsted)}
table.m{border-collapse:collapse;width:100%;font-size:12.5px}table.m th,table.m td{padding:4px 8px;text-align:center;border-bottom:1px solid #0D235D18}
table.m td:first-child,table.m th:first-child{text-align:left;font-weight:600}.pass{background:#D6E6D9;color:#033315}.kind{color:var(--ink-muted);font-weight:400}`

var (
	modeTitle = map[string]string{"light": "Claro", "dark": "Oscuro (noche de tinta)", "light-hc": "Claro · alto contraste", "dark-hc": "Oscuro · alto contraste"}
	alertText = map[string]string{"success": "Listo, ya está guardado.", "warning": "Esta carta aún no tiene fecha.", "danger": "No hemos podido guardarlo.", "info": "Tu familia verá este cambio."}
)

func themePanel(mode string) string {
	theme := "light"
	if strings.HasPrefix(mode, "dark") {
		theme = "dark"
	}
	attrs := `data-theme="` + theme + `"`
	if strings.HasSuffix(mode, "-hc") {
		attrs += ` data-contrast="more"`
	}
	attrs += ` data-accent="tinta"`
	names := []string{"bg", "surface", "surface-raised", "surface-sunken", "border", "border-strong", "ink", "ink-muted", "accent", "accent-soft", "highlight"}
	alerts := join([]string{"success", "warning", "danger", "info"}, func(s string) string {
		return `<div class="alert" style="background:var(--` + s + `-bg);color:var(--` + s + `-fg);border-color:var(--` + s + `-border)">` + alertText[s] + `</div>`
	})
	chips := join(names, func(n string) string { return `<i style="background:var(--` + n + `)" title="` + n + `"></i>` })
	return `<div class="panel" ` + attrs + `><h3>` + modeTitle[mode] + `</h3>
<p class="tag">` + mode + `</p>
<div class="card"><div class="dh">La carta de Lucía</div><p style="margin:0 0 10px;font-size:15px">Tres deseos para los Reyes. <a class="l">Ver la carta</a></p>
<span class="btn">Guardar</span><span class="btn sec">Cancelar</span><div class="input">Escribe un deseo…</div><span class="chip">Navidad 2026</span><span class="hl">Reservado</span></div>
` + alerts + `
<div class="toast">Deseo añadido a tu carta</div>
<div class="chips">` + chips + `</div></div>`
}

func colourPage() string {
	accents := tk.Accents()
	brandHex := map[string]bool{"#2D4E9C": true, "#F7C843": true, "#E94B3C": true, "#FFFDF6": true}
	scaleHTML := join(scales, func(s struct{ name, role string }) string {
		sw := join(tk.VisibleKeys("color", s.name), func(k string) string {
			v, _ := tk.Lookup([]string{"color", s.name, k}).M["$value"].(string)
			brand := ""
			if brandHex[v] {
				brand = " brand"
			}
			return `<div class="sw` + brand + `" style="background:` + v + `;color:` + on(v) + `">` + k + `<span>` + v + `</span></div>`
		})
		return `<div class="scale"><div class="name">` + s.name + `<small>` + s.role + `</small></div>` + sw + `</div>`
	})

	accentCards := join(accents, func(a string) string {
		return join([]string{"light", "dark"}, func(m string) string {
			label := "claro"
			if m == "dark" {
				label = "oscuro"
			}
			s := resolveSet(m, a)
			return `<div class="panel" data-theme="` + m + `" data-accent="` + a + `" style="padding:16px"><h3 style="font-size:18px">` + a + ` · ` + label + `</h3>
<p class="tag" style="margin-bottom:10px">accent ` + s["accent"] + ` · text ` + s["accent-text"] + `</p>
<span class="btn">Reservar</span><span class="chip">Etiqueta</span><p style="margin:12px 0 0;font-size:15px"><a class="l">Enlace de ejemplo</a></p><div class="dh" style="margin-top:8px">Carta a los Reyes</div></div>`
		})
	})

	normal, more := tk.Thresholds("normal"), tk.Thresholds("more")
	rows := join(tk.Pairs(), func(p tokens.Pair) string {
		cells := join(themes, func(m string) string {
			s := resolveSet(m, "tinta")
			r := ratio(s[p.FG], s[p.BG])
			need := normal[p.Kind]
			if strings.HasSuffix(m, "-hc") {
				need = more[p.Kind]
			}
			pass := ""
			if r >= need {
				pass = "pass"
			}
			return `<td class="` + pass + `">` + fmt1(r) + `<span class="kind"> / ` + strconv.FormatFloat(need, 'f', -1, 64) + `</span></td>`
		})
		return `<tr><td>` + p.FG + ` <span class="kind">on</span> ` + p.BG + ` <span class="kind">· ` + p.Kind + `</span></td>` + cells + `</tr>`
	})
	accentRows := join(accentPairs, func(p tokens.Pair) string {
		cells := join(accents, func(a string) string {
			return join([]string{"light", "dark"}, func(m string) string {
				s := resolveSet(m, a)
				r := ratio(s[p.FG], s[p.BG])
				pass := ""
				if r >= normal[p.Kind] {
					pass = "pass"
				}
				return `<td class="` + pass + `">` + fmt1(r) + `</td>`
			})
		})
		return `<tr><td>` + p.FG + ` <span class="kind">on</span> ` + p.BG + ` <span class="kind">· ` + p.Kind + `</span></td>` + cells + `</tr>`
	})

	body := `<p class="eyebrow">Familista · Brand system v1</p><h1 class="title">Sistema de color</h1>
<p class="sub">Cuatro colores del logo (Tinta, Corona, Lacre, Papel), un neutro cálido y dos acentos extra. Todo par de texto/fondo supera WCAG AA en cada tema, acento y modo de contraste (probado en brand/tools/tokens/contrast_test.go).</p>
<h2 class="sec">Escalas 50–950 <span class="small">· el marco blanco marca el color del logo</span></h2>` + scaleHTML + `
<h2 class="sec">Proporción de uso</h2>
<div class="ratio"><div style="flex:60;background:var(--arena-50);color:var(--tinta-900)">60 · Papel y arena (fondos)</div><div style="flex:25;background:var(--tinta-700);color:var(--arena-50)">25 · Tinta (texto, trazo)</div><div style="flex:10;background:var(--corona-400);color:var(--tinta-950)">10 · Corona</div><div style="flex:5;background:var(--lacre-600);color:#FFFDF6">5 · Lacre</div></div>
<h2 class="sec">Temas y alto contraste</h2><div class="row r4">` + join(themes, themePanel) + `</div>
<h2 class="sec">Acentos de usuario <span class="small">· tinta (por defecto), lacre, acebo, ciruela; todos válidos en claro y oscuro</span></h2><div class="row r4">` + accentCards + `</div>
<h2 class="sec">Matriz de contraste <span class="small">· ratio / mínimo exigido; claro, oscuro, claro AC, oscuro AC (acento tinta)</span></h2>
<table class="m"><tr><th>Par</th><th>Claro</th><th>Oscuro</th><th>Claro AC</th><th>Oscuro AC</th></tr>` + rows + `</table>
<h2 class="sec">Pares dependientes del acento <span class="small">· claro / oscuro por acento</span></h2>
<table class="m"><tr><th>Par</th>` + join(accents, func(a string) string { return `<th colspan="2">` + a + `</th>` }) + `</tr><tr><th></th>` + join(accents, func(string) string { return "<th>claro</th><th>oscuro</th>" }) + `</tr>` + accentRows + `</table>`
	return page("Familista · Sistema de color", body, colourCSS)
}

// ---------------- TYPOGRAPHY ----------------

const typeCSS = `
.fam{display:grid;grid-template-columns:repeat(3,1fr);gap:20px}.fam .c{background:var(--surface);border:2px solid var(--border);border-radius:16px;padding:22px;box-shadow:var(--shadow-md)}
.fam .big{font-size:84px;line-height:1;margin:6px 0 10px;color:var(--tinta-700)}.fam .w{font-size:15px;line-height:1.6}
.fam h3{margin:0;font:600 13px var(--font-schibsted);letter-spacing:.12em;text-transform:uppercase;color:var(--ink-muted)}
.scale-row{display:grid;grid-template-columns:150px 1fr 220px;gap:16px;align-items:baseline;padding:10px 0;border-bottom:1px solid var(--border)}
.scale-row .meta{font-size:12px;color:var(--ink-muted);font-family:var(--font-schibsted)}.scale-row .k{font:600 13px var(--font-schibsted);color:var(--accent-text)}
.panel{background:var(--bg);color:var(--ink);border-radius:18px;padding:28px;border:2px solid var(--border)}
.panel h1{font-size:var(--fs-h1);line-height:var(--leading-snug);margin:0 0 8px}.panel h2{font-size:var(--fs-h2);line-height:var(--leading-snug);margin:0 0 8px}
.panel h3{font-size:var(--fs-h3);line-height:var(--leading-heading);margin:18px 0 6px;font-family:var(--font-body);font-weight:650}.panel h4{font-size:var(--fs-h4);line-height:var(--leading-heading);margin:14px 0 4px;font-family:var(--font-body);font-weight:650}
.panel p{max-width:var(--measure-body);margin:0 0 12px}.panel .lead{font-size:var(--fs-lead);line-height:var(--leading-relaxed)}
.panel .small{font-size:var(--fs-small)}.panel .label{font:600 var(--fs-xs)/1.2 var(--font-body);letter-spacing:var(--tracking-label);color:var(--accent-text)}
.panel .btn{display:inline-flex;align-items:center;height:44px;padding:0 18px;border-radius:12px;background:var(--accent);color:var(--accent-fg);font:600 var(--fs-body) var(--font-body);box-shadow:var(--shadow-sm)}
.num{font-variant-numeric:tabular-nums;font-feature-settings:"tnum"}
table.n{border-collapse:collapse;font-size:15px;margin-top:6px}table.n td{padding:4px 18px 4px 0}
.cols{display:grid;grid-template-columns:1fr 1fr;gap:20px}
.rules{display:grid;grid-template-columns:repeat(3,1fr);gap:18px;font-size:15px}.rules div{border:2px solid var(--border);border-radius:14px;padding:16px;background:var(--surface)}.rules b{display:block;margin-bottom:6px;font-family:var(--font-gluten);font-size:20px;font-weight:600}`

const (
	headingStyle = "font-family:var(--font-heading);font-weight:var(--heading-weight)"
	bodyBold     = "font-family:var(--font-body);font-weight:650"
)

type role struct{ name, face, size, lhName, lh, tracking, sample, extra string }

var roles = []role{
	{"display", "Gluten 600", "fs-display", "tight", "1.1", "-0.01em", "Cartas para los Reyes", headingStyle},
	{"h1", "Gluten 600", "fs-h1", "snug", "1.2", "-0.005em", "La carta de Lucía", headingStyle},
	{"h2", "Gluten 600", "fs-h2", "snug", "1.2", "-0.005em", "Deseos de esta Navidad", headingStyle},
	{"h3", "Schibsted 650", "fs-h3", "heading", "1.3", "-0.005em", "Ideas para los abuelos", bodyBold},
	{"h4", "Schibsted 650", "fs-h4", "heading", "1.3", "0", "Quién ha reservado qué", bodyBold},
	{"lead", "Schibsted 400", "fs-lead", "relaxed", "1.65", "0", "Una carta para toda la familia, sin sorpresas estropeadas.", ""},
	{"body", "Schibsted 400", "fs-body", "body", "1.55", "0", "Añade lo que te haría ilusión y tu familia lo verá en la carta.", ""},
	{"small", "Schibsted 400", "fs-small", "body", "1.55", "0", "Última edición hace 2 días", ""},
	{"label", "Schibsted 600", "fs-xs", "body", "1.55", "+0.02em", "Fecha de la ocasión", "font-weight:600;letter-spacing:.02em"},
	{"button", "Schibsted 600", "fs-body", "body", "1.55", "0", "Guardar deseo", "font-weight:600"},
	{"numeric", "Schibsted 500 tnum", "fs-body", "body", "1.55", "0", "12,50 €  ·  6 de enero de 2027", "font-variant-numeric:tabular-nums;font-weight:500"},
}

var sizePx = map[string]string{
	"fs-display": "47 to 81 px fluid", "fs-h1": "36 to 55 px fluid", "fs-h2": "30 to 38 px fluid", "fs-h3": "25.5 px",
	"fs-h4": "21 px", "fs-lead": "20 px", "fs-body": "17 px", "fs-small": "14.9 px", "fs-xs": "14 px",
}

func sample(attrs, title string) string {
	return `<div class="panel" ` + attrs + `><p class="label">` + title + `</p><h1>La carta de Lucía</h1><p class="lead">Tres deseos para los Reyes Magos y una sorpresa que nadie debe saber.</p>
<h2>Deseos de esta Navidad</h2><p>Aquí cada uno apunta lo que le hace ilusión. Cuando alguien reserva un regalo, tú no ves quién ha sido: así la sorpresa se mantiene hasta el día 6.</p>
<h3>Ideas para los abuelos</h3><h4>Cosas pequeñas</h4><p class="small num">Actualizado el 2 de diciembre de 2026 · 3 deseos · 24,90 €</p><span class="btn">Guardar deseo</span></div>`
}

func weights(family string, ws []int) string {
	var b strings.Builder
	for _, w := range ws {
		fmt.Fprintf(&b, `<div class="w" style="font-family:var(--font-%s);font-weight:%d">%d · Una carta para la familia</div>`, family, w, w)
	}
	b.WriteString(`<div class="w" style="font-family:var(--font-` + family + `);font-style:italic">Italic · con cariño</div>`)
	return b.String()
}

func typePage() string {
	scaleRows := join(roles, func(r role) string {
		extra := r.extra
		if extra == "" {
			extra = "font-family:var(--font-body)"
		}
		return `<div class="scale-row"><div><div class="k">` + r.name + `</div><div class="meta">` + r.face + `</div></div><div style="font-size:var(--` + r.size + `);line-height:var(--leading-` + r.lhName + `);` + extra + `">` + r.sample + `</div><div class="meta">` + sizePx[r.size] + `<br>lh ` + r.lh + ` · ls ` + r.tracking + `</div></div>`
	})
	ws := []int{400, 500, 600, 700}
	body := `<p class="eyebrow">Familista · Brand system v1</p><h1 class="title">Sistema tipográfico</h1>
<p class="sub">Gluten pone la voz de carta escrita a mano, solo en display, h1 y h2. Schibsted Grotesk hace todo lo demás. Atkinson Hyperlegible Next es la opción de lectura fácil. Base 17 px, escala fluida solo en titulares.</p>
<div class="fam">
<div class="c"><h3>Display · Gluten</h3><div class="big" style="font-family:var(--font-gluten);font-weight:600">Aa ñ¿</div><div class="w" style="font-family:var(--font-gluten);font-weight:400">Regular 400 · Reyes Magos</div><div class="w" style="font-family:var(--font-gluten);font-weight:600">Semibold 600 · Reyes Magos</div><div class="w" style="font-family:var(--font-gluten);font-weight:800">ExtraBold 800 · solo logotipo</div></div>
<div class="c"><h3>Interfaz · Schibsted Grotesk</h3><div class="big" style="font-family:var(--font-schibsted);font-weight:600">Aa ñ¿</div>` + weights("schibsted", ws) + `</div>
<div class="c"><h3>Lectura fácil · Atkinson Hyperlegible Next</h3><div class="big" style="font-family:var(--font-atkinson);font-weight:600">Aa ñ¿</div>` + weights("atkinson", ws) + `</div></div>
<h2 class="sec">Escala y roles <span class="small">· root 17 px</span></h2>` + scaleRows + `
<h2 class="sec">Cifras tabulares</h2><table class="n num"><tr><td>Camiseta azul</td><td>12,50 €</td></tr><tr><td>Puzle de 500 piezas</td><td>24,90 €</td></tr><tr><td>Libro de cuentos</td><td>9,00 €</td></tr></table>
<h2 class="sec">Claro y oscuro</h2><div class="cols">` + sample(`data-theme="light"`, "Claro · titulares manuscritos") + sample(`data-theme="dark" data-accent="lacre"`, "Oscuro · acento lacre") + `</div>
<h2 class="sec">Opciones de personalización</h2><div class="cols">` + sample(`data-theme="light" data-headings="plain"`, "Titulares sencillos (Schibsted 700)") + sample(`data-theme="light" data-font="easy" data-accent="acebo"`, "Lectura fácil (Atkinson) + acento acebo") + `</div>
<h2 class="sec">Reglas</h2><div class="rules"><div><b>Gluten solo en grande</b>Display, h1, h2 y el logotipo. Nunca en cuerpo, botones, campos, etiquetas ni cifras.</div><div><b>Medida y ritmo</b>Máximo 64 caracteres por línea (44 en columnas estrechas). Interlineado 1,55 (1,65 en lectura fácil).</div><div><b>Sin monoespaciada</b>Los números usan cifras tabulares de Schibsted; nunca tipografía de código en la interfaz.</div></div>`
	return page("Familista · Sistema tipográfico", body, typeCSS)
}

var accentPairs = []tokens.Pair{
	{FG: "accent-fg", BG: "accent", Kind: "text"},
	{FG: "accent-text", BG: "bg", Kind: "text"},
	{FG: "accent-display", BG: "bg", Kind: "large"},
	{FG: "accent", BG: "bg", Kind: "ui"},
	{FG: "accent-ring", BG: "bg", Kind: "ui"},
}
