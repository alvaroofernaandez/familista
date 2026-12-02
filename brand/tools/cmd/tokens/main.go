// Command tokens writes web/static/css/tokens.css from brand/tokens/tokens.json.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/alvaroofernaandez/familista/brand/tools/tokens"
)

func main() {
	t, root, err := tokens.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tokens:", err)
		os.Exit(1)
	}
	out := filepath.Join(root, tokens.CSSPath)
	css := t.BuildCSS()
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "tokens:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(out, []byte(css), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "tokens:", err)
		os.Exit(1)
	}
	fmt.Printf("tokens: wrote %s (%d bytes)\n", out, len(css))
}
