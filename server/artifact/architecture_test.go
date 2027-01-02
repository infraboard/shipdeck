package artifact

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// server/artifact mirrors server/mdeploy: registry.go wires child domain
// modules; every domain has interface.go, api/ and impl/.
func TestArtifactModuleLayout(t *testing.T) {
	domains := []string{"artifact", "assessment", "attestation", "evidence", "finding", "policy", "sbom"}
	for _, domain := range domains {
		if _, err := os.Stat(filepath.Join(domain, "interface.go")); err != nil {
			t.Errorf("domain %s missing interface.go: %v", domain, err)
		}
		if _, err := os.Stat(filepath.Join(domain, "README.md")); err != nil {
			t.Errorf("domain %s missing business design README.md: %v", domain, err)
		}
		for _, layer := range []string{"api", "impl"} {
			entries, err := os.ReadDir(filepath.Join(domain, layer))
			if err != nil {
				t.Errorf("domain %s missing %s/: %v", domain, layer, err)
				continue
			}
			found := false
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") && !strings.HasSuffix(e.Name(), "_test.go") {
					found = true
				}
			}
			if !found {
				t.Errorf("domain %s has empty %s/", domain, layer)
			}
		}
	}
	if _, err := os.Stat("registry.go"); err != nil {
		t.Errorf("missing top-level registry.go: %v", err)
	}
}

// No domain may import another domain's impl layer. The core artifact module's
// legacy impl is the sole compatibility composition point (it also invokes
// the exported SBOM legacy migration function).
func TestArtifactModuleImplBoundaries(t *testing.T) {
	const prefix = "github.com/infraboard/shipdeck/server/artifact/"
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel := filepath.ToSlash(path)
		if !strings.Contains(rel, "/") {
			// The top-level registry intentionally imports every module impl/api.
			return nil
		}
		mod := strings.Split(rel, "/")[0]
		f, perr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if perr != nil {
			t.Fatal(perr)
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			// Core artifact API composes the public artifact_exposure service;
			// subdomain modules must stay independent of mdeploy.
			if mod != "artifact" && strings.Contains(p, "/server/mdeploy/") {
				t.Errorf("%s imports mdeploy: %s", path, p)
			}
			if !strings.HasPrefix(p, prefix) {
				continue
			}
			target := strings.TrimPrefix(p, prefix)
			targetMod := strings.Split(target, "/")[0]
			if strings.Contains(target, "/impl") && mod != "artifact" && mod != targetMod {
				t.Errorf("%s imports another domain's impl: %s", path, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestArtifactDomainExportDocComments enforces the mcube comment convention:
// every exported package-level symbol and interface method in artifact domains
// must have a Go doc comment starting with its identifier.
func TestArtifactDomainExportDocComments(t *testing.T) {
	domains := []string{"artifact", "assessment", "attestation", "evidence", "finding", "policy", "sbom"}
	fset := token.NewFileSet()
	check := func(path, name string, doc *ast.CommentGroup) {
		if doc == nil {
			t.Errorf("%s: exported %s has no Go doc comment", path, name)
			return
		}
		if text := strings.TrimSpace(doc.Text()); !strings.HasPrefix(text, name) {
			t.Errorf("%s: Go doc for %s must start with the identifier", path, name)
		}
	}
	for _, domain := range domains {
		err := filepath.WalkDir(domain, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			f, perr := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if perr != nil {
				return perr
			}
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Name.IsExported() {
						check(path, d.Name.Name, d.Doc)
					}
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						switch s := spec.(type) {
						case *ast.TypeSpec:
							if !s.Name.IsExported() {
								continue
							}
							doc := s.Doc
							if doc == nil {
								doc = d.Doc
							}
							check(path, s.Name.Name, doc)
							if it, ok := s.Type.(*ast.InterfaceType); ok {
								for _, m := range it.Methods.List {
									if len(m.Names) > 0 && m.Names[0].IsExported() {
										check(path, m.Names[0].Name, m.Doc)
									}
								}
							}
							if st, ok := s.Type.(*ast.StructType); ok {
								for _, field := range st.Fields.List {
									for _, n := range field.Names {
										if n.IsExported() {
											check(path, n.Name, field.Doc)
										}
									}
								}
							}
						case *ast.ValueSpec:
							for _, n := range s.Names {
								if n.IsExported() {
									doc := s.Doc
									if doc == nil {
										doc = d.Doc
									}
									check(path, n.Name, doc)
								}
							}
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
