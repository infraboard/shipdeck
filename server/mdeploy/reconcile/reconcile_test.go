package reconcile

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeReconciler struct {
	kind string
	res  Result
	err  error
}

func (f fakeReconciler) Kind() string { return f.kind }
func (f fakeReconciler) Run(context.Context) (Result, error) {
	return f.res, f.err
}

func TestResultReadyAndSummary(t *testing.T) {
	ok := Result{Kind: "slot", Checked: 7}
	if !ok.Ready() {
		t.Fatal("无缺口应判为就绪")
	}
	if !strings.Contains(ok.Summary(), "一致") {
		t.Fatalf("一致时摘要不对: %q", ok.Summary())
	}
	bad := Result{Kind: "slot", Checked: 7, Findings: []Finding{
		{Kind: "slot", Ref: "demo-payment-prod-gray", Check: "exposure_not_reachable", Detail: "x", Fatal: true},
	}, Unconfirmed: 2}
	if bad.Ready() {
		t.Fatal("有致命缺口不得判为就绪")
	}
	s := bad.Summary()
	if !strings.Contains(s, "1 条缺口") || !strings.Contains(s, "1 条致命") {
		t.Fatalf("缺口摘要不对: %q", s)
	}
	// **未能确认必须与缺口分开报**（真实教训：漏报时我困惑了一轮 ✗）
	if !strings.Contains(s, "2 项本次未能确认") {
		t.Fatalf("必须单列未能确认数: %q", s)
	}
}

// 观测失败 ⇒ 记为"未能确认"，**不得**伪造"一致" ✗，也不得算成缺口。
func TestRunOnceObservationFailureIsUnconfirmed(t *testing.T) {
	registry.Lock()
	old := registry.items
	registry.items = nil
	registry.Unlock()
	defer func() {
		registry.Lock()
		registry.items = old
		registry.Unlock()
	}()

	Register(fakeReconciler{kind: "a", err: errors.New("dial tcp: connection refused")})
	Register(fakeReconciler{kind: "b", res: Result{Kind: "b", Checked: 3}})
	results := RunOnce(context.Background())
	if len(results) != 2 {
		t.Fatalf("应返回两个结果，got %d", len(results))
	}
	if results[0].Ready() != true {
		t.Fatal("观测失败不应算作致命缺口")
	}
	if results[0].Unconfirmed != 1 {
		t.Fatalf("观测失败必须记为未能确认，got %+v", results[0])
	}
	if !strings.Contains(results[0].Summary(), "未能确认") {
		t.Fatalf("摘要须体现未能确认: %q", results[0].Summary())
	}
	if !results[1].Ready() || results[1].Checked != 3 {
		t.Fatalf("单个失败不得影响其它对账器，got %+v", results[1])
	}
	// 排序稳定
	if got := Registered(); len(got) != 2 || got[0].Kind() != "a" || got[1].Kind() != "b" {
		t.Fatalf("注册表应按 Kind 稳定排序，got %+v", got)
	}
}
