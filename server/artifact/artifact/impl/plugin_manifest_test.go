package impl

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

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

func TestPluginManifestMetricTypes(t *testing.T) {
	bad := &artifact.RegisterPluginManifestRequest{
		PluginName: "p", Schema: "s@v1", Metrics: []string{"n"}, MetricTypes: map[string]string{"n": "string"},
	}
	bad.Normalize()
	if err := bad.Validate(); err != nil {
		t.Fatalf("valid declared metric type should pass: %v", err)
	}
	bad.MetricTypes["n"] = "unknown"
	if err := bad.Validate(); err == nil {
		t.Fatal("invalid metric type must fail validation")
	}

	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&artifact.PluginManifest{}); err != nil {
		t.Fatal(err)
	}
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	req := &artifact.RegisterPluginManifestRequest{
		PluginName: "typed", Schema: "typed@v1", Metrics: []string{"items"},
		MetricTypes: map[string]string{"items": "number"},
	}
	req.Normalize()
	svc := &ArtifactServiceImpl{}
	if _, err := svc.RegisterPluginManifest(ctx, req); err != nil {
		t.Fatal(err)
	}
	if err := svc.validatePluginEvidence(ctx, &artifact.ReportEvidenceRequest{
		PluginName: "typed", Schema: "typed@v1", PluginMetrics: map[string]any{"items": 2},
	}); err != nil {
		t.Fatalf("number metric should pass: %v", err)
	}
	if err := svc.validatePluginEvidence(ctx, &artifact.ReportEvidenceRequest{
		PluginName: "typed", Schema: "typed@v1", PluginMetrics: map[string]any{"items": "two"},
	}); err == nil {
		t.Fatal("string where number declared must fail")
	}
	if err := svc.validatePluginEvidence(ctx, &artifact.ReportEvidenceRequest{
		PluginName: "typed", Schema: "typed@v1", PluginMetrics: map[string]any{"items": json.Number("2")},
	}); err != nil {
		t.Fatalf("json.Number metric should be accepted: %v", err)
	}
	if err := svc.validatePluginEvidence(ctx, &artifact.ReportEvidenceRequest{
		PluginName: "typed", Schema: "typed@v1", PluginMetrics: map[string]any{"items": float64(2)},
	}); err != nil {
		t.Fatalf("float metric should be accepted: %v", err)
	}
}
