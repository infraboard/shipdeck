package deploycontrol

import "testing"

func TestSkipDeployPolicyGates(t *testing.T) {
	if !DEPLOY_SOURCE_OPERATE.SkipDeployPolicyGates() {
		t.Fatal("operate should skip deploy policy gates")
	}
	if !DEPLOY_SOURCE_ROLLBACK.SkipDeployPolicyGates() {
		t.Fatal("rollback should skip deploy policy gates")
	}
	for _, s := range []DEPLOY_SOURCE{
		DEPLOY_SOURCE_DIRECT,
		DEPLOY_SOURCE_BLUEPRINT,
		DEPLOY_SOURCE_APPLICATION_RELEASE,
		DEPLOY_SOURCE_BREAKGLASS,
		"",
	} {
		if s.SkipDeployPolicyGates() {
			t.Fatalf("%q should not skip deploy policy gates", s)
		}
	}
}
