package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const (
	galleryWidth = 1300
	emailWidth   = 640
	maxSlice     = 760 // tallest gallery slice, in screenshot pixels
)

func hasShots(dir string) bool {
	m, _ := filepath.Glob(filepath.Join(dir, "*.png"))
	return len(m) > 0
}

// brave takes a screenshot of url into dst. extra holds additional flags.
func brave(bin, url, dst string, w, h int, extra ...string) error {
	args := append([]string{"--headless", "--disable-gpu", "--hide-scrollbars", "--virtual-time-budget=5000",
		fmt.Sprintf("--window-size=%d,%d", w, h), "--screenshot=" + dst}, extra...)
	args = append(args, url)
	if b, err := exec.Command(bin, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("brave %s: %v\n%s", url, err, b)
	}
	return nil
}

// takeShots renders the component gallery (light and dark, sliced at whitespace) and
// every email preview (light and dark, cropped to its content).
func takeShots(bin, root, dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	abs, _ := filepath.Abs(root)
	tmp, err := os.MkdirTemp("", "manual-shots")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	for _, th := range []string{"light", "dark"} {
		full := filepath.Join(tmp, "gallery-"+th+".png")
		url := "file://" + filepath.Join(abs, "brand/components/index.html") + "?theme=" + th
		if err := brave(bin, url, full, galleryWidth, 16000); err != nil {
			return err
		}
		if err := sliceFile(full, filepath.Join(dir, "gallery-"+th), maxSlice); err != nil {
			return err
		}
	}
	previews, _ := filepath.Glob(filepath.Join(abs, "brand/emails/preview/*.html"))
	for _, p := range previews {
		name := strings.TrimSuffix(filepath.Base(p), ".html")
		for _, th := range []string{"light", "dark"} {
			full := filepath.Join(tmp, name+"-"+th+".png")
			extra := []string{"--blink-settings=preferredColorScheme=1"}
			if th == "dark" {
				extra = []string{"--blink-settings=preferredColorScheme=0"}
			}
			if err := brave(bin, "file://"+p, full, emailWidth, 2400, extra...); err != nil {
				return err
			}
			if err := cropFile(full, filepath.Join(dir, "email-"+name+"-"+th+".png")); err != nil {
				return err
			}
		}
	}
	return nil
}

func loadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// emptyRows reports for each row whether every pixel equals the page background
// (the top-left pixel).
func emptyRows(img image.Image) []bool {
	b := img.Bounds()
	bg := color.NRGBAModel.Convert(img.At(b.Min.X, b.Min.Y))
	out := make([]bool, b.Dy())
	for y := range out {
		out[y] = true
		for x := b.Min.X; x < b.Max.X; x++ {
			if color.NRGBAModel.Convert(img.At(x, b.Min.Y+y)) != bg {
				out[y] = false
				break
			}
		}
	}
	return out
}

func sub(img image.Image, y0, y1 int) image.Image {
	b := img.Bounds()
	return img.(interface {
		SubImage(image.Rectangle) image.Image
	}).SubImage(image.Rect(b.Min.X, b.Min.Y+y0, b.Max.X, b.Min.Y+y1))
}

// cropFile keeps the content of a screenshot: it drops the empty rows at the bottom.
func cropFile(src, dst string) error {
	img, err := loadPNG(src)
	if err != nil {
		return err
	}
	empty := emptyRows(img)
	end := len(empty)
	for end > 0 && empty[end-1] {
		end--
	}
	end = min(end+24, len(empty))
	return writePNG(dst, sub(img, 0, end))
}

// cuts returns the rows at which to slice a page of the given height: the middle of
// the last empty band of 20 rows or more inside each max-height window.
func cuts(empty []bool, max int) []int {
	end := len(empty)
	for end > 0 && empty[end-1] {
		end--
	}
	end = min(end+16, len(empty))
	type band struct{ a, b int }
	var bands []band
	for y := 0; y < end; {
		if !empty[y] {
			y++
			continue
		}
		z := y
		for z < end && empty[z] {
			z++
		}
		if z-y >= 20 {
			bands = append(bands, band{y, z})
		}
		y = z
	}
	sort.Slice(bands, func(i, j int) bool { return bands[i].a < bands[j].a })
	var out []int
	start := 0
	for end-start > max {
		cut, widest := -1, 0
		for _, bd := range bands {
			if mid := (bd.a + bd.b) / 2; mid > start+max/3 && mid <= start+max && bd.b-bd.a >= widest {
				cut, widest = mid, bd.b-bd.a
			}
		}
		if cut < 0 { // no band in the window: overshoot to the next one rather than cut through a component
			cut = start + max
			for _, bd := range bands {
				if mid := (bd.a + bd.b) / 2; mid > start+max {
					cut = mid
					break
				}
			}
		}
		out = append(out, cut)
		start = cut
	}
	return append(out, end)
}

func sliceFile(src, prefix string, max int) error {
	img, err := loadPNG(src)
	if err != nil {
		return err
	}
	start := 0
	for i, c := range cuts(emptyRows(img), max) {
		if err := writePNG(fmt.Sprintf("%s-%02d.png", prefix, i+1), sub(img, start, c)); err != nil {
			return err
		}
		start = c
	}
	return nil
}
