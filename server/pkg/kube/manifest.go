package kube

import (
	"context"
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/yaml"
)

// ConfigDigestAnnotation 记录该 Pod 模板所用的应用配置内容摘要。
// 配置变了但 Deployment 本身没变时，靠它触发一次滚动，避免 subPath 挂载不更新的坑。
const ConfigDigestAnnotation = "shipdeck.io/config-digest"

// CreateDeploymentFromManifest parses YAML and creates the Deployment in the cluster.
func (c *Client) CreateDeploymentFromManifest(ctx context.Context, manifestYAML string, opts DeploymentApplyOptions) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}
	dep, err := parseDeploymentManifest(manifestYAML)
	if err != nil {
		return err
	}
	applyCreateDeploymentPatches(dep, opts)

	ns := strings.TrimSpace(opts.Namespace)
	if ns == "" {
		ns = strings.TrimSpace(dep.Namespace)
	}
	if ns == "" {
		ns = "default"
	}
	dep.Namespace = ns

	_, err = c.client.AppsV1().Deployments(ns).Create(ctx, dep, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("create deployment %s/%s: %w", ns, dep.Name, err)
	}
	return nil
}

func parseDeploymentManifest(content string) (*appsv1.Deployment, error) {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return nil, fmt.Errorf("deployment manifest is empty")
	}
	dep := &appsv1.Deployment{}
	if err := yaml.Unmarshal([]byte(raw), dep); err != nil {
		return nil, fmt.Errorf("parse deployment manifest: %w", err)
	}
	if dep.APIVersion == "" {
		dep.APIVersion = "apps/v1"
	}
	if dep.Kind == "" {
		dep.Kind = "Deployment"
	}
	if strings.TrimSpace(dep.Name) == "" {
		return nil, fmt.Errorf("deployment metadata.name is required in manifest")
	}
	return dep, nil
}

// applyCreateDeploymentPatches 清单路径的补丁：先补**清单身份**（名字 / 标签 / selector），
// 再把规格交给**唯一**的 applyDeploymentSpec（镜像 / 副本 / 策略 / 配置挂载）。
//
// 身份部分只属于"清单即权威"这条路：补丁会改写 Pod 标签，而清单里 Service 的 selector
// 用的正是该标签，所以名字必须与清单对齐、不能由调用方随意覆盖成另一个。
func applyCreateDeploymentPatches(dep *appsv1.Deployment, opts DeploymentApplyOptions) {
	if dep == nil {
		return
	}
	name := strings.TrimSpace(opts.Name)
	if name == "" {
		name = strings.TrimSpace(dep.Name)
	}
	if name != "" {
		dep.Name = name
		if dep.Labels == nil {
			dep.Labels = map[string]string{}
		}
		dep.Labels["app.kubernetes.io/name"] = name
		if dep.Spec.Selector == nil {
			dep.Spec.Selector = &metav1.LabelSelector{}
		}
		if dep.Spec.Selector.MatchLabels == nil {
			dep.Spec.Selector.MatchLabels = map[string]string{}
		}
		dep.Spec.Selector.MatchLabels["app.kubernetes.io/name"] = name
		if dep.Spec.Template.Labels == nil {
			dep.Spec.Template.Labels = map[string]string{}
		}
		dep.Spec.Template.Labels["app.kubernetes.io/name"] = name
	}

	applyDeploymentSpec(dep, opts)
}

// applyConfigMountPatches 把应用配置推导出的卷/挂载/摘要注解打到 Pod 模板上。
// 创建（CreateDeploymentFromManifest）与滚动（ApplyDeploymentRollout）两条路径共用，
// 保证「首次装上去」和「后续配置变更」行为一致 —— 否则只修一条路，另一条迟早返工。
func applyConfigMountPatches(dep *appsv1.Deployment, containerIdx int, volumes []corev1.Volume, mounts []corev1.VolumeMount, envs []corev1.EnvVar, digest string) {
	if dep == nil {
		return
	}
	containers := dep.Spec.Template.Spec.Containers
	// **应用配置里的环境变量条目（AsEnv）注入容器** ✓（本次会话早前实现 ✓，勿删 ✓）
	if len(envs) > 0 && containerIdx >= 0 && containerIdx < len(containers) {
		containers[containerIdx].Env = mergeConfigEnvs(containers[containerIdx].Env, envs)
	}
	if len(mounts) > 0 && containerIdx >= 0 && containerIdx < len(containers) {
		containers[containerIdx].VolumeMounts = mergeVolumeMounts(containers[containerIdx].VolumeMounts, mounts)
	}
	if len(volumes) > 0 {
		dep.Spec.Template.Spec.Volumes = mergeVolumes(dep.Spec.Template.Spec.Volumes, volumes)
	}
	if d := strings.TrimSpace(digest); d != "" {
		if dep.Spec.Template.Annotations == nil {
			dep.Spec.Template.Annotations = map[string]string{}
		}
		dep.Spec.Template.Annotations[ConfigDigestAnnotation] = d
	}
}

// mergeVolumes 以 incoming 为准合并卷：同名覆盖，其余保留（模板里已有的卷不被清掉）。
func mergeVolumes(existing, incoming []corev1.Volume) []corev1.Volume {
	if len(incoming) == 0 {
		return existing
	}
	idx := make(map[string]int, len(existing))
	for i, v := range existing {
		idx[v.Name] = i
	}
	out := append([]corev1.Volume(nil), existing...)
	for _, v := range incoming {
		if i, ok := idx[v.Name]; ok {
			out[i] = v
			continue
		}
		idx[v.Name] = len(out)
		out = append(out, v)
	}
	return out
}

// mergeVolumeMounts 以 incoming 为准合并挂载点：同「卷名 + 挂载路径」覆盖，其余保留。
// 同一个卷会挂到多个绝对路径（每个配置文件一个 subPath），所以键必须带上挂载路径。
func mergeVolumeMounts(existing, incoming []corev1.VolumeMount) []corev1.VolumeMount {
	if len(incoming) == 0 {
		return existing
	}
	key := func(m corev1.VolumeMount) string { return m.Name + "|" + m.MountPath }
	idx := make(map[string]int, len(existing))
	for i, m := range existing {
		idx[key(m)] = i
	}
	out := append([]corev1.VolumeMount(nil), existing...)
	for _, m := range incoming {
		if i, ok := idx[key(m)]; ok {
			out[i] = m
			continue
		}
		idx[key(m)] = len(out)
		out = append(out, m)
	}
	return out
}

// mergeEnvVarList 合并环境变量：**按名字去重，后者优先** ✓
// （应用配置下发的 ConfigEnvs 应覆盖镜像里写死的同名变量 ✓）。
func mergeConfigEnvs(base, extra []corev1.EnvVar) []corev1.EnvVar {
	if len(extra) == 0 {
		return base
	}
	idx := map[string]int{}
	out := make([]corev1.EnvVar, 0, len(base)+len(extra))
	for _, e := range base {
		idx[e.Name] = len(out)
		out = append(out, e)
	}
	for _, e := range extra {
		if i, ok := idx[e.Name]; ok {
			out[i] = e
			continue
		}
		idx[e.Name] = len(out)
		out = append(out, e)
	}
	return out
}
