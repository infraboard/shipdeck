package impl

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestQuerySBOMComponents(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&artifact.AppArtifact{}, &artifact.SBOMComponentMaster{}, &artifact.ArtifactSBOMComponentLink{}); err != nil {
		t.Fatal(err)
	}
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	addSBOMSecurityArtifact(t, ctx, "a1")
	addSBOMSecurityArtifact(t, ctx, "a2")
	addSBOMSecurityComponent(t, ctx, "c1", "a1", "openssl", "3.0", "pkg:openssl@3.0")
	addSBOMSecurityComponent(t, ctx, "c2", "a2", "openssl", "3.0", "pkg:openssl@3.0")
	addSBOMSecurityComponent(t, ctx, "c3", "a1", "zlib", "1.0", "pkg:zlib@1.0")

	svc := &ArtifactServiceImpl{}
	set, err := svc.QuerySBOMComponents(ctx, &artifact.QuerySBOMComponentsRequest{Namespace: "ns", Name: "openssl", Version: "3.0"})
	if err != nil {
		t.Fatal(err)
	}
	if set.Total != 2 || len(set.Items) != 2 {
		t.Fatalf("want 2 openssl hits, got total=%d items=%d", set.Total, len(set.Items))
	}
	// Both artifact links must point to the same canonical component master.
	if set.Items[0].ComponentId == "" || set.Items[0].ComponentId != set.Items[1].ComponentId {
		t.Fatalf("same purl should share one component id: %+v", set.Items)
	}
	set, err = svc.QuerySBOMComponents(ctx, &artifact.QuerySBOMComponentsRequest{Namespace: "ns", ArtifactId: "a1"})
	if err != nil {
		t.Fatal(err)
	}
	if set.Total != 2 {
		t.Fatalf("want 2 components for a1, got %d", set.Total)
	}
}
