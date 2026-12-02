package tokens

import (
	"regexp"
	"sort"
	"strings"
)

// Minimal CSS cascade simulator for the generated tokens.css.
// Supports :root, [attr="value"] compounds, comma lists and one level of
// @media (prefers-color-scheme: dark). Enough to resolve custom properties for a
// given set of <html> data-attributes, honouring specificity and source order.

type cssRule struct {
	selector    string
	specificity int
	order       int
	decls       map[string]string
	dark        bool
}

var (
	commentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)
	declRe    = regexp.MustCompile(`(--[\w-]+)\s*:\s*([^;]+);`)
	attrRe    = regexp.MustCompile(`\[[^\]]+\]`)
	attrKVRe  = regexp.MustCompile(`\[([\w-]+)(?:="([^"]*)")?\]`)
	darkRe    = regexp.MustCompile(`prefers-color-scheme:\s*dark`)
)

func parseDecls(body string) map[string]string {
	out := map[string]string{}
	for _, m := range declRe.FindAllStringSubmatch(body, -1) {
		out[m[1]] = strings.TrimSpace(m[2])
	}
	return out
}

func parseRules(css string) []cssRule {
	src := commentRe.ReplaceAllString(css, "")
	var rules []cssRule
	order := 0
	var walk func(text string, dark bool)
	walk = func(text string, dark bool) {
		i := 0
		for i < len(text) {
			open := strings.Index(text[i:], "{")
			if open < 0 {
				break
			}
			open += i
			head := strings.TrimSpace(text[i:open])
			depth, j := 1, open+1
			for j < len(text) && depth > 0 {
				switch text[j] {
				case '{':
					depth++
				case '}':
					depth--
				}
				j++
			}
			body := text[open+1 : j-1]
			switch {
			case strings.HasPrefix(head, "@media"):
				walk(body, darkRe.MatchString(head))
			case !strings.HasPrefix(head, "@"):
				for _, sel := range strings.Split(head, ",") {
					sel = strings.TrimSpace(sel)
					spec := len(attrRe.FindAllString(sel, -1))
					if strings.Contains(sel, ":root") {
						spec++
					}
					rules = append(rules, cssRule{sel, spec, order, parseDecls(body), dark})
					order++
				}
			}
			i = j
		}
	}
	walk(src, false)
	return rules
}

type state struct {
	attrs  map[string]string
	osDark bool
}

func (r cssRule) matches(s state) bool {
	if r.dark && !s.osDark {
		return false
	}
	if !strings.HasPrefix(r.selector, ":root") && !strings.HasPrefix(r.selector, "[") {
		return false
	}
	for _, m := range attrKVRe.FindAllStringSubmatch(r.selector, -1) {
		v, ok := s.attrs[m[1]]
		if !ok {
			return false
		}
		if m[2] != "" && v != m[2] {
			return false
		}
	}
	return true
}

func resolveVars(rules []cssRule, s state) map[string]string {
	var hit []cssRule
	for _, r := range rules {
		if r.matches(s) {
			hit = append(hit, r)
		}
	}
	sort.SliceStable(hit, func(i, j int) bool {
		if hit[i].specificity != hit[j].specificity {
			return hit[i].specificity < hit[j].specificity
		}
		return hit[i].order < hit[j].order
	})
	out := map[string]string{}
	for _, r := range hit {
		for k, v := range r.decls {
			out[k] = v
		}
	}
	return out
}
