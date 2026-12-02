package scene

import (
	"strings"
	"testing"
)

func TestTextIsOutlinedNotFontDependent(t *testing.T) {
	Root = "../../.."
	c := NewCanvas(400, 100)
	c.Text(200, 60, 40, 700, "middle", Ink, "Hola ñ")
	svg := c.Svg()
	if strings.Contains(svg, "<text") || strings.Contains(svg, "font-family") {
		t.Fatalf("SVG still depends on an installed font:\n%.300s", svg)
	}
	if !strings.Contains(svg, `aria-label="Hola ñ"`) || !strings.Contains(svg, "<path") {
		t.Fatalf("expected an outlined, labelled text group:\n%.300s", svg)
	}
}

func TestTextAnchorsMoveTheOutline(t *testing.T) {
	Root = "../../.."
	at := func(anchor string) string {
		c := NewCanvas(400, 100)
		c.Text(200, 60, 40, 700, anchor, Ink, "Familista")
		return c.Svg()
	}
	if at("start") == at("middle") || at("middle") == at("end") {
		t.Fatal("anchor has no effect on the outline position")
	}
	if at("middle") != at("middle") {
		t.Fatal("not deterministic")
	}
}
