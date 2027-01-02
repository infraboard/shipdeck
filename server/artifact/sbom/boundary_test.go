package sbom

import (
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// SBOM must stay a subdomain: it may read artifact value types + datasource, but
// it must not import the transport layer, another domain's impl, or mdeploy.
func TestSubdomainImportBoundary(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	forbid := []string{
		"/server/artifact/artifact/impl",
		"/server/artifact/artifact/api",
		"/server/mdeploy/",
		"/server/flow/event",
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
			for _, bad := range forbid {
				if strings.Contains(path, bad) {
					t.Errorf("%s imports forbidden subdomain dependency %q", e.Name(), path)
				}
			}
		}
	}
}
