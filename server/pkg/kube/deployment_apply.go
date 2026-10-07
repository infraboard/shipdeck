package kube

import (
	"strings"

	"github.com/infraboard/mcube/v2/ioc/config/log"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

// DeploymentApplyOptions 一份「期望的 Deployment 规格」。
//
// 这是**唯一**一处 Deployment apply 的入参：新建（CreateDeploymentFromManifest）、
// 单元清单应用（applyDeploymentYAML）、模板滚动（ApplyDeploymentRollout）三条路径共用同一个类型、
// 同一份实现 —— 避免同一规则写两遍、改一处不生效。
//
// 真实代价：本仓库曾有两套并行的 apply（`ApplyDeploymentOptions` 与
// `CreateDeploymentFromManifestOptions`），"单副本用 Recreate"这条规则被抄成两份，
// 且**两处都没生效**（调用方显式传了 RollingUpdate，把两处的默认值都绕过了），
// 定位花了 5 轮 ✗。合并为一处后，规则只写在这里。
type DeploymentApplyOptions struct {
	Namespace     string
	Name          string
	Image         string
	ContainerName string
	// Replicas 为 nil 表示不改动对象上已有的副本数。
	Replicas *int32
	// StrategyType 调用方**显式**要求的 k8s 策略；留空表示"交给本层按副本数决定"。
	//
	// ⚠️ 调用方**不要**为了"单副本"自己算一遍：单副本 ⇒ Recreate 是本层的规则
	// （见 ResolveDeploymentStrategyType），传 RollingUpdate 进来在单副本时同样会被改成 Recreate。
	StrategyType   appsv1.DeploymentStrategyType
	MaxUnavailable *string
	MaxSurge       *string
	ExtraEnv       map[string]string
	// ConfigEnvs 「应用配置」里以 AsEnv 声明的环境变量（valueFrom 引用 Secret/ConfigMap）。
	ConfigEnvs []corev1.EnvVar
	// Volumes / VolumeMounts 由应用配置推导（见 config_mount.go）。
	Volumes      []corev1.Volume
	VolumeMounts []corev1.VolumeMount
	// ConfigDigest 应用配置内容摘要，写入 Pod 模板注解以触发滚动；空则不写。
	ConfigDigest string
}

// ResolveDeploymentStrategyType 决定 Deployment 用的 k8s 策略 —— **全平台唯一一处**。
//
// 规则：**单副本 ⇒ Recreate**（即便调用方显式传 rolling）。
//
// 为什么（真实 bug）：平台允许的策略只有 rolling/canary/blue_green（`recreate` 被生产管控禁止），
// 而 rolling 映射成 k8s `RollingUpdate` 时控制器会**先起一个 surge 副本**；
// 平台里的系统组件基本都是**单副本**，本地又是**单节点** ⇒ 该副本因内存不足调度失败
// ⇒ 新 Pod 永远 Pending/NotReady ⇒ **滚动更新卡死**（用户实测：实例里有个 Pod 一直没 Ready）。
// 单副本本就不需要 surge ⇒ 用 Recreate；多副本仍走 RollingUpdate（要零中断）。
//
// replicas 为 nil 时按 1 计（k8s 的默认副本数就是 1，同样没有 surge 余量）。
func ResolveDeploymentStrategyType(explicit appsv1.DeploymentStrategyType, replicas *int32) appsv1.DeploymentStrategyType {
	if replicas == nil || *replicas <= 1 {
		return appsv1.RecreateDeploymentStrategyType
	}
	if explicit == "" {
		return appsv1.RollingUpdateDeploymentStrategyType
	}
	return explicit
}

// applyDeploymentSpec 把期望规格打到 Deployment 上：
// 镜像 / 环境变量 / 应用配置卷与挂载 / 副本 / 策略。
//
// **创建、清单应用、模板滚动三条路径共用这一处**；调用方只负责拿到基准对象
// （从 YAML 解析、或从集群读回）与写回。
func applyDeploymentSpec(dep *appsv1.Deployment, opts DeploymentApplyOptions) {
	if dep == nil {
		return
	}

	image := strings.TrimSpace(opts.Image)
	containerIdx := 0
	if len(dep.Spec.Template.Spec.Containers) > 0 {
		if cn := strings.TrimSpace(opts.ContainerName); cn != "" {
			for i := range dep.Spec.Template.Spec.Containers {
				if dep.Spec.Template.Spec.Containers[i].Name == cn {
					containerIdx = i
					break
				}
			}
		}
		if image != "" {
			dep.Spec.Template.Spec.Containers[containerIdx].Image = image
		}
		mergeContainerEnv(&dep.Spec.Template.Spec.Containers[containerIdx], opts.ExtraEnv)
	}

	applyConfigMountPatches(dep, containerIdx, opts.Volumes, opts.VolumeMounts, opts.ConfigEnvs, opts.ConfigDigest)

	// 副本数必须先落地：策略要按**期望副本数**判定（单副本 ⇒ Recreate）。
	if opts.Replicas != nil {
		dep.Spec.Replicas = opts.Replicas
	}

	applyDeploymentStrategy(dep, opts)
}

// applyDeploymentStrategy 写入策略。判定只走 ResolveDeploymentStrategyType（唯一入口）。
func applyDeploymentStrategy(dep *appsv1.Deployment, opts DeploymentApplyOptions) {
	resolved := ResolveDeploymentStrategyType(opts.StrategyType, dep.Spec.Replicas)
	dep.Spec.Strategy.Type = resolved

	// Recreate 时必须清掉 rollingUpdate：k8s 校验不允许 Recreate 带 rollingUpdate 参数，
	// 否则 Update 会被 apiserver 直接拒绝（真实坑：从 RollingUpdate 改成 Recreate 时最容易踩到）。
	if resolved != appsv1.RollingUpdateDeploymentStrategyType {
		dep.Spec.Strategy.RollingUpdate = nil
	} else {
		if dep.Spec.Strategy.RollingUpdate == nil {
			dep.Spec.Strategy.RollingUpdate = &appsv1.RollingUpdateDeployment{}
		}
		if opts.MaxUnavailable != nil && strings.TrimSpace(*opts.MaxUnavailable) != "" {
			v := intstr.Parse(strings.TrimSpace(*opts.MaxUnavailable))
			dep.Spec.Strategy.RollingUpdate.MaxUnavailable = &v
		}
		if opts.MaxSurge != nil && strings.TrimSpace(*opts.MaxSurge) != "" {
			v := intstr.Parse(strings.TrimSpace(*opts.MaxSurge))
			dep.Spec.Strategy.RollingUpdate.MaxSurge = &v
		}
	}

	replicas := int32(1)
	if dep.Spec.Replicas != nil {
		replicas = *dep.Spec.Replicas
	}
	log.L().Info().
		Str("deployment", dep.Name).
		Int32("replicas", replicas).
		Str("explicit_strategy", string(opts.StrategyType)).
		Str("resolved_strategy", string(resolved)).
		Bool("single_replica_rule_applied", resolved != opts.StrategyType).
		Msg("k8s deployment 策略判定（单副本 ⇒ Recreate，唯一判定点）")
}
