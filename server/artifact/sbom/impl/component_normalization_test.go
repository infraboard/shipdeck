package impl

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

func sbomNormCtx(t *testing.T) context.Context {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&artifact.AppArtifact{}, &artifact.PluginEvidence{}, &artifact.SBOMComponentMaster{},
		&artifact.ArtifactSBOMComponentLink{}, &artifact.ArtifactSBOMComponent{},
	); err != nil {
		t.Fatal(err)
	}
	return datasource.WithTransactionCtx(context.Background(), db)
}

func sbomNormArtifact(t *testing.T, ctx context.Context, id string) {
	t.Helper()
	art := artifact.NewAppArtifact(artifact.CreateAppArtifactSpec{
		Namespace: "ns", ServiceId: "svc-1", EnvironmentId: "env-1", Type: artifact.TYPE_IMAGE,
		Digest: "sha256:" + strings.Repeat("a", 64), Name: id,
	})
	art.Id = id
	if err := datasource.DBFromCtx(ctx).Create(art).Error; err != nil {
		t.Fatal(err)
	}
}

func sbomNormEvidence(t *testing.T, ctx context.Context, id, artifactID string, components []artifact.SBOMComponent) {
	t.Helper()
	ev := &artifact.PluginEvidence{
		EvidenceMeta: artifact.EvidenceMeta{Id: id, ArtifactId: artifactID, Namespace: "ns", Status: artifact.EVIDENCE_STATUS_SUCCEEDED, RecordedAt: time.Now()},
		Schema:       artifact.SBOMComponentsSchema,
		Metrics:      map[string]any{"component_count": len(components), "components": components},
	}
	if err := datasource.DBFromCtx(ctx).Create(ev).Error; err != nil {
		t.Fatal(err)
	}
}

func TestIndexSBOMNormalizesSharedComponentAndDedupes(t *testing.T) {
	ctx := sbomNormCtx(t)
	sbomNormArtifact(t, ctx, "a1")
	sbomNormArtifact(t, ctx, "a2")
	sbomNormEvidence(t, ctx, "e1", "a1", []artifact.SBOMComponent{
		{Name: "fastjson", Version: "1.2.80", Type: "library", Purl: "pkg:maven/com.alibaba/fastjson@1.2.80", Hashes: []string{"sha256:aaa"}},
		{Name: "fastjson", Version: "1.2.80", Type: "library", Purl: "pkg:maven/com.alibaba/fastjson@1.2.80", Hashes: []string{"sha256:bbb"}},
		{Name: "fastjson", Version: "1.2.80", Type: "library", Purl: "pkg:npm/fastjson@1.2.80"},
	})
	sbomNormEvidence(t, ctx, "e2", "a2", []artifact.SBOMComponent{
		{Name: "fastjson", Version: "1.2.80", Type: "library", Purl: "pkg:maven/com.alibaba/fastjson@1.2.80"},
	})
	svc := NewService()
	r1, err := svc.IndexArtifactSBOM(ctx, &artifact.IndexArtifactSBOMRequest{ArtifactId: "a1", Namespace: "ns"})
	if err != nil {
		t.Fatal(err)
	}
	if r1.ComponentCount != 2 { // duplicate maven purl deduped; npm purl remains distinct
		t.Fatalf("a1 component count = %d, want 2", r1.ComponentCount)
	}
	if _, err := svc.IndexArtifactSBOM(ctx, &artifact.IndexArtifactSBOMRequest{ArtifactId: "a2", Namespace: "ns"}); err != nil {
		t.Fatal(err)
	}
	// same canonical purl uses one master, not 2.
	var masters int64
	if err := datasource.DBFromCtx(ctx).Model(&artifact.SBOMComponentMaster{}).Where("purl = ?", "pkg:maven/com.alibaba/fastjson@1.2.80").Count(&masters).Error; err != nil {
		t.Fatal(err)
	}
	if masters != 1 {
		t.Fatalf("maven fastjson master count = %d, want 1", masters)
	}
	set, err := svc.QuerySBOMComponents(ctx, &artifact.QuerySBOMComponentsRequest{Namespace: "ns", Name: "fastjson", Version: "1.2.80"})
	if err != nil {
		t.Fatal(err)
	}
	if set.Total != 3 { // 2 components on a1 (maven+npm) + 1 on a2 (maven)
		t.Fatalf("query total = %d, want 3", set.Total)
	}
	masterID := ""
	for _, hit := range set.Items {
		if hit.Purl == "pkg:maven/com.alibaba/fastjson@1.2.80" {
			if masterID == "" {
				masterID = hit.ComponentId
			} else if hit.ComponentId != masterID {
				t.Fatalf("same purl has different component ids: %s vs %s", masterID, hit.ComponentId)
			}
		}
	}
	if masterID == "" {
		t.Fatal("maven fastjson component not found in query")
	}
}

func TestBackfillLegacySBOMComponents(t *testing.T) {
	ctx := sbomNormCtx(t)
	sbomNormArtifact(t, ctx, "a1")
	legacy := &artifact.ArtifactSBOMComponent{
		Id: "old-1", Namespace: "ns", ArtifactId: "a1", ComponentName: "openssl", Version: "3.0",
		Purl: "pkg:generic/openssl@3.0", EvidenceId: "old-ev", IndexedAt: time.Now(),
	}
	if err := datasource.DBFromCtx(ctx).Create(legacy).Error; err != nil {
		t.Fatal(err)
	}
	if err := BackfillLegacySBOMComponents(ctx); err != nil {
		t.Fatal(err)
	}
	// Idempotent second run must not duplicate links.
	if err := BackfillLegacySBOMComponents(ctx); err != nil {
		t.Fatal(err)
	}
	var links int64
	if err := datasource.DBFromCtx(ctx).Model(&artifact.ArtifactSBOMComponentLink{}).Count(&links).Error; err != nil {
		t.Fatal(err)
	}
	if links != 1 {
		t.Fatalf("legacy backfill links = %d, want 1", links)
	}
	set, err := NewService().QuerySBOMComponents(ctx, &artifact.QuerySBOMComponentsRequest{Namespace: "ns", Name: "openssl"})
	if err != nil {
		t.Fatal(err)
	}
	if set.Total != 1 || set.Items[0].EvidenceId != "old-ev" {
		t.Fatalf("backfill query = %+v", set)
	}
}
