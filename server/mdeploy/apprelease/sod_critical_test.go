package apprelease_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestParseTruthyExtra(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"true", "TRUE", "1", "yes", "on"} {
		if !apprelease.ParseTruthyExtra(v) {
			t.Fatalf("%q should be truthy", v)
		}
	}
	for _, v := range []string{"", "0", "false", "no", "off"} {
		if apprelease.ParseTruthyExtra(v) {
			t.Fatalf("%q should be falsey", v)
		}
	}
}

func TestRequireCriticalSodDisjointFromExtras(t *testing.T) {
	t.Parallel()
	if apprelease.RequireCriticalSodDisjointFromExtras(nil) {
		t.Fatal("nil extras")
	}
	if !apprelease.RequireCriticalSodDisjointFromExtras(map[string]string{
		apprelease.ExtraKeyRequireCriticalSodDisjoint: "true",
	}) {
		t.Fatal("want enabled")
	}
}

func TestAssertCriticalSodDisjointIfRequired(t *testing.T) {
	t.Parallel()

	overlapping := &environment.Environment{}
	overlapping.RequireApproval = true
	// empty roles → defaults overlap

	disjoint := &environment.Environment{}
	disjoint.RequireApproval = true
	disjoint.ApproverRoles = []string{role.ROLE_NS_ADMIN}
	disjoint.ExecutorRoles = []string{role.ROLE_BIZ_DEV}

	noApproval := &environment.Environment{}
	noApproval.RequireApproval = false

	if err := apprelease.AssertCriticalSodDisjointIfRequired(false, true, overlapping, true); err != nil {
		t.Fatalf("flag off: %v", err)
	}
	if err := apprelease.AssertCriticalSodDisjointIfRequired(true, false, overlapping, true); err != nil {
		t.Fatalf("non-critical: %v", err)
	}
	if err := apprelease.AssertCriticalSodDisjointIfRequired(true, true, noApproval, true); err != nil {
		t.Fatalf("no approval env: %v", err)
	}
	if err := apprelease.AssertCriticalSodDisjointIfRequired(true, true, overlapping, true); err == nil {
		t.Fatal("want overlap error")
	}
	if err := apprelease.AssertCriticalSodDisjointIfRequired(true, true, disjoint, true); err != nil {
		t.Fatalf("disjoint should pass: %v", err)
	}
}
