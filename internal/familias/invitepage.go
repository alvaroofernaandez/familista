package familias

import (
	"errors"
	"html"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
)

// joinPages are where the built join page may live (Astro directory or file format).
var joinPages = []string{"unirse/index.html", "unirse.html"}

var (
	titleTag = regexp.MustCompile(`<title>[^<]*</title>`)
	descTag  = regexp.MustCompile(`<meta name="description" content="[^"]*"\s*/?>`)
)

// handleInvitePage serves the built join page at /i/{code} with the title,
// description and Open Graph tags of the inviting family, so the link shows
// a proper preview when shared. Unknown, expired or revoked codes get the
// page untouched with status 404; the page then shows the expired state.
func (s *Service) handleInvitePage(w http.ResponseWriter, r *http.Request) {
	page, err := s.joinPage()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	status := http.StatusOK
	in, err := s.lookupInvite(r)
	switch {
	case err == nil:
		page = injectMeta(page, pageMeta{
			Title:       "Únete a " + in.Familia + " · Familista",
			Description: inviteDescription(in),
			URL:         s.cfg.PublicURL + "/i/" + in.Code,
			Image:       s.cfg.PublicURL + "/og/familista.png",
		})
	case errors.Is(err, errNotFound):
		status = http.StatusNotFound
	default:
		s.log.Error("invite page", "err", err)
		status = http.StatusInternalServerError
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write([]byte(page))
}

func inviteDescription(in invite) string {
	if in.InvitadoPor != "" {
		return in.InvitadoPor + " te invita a " + in.Familia + " en Familista: escribe tu carta y mira las de los demás."
	}
	return "Te invitan a " + in.Familia + " en Familista: escribe tu carta y mira las de los demás."
}

func (s *Service) joinPage() (string, error) {
	if s.cfg.Site == nil {
		return "", fs.ErrNotExist
	}
	for _, name := range joinPages {
		if b, err := fs.ReadFile(s.cfg.Site, name); err == nil {
			return string(b), nil
		}
	}
	return "", fs.ErrNotExist
}

type pageMeta struct {
	Title, Description, URL, Image string
}

// injectMeta replaces the page's title and description and adds Open Graph
// tags before </head>. Every value is HTML-escaped.
func injectMeta(page string, m pageMeta) string {
	title, desc := html.EscapeString(m.Title), html.EscapeString(m.Description)
	page = titleTag.ReplaceAllLiteralString(page, "<title>"+title+"</title>")
	page = descTag.ReplaceAllLiteralString(page, `<meta name="description" content="`+desc+`">`)
	tags := []string{
		`<meta name="robots" content="noindex">`,
		`<meta property="og:type" content="website">`,
		`<meta property="og:site_name" content="Familista">`,
		`<meta property="og:locale" content="es_ES">`,
		`<meta property="og:title" content="` + title + `">`,
		`<meta property="og:description" content="` + desc + `">`,
		`<meta property="og:url" content="` + html.EscapeString(m.URL) + `">`,
		`<meta property="og:image" content="` + html.EscapeString(m.Image) + `">`,
		`<meta name="twitter:card" content="summary_large_image">`,
	}
	return strings.Replace(page, "</head>", strings.Join(tags, "")+"</head>", 1)
}
