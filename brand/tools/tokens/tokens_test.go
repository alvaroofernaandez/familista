package tokens

import (
	"strings"
	"testing"
)

func TestHexResolvesReferences(t *testing.T) {
	tk, _ := loadForTest(t)
	for path, want := range map[string]string{
		"theme.dark.bg":  "#081431",
		"theme.light.bg": "#FFFDF6",
		"color.white":    "#FFFFFF",
	} {
		got, err := tk.Hex(splitPath(path)...)
		if err != nil || got != want {
			t.Errorf("Hex(%s) = %q, %v; want %q", path, got, err, want)
		}
	}
	if _, err := tk.Hex("theme", "nope"); err == nil {
		t.Error("want an error for a missing token")
	}
}

func splitPath(p string) []string { return strings.Split(p, ".") }
