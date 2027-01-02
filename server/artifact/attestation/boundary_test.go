package attestation

import (
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestSubdomainImportBoundary(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, e.Name(), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			for _, bad := range []string{"/server/artifact/artifact/impl", "/server/artifact/artifact/api", "/server/mdeploy/", "/server/flow/event"} {
				if strings.Contains(path, bad) {
					t.Errorf("%s imports forbidden dependency %q", e.Name(), path)
				}
			}
		}
	}
}
