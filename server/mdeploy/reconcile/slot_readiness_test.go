package reconcile

import (
	"errors"
	"strings"
	"testing"
)

// 本轮真凶：记录已改成 node_port，但集群里还是 ClusterIP（端口无人监听）✗。
// 必须报 `backend_unreachable`——这正是"只读平台记录"永远发现不了的那种漂移。
func TestSlotReadinessCatchesRecordOkButRealityBroken(t *testing.T) {
	findings, unconfirmed := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-order", Slot: "demo-order-prod-gray",
		ExposureType: "node_port", BackendRef: "host.docker.internal:30104",
		GatewayRef: "demo-order-prod-serving",
		ReachErr:   errors.New("dial tcp 127.0.0.1:30104: connect: connection refused"),
	})
	if unconfirmed {
		t.Fatal("connection refused 是资源不对，不是基础设施抖动")
	}
	if len(findings) != 1 || findings[0].Check != CHECK_BACKEND_UNREACHABLE {
		t.Fatalf("必须报 backend_unreachable，got %+v", findings)
	}
	// 非致命：backend_ref 不是权威来源 ✗（order 实例证明记录会过期 ⇒ 不能当致命缺口 ✗）
	if findings[0].Fatal || !strings.Contains(findings[0].Detail, "过期") {
		t.Fatalf("细节应指向「记录改了、现实没改」，got %+v", findings[0])
	}
}

// **DNS 解析失败**才是"未能确认"（与槽自身无关）—— 不得刷成缺口 ✗。
func TestSlotReadinessDNSFailureIsUnconfirmed(t *testing.T) {
	findings, unconfirmed := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-payment", Slot: "demo-payment-prod-gray",
		ExposureType: "node_port", BackendRef: "some.internal:8080",
		GatewayRef: "demo-payment-prod-serving",
		ReachErr:   errors.New("dial tcp: lookup some.internal: no such host"),
	})
	if !unconfirmed {
		t.Fatal("DNS 解析失败必须记为未能确认")
	}
	if len(findings) != 0 {
		t.Fatalf("未能确认不得算作缺口，got %+v", findings)
	}
}

// 阶段复盘修正：**超时算缺口** ✗ —— 发布槽拨号超时最常见的含义就是"端口后面没人"，
// 归为未能确认会把真实故障静默成"环境抖动" ✗。
func TestSlotReadinessTimeoutIsGap(t *testing.T) {
	findings, unconfirmed := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-gateway", Slot: "demo-gateway-prod-gray",
		ExposureType: "node_port", BackendRef: "host.docker.internal:30107",
		GatewayRef: "demo-gateway-prod-full-link",
		ReachErr:   errors.New("dial tcp 127.0.0.1:30107: i/o timeout"),
	})
	if unconfirmed {
		t.Fatal("超时必须算缺口")
	}
	if len(findings) != 1 || findings[0].Check != CHECK_BACKEND_UNREACHABLE {
		t.Fatalf("必须报 backend_unreachable，got %+v", findings)
	}
	if findings[0].Fatal {
		t.Fatal("探测失败不得判为致命（记录可能过期 ✗）")
	}
}

// 三种缺口可同时出现（本轮四个服务就是"暴露不对 + 缺 gateway_ref"一起 ✗）。
func TestSlotReadinessMultipleGaps(t *testing.T) {
	findings, _ := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-payment", Slot: "demo-payment-prod-gray",
		ExposureType: "ingress", BackendRef: "host.docker.internal:30104",
		GatewayRef: "",
		ReachErr:   errors.New("dial tcp 127.0.0.1:30104: connect: connection refused"),
	})
	checks := map[string]bool{}
	for _, f := range findings {
		checks[f.Check] = true
	}
	for _, want := range []string{CHECK_EXPOSURE_NOT_REACHABLE, CHECK_MISSING_GATEWAY_REF, CHECK_BACKEND_UNREACHABLE} {
		if !checks[want] {
			t.Errorf("应报出 %s，got %+v", want, findings)
		}
	}
	// 期望态修好（node_port + gateway_ref）后，只剩现实层缺口
	good, _ := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-payment", Slot: "demo-payment-prod-gray",
		ExposureType: "node_port", BackendRef: "host.docker.internal:30115",
		GatewayRef: "demo-payment-prod-serving",
	})
	if len(good) != 0 {
		t.Fatalf("记录与现实都对时不得有缺口，got %+v", good)
	}
}

// 回归：空 backend_ref **必须算缺口** ✗（我第一版记成"未能确认"⇒ 7 个槽全成了未能确认、
// 一条缺口不报 ⇒ 对账形同失效）。
func TestSlotReadinessEmptyBackendIsGapNotUnconfirmed(t *testing.T) {
	findings, unconfirmed := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-payment", Slot: "demo-payment-prod-gray",
		ExposureType: "ingress", BackendRef: "", GatewayRef: "",
	})
	if unconfirmed {
		t.Fatal("空地址是资源不对，不是未能确认")
	}
	checks := map[string]bool{}
	for _, f := range findings {
		checks[f.Check] = true
	}
	if !checks[CHECK_MISSING_BACKEND] {
		t.Fatalf("必须报 missing_backend，got %+v", findings)
	}
}

// 阶段复盘回归：`backend_ref` 里的 host.docker.internal **只在容器内可解析** ✗ ——
// 从主机上的平台进程探测时必须规范化，否则 6 个槽全被判成"未能确认"、真缺口全被吞掉 ✗。
func TestNormalizeProbeAddr(t *testing.T) {
	cases := map[string]string{
		"host.docker.internal:30104": "127.0.0.1:30104",
		"127.0.0.1:30104":            "127.0.0.1:30104",
		"demo-payment.default:8080":  "demo-payment.default:8080",
	}
	for in, want := range cases {
		if got := NormalizeProbeAddr(in); got != want {
			t.Errorf("NormalizeProbeAddr(%q) = %q, want %q", in, got, want)
		}
	}
}
