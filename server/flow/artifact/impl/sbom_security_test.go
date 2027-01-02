package impl

import (
	"context"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"

	"github.com/infraboard/shipdeck/server/flow/artifact"
)

func sbomSecurityTestCtx(t *testing.T) context.Context {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&artifact.AppArtifact{}, &artifact.ArtifactSBOMComponent{}, &artifact.ArtifactFindingSnapshot{}, &artifact.SbomEvidence{}); err != nil {
		t.Fatal(err)
	}
	return datasource.WithTransactionCtx(context.Background(), db)
}

func addSBOMSecurityArtifact(t *testing.T, ctx context.Context, id string) {
	t.Helper()
	art := artifact.NewAppArtifact(artifact.CreateAppArtifactSpec{
		Namespace: "ns", ServiceId: "svc-1", EnvironmentId: "env-1", Type: artifact.TYPE_IMAGE,
		Digest: "sha256:" + id + "000000000000000000000000000000000000000000000000000000000000000", Name: id,
	})
	art.Id = id
	if err := datasource.DBFromCtx(ctx).Create(art).Error; err != nil {
		t.Fatal(err)
	}
}

func addSBOMSecurityComponent(t *testing.T, ctx context.Context, id, artifactID, name, version, purl string) {
	t.Helper()
	row := &artifact.ArtifactSBOMComponent{
		Id: id, Namespace: "ns", ServiceId: "svc-1", EnvironmentId: "env-1", ArtifactId: artifactID,
		Digest: "sha256:" + artifactID + "000000000000000000000000000000000000000000000000000000000000000", EvidenceId: "plugin-ev-1",
		ComponentName: name, Version: version, Type: "library", Purl: purl, IndexedAt: time.Now(),
	}
	if err := datasource.DBFromCtx(ctx).Create(row).Error; err != nil {
		t.Fatal(err)
	}
}

func TestQueryArtifactSBOMSecurityVerdictsAndHash(t *testing.T) {
	ctx := sbomSecurityTestCtx(t)
	addSBOMSecurityArtifact(t, ctx, "art-1")
	addSBOMSecurityComponent(t, ctx, "c-1", "art-1", "openssl", "3.0.7", "pkg:generic/openssl@3.0.7")
	addSBOMSecurityComponent(t, ctx, "c-2", "art-1", "zlib", "1.2.11", "pkg:generic/zlib@1.2.11")

	ev := &artifact.SbomEvidence{
		EvidenceMeta: artifact.EvidenceMeta{Id: "sbom-ev-1", ArtifactId: "art-1", Namespace: "ns", Status: artifact.EVIDENCE_STATUS_SUCCEEDED, RecordedAt: time.Now()},
		Format:       "cyclonedx", ComponentCount: 2, SBOMSha256: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	if err := datasource.DBFromCtx(ctx).Create(ev).Error; err != nil {
		t.Fatal(err)
	}
	snap := &artifact.ArtifactFindingSnapshot{
		EvidenceId: "find-ev-1", Namespace: "ns", ArtifactId: "art-1", Kind: artifact.EVIDENCE_IMAGE_SCAN,
		Status: artifact.FINDING_SNAPSHOT_SUCCEEDED, Tool: "trivy", RecordedAt: time.Now(),
		Findings: []artifact.Finding{
			{Kind: artifact.EVIDENCE_IMAGE_SCAN, Severity: "CRITICAL", RuleId: "CVE-1", Package: "openssl", InstalledVersion: "3.0.7", CveIds: []string{"CVE-1"}},
			{Kind: artifact.EVIDENCE_IMAGE_SCAN, Severity: "LOW", RuleId: "CVE-2", Package: "zlib", InstalledVersion: "1.2.11"},
		},
	}
	if err := datasource.DBFromCtx(ctx).Create(snap).Error; err != nil {
		t.Fatal(err)
	}

	view, err := (&ArtifactServiceImpl{}).QueryArtifactSBOMSecurity(ctx, &artifact.QueryArtifactSBOMSecurityRequest{ArtifactId: "art-1", Namespace: "ns"})
	if err != nil {
		t.Fatal(err)
	}
	if view.Summary.Total != 2 || view.Summary.Vulnerable != 1 || view.Summary.Attention != 1 || view.Summary.Unassessed != 0 {
		t.Fatalf("summary = %+v", view.Summary)
	}
	byName := map[string]*artifact.ArtifactSBOMComponentSecurity{}
	for _, c := range view.Components {
		byName[c.Name] = c
	}
	if byName["openssl"].Verdict != artifact.SBOM_COMPONENT_VERDICT_VULNERABLE || byName["zlib"].Verdict != artifact.SBOM_COMPONENT_VERDICT_ATTENTION {
		t.Fatalf("verdicts = %+v", view.Components)
	}
	if view.SBOMSha256 == "" || view.ComponentsSha256 == "" || view.SBOMEvidenceId != "sbom-ev-1" {
		t.Fatalf("hash fields = %+v", view)
	}
	if view.Conclusion != artifact.SBOM_VIEW_CONCLUSION_VULNERABLE {
		t.Fatalf("conclusion = %s", view.Conclusion)
	}
}

func TestQueryArtifactSBOMSecurityUnassessedWithoutSnapshot(t *testing.T) {
	ctx := sbomSecurityTestCtx(t)
	addSBOMSecurityArtifact(t, ctx, "art-2")
	addSBOMSecurityComponent(t, ctx, "c-3", "art-2", "openssl", "3.0.7", "pkg:generic/openssl@3.0.7")
	view, err := (&ArtifactServiceImpl{}).QueryArtifactSBOMSecurity(ctx, &artifact.QueryArtifactSBOMSecurityRequest{ArtifactId: "art-2", Namespace: "ns"})
	if err != nil {
		t.Fatal(err)
	}
	if view.Summary.Unassessed != 1 || view.Components[0].Verdict != artifact.SBOM_COMPONENT_VERDICT_UNASSESSED {
		t.Fatalf("view = %+v", view)
	}
	if view.Conclusion != artifact.SBOM_VIEW_CONCLUSION_UNASSESSED {
		t.Fatalf("conclusion = %s", view.Conclusion)
	}
}
