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
