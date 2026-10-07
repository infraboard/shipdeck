package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/flow/event"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	"github.com/infraboard/shipdeck/server/mdeploy/deploy_control"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/instance_ops/k8sops"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// InstallOptions 安装编排参数。
type InstallOptions struct {
	// Strategy 部署策略；系统组件默认滚动。
	Strategy servicedeploy.DEPLOY_STRATEGY
	// Timeout 单步健康门禁超时。
	Timeout time.Duration
	// PollInterval 健康门禁轮询间隔。
	PollInterval time.Duration
	// TotalTimeout 单次安装的总时限。
	//
	// 为什么必须有：集群调用没有超时时，一次卡顿就能让安装**无限期挂着** ——
	// 界面转圈、调用方超时、日志里什么也没有（真实踩到：一次安装 9 分钟无任何进展信息）。
	// 有总时限后，卡住会以明确的错误结束，并留下各阶段耗时。
	TotalTimeout time.Duration
	// DisableRegisterFacility 关闭「装完自动登记设施」。
	// 默认开启：产出设施的组件装完不登记，网关页里就看不到它，"一键安装"不闭环。
	DisableRegisterFacility bool
	// DisableInitSteps 跳过「部署后初始化」（仅测试/特殊场景）。
	DisableInitSteps bool
	// DisablePortForward 关闭「受管端口转发」。
	// 默认开启：port_forward 模式的设施地址是本机端口，没有隧道就永远连不通。
	DisablePortForward bool
}

func (o InstallOptions) withDefaults() InstallOptions {
	if o.Strategy == "" {
		o.Strategy = servicedeploy.STRATEGY_ROLLING
	}
	if o.Timeout <= 0 {
		o.Timeout = 5 * time.Minute
	}
	if o.PollInterval <= 0 {
		o.PollInterval = 3 * time.Second
	}
	if o.TotalTimeout <= 0 {
		o.TotalTimeout = 15 * time.Minute
	}
	return o
}

// InstallStep 单个步骤（一个部署单元）的安装结果。
type InstallStep struct {
	UnitName string `json:"unit_name"`
	UnitId   string `json:"unit_id"`
	DeployId string `json:"deploy_id,omitempty"`
	// DeployStatus 部署记录的状态（只代表「清单已下发」）。
	DeployStatus string `json:"deploy_status,omitempty"`
	// Ready 集群里工作负载是否真的就绪（这才是健康门禁的结论）。
	Ready   bool   `json:"ready"`
	Message string `json:"message,omitempty"`
	// DeployMs 下发耗时（清单校验 + dry-run + apply）。
	DeployMs int64 `json:"deploy_ms,omitempty"`
	// ReadyMs 健康门禁耗时（等待集群真正就绪）。
	ReadyMs int64 `json:"ready_ms,omitempty"`
}

// InstallResult 组件安装结果。
type InstallResult struct {
	// InstallId 本次安装记录 Id（落库锚点：设施登记、审计、"已安装组件"列表都看它）
	InstallId   string        `json:"install_id,omitempty"`
	ComponentId string        `json:"component_id"`
	AppId       string        `json:"app_id"`
	Steps       []InstallStep `json:"steps"`
	// 设施登记结果。登记失败**不影响安装结论**（组件确实装好了），
	// 但必须把原因如实带回 —— 否则"装好了却用不了"会很难查。
	FacilityId      string `json:"facility_id,omitempty"`
	Registered      bool   `json:"registered"`
	RegisterMessage string `json:"register_message,omitempty"`
	// InitSteps 部署后初始化的结果（Vault 的 init/unseal 这类）。
	InitSteps []InitOutcome `json:"init_steps,omitempty"`
	// PhaseMs 各阶段耗时（毫秒）。安装慢的时候，第一件事是能看出慢在哪 ——
	// 没有这个，只能靠猜（真实踩到：一次安装 9 分钟，无法判断是校验、下发还是门禁）。
	PhaseMs map[string]int64 `json:"phase_ms,omitempty"`
	// TotalMs 总耗时。
	TotalMs int64 `json:"total_ms,omitempty"`
}

// InstallComponent 安装系统组件：物化单元 → 落安装记录 → 按序触发部署 → 逐步骤健康门禁。
//
// 失败即停：后面的步骤不再执行，已完成的步骤保持原样。这里**刻意不做自动回滚** ——
// 对 etcd 这种有状态的组件，「删掉重来」通常比「停在中途」更糟；
// 修好原因后重跑本函数即可从断点继续（物化与部署都是幂等的）。
func InstallComponent(ctx context.Context, in InstallTarget, opts InstallOptions) (*InstallResult, error) {
	startedAt := time.Now()
	o := opts.withDefaults()
	ctx, cancel := context.WithTimeout(ctx, o.TotalTimeout)
	defer cancel()

	// 先校验入参、再物化、最后才落记录：参数不对不该留下安装历史
	comp, err := systemcomponent.Describe(in.ComponentId)
	if err != nil {
		return nil, err
	}
	params, err := comp.ResolveParams(in.Params)
	if err != nil {
		return nil, err
	}
	// **落点必须先判定**：否则 placement_kind=host 这类参数会被静默忽略，
	// 组件"照旧装进 k8s"，而调用方以为自己装到了集群外 ——
	// 这正是落点模型要防的"装错地方还不自知"。
	placement, perr := systemcomponent.PlacementFromParams(params)
	if perr != nil {
		return nil, exception.NewBadRequest("落点参数不合法: %s", perr)
	}
	if placement.Kind == systemcomponent.PLACEMENT_HOST {
		// 主机落点（集群外）：走独立编排 —— k8s 路径只多这一个分支，互不影响
		return executeHostInstall(ctx, in, comp, params, placement, o, startedAt)
	}
	if placement.Kind != systemcomponent.PLACEMENT_K8S {
		return nil, exception.NewBadRequest("未知落点类型 %s（可选 k8s / host）", placement.Kind)
	}
	units, err := EnsureComponentUnits(ctx, in)
	if err != nil {
		return nil, err
	}
	// 复用物化阶段算好的内容摘要（与写进单元的是同一个，避免两处各算一遍），
	// 并把**渲染结果**存成快照 —— 回滚靠它，光有摘要不可逆。
	rec, err := StartInstall(ctx, in, comp, params, units.ContentDigest, units.Specs)
	if err != nil {
		return nil, err
	}
	res, err := executeInstall(ctx, in, units, rec, params, o, startedAt)
	if err == nil {
		recordComponentEvent(ctx, rec, event.TypeSystemComponentInstalled,
			fmt.Sprintf("安装/升级系统组件 %s（内容摘要 %s）", comp.Id, shortDigest(units.ContentDigest)))
	}
	return res, err
}

// executeInstall 执行段：确保落点 → 按序部署 → 健康门禁 → 登记设施。
// 安装与回滚共用，保证两条路径行为一致（否则"回滚能装但登记不了"这类问题会长期潜伏）。
func executeInstall(
	ctx context.Context,
	in InstallTarget,
	units *ComponentUnits,
	rec *systemcomponent.InstallRecord,
	params systemcomponent.Params,
	o InstallOptions,
	startedAt time.Time,
) (*InstallResult, error) {
	// 落点可能是全新命名空间：一键安装不该要求运维先手工 kubectl create ns，
	// 否则失败信息只是一句不易关联的 namespaces "xxx" not found。
	nsStart := time.Now()
	if err := ensureTargetNamespace(ctx, units.Units, params["namespace"]); err != nil {
		_ = FinishInstall(ctx, rec.Id, systemcomponent.INSTALL_STATUS_FAILED, err.Error(), nil, snapshotTimings(nil, startedAt))
		return nil, err
	}

	res := &InstallResult{
		InstallId:   rec.Id,
		ComponentId: in.ComponentId,
		AppId:       units.AppId,
		Steps:       make([]InstallStep, 0, len(units.Units)),
		PhaseMs:     map[string]int64{},
	}
	// 到这里为止的成本 = 物化 + 落安装记录 + 确保命名空间
	res.PhaseMs["prepare"] = time.Since(startedAt).Milliseconds()
	res.PhaseMs["ensure_namespace"] = time.Since(nsStart).Milliseconds()
	unitIds := make([]string, 0, len(units.Units))
	for _, unit := range units.Units {
		step, serr := installUnit(ctx, in, unit, o)
		res.Steps = append(res.Steps, step)
		if serr != nil {
			// 失败时记录的是**已完成**的单元（不含失败这一步）：
			// 这样"停在了哪一步"可以直接从 unit_ids 读出来，不会数错。
			// 失败也要记录耗时：既能回答"等了多久"，也能看出卡在哪一步
			_ = FinishInstall(ctx, rec.Id, systemcomponent.INSTALL_STATUS_FAILED,
				fmt.Sprintf("步骤 %s 失败: %s", unit.Name, serr.Error()), unitIds, snapshotTimings(res, startedAt))
			notifyf(ctx, NotifyMessage{
				Level:       NotifyLevelCritical,
				ComponentId: in.ComponentId,
				Namespace:   rec.Namespace,
				EnvID:       rec.EnvironmentId,
				InstallId:   rec.Id,
				Title:       "系统组件安装失败",
				Message:     fmt.Sprintf("步骤 %s 失败: %s", unit.Name, shortMsg(serr.Error())),
				Action:      "查看安装记录与集群事件；修复后重新安装即可（幂等）",
				DedupeKey:   "install_failed|" + in.ComponentId + "|" + unit.Name,
			})
			return res, fmt.Errorf("步骤 %s 安装失败: %w", unit.Name, serr)
		}
		unitIds = append(unitIds, unit.Id)
		if step.DeployMs > 0 {
			res.PhaseMs["deploy:"+unit.Name] = step.DeployMs
		}
		if step.ReadyMs > 0 {
			res.PhaseMs["ready:"+unit.Name] = step.ReadyMs
		}
	}
	if err := FinishInstall(ctx, rec.Id, systemcomponent.INSTALL_STATUS_SUCCESS, "全部步骤已就绪", unitIds, snapshotTimings(res, startedAt)); err != nil {
		return res, err
	}

	// 部署后初始化（Vault init/unseal 这类）：
	// 位置刻意在**健康门禁之后、设施登记之前** —— 未初始化的组件不该被登记成可用设施。
	if !o.DisableInitSteps {
		initStart := time.Now()
		outcomes, ierr := RunInitSteps(ctx, rec, units.Units, params)
		res.PhaseMs["init_steps"] = time.Since(initStart).Milliseconds()
		res.InitSteps = outcomes
		if ierr != nil {
			_ = FinishInstall(ctx, rec.Id, systemcomponent.INSTALL_STATUS_FAILED,
				"初始化失败: "+ierr.Error(), unitIds, snapshotTimings(res, startedAt))
			notifyf(ctx, NotifyMessage{
				Level:       NotifyLevelCritical,
				ComponentId: in.ComponentId,
				Namespace:   rec.Namespace,
				EnvID:       rec.EnvironmentId,
				InstallId:   rec.Id,
				Title:       "系统组件初始化失败",
				Message:     shortMsg(ierr.Error()),
				Action:      "查看安装记录与原始输出；修正后重新安装（初始化步骤是幂等的）",
				DedupeKey:   "init_failed|" + in.ComponentId,
			})
			return res, fmt.Errorf("初始化失败: %w", ierr)
		}
	}

	// port_forward 模式：设施地址是 127.0.0.1:<本地端口>，
	// 必须**在登记之前**把受管隧道建起来，否则探活必然失败
	// （表现为"组件装好了、设施却登记不上"）。
	if !o.DisablePortForward {
		pfStart := time.Now()
		pfErr := ensurePortForwards(ctx, rec)
		// 显式记录而不是 defer：收尾的耗时刷新发生在本函数返回之前，
		// 用 defer 会让这两段耗时来不及进快照（真实踩到：记录里只有 4 段、响应里 6 段）。
		res.PhaseMs["port_forward"] = time.Since(pfStart).Milliseconds()
		if pfErr != nil {
			// 隧道没起来时**必须跳过登记**，原因有两层：
			//  1) 本地端口可能被**别的**服务占着（实测：默认 19180 正好是本地 APISIX 容器），
			//     继续探活会打到那个不相干的服务上，甚至"成功"并登记一个错误地址 ——
			//     静默错配比直接失败危险得多；
			//  2) 真因是隧道，探活失败只是症状，不能被症状覆盖。
			res.RegisterMessage = "端口转发未建立，已跳过设施登记：" + pfErr.Error()
			return res, nil
		}
	}

	if !o.DisableRegisterFacility {
		regStart := time.Now()
		// 按组件声明的 facility_kind 分派（gateway / object_storage / 无设施）
		reg, rerr := RegisterComponentFacility(ctx, rec.Id)
		res.PhaseMs["register"] = time.Since(regStart).Milliseconds()
		switch {
		case rerr != nil:
			// 组件已装好，只是设施没登记上：如实报告，不把安装判为失败
			res.RegisterMessage = rerr.Error()
		case reg != nil:
			res.FacilityId = reg.FacilityId
			res.Registered = reg.Managed && strings.TrimSpace(reg.FacilityId) != ""
			res.RegisterMessage = reg.Message
			if err := LinkInstallFacility(ctx, rec.Id, reg.FacilityId); err != nil {
				return res, err
			}
		}
		// 登记/隧道也是安装成本的一部分：这里再刷一次耗时，
		// 否则列表里的总耗时会小于响应里的总耗时（用户会以为是 bug）。
		_ = UpdateInstallTimings(ctx, rec.Id, snapshotTimings(res, startedAt))
	}
	if res.TotalMs == 0 {
		res.TotalMs = time.Since(startedAt).Milliseconds()
	}
	return res, nil
}

func installUnit(ctx context.Context, in InstallTarget, unit *deployunit.DeployUnit, o InstallOptions) (InstallStep, error) {
	step := InstallStep{UnitName: unit.Name, UnitId: unit.Id}

	req := servicedeploy.NewCreateServiceDeployRequest()
	req.Namespace = in.Namespace
	req.DeployUnitId = unit.Id
	req.CreateBy = operatorOr(in.Operator)
	req.Strategy = o.Strategy
	// **把该单元的组件配置发布并钉进本次部署** ✓✓
	//
	// 为什么必须（真实 bug ✓）：配置"上线"的唯一写入点是
	// `service_deploy.markConfigLiveOnSuccess` ✓，而它**只在部署带了 ConfigReleaseNo 时**才动作 ✗。
	// 组件安装原来不带 ⇒ 配置永远停在"已发布未上线"✗、单元停在"已改配置未部署"✗
	//（用户实测：/ops/deploy-units 的应用配置一直显示这两个状态 ✓）。
	// 组件的配置块本就声明"由系统组件安装流程自动维护" ✓ ⇒ 安装时自动发布 + 钉住版本 ✓：
	// 部署成功后平台自动把它标为**线上** ✓，用户也**不必再手动点"去发版"** ✓。
	if releaseNo, err := publishComponentConfig(ctx, in, unit); err != nil {
		return step, err
	} else if releaseNo > 0 {
		// **钉住发布号** ✓：部署服务在成功时会据此把配置标记为「线上」✓（唯一收口 ✓）
		req.ConfigReleaseNo = &releaseNo
	}
	// **声明来源** ✓：系统组件安装是平台级操作 ✓，不受"禁止应用直发"策略约束 ✓
	//（此前不设置 ⇒ 默认 direct ⇒ 在 deny 环境装不上组件 ✗，真实踩到 ✓）
	req.DeploySource = string(deploycontrol.DEPLOY_SOURCE_SYSTEM_COMPONENT)
	// 组件镜像来自单元的 ArtifactRef/ArtifactTag（组件没有制品记录，走不到质量门禁）
	req.ArtifactRef = unit.WorkloadSpec.ArtifactRef
	req.ArtifactTag = unit.WorkloadSpec.ArtifactTag

	deployStart := time.Now()
	dep, err := servicedeploy.GetService().CreateServiceDeploy(ctx, req)
	step.DeployMs = time.Since(deployStart).Milliseconds()
	if err != nil {
		return step, err
	}
	// 说明：配置「上线」的标记**不在安装路径里做** ✓ ——
	// 它统一由**部署服务**在部署成功时完成 ✓（`CreateServiceDeploy` → `markConfigLiveOnSuccess` ✓），
	// 避免同一条逻辑在两处维护 ✗（用户明确要求：部署接口只有一个，逻辑高度聚合 ✓）。
	if dep != nil {
		step.DeployId = dep.Id
		step.DeployStatus = string(dep.Status)
		step.Message = dep.Message
		// 原生执行器是内联执行的：已经终态失败就没必要再等 5 分钟超时，
		// 否则真正的失败原因（执行器报的错）会被一个「等待就绪超时」盖掉。
		switch servicedeploy.CanonicalStatus(dep.Status) {
		case servicedeploy.DEPLOY_STATUS_FAILED, servicedeploy.DEPLOY_STATUS_CANCELLED:
			return step, fmt.Errorf("部署未成功(status=%s): %s", dep.Status, shortMsg(dep.Message))
		}
	}

	readyStart := time.Now()
	if err := waitWorkloadReady(ctx, unit, o); err != nil {
		step.ReadyMs = time.Since(readyStart).Milliseconds()
		return step, err
	}
	step.ReadyMs = time.Since(readyStart).Milliseconds()
	step.Ready = true
	return step, nil
}

// waitWorkloadReady 健康门禁：直接看集群里的 Deployment 是否真的就绪。
//
// 为什么不只看部署记录状态：声明了清单的单元，执行器「应用完清单」就返回成功，
// 那一刻 Pod 可能还在拉镜像/起容器。把「记录成功」当成「装好了」会得到一个
// 看起来很成功、实际访问不通的网关。
func waitWorkloadReady(ctx context.Context, unit *deployunit.DeployUnit, o InstallOptions) error {
	cli, err := k8sops.ResolveClient(ctx, unit)
	if err != nil {
		return fmt.Errorf("解析集群凭证失败: %w", err)
	}
	defer cli.Close()

	ns := k8sops.K8sNamespace(unit)
	name := k8sops.DeploymentName(unit)
	start := time.Now()

	for {
		var st *kube.DeploymentRolloutStatus
		blocked := ""
		if got, err := cli.GetDeploymentRolloutStatus(ctx, ns, name); err != nil {
			// 探测失败本身不致命（对象可能刚创建）；错误会体现在超时信息里
		} else {
			st = got
			// 卡死原因：crashloop / 镜像拉取失败等，出现即提前判失败（不必等满超时）
			if reason, berr := cli.DeploymentBlockedReason(ctx, ns, name); berr == nil {
				blocked = reason
			}
		}
		verdict, verr := EvaluateWorkloadState(WorkloadState{
			Rollout:       st,
			BlockedReason: blocked,
			Elapsed:       time.Since(start),
			Timeout:       o.Timeout,
		})
		if verr != nil {
			return fmt.Errorf("Deployment %s/%s: %w", ns, name, verr)
		}
		if verdict == ReadinessReady {
			// 就绪结论必须**回写单元记录**：平台的就绪列/健康度看的是单元记录，
			// 不回写就会一直显示"降级 0/1"，而集群里明明 1/1（真实踩到）。
			syncUnitReplicas(ctx, unit, st)
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(o.PollInterval):
		}
	}
}

// shortMsg 截断过长的诊断信息，避免刷屏；按**字符**而不是字节截断，
// 否则会把中文/多字节字符切成半个，报错信息变成乱码。
func shortMsg(v string) string {
	s := strings.TrimSpace(v)
	if s == "" {
		return "无更多信息"
	}
	const max = 300
	rs := []rune(s)
	if len(rs) > max {
		return string(rs[:max]) + "…"
	}
	return s
}

// ensureTargetNamespace 幂等地确保组件的落地命名空间存在。
func ensureTargetNamespace(ctx context.Context, units []*deployunit.DeployUnit, namespace string) error {
	ns := strings.TrimSpace(namespace)
	if ns == "" || len(units) == 0 {
		return nil
	}
	cli, err := k8sops.ResolveClient(ctx, units[0])
	if err != nil {
		return fmt.Errorf("解析集群凭证: %w", err)
	}
	defer cli.Close()
	if err := cli.EnsureNamespace(ctx, ns); err != nil {
		return fmt.Errorf("确保命名空间 %s 存在: %w", ns, err)
	}
	return nil
}

// ReadinessVerdict 健康门禁判定结果。
type ReadinessVerdict string

const (
	ReadinessReady   ReadinessVerdict = "ready"
	ReadinessPending ReadinessVerdict = "pending"
)

// WorkloadState 一次健康门禁探测的全部输入。
type WorkloadState struct {
	// Rollout Deployment 滚动状态（探测失败时为 nil）
	Rollout *kube.DeploymentRolloutStatus
	// BlockedReason 负载卡在无法自愈状态的原因（如 CrashLoopBackOff / ImagePullBackOff）
	BlockedReason string
	Elapsed       time.Duration
	Timeout       time.Duration
}

// EvaluateWorkloadState 把一次探测判定为「就绪 / 继续等」或直接判失败（纯函数）。
//
// 抽成纯函数的原因：这里出过一个最危险的缺陷 —— **k8s 把 0/0 视为 Complete**，
// 于是"0 副本"被门禁判成"装好了"，报告成功而实际没有实例在跑。
// 这种"看起来成功、实际不可用"必须能被单测钉住，不能只靠真实环境才发现。
//
// 判定顺序也是刻意的：**卡死 > 明确失败 > 0 副本 > 就绪 > 超时**。
// 卡死放最前是为了"提前判失败"：crashloop 的负载既不 Complete 也不 Failed，
// 只看副本数会白等满超时，最后丢一句"等待就绪超时"，把真因藏起来。
func EvaluateWorkloadState(s WorkloadState) (ReadinessVerdict, error) {
	if r := strings.TrimSpace(s.BlockedReason); r != "" {
		return "", fmt.Errorf("负载卡在无法自愈的状态，提前判失败（不必等满 %s）: %s", s.Timeout, shortMsg(r))
	}
	if s.Rollout == nil {
		if s.Timeout > 0 && s.Elapsed >= s.Timeout {
			return "", fmt.Errorf("等待就绪超时(%s)", s.Timeout)
		}
		return ReadinessPending, nil
	}
	if s.Rollout.Failed {
		return "", fmt.Errorf("就绪失败: %s", shortMsg(s.Rollout.Message))
	}
	if s.Rollout.DesiredReplicas == 0 {
		return "", fmt.Errorf("期望副本数为 0，没有任何实例在跑")
	}
	// Complete 但镜像未同步 → 不算就绪。
	// 这是升级场景最容易误判的窗口：旧 Pod 还健康时 available/ready 都满足，
	// 而新版本可能连镜像都拉不下来（新 Pod ErrImagePull）。
	if s.Rollout.Complete && s.Rollout.ImageSynced {
		return ReadinessReady, nil
	}
	if s.Timeout > 0 && s.Elapsed >= s.Timeout {
		return "", fmt.Errorf("等待就绪超时(%s): %s", s.Timeout, shortMsg(s.Rollout.Message))
	}
	return ReadinessPending, nil
}

// RollbackComponent 把组件回滚到某次成功安装的内容。
//
// 回滚**用当时的快照重新物化**，而不是"照着摘要猜"：摘要是不可逆的，
// 只有快照才能把网关装回当时的样子（即使平台目录已经变了）。
//
// 回滚会产生一条**新的**安装记录（保留 回滚来源 + 当时的摘要），
// 因此历史是线性的：谁是当前版本、谁被谁取代，一眼可查。
func RollbackComponent(ctx context.Context, installId string, opts InstallOptions) (*InstallResult, error) {
	startedAt := time.Now()
	o := opts.withDefaults()
	ctx, cancel := context.WithTimeout(ctx, o.TotalTimeout)
	defer cancel()
	if strings.TrimSpace(installId) == "" {
		return nil, fmt.Errorf("install id is required")
	}
	target, err := DescribeInstall(ctx, installId)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, fmt.Errorf("安装记录 %s 不存在", installId)
	}
	if target.Status != systemcomponent.INSTALL_STATUS_SUCCESS {
		return nil, fmt.Errorf("只能回滚到成功的安装记录（%s 当前状态 %s）", installId, target.Status)
	}
	if target.Placement().Kind == systemcomponent.PLACEMENT_HOST {
		// 主机落点的回滚 = **拆除该项目**（容器 + 卷），幂等。
		//
		// 位置很关键：必须在"内容快照"检查**之前** ——
		// 主机落点本来就没有 k8s 单元快照，否则会报出"没有内容快照，无法回滚"
		// 这种把人引向错误方向的提示。
		project := systemcomponent.ComposeServiceName(target.ComponentId)
		runner := &LocalDockerHostRunner{BaseDir: hostBaseDir()}
		if err := runner.Remove(ctx, project); err != nil {
			return nil, fmt.Errorf("主机落点回滚（拆除 %s）失败: %w", project, err)
		}
		msg := fmt.Sprintf("已拆除主机落点 %s（容器与卷）", project)
		_ = FinishInstall(ctx, target.Id, systemcomponent.INSTALL_STATUS_FAILED, msg, nil,
			snapshotTimings(&InstallResult{PhaseMs: map[string]int64{"rollback": time.Since(startedAt).Milliseconds()}}, startedAt))
		notifyf(ctx, NotifyMessage{
			Level:       NotifyLevelWarning,
			ComponentId: target.ComponentId,
			Namespace:   target.Namespace,
			EnvID:       target.EnvironmentId,
			InstallId:   target.Id,
			Title:       "系统组件主机落点已拆除",
			Message:     msg,
			Action:      "如需恢复，重新安装即可（主机安装是幂等的）",
			DedupeKey:   "host_rollback|" + target.ComponentId,
		})
		return &InstallResult{
			InstallId:   target.Id,
			ComponentId: target.ComponentId,
			PhaseMs:     map[string]int64{"rollback": time.Since(startedAt).Milliseconds()},
			TotalMs:     time.Since(startedAt).Milliseconds(),
		}, nil
	}
	if len(target.Snapshot) == 0 {
		return nil, fmt.Errorf("安装记录 %s 没有内容快照（早期记录），无法回滚", installId)
	}
	comp, err := systemcomponent.Describe(target.ComponentId)
	if err != nil {
		return nil, err
	}
	params := systemcomponent.Params(target.Params)
	in := InstallTarget{
		ComponentId:   target.ComponentId,
		Namespace:     target.Namespace,
		EnvironmentId: target.EnvironmentId,
		Params:        params,
	}
	units, err := EnsureComponentUnitsFromSpecs(ctx, in, target.Snapshot, params)
	if err != nil {
		return nil, fmt.Errorf("按快照物化失败: %w", err)
	}
	rec, err := StartInstall(ctx, in, comp, params, units.ContentDigest, units.Specs)
	if err != nil {
		return nil, err
	}
	if err := markRollbackSource(ctx, rec.Id, target.Id); err != nil {
		return nil, err
	}
	res, err := executeInstall(ctx, in, units, rec, params, o, startedAt)
	if err == nil {
		recordComponentEvent(ctx, rec, event.TypeSystemComponentRollback,
			fmt.Sprintf("回滚系统组件 %s 到安装记录 %s（内容摘要 %s）",
				comp.Id, target.Id, shortDigest(units.ContentDigest)))
	}
	return res, err
}

// snapshotTimings 取当前阶段耗时快照（总耗时按 startedAt 现算，便于失败路径使用）。
func snapshotTimings(res *InstallResult, startedAt time.Time) systemcomponent.InstallTimings {
	t := systemcomponent.InstallTimings{TotalMs: time.Since(startedAt).Milliseconds()}
	if res != nil {
		out := make(map[string]int64, len(res.PhaseMs)+1)
		for k, v := range res.PhaseMs {
			out[k] = v
		}
		res.TotalMs = t.TotalMs
		t.PhaseMs = out
	}
	return t
}

// syncUnitReplicas 把集群实际的副本数回写到部署单元。
//
// 为什么必须做：健康门禁已经确认"工作负载真的就绪"，但平台的部署单元记录
// （列表里的"就绪"列、健康度、phase）读的是 `ready_replicas` ——
// 不回写就会出现"Pod 1/1、列表却显示 0/1 降级"的自相矛盾（真实踩到）。
//
// 回写失败不影响安装结论（组件确实装好了），但会记一条日志，避免静默。
func syncUnitReplicas(ctx context.Context, unit *deployunit.DeployUnit, st *kube.DeploymentRolloutStatus) {
	if unit == nil || st == nil {
		return
	}
	req := deployunit.NewPatchDeployUnitRuntimeRequest(unit.Id)
	req.Namespace = unit.Namespace
	ready, desired := int(st.ReadyReplicas), int(st.DesiredReplicas)
	req.ReadyReplicas = &ready
	req.DesiredReplicas = &desired
	// 相位也一并对齐：只改副本数而相位还停在"部署中"，界面仍会显得不对劲
	if desired > 0 && ready >= desired {
		req.Phase = deployunit.PHASE_RUNNING
		req.ClearPhaseMessage = true
	}
	if _, err := deployunit.GetService().PatchRuntime(ctx, req); err != nil {
		portForwards.warn().Warn().Err(err).
			Str("unit", unit.Name).
			Msg("sync unit replicas failed")
	}
}

// publishComponentConfig 发布该单元的组件配置并返回发布号 ✓（供部署钉住 ✓）。
//
// 幂等 ✓：配置无变化时平台会复用当前发布 ✓（不产生无意义的新版本 ✓）。
func publishComponentConfig(ctx context.Context, in InstallTarget, unit *deployunit.DeployUnit) (uint64, error) {
	if unit == nil {
		return 0, nil
	}
	rel, err := deployconfig.GetService().PublishConfig(ctx, &deployconfig.PublishConfigRequest{
		DeployUnitId: unit.Id,
		Namespace:    in.Namespace,
		UpdateBy:     operatorOr(in.Operator),
		Remark:       "系统组件安装：自动发布应用配置并钉住版本 ✓",
	})
	if err != nil {
		return 0, fmt.Errorf("发布组件配置: %w", err)
	}
	if rel == nil {
		return 0, nil
	}
	return rel.ReleaseNo, nil
}
