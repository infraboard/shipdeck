package impl

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// ReconcileHealth 一次"装后对账"：把安装那一刻的判断，持续对齐到当前事实。
//
// 覆盖三件此前只在安装时做过一次的事：
//  1. **受管端口转发**：隧道钉住具体 Pod，Pod 被替换后隧道即失效（真实踩到：
//     设施地址登记着、却连不通了）；
//  2. **初始化状态**：Vault 每次进程重启都回到 sealed，而平台只在安装时解封 ——
//     由于初始化步骤是幂等的，周期性重跑它们即可自动收敛；
//  3. 顺带把**版本漂移**也算出来（原有能力，合并到同一条对账里）。
//
// 返回收集到的错误（不中断整体对账：某一条失败不应让其它组件失去自愈机会）。
func ReconcileHealth(ctx context.Context) error {
	var firstErr error
	keep := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}

	// 1) 受管端口转发
	keep(portForwards.Reconcile(ctx))

	// 2) 初始化状态（幂等：已初始化/已解封的步骤会被自动跳过）
	records, err := ListAllInstalls(ctx)
	if err != nil {
		return err
	}
	for _, rec := range systemcomponent.InstallsNeedingInitReconcile(records) {
		comp, derr := systemcomponent.Describe(rec.ComponentId)
		if derr != nil || comp == nil {
			continue
		}
		units, uerr := loadInstalledUnits(ctx, rec)
		if uerr != nil || len(units) == 0 {
			portForwards.warn().Warn().Err(uerr).
				Str("component", rec.ComponentId).
				Msg("reconcile init skipped: 找不到已安装的单元")
			continue
		}
		params := systemcomponent.Params(rec.Params)
		if _, rerr := RunInitStepsAs(ctx, rec, units, params); rerr != nil {
			portForwards.warn().Warn().Err(rerr).
				Str("component", rec.ComponentId).
				Msg("reconcile init failed")
			keep(rerr)
		}
	}
	// 3) 设施可达性：登记是"装那一刻"的判断，登记过就该周期性确认"还能连上"。
	//    放在初始化收敛**之后** —— 否则刚被解封的 Vault 会被误报为不可达。
	for _, rec := range systemcomponent.LatestSuccessfulPerTarget(records) {
		probeManagedFacility(ctx, rec)
	}
	return firstErr
}

// probeManagedFacility 探测已登记托管设施的可达性；不可达则**告警**（带上去重）。
//
// 刻意的取舍：**不去改设施状态字段**。设施枚举里没有"降级"这类语义，
// 自己发明一个状态写入反而会污染平台数据；而"登记了却连不上"这件事，
// 运维需要的是**被告知**，不是让列表悄悄变个颜色。
func probeManagedFacility(ctx context.Context, rec *systemcomponent.InstallRecord) {
	if rec == nil {
		return
	}
	comp, err := systemcomponent.Describe(rec.ComponentId)
	if err != nil || comp == nil || strings.TrimSpace(comp.FacilityKind) == "" {
		return
	}
	// **外拨组件跳过探活** ✓（真实踩到 ✓）：平台在集群外 ✗，探不到集群内的
	// ClusterIP/Service DNS ✗ ⇒ 误报"设施不可达" ✓。而 agent 是**主动外拨**的 ✓，
	// 它的存活应当以 **WebSocket 注册**为准 ✓（devops_agents.registry_at ✓）——
	// 这正是 `Outbound` 这个模型字段要表达的事 ✓。
	if comp.Outbound {
		return
	}
	facilityNS, err := resolveFacilityNamespace(ctx, rec)
	if err != nil {
		return
	}
	fac, err := findFacilityByName(ctx, facilityNS, rec.EnvironmentId, componentFacilityName(comp.Id, rec))
	if err != nil || fac == nil {
		return
	}
	kind, target, ok := systemcomponent.ProbeTargetForAddress(fac.Address)
	if !ok {
		return
	}
	var probeErr error
	switch kind {
	case systemcomponent.PROBE_HTTP:
		probeErr = probeFacilityReachable(ctx, target)
	case systemcomponent.PROBE_TCP:
		host, portStr, splitErr := net.SplitHostPort(target)
		if splitErr != nil {
			return
		}
		port, convErr := strconv.Atoi(portStr)
		if convErr != nil {
			return
		}
		probeErr = probeTCP(host, port)(ctx)
	}
	if probeErr == nil {
		return
	}

	portForwards.warn().Warn().Err(probeErr).
		Str("facility", fac.Name).
		Str("address", fac.Address).
		Msg("managed facility unreachable")
	notifyf(ctx, NotifyMessage{
		Level:       NotifyLevelCritical,
		ComponentId: rec.ComponentId,
		Namespace:   fac.Namespace,
		EnvID:       rec.EnvironmentId,
		InstallId:   rec.Id,
		Title:       "系统组件设施不可达",
		Message:     fmt.Sprintf("%s（%s）探活失败：%s", fac.Name, fac.Address, shortMsg(probeErr.Error())),
		Action:      "确认组件是否在运行（Pod 被驱逐 / 密钥库被 seal / 隧道失效都会导致）；重新安装该组件可自愈",
		DedupeKey:   "facility_unreachable|" + fac.Name + "|" + fac.Address,
	})
}

// healthInterval 对账周期：远短于版本巡检（1h）—— 隧道/解封属于"分钟级要恢复"的事。
const healthInterval = 2 * time.Minute

// startHealthReconciler 启动装后对账（隧道 + 初始化状态）。
func (i *SystemComponentServiceImpl) startHealthReconciler() {
	i.log.Info().Dur("interval", healthInterval).Msg("system component health reconciler started")
	go func() {
		time.Sleep(30 * time.Second)
		ticker := time.NewTicker(healthInterval)
		defer ticker.Stop()
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			if err := ReconcileHealth(ctx); err != nil {
				i.log.Warn().Err(err).Msg("health reconcile finished with errors")
			}
			cancel()
			<-ticker.C
		}
	}()
}

// loadInstalledUnits 读取安装记录里记录的部署单元（对账要进容器执行命令）。
func loadInstalledUnits(ctx context.Context, rec *systemcomponent.InstallRecord) ([]*deployunit.DeployUnit, error) {
	if rec == nil || len(rec.UnitIds) == 0 {
		return nil, fmt.Errorf("安装记录 %s 没有部署单元", rec.Id)
	}
	svc := deployunit.GetService()
	out := make([]*deployunit.DeployUnit, 0, len(rec.UnitIds))
	for _, id := range rec.UnitIds {
		u, err := svc.DescribeDeployUnit(ctx, deployunit.NewDescribeDeployUnitRequest(id))
		if err != nil {
			return nil, fmt.Errorf("读取部署单元 %s: %w", id, err)
		}
		if u != nil {
			out = append(out, u)
		}
	}
	return out, nil
}

// probeFacilityReachable 判断设施地址**在传输层是否可达**。
//
// 刻意不按状态码判成功：设施的登记地址是**基址**，不是健康端点 ——
// 实测网关根路径返回 404、MinIO 根路径返回 403（都需要鉴权/无对应路由），
// 它们都证明"服务在正常应答"。按状态码判会产生大量误报，而误报会让告警被静音。
//
// "是否可用" 由各组件自己的初始化/健康步骤负责（例如 Vault 的 unseal、
// 网关的 Admin 探活）—— 两件事混在一个探针里必然二选一地错。
func probeFacilityReachable(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	// 有响应即视为可达（状态码含义留给各组件自己的健康步骤）
	return nil
}
