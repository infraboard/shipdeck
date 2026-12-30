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

func TestRegisterAndValidatePluginManifest(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&artifact.PluginManifest{}); err != nil {
		t.Fatal(err)
	}
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	svc := &ArtifactServiceImpl{}
	req := &artifact.RegisterPluginManifestRequest{
		PluginName: "checkov-iac", Schema: "devsecops/iac_plan@v1", Metrics: []string{"critical", "high"},
	}
	req.Normalize()
	m, err := svc.RegisterPluginManifest(ctx, req)
	if err != nil || m == nil || !m.Enabled {
		t.Fatalf("register manifest: m=%+v err=%v", m, err)
	}
	in := &artifact.ReportEvidenceRequest{PluginName: "checkov-iac", Schema: "devsecops/iac_plan@v1", PluginMetrics: map[string]any{"critical": 0}}
	if err := svc.validatePluginEvidence(ctx, in); err != nil {
		t.Fatalf("declared metric should pass: %v", err)
	}
	in.PluginMetrics["unknown"] = 1
	if err := svc.validatePluginEvidence(ctx, in); err == nil {
		t.Fatal("undeclared metric must be rejected")
	}
	disabled := false
	_, err = svc.RegisterPluginManifest(ctx, &artifact.RegisterPluginManifestRequest{
		PluginName: "checkov-iac", Schema: "devsecops/iac_plan@v1", Metrics: []string{"critical"}, Enabled: &disabled,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.validatePluginEvidence(ctx, &artifact.ReportEvidenceRequest{PluginName: "checkov-iac", Schema: "devsecops/iac_plan@v1"}); err == nil {
		t.Fatal("disabled manifest must reject evidence")
	}
}
