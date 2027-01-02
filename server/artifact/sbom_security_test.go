package artifact

import "testing"

func TestFindingMatchesSBOMComponentAndVerdict(t *testing.T) {
	c := SBOMComponent{Name: "openssl", Version: "3.0.7", Purl: "pkg:generic/openssl@3.0.7"}
	if !FindingMatchesSBOMComponent(Finding{Package: "openssl", InstalledVersion: "v3.0.7"}, c) {
		t.Fatal("expected package + version match")
	}
	if !FindingMatchesSBOMComponent(Finding{Module: "github.com/example/openssl", InstalledVersion: "3.0.7"}, c) {
		t.Fatal("expected module suffix match")
	}
	if FindingMatchesSBOMComponent(Finding{Package: "zlib", InstalledVersion: "3.0.7"}, c) {
		t.Fatal("different package must not match")
	}
	if FindingMatchesSBOMComponent(Finding{Package: "openssl", InstalledVersion: "3.0.8"}, c) {
		t.Fatal("different version must not match")
	}
	verdict, highest := SBOMVerdictForFindings([]Finding{{Severity: "HIGH"}})
	if verdict != SBOM_COMPONENT_VERDICT_VULNERABLE || highest != "HIGH" {
		t.Fatalf("verdict=%s highest=%s", verdict, highest)
	}
	verdict, _ = SBOMVerdictForFindings([]Finding{{Severity: "LOW"}})
	if verdict != SBOM_COMPONENT_VERDICT_ATTENTION {
		t.Fatalf("low verdict=%s", verdict)
	}
}
