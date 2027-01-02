package impl

import (
	"context"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

func sbomSecurityTestCtx(t *testing.T) context.Context {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&artifact.AppArtifact{}, &artifact.ArtifactSBOMComponent{}, &artifact.SBOMComponentMaster{}, &artifact.ArtifactSBOMComponentLink{}, &artifact.ArtifactFindingSnapshot{}, &artifact.SbomEvidence{}, &artifact.ArtifactSBOMFindingDisposition{}); err != nil {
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
	db := datasource.DBFromCtx(ctx)
	c := artifact.SBOMComponent{Name: name, Version: version, Type: "library", Purl: purl}
	h := artifact.SBOMComponentIdentityHash(c)
	var master artifact.SBOMComponentMaster
	err := db.Where("identity_hash = ?", h).First(&master).Error
	if err == gorm.ErrRecordNotFound {
		master = artifact.SBOMComponentMaster{
			Id: "master-" + id, IdentityHash: h, Purl: purl, Name: name, Version: version, Type: "library",
			FirstSeenAt: time.Now(), LastSeenAt: time.Now(), CreateAt: time.Now(), UpdateAt: time.Now(),
		}
		if err := db.Create(&master).Error; err != nil {
			t.Fatal(err)
		}
	} else if err != nil {
		t.Fatal(err)
	}
	link := &artifact.ArtifactSBOMComponentLink{
		Id: id, Namespace: "ns", ArtifactId: artifactID,
		ArtifactDigest: "sha256:" + artifactID + "000000000000000000000000000000000000000000000000000000000000000",
		ComponentId:    master.Id, EvidenceId: "plugin-ev-1", IndexedAt: time.Now(),
	}
	if err := db.Create(link).Error; err != nil {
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

func TestSBOMDispositionLifecycleAndEffectiveVerdict(t *testing.T) {
	ctx := sbomSecurityTestCtx(t)
	addSBOMSecurityArtifact(t, ctx, "art-3")
	addSBOMSecurityComponent(t, ctx, "c-4", "art-3", "openssl", "3.0.7", "pkg:generic/openssl@3.0.7")
	snap := &artifact.ArtifactFindingSnapshot{
		EvidenceId: "find-ev-3", Namespace: "ns", ArtifactId: "art-3", Kind: artifact.EVIDENCE_IMAGE_SCAN,
		Status: artifact.FINDING_SNAPSHOT_SUCCEEDED, RecordedAt: time.Now(),
		Findings: []artifact.Finding{{Fingerprint: "fp-1", Kind: artifact.EVIDENCE_IMAGE_SCAN, Severity: "CRITICAL", RuleId: "CVE-3", Package: "openssl", InstalledVersion: "3.0.7", CveIds: []string{"CVE-3"}}},
	}
	if err := datasource.DBFromCtx(ctx).Create(snap).Error; err != nil {
		t.Fatal(err)
	}
	svc := &ArtifactServiceImpl{}
	view, err := svc.QueryArtifactSBOMSecurity(ctx, &artifact.QueryArtifactSBOMSecurityRequest{ArtifactId: "art-3", Namespace: "ns"})
	if err != nil {
		t.Fatal(err)
	}
	if view.Components[0].EffectiveVerdict != artifact.SBOM_COMPONENT_VERDICT_VULNERABLE {
		t.Fatalf("raw effective = %s", view.Components[0].EffectiveVerdict)
	}
	d, err := svc.CreateSBOMDisposition(ctx, &artifact.CreateSBOMDispositionRequest{
		Namespace: "ns", ArtifactId: "art-3", FindingFingerprint: "fp-1", Decision: artifact.SBOM_DISPOSITION_WARN,
		Owner: "alice", Reason: "reachability review pending", ExpiresAt: time.Now().Add(24 * time.Hour), CreatedBy: "alice",
	})
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != artifact.SBOM_DISPOSITION_STATUS_PENDING || d.ComponentName != "openssl" || d.VulnerabilityId != "CVE-3" {
		t.Fatalf("disposition = %+v", d)
	}
	view, _ = svc.QueryArtifactSBOMSecurity(ctx, &artifact.QueryArtifactSBOMSecurityRequest{ArtifactId: "art-3", Namespace: "ns"})
	if view.Components[0].Findings[0].Disposition == nil || view.Components[0].Findings[0].Disposition.Status != artifact.SBOM_DISPOSITION_STATUS_PENDING {
		t.Fatal("pending disposition must be visible")
	}
	if _, err := svc.CreateSBOMDisposition(ctx, &artifact.CreateSBOMDispositionRequest{
		Namespace: "ns", ArtifactId: "art-3", FindingFingerprint: "fp-1", Decision: artifact.SBOM_DISPOSITION_WARN,
		Owner: "alice", Reason: "duplicate", ExpiresAt: time.Now().Add(24 * time.Hour), CreatedBy: "alice",
	}); err == nil {
		t.Fatal("duplicate pending disposition must be rejected")
	}
	if view.Components[0].EffectiveVerdict != artifact.SBOM_COMPONENT_VERDICT_VULNERABLE {
		t.Fatalf("pending disposition must not change verdict: %s", view.Components[0].EffectiveVerdict)
	}
	if _, err := svc.ApproveSBOMDisposition(ctx, &artifact.ApproveSBOMDispositionRequest{Namespace: "ns", ArtifactId: "art-3", Id: d.Id, ApprovedBy: "alice"}); err == nil {
		t.Fatal("creator self approval must fail")
	}
	if _, err := svc.ApproveSBOMDisposition(ctx, &artifact.ApproveSBOMDispositionRequest{Namespace: "ns", ArtifactId: "art-3", Id: d.Id, ApprovedBy: "bob"}); err != nil {
		t.Fatal(err)
	}
	view, _ = svc.QueryArtifactSBOMSecurity(ctx, &artifact.QueryArtifactSBOMSecurityRequest{ArtifactId: "art-3", Namespace: "ns"})
	if view.Components[0].EffectiveVerdict != artifact.SBOM_COMPONENT_VERDICT_WARN {
		t.Fatalf("approved warn effective = %s", view.Components[0].EffectiveVerdict)
	}
	if view.Components[0].Findings[0].EffectiveVerdict != artifact.SBOM_COMPONENT_VERDICT_WARN {
		t.Fatal("finding effective must be warn")
	}
	listed, err := svc.QuerySBOMDispositions(ctx, &artifact.QuerySBOMDispositionsRequest{Namespace: "ns", ArtifactId: "art-3", ActiveOnly: true})
	if err != nil || len(listed.Items) != 1 || listed.Items[0].Status != artifact.SBOM_DISPOSITION_STATUS_ACTIVE {
		t.Fatalf("active list = %+v, %v", listed, err)
	}
	if _, err := svc.RevokeSBOMDisposition(ctx, &artifact.RevokeSBOMDispositionRequest{Namespace: "ns", ArtifactId: "art-3", Id: d.Id, RevokedBy: "bob"}); err != nil {
		t.Fatal(err)
	}
	listed, err = svc.QuerySBOMDispositions(ctx, &artifact.QuerySBOMDispositionsRequest{Namespace: "ns", ArtifactId: "art-3", ActiveOnly: true})
	if err != nil || len(listed.Items) != 0 {
		t.Fatalf("active list after revoke = %+v, %v", listed, err)
	}
	view, _ = svc.QueryArtifactSBOMSecurity(ctx, &artifact.QueryArtifactSBOMSecurityRequest{ArtifactId: "art-3", Namespace: "ns"})
	if view.Components[0].EffectiveVerdict != artifact.SBOM_COMPONENT_VERDICT_VULNERABLE {
		t.Fatal("revoked disposition must restore raw verdict")
	}
	d2, err := svc.CreateSBOMDisposition(ctx, &artifact.CreateSBOMDispositionRequest{
		Namespace: "ns", ArtifactId: "art-3", FindingFingerprint: "fp-1", Decision: artifact.SBOM_DISPOSITION_NOT_AFFECTED,
		Owner: "alice", Reason: "verified not reachable", ExpiresAt: time.Now().Add(24 * time.Hour), CreatedBy: "alice",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ApproveSBOMDisposition(ctx, &artifact.ApproveSBOMDispositionRequest{Namespace: "ns", ArtifactId: "art-3", Id: d2.Id, ApprovedBy: "bob"}); err != nil {
		t.Fatal(err)
	}
	view, _ = svc.QueryArtifactSBOMSecurity(ctx, &artifact.QueryArtifactSBOMSecurityRequest{ArtifactId: "art-3", Namespace: "ns"})
	if view.Components[0].EffectiveVerdict != artifact.SBOM_COMPONENT_VERDICT_NOT_AFFECTED {
		t.Fatalf("not_affected effective = %s", view.Components[0].EffectiveVerdict)
	}
}
