package impl

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

func TestFormatQualityGateBlockMessage(t *testing.T) {
	msg := formatQualityGateBlockMessage(&artifact.ArtifactQualityEval{
		Criticality: "high",
		ProfileName: "高重要服务质量门禁",
		Reasons: []artifact.QualityEvalReason{
			{Kind: artifact.EVIDENCE_SAST, Message: "严重问题超标", Actual: "1 个严重", Expected: "不超过 0 个"},
		},
	})
	for _, part := range []string{"阻断", "high", "sast", "严重"} {
		if !strings.Contains(msg, part) {
			t.Fatalf("msg missing %q: %s", part, msg)
		}
	}
}
