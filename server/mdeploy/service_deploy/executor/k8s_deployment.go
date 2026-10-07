package executor

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/ioc/config/log"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"

	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// K8sDeploymentExecutor K8s Deployment 直驱：滚动升级/重建/扩缩容，不经 Pipeline。
type K8sDeploymentExecutor struct{}

func (K8sDeploymentExecutor) Name() string { return "k8s/deployment" }

func (K8sDeploymentExecutor) Supports(unit *deployunit.DeployUnit, strategy servicedeploy.DEPLOY_STRATEGY) bool {
	if unit == nil {
		return false
	}
	if unit.Platform != deployunit.PLATFORM_K8S || unit.Kind != deployunit.KIND_DEPLOYMENT {
		return false
	}
	switch strategy {
	case servicedeploy.STRATEGY_ROLLING, servicedeploy.STRATEGY_RECREATE, servicedeploy.STRATEGY_CUSTOM:
		return true
	default:
		return false
	}
}

func (K8sDeploymentExecutor) Execute(ctx context.Context, ec *ExecContext) (*Result, error) {
	if ec == nil || ec.Unit == nil || ec.Deploy == nil {
		return nil, fmt.Errorf("context required")
	}

	endpoint, cred, err := resolveRuntimeCredential(ctx, ec.Unit)
	if err != nil {
		return nil, err
	}
	if len(cred) == 0 {
		return nil, fmt.Errorf("kubernetes 设施凭证为空；请在环境「公共设施」配置 kubernetes credential")
	}
	cli, err := kube.NewClientFromCredential(endpoint, cred)
	if err != nil {
		return nil, err
	}

	ns := k8sNamespace(ec.Unit)
	name := k8sDeploymentName(ec.Unit)

	// 蓝绿容量 +N/-N：只改副本，不碰镜像
	if ec.Deploy.IsScaleOnlyDeploy() {
		replicas := int32(0)
		if ec.Unit.WorkloadSpec.Replicas != nil {
			replicas = int32(*ec.Unit.WorkloadSpec.Replicas)
		} else {
			replicas = int32(ec.Unit.DesiredReplicas)
		}
		if err := cli.ScaleDeployment(ctx, ns, name, replicas); err != nil {
			return nil, fmt.Errorf("scale deployment %s/%s to %d: %w", ns, name, replicas, err)
		}
		return &Result{
			Status:  servicedeploy.DEPLOY_STATUS_SUCCESS,
			Message: fmt.Sprintf("k8s deployment %s/%s scaled to %d (capacity only)", ns, name, replicas),
			Done:    true,
		}, nil
	}

	digest := ""
	if ec.Deploy != nil {
		digest = ec.Deploy.SnapshotDigest()
	}
	image := PinnedImage(ec.Deploy.ArtifactRef, ec.Deploy.ArtifactTag, digest)
	if image == "" && ec.Unit != nil {
		image = PinnedImage(ec.Unit.WorkloadSpec.ArtifactRef, ec.Unit.WorkloadSpec.ArtifactTag, "")
	}
	if image == "" {
		return nil, fmt.Errorf("artifact image is required")
	}

	// 单元关联的应用配置：先把 ConfigMap/Secret 落盘，再把卷与挂载注入 Deployment。
	// 没有关联配置时是空操作（大多数单元都没有），不会影响既有行为。
	cfgVolumes, cfgMounts, cfgEnvs, cfgDigest, err := resolveConfigMounts(ctx, cli, ec.Unit, ns, name)
	if err != nil {
		return nil, err
	}

	// 平台策略 → k8s 显式策略：**唯一一处映射**（此前在两条分支里各写一遍 ✗，同一条规则两处实现）。
	//
	// 返回空串表示"不指定"：**单副本 ⇒ Recreate 由 kube 层唯一一处判定**
	// （`kube.ResolveDeploymentStrategyType` / `applyDeploymentStrategy`）。
	// 真实坑：这里原来把 rolling 映射成显式 `RollingUpdate` 再传下去，
	// 于是 kube 层"单副本补 Recreate"的默认逻辑**永远走不到** ✗ ——
	// 改了 kube 层也不生效，定位花了 5 轮 ✓。
	strategyHint := k8sStrategyHint(ec.Deploy.Strategy)

	declared := deployunit.DeclaredManifests(ec.Unit)
	applyPath := "template_rollout"
	if len(declared) > 0 {
		applyPath = "manifest"
	}
	// 定位用日志（会话 1 步骤①）：两套 apply 并行时，靠它确认**哪条路径真的在跑** ✓，别再猜 ✗。
	log.L().Info().
		Str("unit", ec.Unit.Id).
		Str("path", applyPath).
		Str("platform_strategy", string(ec.Deploy.Strategy)).
		Str("strategy_hint", string(strategyHint)).
		Msg("k8s deployment apply 路径（单副本 ⇒ Recreate 由 kube 层判定）")

	// 单元清单为准：单元自己声明了清单就整包应用（配置/存储先于负载的顺序由 kube 层保证）。
	// 没声明才走下面的「模板渲染 + 滚动 patch」老路径，保证既有单元行为完全不变。
	if len(declared) > 0 {
		docs := deployunit.DesiredKubeDocs(ec.Unit)

		// 部署名以**清单**为权威：补丁会改写 Pod 标签，而清单里 Service 的 selector 用的正是该标签。
		// 若这里用单元名覆盖清单名，就会出现「Service 选不到 Pod」的静默故障。
		manifestName, containerName, nameErr := kube.WorkloadName(docs)
		if nameErr != nil {
			return nil, fmt.Errorf("unit %s 声明的清单无法确定部署名: %w", ec.Unit.Id, nameErr)
		}
		if bad, serr := kube.ServiceSelectorsMatchWorkload(docs, manifestName); serr != nil {
			return nil, fmt.Errorf("unit %s 清单校验失败: %w", ec.Unit.Id, serr)
		} else if len(bad) > 0 {
			// 这条会真的部署出「Service 选不到 Pod」，必须拦下
			return nil, fmt.Errorf("unit %s 清单内 Service 的 selector 与部署名 %q 不一致: %s；这会导致 Service 选不到 Pod，请先修正清单",
				ec.Unit.Id, manifestName, strings.Join(bad, ", "))
		}
		// 单元上存的 deployment_name 与清单不一致：不拦（清单自身自洽就能跑通），
		// 但要写进部署记录 —— 否则实例观测/运维操作会按另一个名字去找工作负载，属于静默偏差。
		nameNote := ""
		if got := k8sDeploymentName(ec.Unit); got != "" && got != manifestName {
			nameNote = fmt.Sprintf("；注意：单元 deployment_name=%q 与清单部署名 %q 不一致，实例观测可能找不到该工作负载", got, manifestName)
		}

		patch := &kube.DeploymentApplyOptions{
			Namespace: ns,
			// Name 留空：由清单的 metadata.name 决定（见上），保证与清单内 Service 自洽
			Name:          "",
			Image:         image,
			ContainerName: containerName,
			// 只传"平台显式要求"的策略；单副本 ⇒ Recreate 由 kube 层补（一处实现）
			StrategyType: strategyHint,
			Volumes:      cfgVolumes,
			VolumeMounts: cfgMounts,
			ConfigEnvs:   cfgEnvs,
			ConfigDigest: cfgDigest,
			ExtraEnv:     ec.ExtraEnv,
		}
		// 刻意不再用单元上的 Replicas 覆盖清单：清单已声明 replicas 时它就是权威。
		// 反例（真实踩到）：单元记账 desired_replicas=0，把清单里的 replicas: 1 覆盖成 0，
		// Deployment 变成 0 副本 —— 而 k8s 里 0/0 也算 Complete，健康门禁会误判成功。
		if r, ok, rerr := kube.WorkloadReplicas(docs); rerr == nil && ok && r <= 0 {
			return nil, fmt.Errorf("unit %s 清单声明的副本数为 %d，无法部署出可用实例", ec.Unit.Id, r)
		}
		applied, aerr := cli.ApplyManifestDocs(ctx, ns, docs, patch)
		if aerr != nil {
			return nil, fmt.Errorf("apply declared manifests for %s/%s: %w", ns, name, aerr)
		}
		if yamlText := deployunit.WorkloadServiceYAML(ec.Unit); yamlText != "" {
			if _, serr := cli.ApplyServiceYAML(ctx, ns, yamlText); serr != nil {
				return nil, fmt.Errorf("apply service for %s/%s: %w", ns, name, serr)
			}
		}
		return &Result{
			Status:  servicedeploy.DEPLOY_STATUS_SUCCESS,
			Message: fmt.Sprintf("k8s %s/%s applied from unit manifests (%s)%s", ns, manifestName, strings.Join(applied, ","), nameNote),
			Done:    true,
		}, nil
	}

	opts := kube.DeploymentApplyOptions{
		Namespace:     ns,
		Name:          name,
		Image:         image,
		ContainerName: k8sContainerName(ec.Unit),
		// 同上：只传平台显式要求，单副本 ⇒ Recreate 由 kube 层唯一一处判定
		StrategyType: strategyHint,
		Volumes:      cfgVolumes,
		VolumeMounts: cfgMounts,
		ConfigEnvs:   cfgEnvs,
		ConfigDigest: cfgDigest,
	}
	if ec.Unit.WorkloadSpec.Replicas != nil {
		r := int32(*ec.Unit.WorkloadSpec.Replicas)
		opts.Replicas = &r
	}
	if ec.Deploy.StrategySpec.Rolling != nil {
		if v := strings.TrimSpace(ec.Deploy.StrategySpec.Rolling.MaxUnavailable); v != "" {
			opts.MaxUnavailable = &v
		}
		if v := strings.TrimSpace(ec.Deploy.StrategySpec.Rolling.MaxSurge); v != "" {
			opts.MaxSurge = &v
		}
	}
	opts.ExtraEnv = ec.ExtraEnv

	created := false
	if err := cli.ApplyDeploymentRollout(ctx, opts); err != nil {
		if !kube.IsDeploymentNotFound(err) {
			return nil, err
		}
		manifest, renderErr := renderK8sDeploymentManifest(ctx, ec, image)
		if renderErr != nil {
			return nil, fmt.Errorf("deployment %s/%s not found and template render failed: %w", ns, name, renderErr)
		}
		createOpts := kube.DeploymentApplyOptions{
			Namespace:      ns,
			Name:           name,
			Image:          image,
			ContainerName:  opts.ContainerName,
			Replicas:       opts.Replicas,
			StrategyType:   opts.StrategyType,
			MaxUnavailable: opts.MaxUnavailable,
			MaxSurge:       opts.MaxSurge,
			ExtraEnv:       opts.ExtraEnv,
			Volumes:        cfgVolumes,
			VolumeMounts:   cfgMounts,
			ConfigEnvs:     cfgEnvs,
			ConfigDigest:   cfgDigest,
		}
		if createErr := cli.CreateDeploymentFromManifest(ctx, manifest, createOpts); createErr != nil {
			return nil, fmt.Errorf("deployment %s/%s not found, create from template failed: %w", ns, name, createErr)
		}
		created = true
	}
	if yamlText := deployunit.WorkloadServiceYAML(ec.Unit); yamlText != "" {
		if _, serr := cli.ApplyServiceYAML(ctx, ns, yamlText); serr != nil {
			return nil, fmt.Errorf("apply service for %s/%s: %w", ns, name, serr)
		}
	}

	msg := fmt.Sprintf("k8s deployment %s/%s updated (native executor)", ns, name)
	if created {
		msg = fmt.Sprintf("k8s deployment %s/%s created from template (native executor)", ns, name)
	}
	return &Result{
		Status:  servicedeploy.DEPLOY_STATUS_RUNNING,
		Message: msg,
		Done:    false,
	}, nil
}

func (K8sDeploymentExecutor) Sync(ctx context.Context, ec *ExecContext) (*Result, error) {
	if ec == nil || ec.Unit == nil || ec.Deploy == nil {
		return nil, fmt.Errorf("context required")
	}
	endpoint, cred, err := resolveRuntimeCredential(ctx, ec.Unit)
	if err != nil {
		return nil, err
	}
	if len(cred) == 0 {
		return nil, fmt.Errorf("kubernetes credential is empty")
	}
	cli, err := kube.NewClientFromCredential(endpoint, cred)
	if err != nil {
		return nil, err
	}

	ns := k8sNamespace(ec.Unit)
	name := k8sDeploymentName(ec.Unit)
	st, err := cli.GetDeploymentRolloutStatus(ctx, ns, name)
	if err != nil {
		return nil, err
	}
	if st.Failed {
		return &Result{
			Status:  servicedeploy.DEPLOY_STATUS_FAILED,
			Message: st.Message,
			Done:    true,
		}, nil
	}
	if st.Complete {
		return &Result{
			Status:  servicedeploy.DEPLOY_STATUS_SUCCESS,
			Message: st.Message,
			Done:    true,
		}, nil
	}
	return &Result{
		Status:  servicedeploy.DEPLOY_STATUS_RUNNING,
		Message: st.Message,
		Done:    false,
	}, nil
}

// resolveConfigMounts 取单元关联的「应用配置」，推导出卷/挂载，并把配置内容落成
// ConfigMap/Secret（先落配置、再起负载，避免 Pod 因挂载缺失起不来）。
//
// 返回的 digest 会写进 Pod 模板注解：subPath 挂载不会随 ConfigMap 更新而变更，
// 只有靠这个注解变化才能触发滚动，把新配置真正带进容器。
//
// 没有关联配置时返回全空且不报错 —— 绝大多数单元都走这条路，不能因此让部署失败。
func resolveConfigMounts(ctx context.Context, cli *kube.Client, unit *deployunit.DeployUnit, ns, workloadName string) ([]corev1.Volume, []corev1.VolumeMount, []corev1.EnvVar, string, error) {
	if cli == nil || unit == nil || strings.TrimSpace(unit.Id) == "" {
		return nil, nil, nil, "", nil
	}
	eff, err := deployconfig.GetService().ResolveEffectiveConfig(ctx, &deployconfig.ResolveEffectiveConfigRequest{
		DeployUnitId: unit.Id,
		Namespace:    unit.Namespace,
	})
	if err != nil {
		return nil, nil, nil, "", fmt.Errorf("resolve deploy config for unit %s: %w", unit.Id, err)
	}
	if eff == nil || len(eff.Files) == 0 {
		return nil, nil, nil, "", nil
	}

	files := make([]kube.ConfigMountFile, 0, len(eff.Files))
	for path, blob := range eff.Files {
		if blob == nil || strings.TrimSpace(path) == "" {
			continue
		}
		entry := kube.ConfigMountFile{
			Content:  blob.ContentText,
			FileMode: blob.FileMode,
			// 配置文件条目可标记 secret（例如网关 config.yaml 里的 admin_key），
			// 标记后走 Secret 而不是 ConfigMap。
			Secret: blob.Secret,
		}
		// /env/<NAME> 这类条目是**环境变量**而不是文件：不挂载，走 valueFrom 注入
		if envName, ok := deployconfig.ParseEnvEntryPath(path); ok {
			entry.AsEnv = envName
		} else {
			entry.MountPath = path
		}
		files = append(files, entry)
	}
	if len(files) == 0 {
		return nil, nil, nil, "", nil
	}

	plan, err := kube.BuildConfigMountPlan(workloadName, ns, files)
	if err != nil {
		return nil, nil, nil, "", fmt.Errorf("build config mounts for unit %s: %w", unit.Id, err)
	}
	if plan == nil {
		return nil, nil, nil, "", nil
	}
	if err := cli.ApplyConfigMountPlan(ctx, ns, plan); err != nil {
		return nil, nil, nil, "", fmt.Errorf("apply deploy config objects for unit %s: %w", unit.Id, err)
	}
	return plan.Volumes, plan.VolumeMounts, plan.Envs, eff.Digest(), nil
}

// k8sStrategyHint 平台部署策略 → k8s **显式**策略的**唯一**映射点。
//
// 返回空串表示"不指定"：由 kube 层的 ResolveDeploymentStrategyType 按副本数决定
// （单副本 ⇒ Recreate；多副本 ⇒ RollingUpdate）。**不要**在这里把 rolling 映射成显式
// RollingUpdate：那会绕过 kube 层的单副本规则，让"单副本 Recreate"永远不生效
// （真实踩到：同一条规则两处实现，改了其中一处不生效，定位花了 5 轮）。
//
// 只有平台**显式**要求 recreate 时才在这里钉死（生产管控下该值通常被禁止，但语义要保留）。
func k8sStrategyHint(strategy servicedeploy.DEPLOY_STRATEGY) appsv1.DeploymentStrategyType {
	if strategy == servicedeploy.STRATEGY_RECREATE {
		return appsv1.RecreateDeploymentStrategyType
	}
	return ""
}
