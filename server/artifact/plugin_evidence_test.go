package artifact

import "testing"

func TestEvaluatePluginEvidenceMetricThresholds(t *testing.T) {
	rule := QualityRule{
		Kind:       EVIDENCE_PLUGIN,
		PluginName: "checkov-iac",
		MetricThresholds: []QualityMetricThreshold{
			{Metric: "critical", Op: "lte", Value: 0},
			{Metric: "high", Op: "lt", Value: 2},
		},
	}
	pass, reasons := EvaluateAgainstProfile(&ArtifactQualityProfile{Enabled: true, Rules: []QualityRule{rule}}, map[string]*EvidenceSummary{
		"plugin": {Kind: EVIDENCE_PLUGIN, Status: EVIDENCE_STATUS_SUCCEEDED, Metrics: map[string]any{
			"plugin_name": "checkov-iac", "critical": 0, "high": 1,
		}},
	})
	if !pass || len(reasons) != 1 || !reasons[0].Passed {
		t.Fatalf("plugin thresholds should pass: pass=%v reasons=%+v", pass, reasons)
	}
	pass, reasons = EvaluateAgainstProfile(&ArtifactQualityProfile{Enabled: true, Rules: []QualityRule{rule}}, map[string]*EvidenceSummary{
		"plugin": {Kind: EVIDENCE_PLUGIN, Status: EVIDENCE_STATUS_SUCCEEDED, Metrics: map[string]any{
			"plugin_name": "checkov-iac", "critical": 1, "high": 0,
		}},
	})
	if pass || len(reasons) != 1 || reasons[0].Passed {
		t.Fatalf("critical threshold should fail: pass=%v reasons=%+v", pass, reasons)
	}
	// A plugin rule for another plugin must not accidentally fail this evidence.
	other := rule
	other.PluginName = "another-plugin"
	pass, _ = EvaluateAgainstProfile(&ArtifactQualityProfile{Enabled: true, Rules: []QualityRule{other}}, map[string]*EvidenceSummary{
		"plugin": {Kind: EVIDENCE_PLUGIN, Status: EVIDENCE_STATUS_SUCCEEDED, Metrics: map[string]any{
			"plugin_name": "checkov-iac", "critical": 99,
		}},
	})
	if !pass {
		t.Fatal("plugin_name mismatch should not apply another plugin's rule")
	}
}

func TestPluginEvidenceSelectorUsesSchemaNotJustKind(t *testing.T) {
	iac := &EvidenceSummary{Kind: EVIDENCE_PLUGIN, Status: EVIDENCE_STATUS_SUCCEEDED, Metrics: map[string]any{
		"plugin_name": "checkov-iac", "schema": "devsecops/iac_plan@v1", "critical": 1,
	}}
	other := &EvidenceSummary{Kind: EVIDENCE_PLUGIN, Status: EVIDENCE_STATUS_SUCCEEDED, Metrics: map[string]any{
		"plugin_name": "other", "schema": "devsecops/other@v1", "critical": 0,
	}}
	latest := map[string]*EvidenceSummary{
		"plugin": other, // 通用 key 被后一个插件覆盖
		"plugin:checkov-iac:devsecops/iac_plan@v1": iac,
		"plugin:other:devsecops/other@v1":          other,
	}
	rule := QualityRule{
		Kind: EVIDENCE_PLUGIN, PluginName: "checkov-iac", PluginSchema: "devsecops/iac_plan@v1",
		MetricThresholds: []QualityMetricThreshold{{Metric: "critical", Op: "lte", Value: 0}},
	}
	pass, reasons := EvaluateAgainstProfile(&ArtifactQualityProfile{Enabled: true, Rules: []QualityRule{rule}}, latest)
	if pass || len(reasons) != 1 || reasons[0].Passed {
		t.Fatalf("schema-specific plugin evidence should find fail: pass=%v reasons=%+v", pass, reasons)
	}
	rule.PluginSchema = "devsecops/missing@v1"
	rule.Require = true
	pass, _ = EvaluateAgainstProfile(&ArtifactQualityProfile{Enabled: true, Rules: []QualityRule{rule}}, latest)
	if pass {
		t.Fatal("required plugin schema missing evidence must fail")
	}
}

func TestProvenancePluginRequireGatePassed(t *testing.T) {
	rule := QualityRule{Kind: EVIDENCE_PLUGIN, PluginName: "shipdeck-provenance-verifier", PluginSchema: "devsecops/provenance@v1", Require: true, RequireGatePassed: true}
	profile := &ArtifactQualityProfile{Enabled: true, Rules: []QualityRule{rule}}
	summary := &EvidenceSummary{Kind: EVIDENCE_PLUGIN, Status: EVIDENCE_STATUS_SUCCEEDED, Metrics: map[string]any{
		"plugin_name": "shipdeck-provenance-verifier", "schema": "devsecops/provenance@v1", "verified": true,
	}}
	pass, reasons := EvaluateAgainstProfile(profile, map[string]*EvidenceSummary{"plugin": summary})
	if !pass || len(reasons) != 1 || !reasons[0].Passed {
		t.Fatalf("verified provenance should pass: pass=%v reasons=%+v", pass, reasons)
	}
	summary.Metrics["verified"] = false
	pass, _ = EvaluateAgainstProfile(profile, map[string]*EvidenceSummary{"plugin": summary})
	if pass {
		t.Fatal("provenance verified=false must fail require_gate_passed")
	}
	pass, _ = EvaluateAgainstProfile(profile, map[string]*EvidenceSummary{})
	if pass {
		t.Fatal("missing required provenance evidence must fail")
	}
}
