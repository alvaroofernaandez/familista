package main

import (
	"html"
	"os"
	"regexp"
	"strings"
	"testing"
)

// D8: nothing technical ever reaches the UI. This scans everything a person can
// read or hear in the showcase source: text nodes plus alt, aria-label, title and
// placeholder attributes. Ids, classes and data-* attributes are not visible and
// are not scanned.

var (
	dropBlocks  = regexp.MustCompile(`(?s)<!--.*?-->|<style\b.*?</style>|<script\b.*?</script>`)
	placeholder = regexp.MustCompile(`\{\{[^}]*\}\}`)
	visibleAttr = regexp.MustCompile(`(?i)\s(?:alt|aria-label|title|placeholder)="([^"]*)"`)
	anyTag      = regexp.MustCompile(`(?s)<[^>]*>`)
)

// visibleStrings returns every human-readable string of the page source.
func visibleStrings(src string) []string {
	src = dropBlocks.ReplaceAllString(src, " ")
	src = placeholder.ReplaceAllString(src, " ")
	var out []string
	for _, m := range visibleAttr.FindAllStringSubmatch(src, -1) {
		out = append(out, html.UnescapeString(m[1]))
	}
	for _, t := range strings.Split(anyTag.ReplaceAllString(src, "\n"), "\n") {
		if t = strings.TrimSpace(html.UnescapeString(t)); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// word matches a case-insensitive whole word; Go's \b is ASCII-only, so letters
// are bounded explicitly to keep accents ("parámetro") working.
func word(alts string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}_])(` + alts + `)(?:[^\p{L}\p{N}_]|$)`)
}

var forbidden = []struct {
	name string
	re   *regexp.Regexp
}{
	{"uuid", regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)},
	{"identifier", word(`ids?|uuid|slug|hash`)},
	{"http status", regexp.MustCompile(`(?i)\bhttp\b|(?:^|[^\p{L}\p{N},.])(?:40[0-9]|50[0-9])(?:[^\p{L}\p{N},.]|$)`)},
	{"error code", regexp.MustCompile(`ERR_\w+|\bP\d{4}\b|(?i:código de error|error \d+)`)},
	{"raw url", regexp.MustCompile(`(?i)https?://|www\.|\.(?:com|org|net)/`)},
	{"raw timestamp", regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d`)},
	{"field or enum name", regexp.MustCompile(`\b[a-z]+_[a-z_]+\b|\b[A-Z]{3,}_[A-Z_]+\b|\b(?:PENDING|ACTIVE|NULL)\b`)},
	{"stack or path", regexp.MustCompile(`(?i)\bat \w+\.\w+\(|\.(?:go|js|ts|html):\d+|(?:^|\s)/(?:\w+/)+\w+`)},
	{"jargon", word(`token|null|undefined|nan|servidor|base de datos|api|json|request|endpoint|cache|caché|timeout|backend|query|payload|webhook|cookies?|parámetro|excepción|sesión expirada|debug|logs?|exception|stack trace|error de validación`)},
}

func TestShowcaseCopyHasNothingTechnical(t *testing.T) {
	b, err := os.ReadFile("../index.src.html")
	if err != nil {
		t.Fatal(err)
	}
	strs := visibleStrings(string(b))
	if len(strs) < 100 {
		t.Fatalf("only %d visible strings found: the extractor is broken", len(strs))
	}
	for _, s := range strs {
		for _, f := range forbidden {
			if m := f.re.FindString(s); m != "" {
				t.Errorf("%s in %q (matched %q)", f.name, s, strings.TrimSpace(m))
			}
		}
	}
}

func TestCopyDetectorCatchesTechnicalCopy(t *testing.T) {
	for _, bad := range []string{
		`<p>Error 500 en el servidor</p>`,
		`<button aria-label="token caducado">x</button>`,
		`<p>3f2b8c1e-9a4d-4c1b-8e7f-0a1b2c3d4e5f</p>`,
		`<a href="#">https://tienda.example.com/p/123</a>`,
		`<p>wish_id undefined</p>`,
	} {
		hit := false
		for _, s := range visibleStrings(bad) {
			for _, f := range forbidden {
				hit = hit || f.re.MatchString(s)
			}
		}
		if !hit {
			t.Errorf("detector missed %s", bad)
		}
	}
}
