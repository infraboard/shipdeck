package artifact

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The artifact health refactor established six subdomain packages. They may
// depend on the public artifact value types and on declared upstream
// subdomains, but never on transport, another domain's impl, or deployment.
func TestArtifactSecuritySubdomainDependencies(t *testing.T) {
	subdomains := []string{"attestation", "assessment", "evidence", "finding", "policy", "sbom"}
	forbidden := []string{"/server/flow/artifact/impl", "/server/flow/artifact/api", "/server/mdeploy/"}
	fset := token.NewFileSet()
	for _, sub := range subdomains {
		dir := sub
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("subdomain %s not found: %v", sub, err)
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range f.Imports {
				path := strings.Trim(imp.Path.Value, `"`)
				for _, bad := range forbidden {
					if strings.Contains(path, bad) {
						t.Errorf("%s/%s imports forbidden layer %q", sub, e.Name(), path)
					}
				}
				if strings.Contains(path, "/server/flow/artifact/") {
					allowed := (sub == "assessment" && strings.HasSuffix(path, "/sbom")) ||
						(sub == "evidence" && strings.HasSuffix(path, "/sbom")) ||
						(sub == "policy" && strings.HasSuffix(path, "/finding"))
					if !allowed {
						t.Errorf("%s/%s has unexpected subdomain dependency %q", sub, e.Name(), path)
					}
				}
			}
		}
	}
	// The shared root must not depend on any subdomain (would be a cycle).
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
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
			if strings.Contains(path, "/server/flow/artifact/") {
				t.Errorf("root %s imports subdomain %q", e.Name(), path)
			}
		}
	}
}
