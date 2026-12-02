package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alvaroofernaandez/familista/brand/tools/scene"
)

func TestMain(m *testing.M) {
	scene.Root = "../../../.."
	os.Exit(m.Run())
}

func TestImagesAreDeterministic(t *testing.T) {
	if len(images()) != 10 {
		t.Fatalf("want 10 images, got %d", len(images()))
	}
	for _, im := range images() {
		a, b := im.build().Svg(), im.build().Svg()
		if a != b {
			t.Errorf("%s: two runs differ", im.name)
		}
	}
}

func TestTemplatesKeepThePlaceholder(t *testing.T) {
	for _, name := range []string{"og-invitacion-plantilla", "og-carta-plantilla"} {
		for _, im := range images() {
			if im.name != name {
				continue
			}
			svg := im.build().Svg()
			if !strings.Contains(svg, `id="nombre"`) || !strings.Contains(svg, ">"+placeholder+"<") {
				t.Errorf("%s: placeholder text with id=\"nombre\" missing", name)
			}
		}
	}
}

// Two full renders, SVG and PNG, are byte-identical and each PNG stays under 300 KB.
func TestPNGsAreIdenticalAndSmall(t *testing.T) {
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert not installed")
	}
	env := scene.Fontconfig()
	dir := t.TempDir()
	for _, im := range images() {
		var first []byte
		for run := 0; run < 2; run++ {
			svg := filepath.Join(dir, im.name+".svg")
			png := filepath.Join(dir, im.name+".png")
			if err := os.WriteFile(svg, []byte(im.build().Svg()), 0o644); err != nil {
				t.Fatal(err)
			}
			var extra []string
			if im.zoom > 1 {
				extra = []string{"-z", "2"}
			}
			if err := scene.Rasterise(env, svg, png, extra...); err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(png)
			if len(got) > 300*1024 {
				t.Errorf("%s: %d bytes, want <= 307200", im.name, len(got))
			}
			if run == 0 {
				first = got
			} else if !bytes.Equal(first, got) {
				t.Errorf("%s: PNG differs between two runs", im.name)
			}
		}
	}
}
