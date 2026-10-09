package reconcile

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

func unit(name, env, slot string, active bool) *deployunit.DeployUnit {
	u := &deployunit.DeployUnit{}
	u.ServiceId = "svc-1"
	u.SlotRole = deployunit.SLOT_ROLE(slot)
	u.Name = name
	u.EnvironmentId = env
	u.Status = deployunit.UNIT_STATUS_ACTIVE
	u.TrafficBinding = &deployunit.TrafficBinding{IsActive: active}
	return u
}

// 真实故障复现（2026-10-08）：候选里混着 test 的槽，且它排在前面。
// 必须**只在同环境**里挑 serving —— 否则会拿 test 的 gateway_facility_ref 去 prod 解析，
// 解析失败 ⇒ 判"网关在集群外" ⇒ prod 槽的真实缺口被静默漏报。
func TestPickServingInEnvironmentSkipsOtherEnvironments(t *testing.T) {
	target := unit("demo-payment-prod-gray", "env-prod", "gray", true)
	// 故意把 test 的槽排在前面（DB 无 ORDER BY 时真实会发生）。
	candidates := []*deployunit.DeployUnit{
		unit("demo-payment-test-slot-a", "env-test", "slot_a", true),
		unit("demo-payment-test-slot-b", "env-test", "slot_b", true),
		unit("demo-payment-prod-slot-a", "env-prod", "slot_a", true),
		unit("demo-payment-prod-slot-b", "env-prod", "slot_b", false),
	}
	got := pickServingInEnvironment(target, candidates)
	if got == nil {
		t.Fatal("同环境有 serving 槽时必须挑出来")
	}
	if got.EnvironmentId != "env-prod" || got.Name != "demo-payment-prod-slot-a" {
		t.Fatalf("必须挑同环境的 serving 槽，got %s/%s", got.EnvironmentId, got.Name)
	}
}

// 同环境里没有任何可对齐的槽 ⇒ 返回 nil（如实表示"没有 serving 可对齐"，
// 不要退回别的环境的槽充数 ✗）。
func TestPickServingInEnvironmentNoCandidateInEnv(t *testing.T) {
	target := unit("demo-payment-prod-gray", "env-prod", "gray", true)
	candidates := []*deployunit.DeployUnit{
		unit("demo-payment-test-slot-a", "env-test", "slot_a", true),
	}
	if got := pickServingInEnvironment(target, candidates); got != nil {
		t.Fatalf("不应跨环境挑槽，got %s/%s", got.EnvironmentId, got.Name)
	}
}

// driftInput 造一个"记录 vs 现实"的槽输入（暴露已启用、网关在集群内 ⇒ 期望 ClusterIP ✓）。
func driftInput(actual string, observed, absent bool) SlotReadinessInput {
	return SlotReadinessInput{
		Service:                "svc-1",
		Slot:                   "demo-worker-prod-gray",
		EnvironmentId:          "env-prod",
		GatewayInCluster:       true,
		ExposureType:           string(deployunit.EXPOSURE_CLUSTER_IP),
		ExposureEnabled:        true,
		SupposedPresent:        true,
		ExpectedK8sServiceType: "ClusterIP",
		ServiceObserved:        observed,
		ServiceAbsent:          absent,
		ActualK8sServiceType:   actual,
	}
}

func hasCheck(findings []Finding, check string) bool {
	for _, f := range findings {
		if f.Check == check {
			return true
		}
	}
	return false
}

// 本会话"假绿"的根因（2026-10-08）：记录已 ClusterIP、集群里 Service 仍是 NodePort。
// 只读记录永远查不出 ⇒ 必须从集群读实际 `spec.type` 并报**缺口** ✗（不能报"对账一致" ✗）。
func TestSlotReadinessFlagsExposureDrift(t *testing.T) {
	findings, _ := EvaluateSlotReadiness(driftInput("NodePort", true, false))
	if !hasCheck(findings, CHECK_EXPOSURE_DRIFT) {
		t.Fatalf("记录 ClusterIP / 集群 NodePort 必须报 %s，got %+v", CHECK_EXPOSURE_DRIFT, findings)
	}
}

// 记录与集群一致 ⇒ **不报**漂移 ✗（判据不能误杀，否则对账失去信任 ✗）。
func TestSlotReadinessAcceptsMatchingClusterIP(t *testing.T) {
	findings, _ := EvaluateSlotReadiness(driftInput("ClusterIP", true, false))
	if hasCheck(findings, CHECK_EXPOSURE_DRIFT) || hasCheck(findings, CHECK_EXPOSURE_ABSENT) {
		t.Fatalf("记录与集群一致时不应报漂移，got %+v", findings)
	}
}

// 读到了形态但集群里**没有**这个 Service ⇒ 该槽从未真正部署 ✗（与"存在但类型不对"分开 ✓）。
func TestSlotReadinessFlagsAbsentService(t *testing.T) {
	findings, _ := EvaluateSlotReadiness(driftInput("", true, true))
	if !hasCheck(findings, CHECK_EXPOSURE_ABSENT) {
		t.Fatalf("集群缺 Service 必须报 %s，got %+v", CHECK_EXPOSURE_ABSENT, findings)
	}
}

// 读不到集群形态（无凭据/通道不可用 ✗）⇒ **不判真假** ✗（与 ReachVerified 同一纪律 ✓）。
func TestSlotReadinessSkipsDriftWhenUnobserved(t *testing.T) {
	findings, _ := EvaluateSlotReadiness(driftInput("NodePort", false, false))
	if hasCheck(findings, CHECK_EXPOSURE_DRIFT) || hasCheck(findings, CHECK_EXPOSURE_ABSENT) {
		t.Fatalf("未观测到集群形态时不得下结论，got %+v", findings)
	}
}

// 暴露关闭 ⇒ 本来就没有 Service ⇒ 不得据此报"缺失" ✗。
func TestSlotReadinessSkipsDriftWhenExposureDisabled(t *testing.T) {
	in := driftInput("", true, true)
	in.ExposureEnabled = false
	findings, _ := EvaluateSlotReadiness(in)
	if hasCheck(findings, CHECK_EXPOSURE_DRIFT) || hasCheck(findings, CHECK_EXPOSURE_ABSENT) {
		t.Fatalf("暴露关闭时不得报 Service 缺口，got %+v", findings)
	}
}

// `phase=stopped` / `desired_replicas=0` 的槽**按设计就没有** Service ✗ ⇒ 不得报缺口 ✗
// （2026-10-08 全量普查实测 6 个：`demo-worker-prod` / `slot-b` ×4 / `order-prod-green` ✓
// —— 若报成缺口就是**假阳性** ✗，对账一旦误报比不报更糟 ✗）。
func TestSlotReadinessSkipsDriftWhenNotSupposedPresent(t *testing.T) {
	in := driftInput("", true, true)
	in.SupposedPresent = false
	findings, _ := EvaluateSlotReadiness(in)
	if hasCheck(findings, CHECK_EXPOSURE_DRIFT) || hasCheck(findings, CHECK_EXPOSURE_ABSENT) {
		t.Fatalf("本不应存在工作负载的槽不得报 Service 缺口，got %+v", findings)
	}
}

// "本应存在"必须复用既有健康判定 ✓（`ListHealthFromStored` ✓），**不另写 phase 列表** ✗。
func TestSlotReadinessFromUnitSupposedPresentFollowsStoredHealth(t *testing.T) {
	cases := []struct {
		phase  deployunit.UNIT_PHASE
		ready  int
		expect bool
	}{
		{deployunit.PHASE_RUNNING, 1, true},
		{deployunit.PHASE_DEPLOYING, 0, true},
		{deployunit.PHASE_FAILED, 0, true},
		{deployunit.PHASE_STOPPED, 0, false},
		{deployunit.PHASE_PENDING, 0, false},
		{deployunit.PHASE_SUSPENDED, 0, false},
	}
	for _, c := range cases {
		u := &deployunit.DeployUnit{Phase: c.phase, ReadyReplicas: c.ready}
		if got := SlotReadinessFromUnit(u).SupposedPresent; got != c.expect {
			t.Fatalf("phase=%s SupposedPresent=%v，期望 %v", c.phase, got, c.expect)
		}
	}
}

// 预发槽**按设计就没有** `gateway_ref` ✓ ⇒ 不得报 `missing_gateway_ref` ✗
// （扩范围时实测的**假阳性** ✗：6 个预发槽被误报致命缺口 —— `BuildPreReleaseSpec` 会显式清空它 ✓）。
func TestSlotReadinessSkipsGatewayRefForPreRelease(t *testing.T) {
	in := driftInput("ClusterIP", true, false)
	in.PreRelease = true
	in.GatewayRef = ""
	findings, _ := EvaluateSlotReadiness(in)
	if hasCheck(findings, CHECK_MISSING_GATEWAY_REF) {
		t.Fatalf("预发槽缺 gateway_ref 是按设计，不得报缺口，got %+v", findings)
	}
	// 对照组：同样缺 gateway_ref 的**灰度**槽必须报 ✓（否则就是把判据一起改没了 ✗）。
	gray := driftInput("ClusterIP", true, false)
	gray.GatewayRef = ""
	if findings, _ := EvaluateSlotReadiness(gray); !hasCheck(findings, CHECK_MISSING_GATEWAY_REF) {
		t.Fatalf("灰度槽缺 gateway_ref 必须报缺口，got %+v", findings)
	}
}

// `PreRelease` 必须复用 `deployunit.IsPreReleaseUnit` ✓，**不另写一份 shape 判据** ✗。
func TestSlotReadinessPreReleaseFollowsUnitPredicate(t *testing.T) {
	pre := &deployunit.DeployUnit{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
		ReleaseShape: deployunit.SHAPE_PRE_RELEASE,
	}}
	if !SlotReadinessFromUnit(pre).PreRelease {
		t.Fatal("预发单元应被标记 PreRelease")
	}
	// SlotRole 单独命中也要认（`IsPreReleaseUnit` 是两者取或 ✓）。
	byRole := &deployunit.DeployUnit{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
		SlotRole: deployunit.SLOT_PRE_RELEASE,
	}}
	if !SlotReadinessFromUnit(byRole).PreRelease {
		t.Fatal("slot_role=pre_release 也应被标记 PreRelease")
	}
	gray := &deployunit.DeployUnit{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
		ReleaseShape: deployunit.SHAPE_GRAY, SlotRole: deployunit.SLOT_GRAY,
	}}
	if SlotReadinessFromUnit(gray).PreRelease {
		t.Fatal("灰度槽不得被标记 PreRelease")
	}
}

// 对账范围是**守门判据** ✓：扩到"判据还没拍板"的形态只会造出"红且无解" ✗（纪律：
// 对账一旦误报就失去信任，比不报更糟 ✗）。本用例把范围**钉死** ⇒ 改范围必须是一次
// 带用例的**显式动作** ✓，不会顺手被 `Where` 里加半句就漂掉 ✗。
func TestReconciledShapesAreSessionManagedTemporarySlots(t *testing.T) {
	want := []string{string(deployunit.SHAPE_GRAY), string(deployunit.SHAPE_PRE_RELEASE)}
	got := ReconciledShapes()
	if len(got) != len(want) {
		t.Fatalf("对账范围变了：got %v，期望 %v（改范围请同步 OPEN_ITEMS A8/A56 与用例）", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("对账范围变了：got %v，期望 %v", got, want)
		}
	}
	// 判据未定者**不得**进范围 ✗（A8：标准槽 / blue-green 的暴露是否必须 node_port 还没拍板 ✓）。
	for _, sh := range got {
		if sh == string(deployunit.SHAPE_MULTI_SLOT) || sh == string(deployunit.SHAPE_BLUE_GREEN) {
			t.Fatalf("形态 %s 的判据未定（A8），不得纳入对账", sh)
		}
	}
}

// 下钻提示必须指向**同形态**的会话 ✓ —— 拿灰度会话去顶预发槽是误导 ✗。
func TestSessionPhaseHintFollowsShape(t *testing.T) {
	pre := &deployunit.DeployUnit{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
		ReleaseShape: deployunit.SHAPE_PRE_RELEASE, SlotRole: deployunit.SLOT_PRE_RELEASE,
	}}
	if got := SessionPhaseHintForUnit(pre); got != "pre" {
		t.Fatalf("预发槽的会话阶段应为 pre，got %q", got)
	}
	gray := &deployunit.DeployUnit{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
		ReleaseShape: deployunit.SHAPE_GRAY, SlotRole: deployunit.SLOT_GRAY,
	}}
	if got := SessionPhaseHintForUnit(gray); got != "gray" {
		t.Fatalf("灰度槽的会话阶段应为 gray，got %q", got)
	}
}
