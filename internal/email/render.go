package email

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"io/fs"
	"strings"
	texttemplate "text/template"
	"time"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

//go:embed assets/logo.png
var logoPNG []byte

// LogoPNG is the logo shown in the header of every email. The app must serve
// it at AssetsBaseURL + "/logo.png".
func LogoPNG() []byte { return logoPNG }

// AssetsBaseURL is the public folder that serves logo.png, without trailing
// slash. Set it once at start-up from the app configuration.
var AssetsBaseURL = "https://familista.app/email"

// view is what every template receives.
type view struct {
	Subject string
	Preview string
	LogoURL string
	Data    any
}

type button struct{ URL, Label string }

var months = [...]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}

func dateInWords(t time.Time) string {
	return fmt.Sprintf("%d de %s de %d", t.Day(), months[t.Month()-1], t.Year())
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func days(n int) string { return fmt.Sprintf("%d %s", n, plural(n, "día", "días")) }

var funcs = map[string]any{
	"btn":    func(url, label string) button { return button{url, label} },
	"date":   dateInWords,
	"days":   days,
	"plural": plural,
}

type compiled struct {
	meta *texttemplate.Template
	html *htmltemplate.Template
	text *texttemplate.Template
}

var compiledKinds = mustCompile()

func mustCompile() map[Kind]compiled {
	read := func(name string) string {
		b, err := fs.ReadFile(templateFS, "templates/"+name)
		if err != nil {
			panic(err)
		}
		return string(b)
	}
	out := map[Kind]compiled{}
	for _, k := range Kinds() {
		n := string(k)
		out[k] = compiled{
			meta: texttemplate.Must(texttemplate.New("meta").Funcs(funcs).Parse(read(n + ".meta.tmpl"))),
			html: htmltemplate.Must(htmltemplate.New("layout").Funcs(funcs).
				Parse(read("_layout.html.tmpl") + read("_partials.html.tmpl") + read(n+".html.tmpl"))),
			text: texttemplate.Must(texttemplate.New("text").Funcs(funcs).
				Parse(read("_layout.txt.tmpl") + read(n+".txt.tmpl"))),
		}
	}
	return out
}

// Render renders the email of the given kind. data must be the struct that
// belongs to kind.
func Render(kind Kind, data Data) (Message, error) {
	c, ok := compiledKinds[kind]
	if !ok {
		return Message{}, fmt.Errorf("email: unknown kind %q", kind)
	}
	if data == nil || data.Kind() != kind {
		return Message{}, fmt.Errorf("email: data does not match kind %q", kind)
	}
	v := view{Data: data, LogoURL: strings.TrimRight(AssetsBaseURL, "/") + "/logo.png"}

	pick := func(name string) (string, error) {
		var b bytes.Buffer
		if err := c.meta.ExecuteTemplate(&b, name, v); err != nil {
			return "", err
		}
		return strings.TrimSpace(b.String()), nil
	}
	var err error
	var m Message
	if m.Subject, err = pick("subject"); err != nil {
		return Message{}, fmt.Errorf("email: %s subject: %w", kind, err)
	}
	if m.Preview, err = pick("preview"); err != nil {
		return Message{}, fmt.Errorf("email: %s preview: %w", kind, err)
	}
	v.Subject, v.Preview = m.Subject, m.Preview

	var hb, tb bytes.Buffer
	if err := c.html.ExecuteTemplate(&hb, "layout", v); err != nil {
		return Message{}, fmt.Errorf("email: %s html: %w", kind, err)
	}
	if err := c.text.ExecuteTemplate(&tb, "text", v); err != nil {
		return Message{}, fmt.Errorf("email: %s text: %w", kind, err)
	}
	m.HTML = hb.String()
	m.Text = strings.TrimSpace(tb.String()) + "\n"
	return m, nil
}
