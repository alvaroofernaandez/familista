package tokens

import (
	"math"
	"strconv"
	"strings"
)

func lin(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// Luminance parses #RGB, #RRGGBB or #RRGGBBAA. Alpha is ignored (never used for text pairs).
func Luminance(hex string) float64 {
	h := strings.TrimPrefix(hex, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	ch := func(i int) float64 {
		n, err := strconv.ParseUint(h[i:i+2], 16, 8)
		if err != nil {
			panic("bad colour " + hex)
		}
		return lin(float64(n) / 255)
	}
	return 0.2126*ch(0) + 0.7152*ch(2) + 0.0722*ch(4)
}

// Contrast is the WCAG contrast ratio between two colours.
func Contrast(a, b string) float64 {
	x, y := Luminance(a), Luminance(b)
	return (math.Max(x, y) + 0.05) / (math.Min(x, y) + 0.05)
}
