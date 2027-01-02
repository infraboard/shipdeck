package artifact

import (
	"strings"
	"testing"
)

func TestAcceptDeployVerifyEvidence(t *testing.T) {
	t.Parallel()
	if !AcceptDeployVerifyEvidence("prod", "e2e", "succeeded", "formal", "test", "public") {
		t.Fatal("test formal e2e counts")
	}
	if !AcceptDeployVerifyEvidence("prod", "loadtest", "succeeded", "stage", "staging", "") {
		t.Fatal("stage reads as formal")
	}
	if AcceptDeployVerifyEvidence("prod", "e2e", "succeeded", "gray", "test", "candidate") {
		t.Fatal("gray does not count")
	}
	if AcceptDeployVerifyEvidence("prod", "e2e", "succeeded", "formal", "test", "candidate") {
		t.Fatal("candidate door does not count as formal")
	}
	if AcceptDeployVerifyEvidence("prod", "e2e", "succeeded", "formal", "test", "pre") {
		t.Fatal("pre door does not count")
	}
	if AcceptDeployVerifyEvidence("prod", "e2e", "succeeded", "pre", "test", "public") {
		t.Fatal("pre does not count")
	}
	if AcceptDeployVerifyEvidence("prod", "e2e", "succeeded", "formal", "prod", "public") {
		t.Fatal("prod source does not count")
	}
	if AcceptDeployVerifyEvidence("test", "e2e", "succeeded", "formal", "test", "public") {
		t.Fatal("only production gate reads these")
	}
	if AcceptDeployVerifyEvidence("prod", "e2e", "failed", "formal", "test", "public") {
		t.Fatal("failed evidence does not count")
	}
}

func TestResolveDeployVerifySource(t *testing.T) {
	t.Parallel()
	if src, ok := ResolveDeployVerifySource("test", "test", true); !ok || src != "test" {
		t.Fatalf("%s %v", src, ok)
	}
	if src, ok := ResolveDeployVerifySource("", "staging", true); !ok || src != "staging" {
		t.Fatalf("%s %v", src, ok)
	}
	if src, ok := ResolveDeployVerifySource("test", "prod", true); !ok || src != "" {
		t.Fatal("snapshot and live type disagree")
	}
	if _, ok := ResolveDeployVerifySource("test", "", false); ok {
		t.Fatal("unread source must not pass")
	}
}

func TestDefaultProfilesStayCoreSix(t *testing.T) {
	t.Parallel()
	for _, profile := range DefaultQualityProfiles() {
		if len(profile.Rules) != 6 {
			t.Fatalf("%s rules=%d", profile.Criticality, len(profile.Rules))
		}
		for _, rule := range profile.Rules {
			if IsDeployVerifyKind(string(rule.Kind)) {
				t.Fatalf("default includes %s", rule.Kind)
			}
		}
	}
}

func TestEvaluateDeployVerifyIgnoresNumbers(t *testing.T) {
	t.Parallel()
	rule := QualityRule{Kind: "loadtest", Require: true}
	got := evaluateRule(rule, &EvidenceSummary{
		Status:  EVIDENCE_STATUS_SUCCEEDED,
		Summary: "p99 900ms",
		Metrics: map[string]any{"p99_ms": 900},
	})
	if !got.Passed {
		t.Fatal(got.Message)
	}
	miss := evaluateRule(rule, nil)
	if miss.Passed || !strings.Contains(miss.Message, "压测") {
		t.Fatalf("%+v", miss)
	}
	profile := &ArtifactQualityProfile{Rules: []QualityRule{
		{Kind: "unit_test", Require: false},
		{Kind: "e2e", Require: true},
	}}
	stripped := ProfileWithoutDeployVerify(profile)
	if len(stripped.Rules) != 1 || IsDeployVerifyKind(string(stripped.Rules[0].Kind)) {
		t.Fatalf("%+v", stripped.Rules)
	}
}

func TestDeployVerifyUnresolvedTarget(t *testing.T) {
	t.Parallel()
	got := evaluateRule(QualityRule{Kind: "e2e", Require: true}, &EvidenceSummary{
		Status:  EVIDENCE_STATUS_FAILED,
		Summary: "没读到目标环境类型，不能确认是不是生产",
	})
	if got.Passed || !strings.Contains(got.Message, "环境类型") {
		t.Fatal(got.Message)
	}
}

func TestDeployVerifyRuleRejectsThreshold(t *testing.T) {
	t.Parallel()
	n := 1
	req := &UpdateQualityProfileRequest{
		Criticality: ProfileCriticalityCritical,
		Rules:       []QualityRule{{Kind: "e2e", Require: true, MaxHigh: &n}},
	}
	if err := req.Validate(); err == nil {
		t.Fatal("numeric threshold on e2e")
	}
	ok := &UpdateQualityProfileRequest{
		Criticality: ProfileCriticalityCritical,
		Rules:       []QualityRule{{Kind: "e2e", Require: true}},
	}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
}
