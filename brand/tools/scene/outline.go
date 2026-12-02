package scene

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/alvaroofernaandez/familista/brand/tools/hand"
)

// Text is set as outlines, not as <text>, so an SVG looks the same on a machine
// without Gluten. Shaping (kerning included) and outlines come from harfbuzz
// (hb-shape, hb-vector: brew install harfbuzz), the same tools as cmd/wordmarks.

const fontFile = "brand/fonts/Gluten-Variable.ttf"

type outlined struct {
	d    string  // path data in font units, y up
	adv  float64 // advance width in font units
	upem float64
}

var (
	outlineMu    sync.Mutex
	outlineCache = map[string]outlined{}
	upemCache    float64
	pathRe       = regexp.MustCompile(`<path d="([^"]*)"`)
)

func hb(args ...string) []byte {
	out, err := exec.Command(args[0], args[1:]...).Output()
	if err != nil {
		log.Fatalf("%s: %v (is harfbuzz installed? brew install harfbuzz)", args[0], err)
	}
	return out
}

// unitsPerEm reads the head table of the font.
func unitsPerEm(font string) float64 {
	if upemCache != 0 {
		return upemCache
	}
	b, err := os.ReadFile(font)
	if err != nil {
		log.Fatal(err)
	}
	n := int(binary.BigEndian.Uint16(b[4:]))
	for i := 0; i < n; i++ {
		rec := b[12+16*i:]
		if string(rec[:4]) == "head" {
			off := binary.BigEndian.Uint32(rec[8:])
			upemCache = float64(binary.BigEndian.Uint16(b[off+18:]))
			return upemCache
		}
	}
	log.Fatalf("%s: no head table", font)
	return 0
}

func outline(weight int, s string) outlined {
	outlineMu.Lock()
	defer outlineMu.Unlock()
	key := fmt.Sprintf("%d|%s", weight, s)
	if o, ok := outlineCache[key]; ok {
		return o
	}
	font := filepath.Join(Root, fontFile)
	va := fmt.Sprintf("--variations=wght=%d", weight)
	var gl []struct{ Ax int }
	if err := json.Unmarshal(hb("hb-shape", font, "--features=kern", "--output-format=json", va, s), &gl); err != nil {
		log.Fatal(err)
	}
	o := outlined{upem: unitsPerEm(font)}
	for _, g := range gl {
		o.adv += float64(g.Ax)
	}
	var d strings.Builder
	for _, m := range pathRe.FindAllSubmatch(hb("hb-vector", font, "--features=kern", "--precision=2", "--background=none", va, s), -1) {
		d.Write(m[1])
	}
	o.d = d.String()
	outlineCache[key] = o
	return o
}

// Text draws s in Gluten at the given weight as filled outlines. x is the anchor
// point ("start", "middle" or "end"), y the baseline.
func (c *Canvas) Text(x, y, size float64, weight int, anchor, fill, s string) {
	o := outline(weight, s)
	k := size / o.upem
	switch anchor {
	case "middle":
		x -= o.adv * k / 2
	case "end":
		x -= o.adv * k
	}
	c.Add(`<g role="img" aria-label="%s"><path transform="translate(%s %s) scale(%s -%s)" d="%s" fill="%s"/></g>`,
		Esc(s), N(x), N(y), hand.Num(k, 6), hand.Num(k, 6), o.d, fill)
}
