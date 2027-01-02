package impl

import (
	"context"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactfinding "github.com/infraboard/shipdeck/server/artifact/finding"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newFindingSnapshotTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&artifact.UnitTestEvidence{}, &artifact.CoverageEvidence{}, &artifact.CodeQualityEvidence{},
		&artifact.SastEvidence{}, &artifact.ScaEvidence{}, &artifact.ImageScanEvidence{}, &artifact.SbomEvidence{},
		&artifact.ProvenanceEvidence{}, &artifact.IacPlanEvidence{}, &artifact.PluginEvidence{}, &artifact.SignatureEvidence{}, &artifact.MiscEvidence{},
		&artifact.ArtifactFindingSnapshot{}, &artifact.ArtifactFindingFirstSeen{}, &artifact.AppArtifact{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestEnsureFindingSnapshotUsesPluginEvidence(t *testing.T) {
	db := newFindingSnapshotTestDB(t)
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	now := time.Now()
	row := &artifact.SastEvidence{EvidenceMeta: artifact.EvidenceMeta{Id: "ev1", ArtifactId: "art1", Namespace: "ns", ServiceId: "svc", Status: artifact.EVIDENCE_STATUS_SUCCEEDED, RecordedAt: now}}
	if err := db.Create(row).Error; err != nil {
		t.Fatal(err)
	}
	pev := &artifact.PluginEvidence{
		EvidenceMeta: artifact.EvidenceMeta{Id: "pev1", ArtifactId: "art1", Namespace: "ns", ServiceId: "svc", Status: artifact.EVIDENCE_STATUS_SUCCEEDED, RecordedAt: now.Add(time.Second)},
		PluginName:   "shipdeck-findings", PluginVersion: "0.1.0", Schema: artifact.FindingsSchemaForKind(artifact.EVIDENCE_SAST),
		Metrics: map[string]any{"tool": "gosec", "findings": []any{
			map[string]any{"severity": "HIGH", "rule_id": "r1", "file": "a.go", "line": float64(7), "code": "x := 1"},
		}},
	}
	if err := db.Create(pev).Error; err != nil {
		t.Fatal(err)
	}
	summary := &artifact.EvidenceSummary{Id: "ev1", Kind: artifact.EVIDENCE_SAST, ArtifactId: "art1", Namespace: "ns", ServiceId: "svc", Status: artifact.EVIDENCE_STATUS_SUCCEEDED, RecordedAt: now}
	snap, err := artifactfinding.GetService().EnsureFindingSnapshot(ctx, summary)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Status != artifact.FINDING_SNAPSHOT_SUCCEEDED || len(snap.Findings) != 1 || snap.Findings[0].Fingerprint == "" {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
	if snap.Findings[0].Code != "" {
		t.Fatal("source code must not be persisted in snapshot")
	}
}

func TestEnsureFindingSnapshotRejectsStalePluginEvidence(t *testing.T) {
	db := newFindingSnapshotTestDB(t)
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	now := time.Now()
	row := &artifact.SastEvidence{EvidenceMeta: artifact.EvidenceMeta{Id: "ev1", ArtifactId: "art1", Namespace: "ns", ServiceId: "svc", Status: artifact.EVIDENCE_STATUS_SUCCEEDED, RecordedAt: now}}
	if err := db.Create(row).Error; err != nil {
		t.Fatal(err)
	}
	pev := &artifact.PluginEvidence{
		EvidenceMeta: artifact.EvidenceMeta{Id: "pev-old", ArtifactId: "art1", Namespace: "ns", ServiceId: "svc", Status: artifact.EVIDENCE_STATUS_SUCCEEDED, RecordedAt: now.Add(-time.Minute)},
		PluginName:   "shipdeck-findings", Schema: artifact.FindingsSchemaForKind(artifact.EVIDENCE_SAST),
		Metrics: map[string]any{"tool": "gosec", "findings": []any{map[string]any{"severity": "HIGH", "rule_id": "r1", "file": "a.go"}}},
	}
	if err := db.Create(pev).Error; err != nil {
		t.Fatal(err)
	}
	summary := &artifact.EvidenceSummary{Id: "ev1", Kind: artifact.EVIDENCE_SAST, ArtifactId: "art1", Namespace: "ns", ServiceId: "svc", Status: artifact.EVIDENCE_STATUS_SUCCEEDED, RecordedAt: now}
	snap, err := artifactfinding.GetService().EnsureFindingSnapshot(ctx, summary)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Status != artifact.FINDING_SNAPSHOT_ERROR {
		t.Fatalf("stale plugin evidence must not be used: %+v", snap)
	}
}
