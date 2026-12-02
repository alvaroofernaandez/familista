// Command social writes the Familista sharing and marketing images into brand/social:
// Open Graph cards (default, invitation, carta; the last two also as templates with a
// placeholder name), launch formats and the landing hero layouts. The README banner
// is not here: it is docs/readme/hero, made by cmd/readme.
//
//	go run ./brand/tools/cmd/social            # from the repository root
//
// Text is outlined from Gluten (harfbuzz), except the live name of the *-plantilla files; the
// PNGs never depend on installed fonts. PNGs are optimised with oxipng when present.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/alvaroofernaandez/familista/brand/tools/scene"
)

func main() {
	flag.StringVar(&scene.Root, "root", ".", "repository root")
	flag.Parse()
	out := filepath.Join(scene.Root, "brand/social")
	if err := os.MkdirAll(out, 0o755); err != nil {
		log.Fatal(err)
	}
	env := scene.Fontconfig()
	for _, im := range images() {
		svg := filepath.Join(out, im.name+".svg")
		png := filepath.Join(out, im.name+".png")
		if err := os.WriteFile(svg, []byte(im.build().Svg()), 0o644); err != nil {
			log.Fatal(err)
		}
		var extra []string
		if im.zoom > 1 {
			extra = []string{"-z", fmt.Sprint(im.zoom)}
		}
		if err := scene.Rasterise(env, svg, png, extra...); err != nil {
			log.Fatal(err)
		}
		fmt.Println("wrote", png)
	}
}
