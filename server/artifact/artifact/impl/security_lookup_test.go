package impl

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

func securityLookupTestCtx(t *testing.T) context.Context {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&artifact.AppArtifact{}, &artifact.ArtifactFindingSnapshot{}); err != nil {
		t.Fatal(err)
	}
	return datasource.WithTransactionCtx(context.Background(), db)
}

func addLookupArtifact(t *testing.T, ctx context.Context, id, digest string) {
	t.Helper()
	art := artifact.NewAppArtifact(artifact.CreateAppArtifactSpec{
		Namespace: "ns", ServiceId: "svc-1", EnvironmentId: "env-1", Type: artifact.TYPE_IMAGE, Digest: digest, Name: id,
	})
	art.Id = id
	if err := datasource.DBFromCtx(ctx).Create(art).Error; err != nil {
		t.Fatal(err)
	}
}

func TestQueryArtifactsByVulnerability(t *testing.T) {
	ctx := securityLookupTestCtx(t)
	addLookupArtifact(t, ctx, "art-sca", "sha256:sca")
	addLookupArtifact(t, ctx, "art-image", "sha256:image")
	addLookupArtifact(t, ctx, "art-none", "sha256:none")
	addLookupArtifact(t, ctx, "art-stale", "sha256:stale")

	snaps := []*artifact.ArtifactFindingSnapshot{
		{EvidenceId: "ev-sca", Namespace: "ns", ArtifactId: "art-sca", ServiceId: "svc-1", EnvironmentId: "env-1",
			Kind: artifact.EVIDENCE_SCA, Status: artifact.FINDING_SNAPSHOT_SUCCEEDED, Tool: "trivy",
			Findings: []artifact.Finding{{CveIds: []string{"CVE-2024-0001"}}}},
		{EvidenceId: "ev-image", Namespace: "ns", ArtifactId: "art-image", ServiceId: "svc-1", EnvironmentId: "env-1",
			Kind: artifact.EVIDENCE_IMAGE_SCAN, Status: artifact.FINDING_SNAPSHOT_SUCCEEDED, Tool: "grype",
			Findings: []artifact.Finding{{RuleId: "CVE-2024-0001"}}},
		{EvidenceId: "ev-none", Namespace: "ns", ArtifactId: "art-none", Kind: artifact.EVIDENCE_SCA,
			Status: artifact.FINDING_SNAPSHOT_SUCCEEDED, Findings: []artifact.Finding{{CveIds: []string{"CVE-2024-9999"}}}},
		{EvidenceId: "ev-stale", Namespace: "ns", ArtifactId: "art-stale", Kind: artifact.EVIDENCE_SCA,
			Status: artifact.FINDING_SNAPSHOT_ERROR, Findings: []artifact.Finding{{CveIds: []string{"CVE-2024-0001"}}}},
	}
	for _, snap := range snaps {
		if err := datasource.DBFromCtx(ctx).Create(snap).Error; err != nil {
			t.Fatal(err)
		}
	}
	set, err := (&ArtifactServiceImpl{}).QueryArtifactsByVulnerability(ctx, &artifact.QueryArtifactsByVulnerabilityRequest{
		Namespace: "ns", VulnerabilityId: "cve-2024-0001",
	})
	if err != nil {
		t.Fatal(err)
	}
	if set.Total != 2 || len(set.Items) != 2 {
		t.Fatalf("matches = %d: %+v", set.Total, set.Items)
	}
	if set.Items[0].ArtifactId != "art-image" || set.Items[0].Digest != "sha256:image" ||
		set.Items[1].ArtifactId != "art-sca" || set.Items[1].Digest != "sha256:sca" {
		t.Fatalf("unexpected matches: %+v", set.Items)
	}
}

func TestQueryArtifactsByVulnerabilityValidation(t *testing.T) {
	ctx := securityLookupTestCtx(t)
	if _, err := (&ArtifactServiceImpl{}).QueryArtifactsByVulnerability(ctx, &artifact.QueryArtifactsByVulnerabilityRequest{Namespace: "ns"}); err == nil {
		t.Fatal("empty vulnerability id should fail")
	}
	if _, err := (&ArtifactServiceImpl{}).QueryArtifactsByVulnerability(ctx, &artifact.QueryArtifactsByVulnerabilityRequest{VulnerabilityId: "CVE-1"}); err == nil {
		t.Fatal("empty namespace should fail")
	}
}
