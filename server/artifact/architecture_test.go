package artifact

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// server/artifact is a top-level service module like server/mdeploy:
// registry.go wires child domain modules; each child module owns its code.
// Domain packages may depend on the shared artifact contract
// (server/artifact/artifact) and on the explicitly allowed upstream domains,
// but never on the public API or impl layer, or on mdeploy impl.
func TestArtifactSecuritySubdomainDependencies(t *testing.T) {
	const root = "github.com/infraboard/shipdeck/server/artifact"
	const core = root + "/artifact"
	domains := []string{"artifact", "attestation", "assessment", "evidence", "finding", "policy", "sbom"}
	forbidden := []string{root + "/artifact/api", root + "/artifact/impl", "/server/mdeploy/"}
	fset := token.NewFileSet()
	for _, domain := range domains {
		dir := domain
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("domain %s not found: %v", domain, err)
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
						t.Errorf("%s/%s imports forbidden layer %q", domain, e.Name(), path)
					}
				}
				if path == core {
					continue // shared artifact contract/kernel
				}
				if strings.Contains(path, root+"/") {
					allowed := (domain == "assessment" && strings.HasSuffix(path, root+"/sbom")) ||
						(domain == "evidence" && strings.HasSuffix(path, root+"/sbom")) ||
						(domain == "policy" && strings.HasSuffix(path, root+"/finding"))
					if !allowed {
						t.Errorf("%s/%s has unexpected domain dependency %q", domain, e.Name(), path)
					}
				}
			}
		}
	}
	// The parent package is a registry only: it may wire the core API/impl but
	// must not import domain implementation packages directly (no cycles).
	allowedRoot := map[string]bool{core + "/api": true, core + "/impl": true}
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
			if strings.HasPrefix(path, root+"/") && !allowedRoot[path] {
				t.Errorf("root %s imports unexpected module %q", e.Name(), path)
			}
		}
	}
}
