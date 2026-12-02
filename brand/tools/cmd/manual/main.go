// Command manual compiles the Familista brand manual into brand/manual/manual.html
// (one self-contained file: CSS, fonts, SVG and PNG inlined) and brand/manual/manual.pdf
// (printed with headless Brave).
//
//	go run ./brand/tools/cmd/manual            # from the repository root
//	go run ./brand/tools/cmd/manual -shots     # also refresh the screenshots
//
// Screenshots of the component gallery and of the email previews are cached in
// brand/manual/shots and only retaken with -shots or when missing. Flags -pdf=false
// skips the PDF.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

const braveApp = "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"

func main() {
	root := flag.String("root", ".", "repository root")
	refresh := flag.Bool("shots", false, "retake the screenshots even when cached")
	pdf := flag.Bool("pdf", true, "also print manual.pdf")
	brave := flag.String("brave", braveApp, "path of the Brave binary")
	flag.Parse()

	shots := filepath.Join(*root, "brand/manual/shots")
	if *refresh || !hasShots(shots) {
		if err := takeShots(*brave, *root, shots); err != nil {
			log.Fatal(err)
		}
	}
	html, err := Build(*root)
	if err != nil {
		log.Fatal(err)
	}
	out := filepath.Join(*root, "brand/manual/manual.html")
	if err := os.WriteFile(out, []byte(html), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s %d KB\n", out, len(html)/1024)
	if !*pdf {
		return
	}
	abs, _ := filepath.Abs(out)
	dst := filepath.Join(filepath.Dir(abs), "manual.pdf")
	cmd := exec.Command(*brave, "--headless", "--disable-gpu", "--no-pdf-header-footer",
		"--virtual-time-budget=20000", "--print-to-pdf="+dst, "file://"+abs)
	if b, err := cmd.CombinedOutput(); err != nil {
		log.Fatalf("brave: %v\n%s", err, b)
	}
	if st, err := os.Stat(dst); err == nil {
		fmt.Printf("%s %.1f MB\n", dst, float64(st.Size())/1e6)
	}
}
