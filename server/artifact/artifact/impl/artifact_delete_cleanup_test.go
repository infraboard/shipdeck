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

func TestDeleteEvidenceForArtifactCleansSBOMAndSnapshot(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&artifact.ArtifactSBOMComponent{}, &artifact.ArtifactSBOMComponentLink{}, &artifact.ArtifactFindingSnapshot{}); err != nil {
		t.Fatal(err)
	}
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	if err := db.Create(&artifact.ArtifactSBOMComponent{Id: "c1", ArtifactId: "a1", ComponentName: "openssl"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&artifact.ArtifactSBOMComponentLink{Id: "l1", Namespace: "ns", ArtifactId: "a1", ComponentId: "m1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&artifact.ArtifactFindingSnapshot{EvidenceId: "e1", ArtifactId: "a1"}).Error; err != nil {
		t.Fatal(err)
	}
	svc := &ArtifactServiceImpl{}
	svc.deleteEvidenceForArtifact(ctx, &artifact.AppArtifact{Id: "a1"})
	var sn int64
	db.Model(&artifact.ArtifactSBOMComponent{}).Where("artifact_id = ?", "a1").Count(&sn)
	var sn2 int64
	db.Model(&artifact.ArtifactFindingSnapshot{}).Where("artifact_id = ?", "a1").Count(&sn2)
	var sn3 int64
	db.Model(&artifact.ArtifactSBOMComponentLink{}).Where("artifact_id = ?", "a1").Count(&sn3)
	if sn != 0 || sn2 != 0 || sn3 != 0 {
		t.Fatalf("derived rows leaked after artifact delete: sbom=%d snapshot=%d links=%d", sn, sn2, sn3)
	}
}
