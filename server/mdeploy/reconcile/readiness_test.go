package reconcile

import (
	"strings"
	"testing"
	"time"
)

// 阶段 2 复盘修正：**没有结果 ≠ 就绪** ✗（第一版按"致命数==0"判 ⇒ 服务刚启动会返回
// ready=true ✗ 的**假就绪** ✗，运维会以为一切正常 ✓，比不报更危险）。
func TestReadinessEmptyIsUnknownNotReady(t *testing.T) {
	r := EvaluateReadiness(nil, time.Time{}, time.Now(), time.Minute)
	if r.Ready {
		t.Fatal("无结果时不得判为就绪")
	}
	if r.Known {
		t.Fatal("无结果时应标为未知")
	}
	if !strings.Contains(r.Note, "不代表就绪") {
		t.Fatalf("必须给出原因，got %q", r.Note)
	}
}

// 过期同样不等于就绪 ✗。
func TestReadinessStaleIsUnknown(t *testing.T) {
	now := time.Now()
	r := EvaluateReadiness([]Result{{Kind: "slot", Checked: 3}}, now.Add(-30*time.Minute), now, 10*time.Minute)
	if r.Ready || r.Known {
		t.Fatalf("过期结果不得判为就绪/已知，got %+v", r)
	}
}

// 有结果且新鲜：致命缺口决定就绪与否；疑似缺口不影响就绪但必须计数 ✓。
func TestReadinessCountsAndDecision(t *testing.T) {
	now := time.Now()
	ok := EvaluateReadiness([]Result{{Kind: "slot", Checked: 7}}, now.Add(-time.Minute), now, 10*time.Minute)
	if !ok.Ready || !ok.Known || ok.FatalCount != 0 {
		t.Fatalf("新鲜且无致命缺口应判就绪，got %+v", ok)
	}
	mixed := EvaluateReadiness([]Result{{
		Kind: "slot", Checked: 7, Unconfirmed: 1,
		Findings: []Finding{
			{Check: "missing_gateway_ref", Fatal: true},
			{Check: "backend_unreachable", Fatal: false},
		},
	}}, now.Add(-time.Minute), now, 10*time.Minute)
	if mixed.Ready || mixed.FatalCount != 1 || mixed.SuspectedCount != 1 || mixed.UnconfirmedCount != 1 {
		t.Fatalf("计数/判定不对，got %+v", mixed)
	}
}
