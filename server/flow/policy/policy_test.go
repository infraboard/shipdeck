package policy

import "testing"

func TestEvaluatePolicyRulesChoosesStrongestEffect(t *testing.T) {
	rules := []PolicyRule{
		{Id: "deny-critical", When: `action == "deploy" && input.criticality == "critical"`, Effect: POLICY_EFFECT_DENY, Message: "critical change needs security approval"},
		{Id: "warn-any", When: `action == "deploy"`, Effect: POLICY_EFFECT_WARN, Message: "deploy observed"},
		{Id: "allow-read", When: `action == "read"`, Effect: POLICY_EFFECT_ALLOW},
	}
	got, rule, msg, err := EvaluatePolicyRules(rules, "deploy", map[string]any{"criticality": "critical"})
	if err != nil {
		t.Fatal(err)
	}
	if got != POLICY_EFFECT_DENY || rule != "deny-critical" || msg != "critical change needs security approval" {
		t.Fatalf("unexpected deny: result=%s rule=%s msg=%q", got, rule, msg)
	}
	got, rule, _, err = EvaluatePolicyRules(rules, "deploy", map[string]any{"criticality": "low"})
	if err != nil {
		t.Fatal(err)
	}
	if got != POLICY_EFFECT_WARN || rule != "warn-any" {
		t.Fatalf("unexpected warn: result=%s rule=%s", got, rule)
	}
	got, _, _, err = EvaluatePolicyRules(rules, "unknown", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != POLICY_EFFECT_ALLOW {
		t.Fatalf("no rule should default allow, got %s", got)
	}
}

func TestCreatePolicyBundleRequestRejectsInvalidExpression(t *testing.T) {
	req := &CreatePolicyBundleRequest{
		Namespace: "ns", Name: "base", Version: "v1",
		Rules: []PolicyRule{{Id: "bad", When: "input.x ==", Effect: POLICY_EFFECT_DENY}},
	}
	req.Normalize()
	if err := req.Validate(); err == nil {
		t.Fatal("invalid expression must fail validation")
	}
}
