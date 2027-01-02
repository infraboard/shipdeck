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

func TestRecordFindingFirstSeenUsesEvidenceRecordedAt(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&artifact.ArtifactFindingFirstSeen{}); err != nil {
		t.Fatal(err)
	}
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	snap := &artifact.ArtifactFindingSnapshot{
		Namespace: "ns", ServiceId: "svc", EnvironmentId: "env", Kind: artifact.EVIDENCE_SAST,
		Findings: []artifact.Finding{{Fingerprint: "fp1", FingerprintVersion: artifact.FindingFingerprintVersion, Kind: artifact.EVIDENCE_SAST, Severity: "HIGH"}},
	}
	if err := artifactfinding.GetService().RecordFindingFirstSeen(ctx, snap, base); err != nil {
		t.Fatal(err)
	}
	var row artifact.ArtifactFindingFirstSeen
	if err := db.First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if !row.FirstSeenAt.Equal(base) || !row.LastSeenAt.Equal(base) {
		t.Fatalf("unexpected first/last: %v / %v", row.FirstSeenAt, row.LastSeenAt)
	}

	if err := artifactfinding.GetService().RecordFindingFirstSeen(ctx, snap, base.Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if !row.FirstSeenAt.Equal(base) || !row.LastSeenAt.Equal(base.Add(24*time.Hour)) {
		t.Fatalf("later snapshot should only move last_seen: %v / %v", row.FirstSeenAt, row.LastSeenAt)
	}

	if err := artifactfinding.GetService().RecordFindingFirstSeen(ctx, snap, base.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if !row.FirstSeenAt.Equal(base.Add(-time.Hour)) {
		t.Fatalf("older indexed evidence should move first_seen earlier: %v", row.FirstSeenAt)
	}
}
