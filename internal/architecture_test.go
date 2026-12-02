package internal_test

import (
	"encoding/json"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

const module = "github.com/alvaroofernaandez/familista"

type listedPkg struct {
	ImportPath string
	Imports    []string
}

// featurePkgs are the screaming-architecture feature packages (D19).
var featurePkgs = []string{"cuentas", "familias", "listas", "reservas", "ocasiones", "sugerencias", "fotos", "amigo", "metricas"}

// sharedPkgs may be imported by any feature package.
var sharedPkgs = []string{"db", "mail", "email", "ratelimit"}

// exceptions lists extra allowed edges, package -> imported packages (both
// relative to the module). Start empty; every entry needs a reason.
var exceptions = map[string][]string{
	// emailpreview renders the email templates to disk for design review.
	"cmd/emailpreview": {"internal/email"},
}

// checkImports returns one message per forbidden internal import edge.
func checkImports(pkgs []listedPkg, exceptions map[string][]string) []string {
	var out []string
	for _, p := range pkgs {
		from := strings.TrimPrefix(p.ImportPath, module+"/")
		for _, imp := range p.Imports {
			if !strings.HasPrefix(imp, module+"/") {
				continue
			}
			to := strings.TrimPrefix(imp, module+"/")
			if slices.Contains(exceptions[from], to) || allowed(from, to) {
				continue
			}
			out = append(out, from+" must not import "+to)
		}
	}
	return out
}

func allowed(from, to string) bool {
	switch {
	case from == "internal/app":
		return true // composition root
	case from == "internal/db", from == "internal/mail", from == "internal/email", from == "internal/ratelimit":
		return false // leaf packages import no internal package
	case strings.HasPrefix(from, "cmd/"):
		return to == "internal/app"
	case isFeature(from):
		return slices.Contains(sharedPkgs, strings.TrimPrefix(to, "internal/"))
	}
	return true
}

func isFeature(p string) bool {
	return slices.Contains(featurePkgs, strings.TrimPrefix(p, "internal/")) && strings.HasPrefix(p, "internal/")
}

func TestArchitectureImportAllowlist(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go list")
	}
	out, err := exec.Command("go", "list", "-json", "../cmd/...", "../internal/...").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	var pkgs []listedPkg
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for dec.More() {
		var p listedPkg
		if err := dec.Decode(&p); err != nil {
			t.Fatal(err)
		}
		pkgs = append(pkgs, p)
	}
	if len(pkgs) == 0 {
		t.Fatal("go list returned no packages")
	}
	for _, v := range checkImports(pkgs, exceptions) {
		t.Error(v)
	}
}

func TestArchitectureCheckerCatchesPlantedViolations(t *testing.T) {
	pkg := func(from string, imports ...string) listedPkg {
		for i := range imports {
			imports[i] = module + "/" + imports[i]
		}
		return listedPkg{ImportPath: module + "/" + from, Imports: imports}
	}
	cases := []struct {
		name string
		pkg  listedPkg
		bad  bool
	}{
		{"feature to feature", pkg("internal/listas", "internal/familias"), true},
		{"feature to db", pkg("internal/listas", "internal/db"), false},
		{"feature to mail", pkg("internal/reservas", "internal/mail", "internal/email"), false},
		{"feature to app", pkg("internal/listas", "internal/app"), true},
		{"db to any internal", pkg("internal/db", "internal/cuentas"), true},
		{"cmd to feature", pkg("cmd/familista", "internal/listas"), true},
		{"cmd to app", pkg("cmd/familista", "internal/app"), false},
		{"mail to feature", pkg("internal/mail", "internal/cuentas"), true},
		{"app to anything", pkg("internal/app", "internal/listas", "web"), false},
		{"stdlib and third party ignored", listedPkg{ImportPath: module + "/internal/listas", Imports: []string{"net/http", "modernc.org/sqlite"}}, false},
	}
	for _, c := range cases {
		got := checkImports([]listedPkg{c.pkg}, nil)
		if (len(got) > 0) != c.bad {
			t.Errorf("%s: violations = %v, want bad=%v", c.name, got, c.bad)
		}
	}
	// An exception admits exactly the listed edge.
	p := pkg("internal/listas", "internal/familias")
	if got := checkImports([]listedPkg{p}, map[string][]string{"internal/listas": {"internal/familias"}}); len(got) != 0 {
		t.Errorf("exception not honoured: %v", got)
	}
}
