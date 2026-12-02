package hand

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// F formats like Python's f"{v:.{nd}f}" (no trailing-zero stripping).
func F(v float64, nd int) string { return strconv.FormatFloat(v, 'f', nd, 64) }

// Repr formats a float like Python's str(float) for the magnitudes the brand tools print.
func Repr(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

// Rsvg rasterises an SVG file with rsvg-convert; extra holds additional CLI flags.
func Rsvg(svg, png string, extra ...string) error {
	args := append(append([]string{}, extra...), svg, "-o", png)
	out, err := exec.Command("rsvg-convert", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("rsvg-convert: %v: %s", err, out)
	}
	return nil
}

// Plain is the shortest decimal form of v (338 stays 338, no forced ".0").
func Plain(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
