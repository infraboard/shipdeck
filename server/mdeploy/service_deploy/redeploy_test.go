package servicedeploy

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/deploy_control"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

// liveUnit 一个"正在跑、有完整制品声明"的单元：重下发的**正例** ✓。
func liveUnit() *deployunit.DeployUnit {
	return &deployunit.DeployUnit{
		Id: "u-1",
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			Name:      "demo-inventory-prod-pre",
			Namespace: "default",
			WorkloadSpec: deployunit.WorkloadSpec{
				ArtifactId:  "art-1",
				ArtifactRef: "127.0.0.1:5001/demo-inventory",
				ArtifactTag: "v1.1.0",
			},
		},
		Phase:           deployunit.PHASE_RUNNING,
		DesiredReplicas: 1,
		ReadyReplicas:   1,
	}
}

// "按设计不存在"的槽**不许**被重下发拉起 ✓ —— 复用既有 `ListHealthFromStored` 判据 ✓
// （实测 6 个：`demo-worker-prod` / `*-slot-b` ×4 / `order-prod-green ✓`；
// 拉起它们等于绕过容量轴 ✗，容量轴只归会话 `deploy.scale` ✓）。
func TestRefuseRedeployRejectsIntentionallyAbsentPhases(t *testing.T) {
	for _, phase := range []deployunit.UNIT_PHASE{
		deployunit.PHASE_STOPPED,
		deployunit.PHASE_PENDING,
		deployunit.PHASE_SUSPENDED,
		deployunit.PHASE_RELEASED,
	} {
		u := liveUnit()
		u.Phase = phase
		u.DesiredReplicas = 0
		if err := RefuseRedeploy(u); err == nil {
			t.Fatalf("phase=%s 的单元必须拒绝重下发（否则会凭空拉起）", phase)
		}
	}
}

// `failed` / `deploying` 不是"按设计不存在" ✓ ⇒ 允许重下发 ✓（这正是修复场景 ✓）。
func TestRefuseRedeployAllowsBrokenOrInProgressPhases(t *testing.T) {
	for _, phase := range []deployunit.UNIT_PHASE{
		deployunit.PHASE_FAILED,
		deployunit.PHASE_DEGRADED,
		deployunit.PHASE_DEPLOYING,
		deployunit.PHASE_RUNNING,
	} {
		u := liveUnit()
		u.Phase = phase
		if err := RefuseRedeploy(u); err != nil {
			t.Fatalf("phase=%s 应允许重下发，got %v", phase, err)
		}
	}
}

// 没有制品声明 ⇒ 推不出发什么 ⇒ 必须拒绝 ✓（实测 `demo-worker-prod` / `demo-shop-web-prod`
// 的 `workload_spec` 全空 ✓，且 `phase=stopped` ✓ ⇒ 两道闸都会拦 ✓）。
func TestRefuseRedeployRejectsUnitWithoutArtifact(t *testing.T) {
	u := liveUnit()
	u.WorkloadSpec = deployunit.WorkloadSpec{}
	if err := RefuseRedeploy(u); err == nil {
		t.Fatal("没有制品声明的单元必须拒绝重下发")
	}
	// 只有 Ref、"薄记录"：`CreateServiceDeploy` 的 Validate 跑在回落 Ref **之前** ✓
	// ⇒ 这种单元推不动一次部署 ✗ ⇒ 本闸必须与 Validate 同句、提前拦下 ✓（否则报错难懂 ✗）。
	u.WorkloadSpec = deployunit.WorkloadSpec{ArtifactRef: "127.0.0.1:5001/x"}
	if err := RefuseRedeploy(u); err == nil {
		t.Fatal("只有 artifact_ref 的薄记录单元必须拒绝重下发（否则会撞 Validate）")
	}
}

func TestBuildRedeploySpecKeepsArtifactVerbatim(t *testing.T) {
	u := liveUnit()
	spec, err := BuildRedeploySpec(u, "修 Service 形态漂移", "alice")
	if err != nil {
		t.Fatalf("正例不该报错：%v", err)
	}
	// 不变量 ①：不换制品 ✓（重下发 ≠ 发布新版 ✓）。
	if spec.ArtifactId != "art-1" || spec.ArtifactRef != "127.0.0.1:5001/demo-inventory" || spec.ArtifactTag != "v1.1.0" {
		t.Fatalf("制品三字段必须原样抄自单元，got id=%q ref=%q tag=%q", spec.ArtifactId, spec.ArtifactRef, spec.ArtifactTag)
	}
	// 不变量 ②：来源 = operate ✓（与"维护动作（扩缩/重启/停止）"同归属 ✓），
	// 且它**必须**跳过"禁止应用直发"的策略门 ✓ —— 否则平台自身的修复动作会被挡 ✗（A48 的真实教训）。
	if spec.DeploySource != string(deploycontrol.DEPLOY_SOURCE_OPERATE) {
		t.Fatalf("来源必须是 %s，got %q", deploycontrol.DEPLOY_SOURCE_OPERATE, spec.DeploySource)
	}
	if !deploycontrol.DEPLOY_SOURCE(spec.DeploySource).SkipDeployPolicyGates() {
		t.Fatal("重下发必须过 SkipDeployPolicyGates（它是维护动作，不是应用直发）")
	}
	// 不变量 ③：策略回落 rolling ✓（`Validate` 本就拒绝 blue_green / canary ✓）。
	if spec.Strategy != STRATEGY_ROLLING {
		t.Fatalf("策略必须是 rolling，got %q", spec.Strategy)
	}
	if spec.DeployIntent != DEPLOY_INTENT_FORWARD {
		t.Fatalf("意图必须是 forward（重下发不是回滚），got %q", spec.DeployIntent)
	}
	// 容量轴不归本入口 ✓。
	if spec.ScaleOnly {
		t.Fatal("重下发不得设置 ScaleOnly（容量轴只归会话 deploy.scale）")
	}
	if spec.DeployUnitId != "u-1" || spec.Namespace != "default" || spec.CreateBy != "alice" {
		t.Fatalf("基本字段应从单元/操作人抄全，got %+v", spec)
	}
	if spec.Remark != "修 Service 形态漂移" {
		t.Fatalf("原因应写入备注，got %q", spec.Remark)
	}
	// **关键**：组装出的规格必须能过 `CreateServiceDeploy` 的第一道闸 ✓ ——
	// 否则就是"过了本闸、死在 Validate"的矛盾 ✗（这正是 Ref 薄记录必须提前拒的原因 ✓）。
	if err := spec.Validate(); err != nil {
		t.Fatalf("组装出的规格必须通过 CreateServiceDeploySpec.Validate，got %v", err)
	}
}

// 备注缺省时给一句可读的默认原因 ✓（避免部署记录里出现空备注 ✗）。
func TestBuildRedeploySpecDefaultsReason(t *testing.T) {
	u := liveUnit()
	spec, err := BuildRedeploySpec(u, "", "alice")
	if err != nil {
		t.Fatalf("不该报错：%v", err)
	}
	if spec.Remark == "" {
		t.Fatal("备注不该为空")
	}
	if spec.Remark != DefaultRedeployReason {
		t.Fatalf("缺省备注应为 %q，got %q", DefaultRedeployReason, spec.Remark)
	}
}

func TestBuildRedeploySpecPropagatesRefusal(t *testing.T) {
	if _, err := BuildRedeploySpec(nil, "x", "alice"); err == nil {
		t.Fatal("nil 单元必须报错")
	}
	u := liveUnit()
	u.Phase = deployunit.PHASE_STOPPED
	u.DesiredReplicas = 0
	if _, err := BuildRedeploySpec(u, "x", "alice"); err == nil {
		t.Fatal("按设计不存在的单元必须报错")
	}
}
