package apprelease_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestAutoBatchAllowedCriticality(t *testing.T) {
	t.Parallel()
	if !apprelease.AutoBatchAllowedCriticality(application.CRITICALITY_LOW) {
		t.Fatal("low")
	}
	if !apprelease.AutoBatchAllowedCriticality(application.CRITICALITY_MEDIUM) {
		t.Fatal("medium")
	}
	if !apprelease.AutoBatchAllowedCriticality("") {
		t.Fatal("empty defaults allowed")
	}
	if apprelease.AutoBatchAllowedCriticality(application.CRITICALITY_HIGH) {
		t.Fatal("high blocked")
	}
	if apprelease.AutoBatchAllowedCriticality(application.CRITICALITY_CRITICAL) {
		t.Fatal("critical blocked")
	}
}

func TestAssertAutoBatchRemediationAllowed(t *testing.T) {
	t.Parallel()
	if err := apprelease.AssertAutoBatchRemediationAllowed(false, nil); err == nil {
		t.Fatal("want space denied")
	}
	if err := apprelease.AssertAutoBatchRemediationAllowed(true, []application.SERVICE_CRITICALITY{
		application.CRITICALITY_LOW,
		application.CRITICALITY_MEDIUM,
	}); err != nil {
		t.Fatalf("want ok: %v", err)
	}
	if err := apprelease.AssertAutoBatchRemediationAllowed(true, []application.SERVICE_CRITICALITY{
		application.CRITICALITY_HIGH,
		application.CRITICALITY_CRITICAL,
	}); err != nil {
		t.Fatalf("confirmed rollback should include high and critical: %v", err)
	}
}

func TestAllowAutoBatchRemediationFromExtras(t *testing.T) {
	t.Parallel()
	if apprelease.AllowAutoBatchRemediationFromExtras(nil) {
		t.Fatal("nil")
	}
	if !apprelease.AllowAutoBatchRemediationFromExtras(map[string]string{
		apprelease.ExtraKeyAllowAutoBatchRemediation: "1",
	}) {
		t.Fatal("want enabled")
	}
}
