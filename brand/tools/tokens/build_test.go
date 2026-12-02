package tokens

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSelectorsAreEmitted(t *testing.T) {
	tk, _ := loadForTest(t)
	css := tk.BuildCSS()
	sels := []string{
		":root", `[data-theme="dark"]`, `[data-theme="system"]`,
		"@media (prefers-color-scheme: dark)", "@media (prefers-reduced-motion: reduce)",
		`[data-density="compact"]`, `[data-font="easy"]`, `[data-headings="plain"]`,
		`[data-motion="reduce"]`, `[data-contrast="more"]`,
	}
	for _, s := range []string{"s", "m", "l", "xl"} {
		sels = append(sels, fmt.Sprintf(`[data-text-size="%s"]`, s))
	}
	for _, a := range []string{"tinta", "lacre", "acebo", "ciruela"} {
		sels = append(sels, fmt.Sprintf(`[data-accent="%s"]`, a),
			fmt.Sprintf(`[data-theme="dark"][data-accent="%s"]`, a),
			fmt.Sprintf(`[data-theme="system"][data-accent="%s"]`, a))
	}
	for _, s := range sels {
		if !strings.Contains(css, s) {
			t.Errorf("missing %s", s)
		}
	}
}

func TestNoTailwindBlocks(t *testing.T) {
	tk, _ := loadForTest(t)
	if css := tk.BuildCSS(); strings.Contains(css, "@theme") {
		t.Fatal("tokens.css must be plain custom properties (D13), found @theme")
	}
}

func TestFontFaces(t *testing.T) {
	tk, _ := loadForTest(t)
	css := tk.BuildCSS()
	for _, fam := range []string{"Gluten", "Schibsted Grotesk", "Atkinson Hyperlegible Next"} {
		if !strings.Contains(css, `font-family: "`+fam+`"`) {
			t.Errorf("missing family %s", fam)
		}
	}
	if n := strings.Count(css, "@font-face"); n != 5 {
		t.Errorf("@font-face = %d, want 5", n)
	}
	if n := strings.Count(css, "font-display: swap"); n != 5 {
		t.Errorf("font-display: swap = %d, want 5", n)
	}
	for _, s := range []string{`format("woff2")`, `url("../fonts/Gluten.woff2")`, "font-weight: 400 900", "font-weight: 200 800"} {
		if !strings.Contains(css, s) {
			t.Errorf("missing %s", s)
		}
	}
}

func TestEveryTokenIsEmitted(t *testing.T) {
	tk, _ := loadForTest(t)
	css := tk.BuildCSS()
	leaves := tk.Leaves()
	if len(leaves) <= 300 {
		t.Fatalf("only %d tokens, want > 300", len(leaves))
	}
	for _, l := range leaves {
		if n := VarName(l.Path); !strings.Contains(css, n+":") {
			t.Errorf("%s (%s) not declared", n, strings.Join(l.Path, "."))
		}
	}
	for _, n := range []string{
		"--ink", "--bg", "--surface", "--accent", "--accent-fg", "--success-bg", "--danger-border",
		"--tinta-500", "--corona-400", "--lacre-500", "--arena-50", "--focus-ring-width",
		"--space-4", "--radius-md", "--shadow-md", "--dur-base", "--ease-out", "--z-dialog",
		"--font-gluten", "--font-heading", "--font-body", "--fs-body", "--fs-display", "--button-height", "--input-height",
		"--card-radius", "--chip-radius", "--toast-radius", "--dialog-radius", "--root-size",
	} {
		if !regexp.MustCompile(regexp.QuoteMeta(n) + ":").MatchString(css) {
			t.Errorf("%s not defined", n)
		}
	}
}

func TestBrandAnchorsStayPinned(t *testing.T) {
	tk, _ := loadForTest(t)
	for _, a := range []struct{ scale, step, hex string }{
		{"tinta", "700", "#2D4E9C"}, {"corona", "400", "#F7C843"}, {"lacre", "500", "#E94B3C"}, {"arena", "50", "#FFFDF6"},
	} {
		got := tk.Lookup([]string{"color", a.scale, a.step}).M["$value"]
		if got != a.hex {
			t.Errorf("color.%s.%s = %v, want %s", a.scale, a.step, got, a.hex)
		}
	}
}

func TestTokensCSSOnDiskIsUpToDate(t *testing.T) {
	tk, root := loadForTest(t)
	onDisk, err := os.ReadFile(filepath.Join(root, CSSPath))
	if err != nil {
		t.Fatal(err)
	}
	if string(onDisk) != tk.BuildCSS() {
		t.Fatalf("%s is stale: run `go run ./brand/tools/cmd/tokens`", CSSPath)
	}
}
