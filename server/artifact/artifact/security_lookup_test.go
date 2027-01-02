package artifact

import "testing"

func TestFindingMatchesVulnerability(t *testing.T) {
	f := Finding{RuleId: "GHSA-xxxx", CveIds: []string{"CVE-2024-0001", "CVE-2024-0002"}}
	for _, id := range []string{"CVE-2024-0001", "cve-2024-0002", " ghsa-xxxx "} {
		if !FindingMatchesVulnerability(f, id) {
			t.Fatalf("expected %q to match", id)
		}
	}
	if FindingMatchesVulnerability(f, "CVE-2024-9999") {
		t.Fatal("unexpected match")
	}
	if FindingMatchesVulnerability(f, "") {
		t.Fatal("empty vulnerability id must not match")
	}
}
