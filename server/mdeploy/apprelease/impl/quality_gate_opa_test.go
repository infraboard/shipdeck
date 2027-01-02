package impl

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/flow/policy"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestMonitorStagePolicyPrefersOPAAndRecordsDecision(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		if r.URL.Path != "/v1/data/shipdeck/gate/decision" {
			t.Fatalf("unexpected OPA path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"result":{"effect":"deny","rule_id":"gate.quality_blocked","message":"blocked"}}`))
	}))
	defer ts.Close()
	t.Setenv("SHIPDECK_OPA_URL", ts.URL)

	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&policy.PolicyDecision{}); err != nil {
		t.Fatal(err)
	}
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	svc := &ApplicationReleaseServiceImpl{}
	rel := &apprelease.ApplicationRelease{Id: "rel-1"}
	rel.Namespace = "default"
	stage := &apprelease.ReleaseStage{StageKey: "test", EnvironmentId: "env-test"}
	eval := &artifact.ArtifactQualityEval{Result: "fail", Blocked: true, Criticality: "high"}
	dec := svc.monitorStagePolicy(ctx, rel, stage, apprelease.ServiceBinding{ServiceId: "svc-1", ArtifactId: "art-1"}, eval)
	if dec == nil || dec.Engine != "opa" || dec.Result != policy.POLICY_EFFECT_DENY || dec.RuleId != "gate.quality_blocked" {
		t.Fatalf("unexpected OPA decision: %+v", dec)
	}
	var row policy.PolicyDecision
	if err := db.Where("id = ?", dec.Id).First(&row).Error; err != nil {
		t.Fatalf("OPA decision not recorded: %v", err)
	}
	if row.Action != "apprelease.stage.gate" || row.InputDigest == "" {
		t.Fatalf("unexpected persisted decision: %+v", row)
	}
}

func TestPolicyEnforceEnabled(t *testing.T) {
	t.Setenv("SHIPDECK_OPA_MODE", "")
	if policyEnforceEnabled() {
		t.Fatal("OPA mode must default to monitor")
	}
	t.Setenv("SHIPDECK_OPA_MODE", "monitor")
	if policyEnforceEnabled() {
		t.Fatal("monitor mode must not enforce")
	}
	t.Setenv("SHIPDECK_OPA_MODE", "ENFORCE")
	if !policyEnforceEnabled() {
		t.Fatal("explicit enforce must enable policy blocking")
	}
}
