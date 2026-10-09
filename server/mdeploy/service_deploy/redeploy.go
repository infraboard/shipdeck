package servicedeploy

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"

	"github.com/infraboard/shipdeck/server/mdeploy/deploy_control"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

// ---- 职责边界（**一职责一入口** ✓，改前必读）----
//
// 本文件只加**一个**能力：把某个**部署单元的当前期望态**重新下发一遍（重建工作负载 + Service ✓）。
//
// | 职责 | 唯一入口 |
// |---|---|
// | **版本推进**（换制品 / 换版本 / 分批放量） | 发布会话 `POST /release_session/{id}/action` 的 `deploy.roll` ✓ |
// | **期望态重下发**（**不换制品** ⇒ 只重建工作负载 + Service） | `POST /deploy_unit/{id}/redeploy`（本入口 ✓） |
//
// 两者**共用同一个实现** `ServiceDeployServiceImpl.CreateServiceDeploy` ✓ ——
// 本入口只做"取单元当前期望态 → 组装部署规格 ✓"，**不写第二份部署逻辑** ✗。
//
// # 为什么必须有它（2026-10-08 实测 ✓，OPEN_ITEMS A56）
//
// `deploy.roll` 是**会话作用域**的 ✓：`assertUnitInSession` 要求单元落在会话泳道内 ✓。
// 会话一旦走过 `gray` / `pre` 阶段 ✓，该槽就被挡在外面 ✗：
//
//	POST /release_session/875bcd56…/action {action:deploy.roll, deploy_unit_id:7b5f82d0…(demo-inventory-prod-pre)}
//	⇒ 400 deploy unit 7b5f82d0… is not in session lane scope
//
// ⇒ 槽的 Service 形态漂移（记录 `cluster_ip` / 集群 `NodePort` ✗）**长期无人可修** ✗
// （这正是 A50 → A55 → A56 反复出现的同一个死结 ✓）。
//
// 本入口与**会话阶段解耦** ✓，是那条死路的出口 ✓；也正因为解耦 ✓，它**不需要**
// "每加一种槽位形态就特批一个泳道前缀" ✗（`-gray-` / `-pre` / `-slot-` … 那种写法是补丁 ✗）。

// RedeployDeployUnitRequest 重新下发某部署单元的**当前期望态**。
type RedeployDeployUnitRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Reason       string `json:"reason" description:"原因（写入部署记录备注）"`
	Namespace    string `json:"namespace" description:"所属空间 code"`
	CreateBy     string `json:"create_by" description:"创建人"`
}

func (r *RedeployDeployUnitRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	return nil
}

func (r *RedeployDeployUnitRequest) Normalize() {
	if r == nil {
		return
	}
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.Reason = strings.TrimSpace(r.Reason)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
}

// DefaultRedeployReason 备注缺省值：部署记录里必须能看懂"为什么发这一次" ✓。
const DefaultRedeployReason = "重新下发期望态"

// RefuseRedeploy 该单元**现在能不能**重新下发期望态（返回 nil 表示可以）。
//
// 这是**纯判据** ✓（无 IO ✓），两条不变量各挡一类误用：
//
//  1. **必须有可重下发的期望态** ✓：单元的 `WorkloadSpec` 里有制品 ✓。
//     没有 ⇒ 该单元**从未部署过** ✓（实测：`demo-worker-prod` / `demo-shop-web-prod`
//     的 `workload_spec` 全空 ✓）⇒ 重下发**推不出要发什么** ✗ ⇒ 必须走**首次部署**（会话 ✓）、
//     不能靠本入口"凭空造一个部署" ✗。
//
//  2. **不许把"按设计不存在"的单元拉起来** ✓：复用**既有唯一判据**
//     `deployunit.ListHealthFromStored(u) == WORKLOAD_HEALTH_ABSENT` ✓
//     （`list_health.go` ✓ 已把 `pending / released / stopped / suspended` 归为"按设计不存在" ✓）。
//     **不另写一份 phase 列表** ✗ —— 两份判据必然漂移 ✗，且对账侧
//     （`reconcile.SlotReadinessInput.SupposedPresent` ✓）用的是**同一句** ✓，两边必然一致 ✓。
//
//     为什么这条重要 ✗：`stopped`（`desired_replicas=0`）的槽若被"重下发"拉起 ✗，
//     等于绕过容量轴（容量轴只归发布会话 `deploy.scale` ✓）⇒ 平台会**凭空多出实例** ✗。
func RefuseRedeploy(u *deployunit.DeployUnit) error {
	if u == nil {
		return exception.NewNotFound("deploy unit not found")
	}
	if strings.TrimSpace(u.Id) == "" {
		return exception.NewBadRequest("deploy unit id is required")
	}
	if deployunit.ListHealthFromStored(u) == deployunit.WORKLOAD_HEALTH_ABSENT {
		return exception.NewBadRequest(
			"部署单元 %s 当前按设计不存在（phase=%s，desired_replicas=%d）：没有可重下发的运行态；"+
				"如需拉起或变更容量，请走发布会话的部署动作（deploy.roll / deploy.scale）",
			u.Name, u.Phase, u.DesiredReplicas)
	}
	if !HasRedeployableWorkload(u) {
		return exception.NewBadRequest(
			"部署单元 %s 没有可重下发的制品声明（需要 artifact_id 或 artifact_tag）："+
				"该单元尚未部署过、或记录太薄推不出发什么，请先走首次部署/补全单元制品声明",
			u.Name)
	}
	return nil
}

// HasRedeployableWorkload 单元是否留有"可原样再发一遍"的制品声明 ✓。
//
// 判据**必须**与 `CreateServiceDeploySpec.Validate` 完全同句 ✓（`artifact_id` **或**
// `artifact_tag` 至少有一个 ✓）—— 否则会造出"过了本闸、却被 Validate 以
// `artifact_tag or artifact_id is required` 拒"的矛盾 ✗（`CreateServiceDeploy` 里
// Validate 跑在"回落 `WorkloadSpec.ArtifactRef`"**之前** ✓，所以只有 `ArtifactRef`
// 的"薄记录"**推不动**一次部署 ✗ —— 实测 `demo-worker-prod` / `demo-shop-web-prod`
// 就是这种空记录 ✓）。
func HasRedeployableWorkload(u *deployunit.DeployUnit) bool {
	if u == nil {
		return false
	}
	ws := u.WorkloadSpec
	return strings.TrimSpace(ws.ArtifactId) != "" || strings.TrimSpace(ws.ArtifactTag) != ""
}

// BuildRedeploySpec 由**单元当前期望态**组装"重下发"部署规格（**纯函数** ✓，可单测 ✓）。
//
// 三条不变量 ✓（每条都在用例里钉住 ✓）：
//
//  1. **不换制品** ✓：制品三个字段**原样抄自单元** ✓（不新解析、不接受入参覆盖 ✗）
//     ⇒ 语义是"重下发" ✓ 而非"发布新版" ✗（要换版本请走发布会话 ✓）。
//  2. **来源 = `operate`** ✓：与既有"维护动作（扩缩 / **重启** / 停止 ✓）"同一归属 ✓
//     （`deploy_control.DEPLOY_SOURCE_OPERATE` ✓ ⇒ `SkipDeployPolicyGates()` ✓：
//     只过窗口 ✓、不受"该环境禁止应用直发"的策略约束 ✗）。
//     **不新造来源** ✗ —— 新来源要在策略层（`deploy_control` ✓）再放行一处 ⇒ 两份判据 ✗。
//     真实教训（A48 ✓）：平台自身的修复动作曾被 `DIRECT_DEPLOY_DENIED` 挡住 ✗。
//  3. **策略回落 `rolling`** ✓：重下发是"把当前期望态落下去" ✓ ⇒ 不复用单元上的
//     blue_green / canary ✓（那会带上切流语义 ✗）。与 `RollbackDeployUnit` 的既有做法一致 ✓
//     （`rollback.go` ✓）；且 `CreateServiceDeploySpec.Validate` 本就**拒绝**这两个策略 ✓。
//
// 不设置 `ScaleOnly` ✓：容量轴不归本入口 ✓（见 `RefuseRedeploy` 第 2 条 ✓）。
func BuildRedeploySpec(u *deployunit.DeployUnit, reason, operator string) (CreateServiceDeploySpec, error) {
	spec := CreateServiceDeploySpec{}
	if err := RefuseRedeploy(u); err != nil {
		return spec, err
	}
	spec.Namespace = strings.TrimSpace(u.Namespace)
	spec.DeployUnitId = strings.TrimSpace(u.Id)
	spec.CreateBy = strings.TrimSpace(operator)
	spec.ArtifactId = strings.TrimSpace(u.WorkloadSpec.ArtifactId)
	spec.ArtifactRef = strings.TrimSpace(u.WorkloadSpec.ArtifactRef)
	spec.ArtifactTag = strings.TrimSpace(u.WorkloadSpec.ArtifactTag)
	spec.Strategy = STRATEGY_ROLLING
	spec.Remark = strings.TrimSpace(reason)
	if spec.Remark == "" {
		spec.Remark = DefaultRedeployReason
	}
	spec.DeployIntent = DEPLOY_INTENT_FORWARD
	spec.DeploySource = string(deploycontrol.DEPLOY_SOURCE_OPERATE)
	spec.Normalize()
	return spec, nil
}
