package internal_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Patterns are assembled so this file never matches itself.
var forbidden = []struct {
	re     *regexp.Regexp
	reason string
}{
	{regexp.MustCompile(`time\.` + `Sleep\(`), "time.Sleep makes tests slow and flaky: poll a condition with a deadline"},
	{regexp.MustCompile(`os\.` + `MkdirTemp\(`), "use t.TempDir(), which cleans up"},
	{regexp.MustCompile(`err\.Error\(\)\s*[=!]=`), "compare errors with errors.Is / errors.As, not their text"},
	{regexp.MustCompile(`\.Error\(\), "`), "do not compare or match error text; use errors.Is / errors.As"},
}

// scan returns one message per forbidden construct found in src.
func scan(name, src string) []string {
	var out []string
	for i, line := range strings.Split(src, "\n") {
		for _, f := range forbidden {
			if f.re.MatchString(line) {
				out = append(out, name+":"+strconv.Itoa(i+1)+": "+f.reason)
			}
		}
	}
	return out
}

func TestHygiene(t *testing.T) {
	for _, root := range []string{".", "../cmd"} {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
				return err
			}
			if filepath.Base(p) == "hygiene_test.go" && filepath.Dir(p) == "." {
				return nil
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for _, v := range scan(p, string(src)) {
				t.Error(v)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}
}

func TestHygieneScannerCatchesPlantedViolations(t *testing.T) {
	bad := []string{
		"\ttime." + "Sleep(time.Second)",
		"\td, _ := os." + "MkdirTemp(\"\", \"x\")",
		"\tif err.Error() == \"boom\" {",
		"\tif err.Error() != \"boom\" {",
		"\tt.Fatalf(\"%s\", err.Error(), \"extra\")",
	}
	for _, line := range bad {
		if len(scan("x.go", line)) == 0 {
			t.Errorf("not caught: %s", line)
		}
	}
	if got := scan("x.go", "\tif errors.Is(err, io.EOF) {"); len(got) != 0 {
		t.Errorf("false positive: %v", got)
	}
}
