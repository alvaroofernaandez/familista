package tokens

import (
	"fmt"
	"sort"
	"testing"
)

func loadForTest(t *testing.T) (*Tokens, string) {
	t.Helper()
	tk, root, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return tk, root
}

func TestDeclaredPairsCoverEveryRole(t *testing.T) {
	tk, _ := loadForTest(t)
	pairs := tk.Pairs()
	if len(pairs) < 40 {
		t.Fatalf("want >= 40 declared pairs, got %d (a vacuous pass is not a pass)", len(pairs))
	}
	kinds := map[string]bool{}
	for _, p := range pairs {
		kinds[p.Kind] = true
	}
	var got []string
	for k := range kinds {
		got = append(got, k)
	}
	sort.Strings(got)
	if fmt.Sprint(got) != "[large text ui]" {
		t.Fatalf("kinds = %v, want [large text ui]", got)
	}
}

func TestThresholdsMatchWCAG(t *testing.T) {
	tk, _ := loadForTest(t)
	want := map[string]map[string]float64{
		"normal": {"text": 4.5, "large": 3, "ui": 3},
		"more":   {"text": 7, "large": 4.5, "ui": 4.5},
	}
	for mode, kinds := range want {
		for k, v := range kinds {
			if got := tk.Thresholds(mode)[k]; got != v {
				t.Errorf("threshold %s/%s = %v, want %v", mode, k, got, v)
			}
		}
	}
}

func TestContrastEveryThemeAccentContrast(t *testing.T) {
	tk, _ := loadForTest(t)
	rules := parseRules(tk.BuildCSS())
	pairs := tk.Pairs()
	themes := []struct {
		name, theme string
		osDark      bool
	}{
		{"light", "light", false},
		{"dark", "dark", false},
		{"system (OS light)", "system", false},
		{"system (OS dark)", "system", true},
	}
	for _, th := range themes {
		for _, accent := range tk.Accents() {
			for _, c := range []string{"normal", "more"} {
				t.Run(fmt.Sprintf("%s/%s/%s", th.name, accent, c), func(t *testing.T) {
					attrs := map[string]string{"data-theme": th.theme, "data-accent": accent}
					if c == "more" {
						attrs["data-contrast"] = "more"
					}
					vars := resolveVars(rules, state{attrs, th.osDark})
					min := tk.Thresholds(c)
					for _, p := range pairs {
						a, b := vars["--"+p.FG], vars["--"+p.BG]
						if a == "" || b == "" {
							t.Errorf("%s on %s: unresolved (%q, %q)", p.FG, p.BG, a, b)
							continue
						}
						if r := Contrast(a, b); r < min[p.Kind] {
							t.Errorf("%s %s on %s %s [%s] %.2f < %v", p.FG, a, p.BG, b, p.Kind, r, min[p.Kind])
						}
					}
				})
			}
		}
	}
}

func TestContrastCombinationCount(t *testing.T) {
	tk, _ := loadForTest(t)
	if n := len(tk.Accents()) * 4 * 2; n != 32 {
		t.Fatalf("theme x accent x contrast combinations = %d, want 32", n)
	}
}

func TestDefaultResolvesToLightTintaAndPassesAA(t *testing.T) {
	tk, _ := loadForTest(t)
	vars := resolveVars(parseRules(tk.BuildCSS()), state{attrs: map[string]string{}})
	if vars["--bg"] != "#FFFDF6" {
		t.Fatalf("--bg = %q, want #FFFDF6", vars["--bg"])
	}
	min := tk.Thresholds("normal")
	for _, p := range tk.Pairs() {
		if r := Contrast(vars["--"+p.FG], vars["--"+p.BG]); r < min[p.Kind] {
			t.Errorf("%s on %s: %.2f < %v", p.FG, p.BG, r, min[p.Kind])
		}
	}
}

func TestOSDarkDoesNotOverrideExplicitLight(t *testing.T) {
	tk, _ := loadForTest(t)
	vars := resolveVars(parseRules(tk.BuildCSS()), state{attrs: map[string]string{"data-theme": "light"}, osDark: true})
	if vars["--bg"] != "#FFFDF6" {
		t.Fatalf("--bg = %q, want #FFFDF6", vars["--bg"])
	}
}
