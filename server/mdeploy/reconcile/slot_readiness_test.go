package reconcile

import (
	"errors"
	"os"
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
		// 外部地址 ⇒ 平台本机可判 ⇒ 结论**可信** ✓
		ReachErr:      errors.New("dial tcp 127.0.0.1:30104: connect: connection refused"),
		ReachVerified: true,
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

// **集群内地址**（网关在集群内 ⇒ backend_ref 是 `<svc>.<ns>.svc:<port>`）：
// 结论不由平台本机下 ✗ —— 没有在线 agent / 通道不可用 ⇒ **不可信** ⇒ 只记"未能确认" ✓。
// （旧实现靠错误文案猜「DNS 失败 ⇒ 不可信」✗，现在由**地址形态**统一给出 ✓，见 A27 ✓。）
func TestSlotReadinessClusterInternalUnverifiedIsNotGap(t *testing.T) {
	findings, unconfirmed := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-payment", Slot: "demo-payment-prod-gray",
		EnvironmentId: "env-prod",
		// 网关在集群内 ⇒ 期望 ClusterIP ✓
		GatewayInCluster: true,
		ExposureType:     "cluster_ip", BackendRef: "demo-payment-slot-a.default.svc:8080",
		GatewayRef: "demo-payment-prod-serving",
		// agent 不在线 ⇒ 平台无权下结论 ✓
		ReachErr:      errors.New("集群通道不可用（无在线 agent）"),
		ReachVerified: false,
	})
	if !unconfirmed {
		t.Fatal("平台无权下结论时必须记为未能确认")
	}
	if len(findings) != 0 {
		t.Fatalf("未能确认不得算作缺口，got %+v", findings)
	}
}

// 同上是**可信的不可达**（集群内视角已判定不通）⇒ 必须报出来 ✓。
func TestSlotReadinessClusterInternalVerifiedUnreachableIsGap(t *testing.T) {
	findings, unconfirmed := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-payment", Slot: "demo-payment-prod-gray",
		EnvironmentId: "env-prod", GatewayInCluster: true,
		ExposureType: "cluster_ip", BackendRef: "demo-payment-slot-a.default.svc:8080",
		GatewayRef:    "demo-payment-prod-serving",
		ReachErr:      errors.New("connection refused（cluster）"),
		ReachVerified: true,
	})
	if unconfirmed {
		t.Fatal("集群内视角给出的不可达是可信结论，不是未能确认")
	}
	if len(findings) != 1 || findings[0].Check != CHECK_BACKEND_UNREACHABLE {
		t.Fatalf("必须报 backend_unreachable，got %+v", findings)
	}
}

// **A13 回归（本轮迁移的关键）**：网关在**集群内**时，ClusterIP 就是**正确**形态 ✓
// ⇒ 不得报 `exposure_not_reachable` ✗（旧实现无条件要求 node_port ✗ ⇒ 会把平台自己刚建好的
// ClusterIP 槽判成缺口 ⇒ 再"一键修复"回 NodePort ⇒ 把网关进集群的迁移整个推翻 ✗）。
func TestSlotReadinessInClusterAcceptsClusterIP(t *testing.T) {
	good, _ := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-payment", Slot: "demo-payment-prod-gray",
		EnvironmentId: "env-prod", GatewayInCluster: true,
		ExposureType: "cluster_ip", BackendRef: "demo-payment-slot-a.default.svc:8080",
		GatewayRef: "demo-payment-prod-serving",
	})
	if len(good) != 0 {
		t.Fatalf("集群内网关 + ClusterIP 不得报缺口，got %+v", good)
	}
	// 反过来：网关在集群内却仍是 node_port ⇒ 报缺口（并给出 ClusterIP 的下一步 ✓）
	bad, _ := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-payment", Slot: "demo-payment-prod-gray",
		EnvironmentId: "env-prod", GatewayInCluster: true,
		ExposureType: "node_port", BackendRef: "host.docker.internal:30107",
		GatewayRef: "demo-payment-prod-serving",
	})
	if len(bad) != 1 || bad[0].Check != CHECK_EXPOSURE_NOT_REACHABLE {
		t.Fatalf("集群内网关 + node_port 应报 exposure_not_reachable，got %+v", bad)
	}
	if !strings.Contains(bad[0].Detail, "集群内") || !strings.Contains(bad[0].NextAction, "ClusterIP") {
		t.Fatalf("缺口说明必须指向 ClusterIP（而不是 node_port ✗），got %+v", bad[0])
	}
}

// 集群外网关（本机开发/遗留）⇒ 仍要求 node_port/load_balancer（既有语义不变 ✓）。
func TestSlotReadinessOffClusterRequiresNodePort(t *testing.T) {
	findings, _ := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-payment", Slot: "demo-payment-prod-gray",
		GatewayInCluster: false,
		ExposureType:     "cluster_ip", BackendRef: "host.docker.internal:30107",
		GatewayRef: "demo-payment-prod-serving",
	})
	if len(findings) != 1 || findings[0].Check != CHECK_EXPOSURE_NOT_REACHABLE {
		t.Fatalf("集群外网关 + cluster_ip 应报 exposure_not_reachable，got %+v", findings)
	}
	if !strings.Contains(findings[0].NextAction, "node_port") {
		t.Fatalf("集群外应指向 node_port，got %+v", findings[0])
	}
}

// 三种缺口可同时出现（本轮四个服务就是"暴露不对 + 缺 gateway_ref"一起 ✗）。
func TestSlotReadinessMultipleGaps(t *testing.T) {
	findings, _ := EvaluateSlotReadiness(SlotReadinessInput{
		Service: "demo-payment", Slot: "demo-payment-prod-gray",
		ExposureType: "ingress", BackendRef: "host.docker.internal:30104",
		GatewayRef: "",
		// 外部地址 ⇒ 平台本机可判 ⇒ 结论可信 ✓
		ReachErr:      errors.New("dial tcp 127.0.0.1:30104: connect: connection refused"),
		ReachVerified: true,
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

// 阶段复盘回归（**已随 A27 收口改造** ✓）：`backend_ref` 里的 `host.docker.internal`
// **只在容器内可解析** ✗ —— 这类"容器内专用地址"的规范化**不再各写一份** ✗，
// 而是留在 `ProbeBackendTCP` 内部（`probeDialAddrs` ✓，见 `traffic/backend_probe.go` ✓），
// 由唯一的探测入口 `traffic.ProbeBackendRef` 统一使用 ✓。
//
// 本用例改为守住**入口收敛**这一条：`reconcile` 不得再自带探测实现 ✗（A27 ✓）。
func TestReconcileHasNoOwnProbeImplementation(t *testing.T) {
	src, err := os.ReadFile("slot_readiness.go")
	if err != nil {
		t.Fatalf("读源文件失败: %v", err)
	}
	text := string(src)
	for _, banned := range []string{"net.DialTimeout", "func ProbeBackendTCP(", "func NormalizeProbeAddr("} {
		if strings.Contains(text, banned) {
			t.Fatalf("reconcile 不得自带集群内/本机探测实现 ✗（发现 %q）—— 应走 traffic.ProbeBackendRef ✓（A27）", banned)
		}
	}
}
