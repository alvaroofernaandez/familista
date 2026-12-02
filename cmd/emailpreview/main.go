// Command emailpreview renders every email into brand/emails/preview.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alvaroofernaandez/familista/internal/email"
)

func main() {
	dir := "brand/emails/preview"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err)
	}
	write(filepath.Join(dir, "logo.png"), email.LogoPNG())
	samples := email.Samples()
	for _, k := range email.Kinds() {
		m, err := email.Render(k, samples[k])
		if err != nil {
			fail(err)
		}
		write(filepath.Join(dir, string(k)+".html"), []byte(strings.ReplaceAll(m.HTML, "cid:"+email.LogoCID, "logo.png")))
		write(filepath.Join(dir, string(k)+".txt"), []byte("Asunto: "+m.Subject+"\nPrevisualización: "+m.Preview+"\n\n"+m.Text))
	}
	fmt.Println("emails written to", dir)
}

func write(p string, b []byte) {
	if err := os.WriteFile(p, b, 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
