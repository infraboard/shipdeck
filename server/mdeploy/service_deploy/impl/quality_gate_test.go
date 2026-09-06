package impl

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/artifact"
)

func TestFormatQualityGateBlockMessage(t *testing.T) {
	msg := formatQualityGateBlockMessage(&artifact.ArtifactQualityEval{
		Criticality: "high",
		ProfileName: "高重要服务质量门禁",
		Reasons: []artifact.QualityEvalReason{
			{Kind: artifact.EVIDENCE_SAST, Message: "critical 超限", Actual: "1", Expected: "<=0"},
		},
	})
	for _, part := range []string{"阻断", "high", "sast", "critical"} {
		if !strings.Contains(msg, part) {
			t.Fatalf("msg missing %q: %s", part, msg)
		}
	}
}
