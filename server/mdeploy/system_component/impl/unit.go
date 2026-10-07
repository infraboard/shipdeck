package impl

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// InstallTarget 组件安装目标。
//
// Namespace 是**平台空间**（内置应用/服务与部署单元都落这里，建议 system）；
// 组件参数里的 namespace 才是**集群里装到哪个命名空间**，两者不要混。
type InstallTarget struct {
	ComponentId   string
	Namespace     string
	EnvironmentId string
	// FacilityRef 可选：钉死某个 k8s 设施（多集群时用）
	FacilityRef string
	Operator    string
	Params      systemcomponent.Params
}

// ComponentUnits 组件展开出来的部署单元，**按安装顺序**排列。
type ComponentUnits struct {
	Component *systemcomponent.Component
	AppId     string
	Units     []*deployunit.DeployUnit
	// ContentDigest 本次物化内容的摘要（清单+配置文件，含内嵌插件源码）。
	// 既落进单元（集群侧可见），也落进安装记录（用于漂移检测）。
	ContentDigest string
	// Specs 本次真正物化所用的渲染结果。安装时存进快照，
	// 回滚时用它（而不是目录）重新物化 —— 这样"回滚"就是确定性的。
	Specs []systemcomponent.UnitSpec
	// Params 生效参数（含默认值与派生值），回滚时复用同一套参数渲染。
	Params systemcomponent.Params
}

// EnsureComponentUnits 幂等地把组件展开成一组部署单元：存在则更新期望态，不存在则创建。
//
// 只做「单元物化」，不触发部署 —— 触发与健康门禁是编排层的事，
// 这样单元物化可以被重复调用（改参数重装）而不会产生副作用。
func EnsureComponentUnits(ctx context.Context, in InstallTarget) (*ComponentUnits, error) {
	ns := strings.TrimSpace(in.Namespace)
	envID := strings.TrimSpace(in.EnvironmentId)
	if ns == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	if envID == "" {
		return nil, fmt.Errorf("environment id is required")
	}
	comp, err := systemcomponent.Describe(in.ComponentId)
	if err != nil {
		return nil, err
	}
	params, err := comp.ResolveParams(in.Params)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(params["namespace"]) == "" {
		return nil, fmt.Errorf("组件参数 namespace 必填（决定装到集群里哪个命名空间）")
	}

	mark("ensure_system_app")
	app, err := EnsureSystemApp(ctx, ns)
	if err != nil {
		return nil, err
	}
	mark("ensure_component_services")
	svcIDs, err := EnsureComponentServices(ctx, ns, app.Id, comp)
	if err != nil {
		return nil, err
	}
	mark("services_ready")
	specs, err := comp.UnitSpecs(params)
	if err != nil {
		return nil, err
	}
	return materializeUnits(ctx, in, comp, app.Id, svcIDs, params, specs)
}

// EnsureComponentUnitsFromSpecs 用**给定的渲染结果**物化（回滚专用）。
//
// 与 EnsureComponentUnits 的区别：不重新渲染目录，而是用安装时保存的快照。
// 这样"回滚到上一版"是确定性的 —— 即使平台目录已经变了，也能装回当时的内容。
func EnsureComponentUnitsFromSpecs(
	ctx context.Context,
	in InstallTarget,
	specs []systemcomponent.UnitSpec,
	params systemcomponent.Params,
) (*ComponentUnits, error) {
	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	if strings.TrimSpace(in.EnvironmentId) == "" {
		return nil, fmt.Errorf("environment id is required")
	}
	if len(specs) == 0 {
		return nil, fmt.Errorf("快照为空，无法回滚")
	}
	comp, err := systemcomponent.Describe(in.ComponentId)
	if err != nil {
		return nil, err
	}
	mark("ensure_system_app")
	app, err := EnsureSystemApp(ctx, ns)
	if err != nil {
		return nil, err
	}
	mark("ensure_component_services")
	svcIDs, err := EnsureComponentServices(ctx, ns, app.Id, comp)
	if err != nil {
		return nil, err
	}
	mark("services_ready")
	return materializeUnits(ctx, in, comp, app.Id, svcIDs, params, specs)
}

// materializeUnits 物化的公共实现：给定渲染结果 → 单元 + 配置。
func materializeUnits(
	ctx context.Context,
	in InstallTarget,
	comp *systemcomponent.Component,
	appID string,
	svcIDs map[string]string,
	params systemcomponent.Params,
	specs []systemcomponent.UnitSpec,
) (*ComponentUnits, error) {
	// 摘要按**实际使用的渲染结果**计算：回滚时算出来的是旧版本的摘要，
	// 于是"回滚后的记录相对当前平台是落后的"能被如实反映（这是正确行为，不是 bug）。
	contentDigest, err := systemcomponent.ContentDigestOf(specs)
	if err != nil {
		return nil, err
	}

	// **凭证密钥必须先就位** ✓：配置文件里写的是 `${secret:<名>}`，
	// 部署/发布阶段会在**本空间**按名字解析；密钥不在，配置就发不出去 ✗
	//（真实踩到：设施凭证建在环境空间、单元在 system ⇒ 引用解析不到 ✗）。
	// 放在物化这里而不是编排层：它和"落配置块"是同一件事的两半（配置引用的就是它 ✓），
	// 而且回滚路径会复用同一物化函数 ⇒ 两条路径行为一致 ✓。
	if err := ensureComponentCredentialSecret(ctx, in, comp, params); err != nil {
		return nil, err
	}

	out := &ComponentUnits{
		Component: comp, AppId: appID, ContentDigest: contentDigest,
		Specs: specs, Params: params,
		Units: make([]*deployunit.DeployUnit, 0, len(specs)),
	}
	for _, spec := range specs {
		unit, err := ensureComponentUnit(ctx, in, comp, appID, svcIDs[spec.ServiceName], spec, params, contentDigest)
		if err != nil {
			return nil, fmt.Errorf("步骤 %s: %w", spec.Name, err)
		}
		// 配置文件必须在「触发部署之前」就位：清单里刻意没有 ConfigMap/volumes，
		// 配置靠应用配置下发；缺了它 Pod 起不来（既没有 config.yaml 也没有插件源码）。
		if _, cerr := ensureComponentConfig(ctx, in, comp, spec, unit); cerr != nil {
			return nil, fmt.Errorf("步骤 %s 配置: %w", spec.Name, cerr)
		}
		out.Units = append(out.Units, unit)
	}
	return out, nil
}

func ensureComponentUnit(
	ctx context.Context,
	in InstallTarget,
	comp *systemcomponent.Component,
	appID, serviceID string,
	spec systemcomponent.UnitSpec,
	params systemcomponent.Params,
	contentDigest string,
) (*deployunit.DeployUnit, error) {
	if strings.TrimSpace(serviceID) == "" {
		return nil, fmt.Errorf("找不到归属服务 %s（部署单元强制要求 service_id）", spec.ServiceName)
	}
	manifests, err := kube.ManifestsByKind(spec.Manifests)
	if err != nil {
		return nil, err
	}
	if len(manifests) == 0 {
		return nil, fmt.Errorf("没有可下发的清单")
	}
	// 工作负载名必须与清单里 Service selector 的标签保持一致，否则 Service 选不到 Pod
	depName, containerName, err := systemcomponent.WorkloadNames(spec.Manifests)
	if err != nil {
		return nil, err
	}
	kindSpec := map[string]any{"manifests": manifests}
	if depName != "" {
		kindSpec[deployunit.KindSpecDeploymentName] = depName
	}
	if containerName != "" {
		kindSpec[deployunit.KindSpecContainerName] = containerName
	}
	kindSpec["system_component_id"] = comp.Id
	kindSpec["system_component_step"] = spec.Name
	// 内容摘要写进单元：在集群侧排查"这个工作负载对应平台哪个版本"时直接可读
	if strings.TrimSpace(contentDigest) != "" {
		kindSpec["system_component_digest"] = contentDigest
	}

	// 镜像必须拆成 ref + tag：部署校验要求 artifact_tag 或 artifact_id，
	// 只给 ArtifactRef（哪怕里面带了 tag）会被 CreateServiceDeploy 直接拒掉。
	imageRef, imageTag, err := systemcomponent.SplitImage(spec.Image)
	if err != nil {
		return nil, err
	}
	workload := deployunit.WorkloadSpec{
		ArtifactRef: imageRef,
		ArtifactTag: imageTag,
		KindSpec:    kindSpec,
	}
	// 单元记账的副本数必须与清单一致：单元默认 DesiredReplicas=0，
	// 若不同步，后续可能把清单里的 replicas 覆盖成 0（真实踩到）。
	if r, ok, rerr := kube.WorkloadReplicas(spec.Manifests); rerr == nil && ok {
		rr := int(r)
		workload.Replicas = &rr
	}

	existing, err := findComponentUnit(ctx, in, serviceID, spec.Name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return deployunit.GetService().UpdateDeployUnit(ctx,
			buildUnitUpdateRequest(existing, workload,
				buildComponentTarget(in, params, existing.Target.FacilityRef)))
	}

	req := deployunit.NewCreateDeployUnitRequest()
	req.Namespace = in.Namespace
	req.CreateBy = operatorOr(in.Operator)
	req.AppId = appID
	req.ServiceId = serviceID
	req.EnvironmentId = in.EnvironmentId
	req.Platform = deployunit.PLATFORM_K8S
	req.Kind = deployunit.KIND_DEPLOYMENT
	req.InstanceModel = deployunit.INSTANCE_MODEL_REPLICAS
	req.Name = spec.Name
	req.Target = deployunit.DeployTarget{
		FacilityRef: strings.TrimSpace(in.FacilityRef),
		// 落点必须与清单里的 ${NAMESPACE} 一致：否则平台按 default 记账、
		// 清单却把资源建到别的命名空间，日志与实例观测都会对不上（真实踩到）。
		K8sNamespace: strings.TrimSpace(params["namespace"]),
	}
	req.WorkloadSpec = workload
	// Exposure 保持关闭：Service 由组件清单自己声明，避免两处各渲染一份 Service 互相覆盖。
	return deployunit.GetService().CreateDeployUnit(ctx, req)
}

// findComponentUnit 按唯一键（空间 + 服务 + 环境 + 平台 + 形态 + 名称）定位已存在的单元。
func findComponentUnit(ctx context.Context, in InstallTarget, serviceID, name string) (*deployunit.DeployUnit, error) {
	db := datasource.DBFromCtx(ctx)
	out := &deployunit.DeployUnit{}
	err := db.WithContext(ctx).
		Where("namespace = ? AND service_id = ? AND environment_id = ? AND platform = ? AND kind = ? AND name = ?",
			in.Namespace, serviceID, in.EnvironmentId, deployunit.PLATFORM_K8S, deployunit.KIND_DEPLOYMENT, name).
		First(out).Error
	// 用 errors.Is 而不是 == ：gorm 的 ErrRecordNotFound 可能被包装，直接比较会漏判成"真错误"
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func operatorOr(v string) string {
	if s := strings.TrimSpace(v); s != "" {
		return s
	}
	return systemcomponent.CreatedBySystem
}

// buildComponentTarget 组件单元的投放目标。
//
// 落点（k8s 命名空间）必须与清单里的 ${NAMESPACE} 一致：
// 不一致时平台按 A 记账、清单把资源建到 B，日志与实例观测都会对不上（真实踩到，
// Service 被建到了 default）。
func buildComponentTarget(in InstallTarget, params systemcomponent.Params, fallbackFacilityRef string) deployunit.DeployTarget {
	ref := strings.TrimSpace(in.FacilityRef)
	if ref == "" {
		// 未指定就沿用已有的：否则一次"只改命名空间"的更新会把设施引用清空
		ref = strings.TrimSpace(fallbackFacilityRef)
	}
	return deployunit.DeployTarget{
		FacilityRef:  ref,
		K8sNamespace: strings.TrimSpace(params["namespace"]),
	}
}

// buildUnitUpdateRequest 构造单元更新请求。
//
// 关键：**Target 与 WorkloadSpec 必须一起更新**。
// 只更新 WorkloadSpec 会让"改名/换命名空间"这类修正对已存在的单元永远不生效
// （真实踩到：命名空间修正后，旧单元仍带着空落点）。
func buildUnitUpdateRequest(
	existing *deployunit.DeployUnit,
	workload deployunit.WorkloadSpec,
	target deployunit.DeployTarget,
) *deployunit.UpdateDeployUnitRequest {
	req := deployunit.NewUpdateDeployUnitRequest(existing.Id)
	req.Namespace = existing.Namespace
	req.WorkloadSpec = &workload
	t := target
	req.Target = &t
	return req
}

// mark 物化阶段的分步日志。
//
// 为什么需要：物化阶段慢/卡时，外部只能看到"请求没返回"，DB 与集群日志都正常 ——
// 真实踩到：一次安装卡在这里，查了 DB、集群延迟、慢查询全无异常，无从下手。
// 有了分步日志，最后一条就是卡住的位置。
func mark(step string) {
	portForwards.warn().Info().Str("materialize_step", step).Msg("component materialize step")
}
