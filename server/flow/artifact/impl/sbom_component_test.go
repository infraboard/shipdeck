package impl

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/artifact"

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
	if err := db.AutoMigrate(&artifact.ArtifactSBOMComponent{}, &artifact.AppArtifact{}); err != nil {
		t.Fatal(err)
	}
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	rows := []*artifact.ArtifactSBOMComponent{
		{Id: "c1", Namespace: "ns", ServiceId: "svc", EnvironmentId: "env", ArtifactId: "a1", ComponentName: "openssl", Version: "3.0", Purl: "pkg:openssl@3.0"},
		{Id: "c2", Namespace: "ns", ServiceId: "svc", EnvironmentId: "env", ArtifactId: "a2", ComponentName: "openssl", Version: "3.0", Purl: "pkg:openssl@3.0"},
		{Id: "c3", Namespace: "ns", ServiceId: "svc", EnvironmentId: "env", ArtifactId: "a1", ComponentName: "zlib", Version: "1.0"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	svc := &ArtifactServiceImpl{}
	set, err := svc.QuerySBOMComponents(ctx, &artifact.QuerySBOMComponentsRequest{Namespace: "ns", Name: "openssl", Version: "3.0"})
	if err != nil {
		t.Fatal(err)
	}
	if set.Total != 2 || len(set.Items) != 2 {
		t.Fatalf("want 2 openssl hits, got total=%d items=%d", set.Total, len(set.Items))
	}
	set, err = svc.QuerySBOMComponents(ctx, &artifact.QuerySBOMComponentsRequest{Namespace: "ns", ArtifactId: "a1"})
	if err != nil {
		t.Fatal(err)
	}
	if set.Total != 2 {
		t.Fatalf("want 2 components for a1, got %d", set.Total)
	}
}
