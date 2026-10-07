package kube

import (
	"context"
	"fmt"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/yaml"
	"sort"
	"strings"
)

// 清单包支持的 kind 白名单。不在白名单里的 kind 会被拒绝 —— 宁可报错，也不静默跳过。
const (
	ManifestKindDeployment            = "deployment"
	ManifestKindStatefulSet           = "statefulset"
	ManifestKindService               = "service"
	ManifestKindIngress               = "ingress"
	ManifestKindConfigMap             = "configmap"
	ManifestKindSecret                = "secret"
	ManifestKindPersistentVolumeClaim = "persistentvolumeclaim"
)

// manifestApplyPhase 应用顺序：依赖（配置/存储）→ 入口 → 负载。
// 顺序错了会出现「Pod 因挂载缺失起不来」，所以这里显式编码，不依赖调用方自觉。
func manifestApplyPhase(kind string) int {
	switch NormalizeManifestKind(kind) {
	case ManifestKindConfigMap, ManifestKindSecret, ManifestKindPersistentVolumeClaim:
		return 0
	// **RBAC 与 ServiceAccount** ✓：必须**先于**工作负载下发 ✓（Deployment 引用的 SA 与权限得先存在 ✓）。
	// 为什么必须支持（真实缺口 ✓）：集群内 agent 需要最小权限（只读资源 + pods/exec ✓），
	// 而此前白名单不含 RBAC 类 ✗ ⇒ 系统组件安装**无法落地** ✗（真实踩到：kind "clusterrole" 被拒 ✓）。
	case "serviceaccount", "clusterrole", "clusterrolebinding", "role", "rolebinding":
		return 0
	case ManifestKindService, ManifestKindIngress:
		return 1
	case ManifestKindDeployment, ManifestKindStatefulSet:
		return 2
	default:
		return 9
	}
}

// NormalizeManifestKind 归一化 kind：小写去空格，并兼容常见别名。
func NormalizeManifestKind(kind string) string {
	k := strings.ToLower(strings.TrimSpace(kind))
	switch k {
	case "cm":
		return ManifestKindConfigMap
	case "pvc":
		return ManifestKindPersistentVolumeClaim
	case "deploy":
		return ManifestKindDeployment
	case "sts":
		return ManifestKindStatefulSet
	}
	return k
}

// ApplyManifestDocs 把一组 K8s 文档按「依赖 → 入口 → 负载」的顺序落到集群（创建或更新）。
//
// depOpts 只对 Deployment 生效（镜像 / 副本 / 策略 / 配置挂载补丁），传 nil 就是原样应用。
// 返回按实际应用顺序排列的 kind 列表，便于日志与测试断言。
func (c *Client) ApplyManifestDocs(ctx context.Context, namespace string, docs []WorkloadManifestDoc, depOpts *DeploymentApplyOptions) ([]string, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	ordered, err := OrderManifestDocs(docs)
	if err != nil {
		return nil, err
	}
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}

	applied := make([]string, 0, len(ordered))
	for _, doc := range ordered {
		kind := NormalizeManifestKind(doc.Kind)
		yamlText := strings.TrimSpace(doc.YAML)
		if yamlText == "" {
			continue
		}
		if err := c.applyOneManifest(ctx, ns, kind, yamlText, depOpts); err != nil {
			return applied, fmt.Errorf("apply %s: %w", kind, err)
		}
		applied = append(applied, kind)
	}
	return applied, nil
}

// OrderManifestDocs 校验白名单并返回按应用顺序排好的文档（同阶段内保持原有相对顺序）。
func OrderManifestDocs(docs []WorkloadManifestDoc) ([]WorkloadManifestDoc, error) {
	type item struct {
		doc   WorkloadManifestDoc
		phase int
		idx   int
	}
	items := make([]item, 0, len(docs))
	for i, doc := range docs {
		if strings.TrimSpace(doc.YAML) == "" {
			continue
		}
		kind := NormalizeManifestKind(doc.Kind)
		if kind == "" {
			inferred, err := InferManifestKind(doc.YAML)
			if err != nil {
				return nil, fmt.Errorf("doc %d: %w", i, err)
			}
			kind = NormalizeManifestKind(inferred)
		}
		phase := manifestApplyPhase(kind)
		if phase == 9 {
			return nil, fmt.Errorf("不支持的清单 kind %q（白名单：Deployment/StatefulSet/Service/Ingress/ConfigMap/Secret/PersistentVolumeClaim）", kind)
		}
		doc.Kind = kind
		items = append(items, item{doc: doc, phase: phase, idx: i})
	}
	sort.SliceStable(items, func(a, b int) bool {
		if items[a].phase != items[b].phase {
			return items[a].phase < items[b].phase
		}
		return items[a].idx < items[b].idx
	})
	out := make([]WorkloadManifestDoc, 0, len(items))
	for _, it := range items {
		out = append(out, it.doc)
	}
	return out, nil
}

// InferManifestKind 从 YAML 里读出 kind（doc.Kind 为空时用）。
func InferManifestKind(yamlText string) (string, error) {
	var head struct {
		Kind string `json:"kind"`
	}
	if err := yaml.Unmarshal([]byte(strings.TrimSpace(yamlText)), &head); err != nil {
		return "", fmt.Errorf("parse kind: %w", err)
	}
	k := strings.TrimSpace(head.Kind)
	if k == "" {
		return "", fmt.Errorf("manifest kind is empty and cannot be inferred from YAML")
	}
	return k, nil
}

func (c *Client) applyOneManifest(ctx context.Context, ns, kind, yamlText string, depOpts *DeploymentApplyOptions) error {
	switch kind {
	case ManifestKindConfigMap:
		return c.applyConfigMapYAML(ctx, ns, yamlText)
	case ManifestKindSecret:
		return c.applySecretYAML(ctx, ns, yamlText)
	case ManifestKindPersistentVolumeClaim:
		return c.applyPersistentVolumeClaimYAML(ctx, ns, yamlText)
	case ManifestKindService:
		// 传清单自身的 namespace：ApplyServiceYAML 会把传入值当权威并覆盖 Service 上的 namespace，
		// 若这里传调用方的 ns（可能来自单元上的旧落点），Service 会被建到错误的命名空间。
		_, err := c.ApplyServiceYAML(ctx, manifestNamespace(yamlText, ns), yamlText)
		return err
	case ManifestKindIngress:
		return c.applyIngressYAML(ctx, ns, yamlText)
	case ManifestKindDeployment:
		return c.applyDeploymentYAML(ctx, ns, yamlText, depOpts)
	case ManifestKindStatefulSet:
		return c.applyStatefulSetYAML(ctx, ns, yamlText)
	// **RBAC / ServiceAccount** ✓（集群内组件需要最小权限 ✓，例如 shipdeck-agent 的"只读 + pods/exec" ✓）
	case "serviceaccount":
		return c.applyServiceAccountYAML(ctx, ns, yamlText)
	case "clusterrole":
		return c.applyClusterRoleYAML(ctx, yamlText)
	case "clusterrolebinding":
		return c.applyClusterRoleBindingYAML(ctx, yamlText)
	default:
		return fmt.Errorf("unsupported kind %q", kind)
	}
}

func (c *Client) applyConfigMapYAML(ctx context.Context, ns, yamlText string) error {
	obj := &corev1.ConfigMap{}
	if err := yaml.Unmarshal([]byte(yamlText), obj); err != nil {
		return fmt.Errorf("parse ConfigMap: %w", err)
	}
	if strings.TrimSpace(obj.Name) == "" {
		return fmt.Errorf("ConfigMap metadata.name is required")
	}
	if strings.TrimSpace(obj.Namespace) == "" {
		obj.Namespace = ns
	}
	existing, err := c.client.CoreV1().ConfigMaps(obj.Namespace).Get(ctx, obj.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, err = c.client.CoreV1().ConfigMaps(obj.Namespace).Create(ctx, obj, metav1.CreateOptions{})
		return err
	}
	if err != nil {
		return err
	}
	obj.ResourceVersion = existing.ResourceVersion
	_, err = c.client.CoreV1().ConfigMaps(obj.Namespace).Update(ctx, obj, metav1.UpdateOptions{})
	return err
}

func (c *Client) applySecretYAML(ctx context.Context, ns, yamlText string) error {
	obj := &corev1.Secret{}
	if err := yaml.Unmarshal([]byte(yamlText), obj); err != nil {
		return fmt.Errorf("parse Secret: %w", err)
	}
	if strings.TrimSpace(obj.Name) == "" {
		return fmt.Errorf("Secret metadata.name is required")
	}
	if strings.TrimSpace(obj.Namespace) == "" {
		obj.Namespace = ns
	}
	// StringData 只在创建时被 apiserver 合入 Data；更新走的是 Data，所以这里先折叠一次，
	// 保证「改 YAML 里的 stringData」在已存在的对象上也能生效。
	if len(obj.StringData) > 0 {
		if obj.Data == nil {
			obj.Data = map[string][]byte{}
		}
		for k, v := range obj.StringData {
			obj.Data[k] = []byte(v)
		}
		obj.StringData = nil
	}
	existing, err := c.client.CoreV1().Secrets(obj.Namespace).Get(ctx, obj.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, err = c.client.CoreV1().Secrets(obj.Namespace).Create(ctx, obj, metav1.CreateOptions{})
		return err
	}
	if err != nil {
		return err
	}
	obj.ResourceVersion = existing.ResourceVersion
	_, err = c.client.CoreV1().Secrets(obj.Namespace).Update(ctx, obj, metav1.UpdateOptions{})
	return err
}

// applyPersistentVolumeClaimYAML 只创建、不更新：PVC 的 spec 大多不可变，硬更新会被 apiserver 拒绝。
//
// 已存在且规格一致 → 幂等成功；规格不一致 → **明确报错**。
// 不能静默忽略：否则「在清单里改了存储大小却毫无反应」会变成一个很难查的谜题。
func (c *Client) applyPersistentVolumeClaimYAML(ctx context.Context, ns, yamlText string) error {
	obj := &corev1.PersistentVolumeClaim{}
	if err := yaml.Unmarshal([]byte(yamlText), obj); err != nil {
		return fmt.Errorf("parse PersistentVolumeClaim: %w", err)
	}
	if strings.TrimSpace(obj.Name) == "" {
		return fmt.Errorf("PersistentVolumeClaim metadata.name is required")
	}
	if strings.TrimSpace(obj.Namespace) == "" {
		obj.Namespace = ns
	}
	existing, err := c.client.CoreV1().PersistentVolumeClaims(obj.Namespace).Get(ctx, obj.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, err = c.client.CoreV1().PersistentVolumeClaims(obj.Namespace).Create(ctx, obj, metav1.CreateOptions{})
		return err
	}
	if err != nil {
		return err
	}
	if diff := persistentVolumeClaimSpecDiff(existing, obj); diff != "" {
		return fmt.Errorf("PersistentVolumeClaim %s/%s 已存在且与期望不一致（%s）；PVC 规格不可变，请人工确认后再重试",
			obj.Namespace, obj.Name, diff)
	}
	return nil
}

// persistentVolumeClaimSpecDiff 比较期望与实际的容量/访问模式，返回人类可读的差异描述。
func persistentVolumeClaimSpecDiff(existing, desired *corev1.PersistentVolumeClaim) string {
	if existing == nil || desired == nil {
		return ""
	}
	var parts []string
	want := desired.Spec.Resources.Requests[corev1.ResourceStorage]
	got := existing.Spec.Resources.Requests[corev1.ResourceStorage]
	if !want.IsZero() && !got.Equal(want) {
		parts = append(parts, fmt.Sprintf("期望容量 %s，实际 %s", want.String(), got.String()))
	}
	if len(desired.Spec.AccessModes) > 0 && !sameAccessModes(existing.Spec.AccessModes, desired.Spec.AccessModes) {
		parts = append(parts, fmt.Sprintf("期望访问模式 %v，实际 %v", desired.Spec.AccessModes, existing.Spec.AccessModes))
	}
	return strings.Join(parts, "；")
}

func sameAccessModes(a, b []corev1.PersistentVolumeAccessMode) bool {
	if len(a) != len(b) {
		return false
	}
	set := make(map[corev1.PersistentVolumeAccessMode]int, len(a))
	for _, m := range a {
		set[m]++
	}
	for _, m := range b {
		if set[m] == 0 {
			return false
		}
		set[m]--
	}
	return true
}

func (c *Client) applyIngressYAML(ctx context.Context, ns, yamlText string) error {
	obj := &networkingv1.Ingress{}
	if err := yaml.Unmarshal([]byte(yamlText), obj); err != nil {
		return fmt.Errorf("parse Ingress: %w", err)
	}
	if strings.TrimSpace(obj.Name) == "" {
		return fmt.Errorf("Ingress metadata.name is required")
	}
	if strings.TrimSpace(obj.Namespace) == "" {
		obj.Namespace = ns
	}
	existing, err := c.client.NetworkingV1().Ingresses(obj.Namespace).Get(ctx, obj.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, err = c.client.NetworkingV1().Ingresses(obj.Namespace).Create(ctx, obj, metav1.CreateOptions{})
		return err
	}
	if err != nil {
		return err
	}
	obj.ResourceVersion = existing.ResourceVersion
	_, err = c.client.NetworkingV1().Ingresses(obj.Namespace).Update(ctx, obj, metav1.UpdateOptions{})
	return err
}

// applyDeploymentYAML 单元清单为准时的 Deployment 应用：整份 spec 覆盖，同时保留 ResourceVersion。
// 镜像 / 副本 / 策略 / 应用配置挂载仍通过 depOpts 打补丁，保证与创建路径同一套语义。
func (c *Client) applyDeploymentYAML(ctx context.Context, ns, yamlText string, depOpts *DeploymentApplyOptions) error {
	dep, err := parseDeploymentManifest(yamlText)
	if err != nil {
		return err
	}
	opts := DeploymentApplyOptions{}
	if depOpts != nil {
		opts = *depOpts
	}
	if strings.TrimSpace(opts.Namespace) == "" {
		opts.Namespace = ns
	}
	applyCreateDeploymentPatches(dep, opts)
	if strings.TrimSpace(dep.Namespace) == "" {
		dep.Namespace = opts.Namespace
	}
	existing, err := c.client.AppsV1().Deployments(dep.Namespace).Get(ctx, dep.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, err = c.client.AppsV1().Deployments(dep.Namespace).Create(ctx, dep, metav1.CreateOptions{})
		return err
	}
	if err != nil {
		return err
	}
	dep.ResourceVersion = existing.ResourceVersion
	_, err = c.client.AppsV1().Deployments(dep.Namespace).Update(ctx, dep, metav1.UpdateOptions{})
	return err
}

func (c *Client) applyStatefulSetYAML(ctx context.Context, ns, yamlText string) error {
	sts := &appsv1.StatefulSet{}
	if err := yaml.Unmarshal([]byte(yamlText), sts); err != nil {
		return fmt.Errorf("parse StatefulSet: %w", err)
	}
	if strings.TrimSpace(sts.Name) == "" {
		return fmt.Errorf("StatefulSet metadata.name is required")
	}
	if strings.TrimSpace(sts.Namespace) == "" {
		sts.Namespace = ns
	}
	existing, err := c.client.AppsV1().StatefulSets(sts.Namespace).Get(ctx, sts.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, err = c.client.AppsV1().StatefulSets(sts.Namespace).Create(ctx, sts, metav1.CreateOptions{})
		return err
	}
	if err != nil {
		return err
	}
	sts.ResourceVersion = existing.ResourceVersion
	_, err = c.client.AppsV1().StatefulSets(sts.Namespace).Update(ctx, sts, metav1.UpdateOptions{})
	return err
}

// manifestNamespace 取清单里的 metadata.namespace；为空时回落到 fallback。
func manifestNamespace(yamlText, fallback string) string {
	var head struct {
		Metadata struct {
			Namespace string `json:"namespace"`
		} `json:"metadata"`
	}
	if err := yaml.Unmarshal([]byte(yamlText), &head); err != nil {
		return fallback
	}
	if ns := strings.TrimSpace(head.Metadata.Namespace); ns != "" {
		return ns
	}
	return fallback
}

// applyServiceAccountYAML 幂等下发 ServiceAccount ✓（命名空间级）。
func (c *Client) applyServiceAccountYAML(ctx context.Context, ns, yamlText string) error {
	obj := &corev1.ServiceAccount{}
	if err := yaml.Unmarshal([]byte(yamlText), obj); err != nil {
		return fmt.Errorf("parse serviceaccount: %w", err)
	}
	if obj.Namespace == "" {
		obj.Namespace = ns
	}
	cur, err := c.client.CoreV1().ServiceAccounts(obj.Namespace).Get(ctx, obj.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, err = c.client.CoreV1().ServiceAccounts(obj.Namespace).Create(ctx, obj, metav1.CreateOptions{})
		return err
	}
	if err != nil {
		return err
	}
	cur.Labels, cur.Annotations = obj.Labels, obj.Annotations
	_, err = c.client.CoreV1().ServiceAccounts(obj.Namespace).Update(ctx, cur, metav1.UpdateOptions{})
	return err
}

// applyClusterRoleYAML 幂等下发 ClusterRole ✓（集群级，无命名空间）。
func (c *Client) applyClusterRoleYAML(ctx context.Context, yamlText string) error {
	obj := &rbacv1.ClusterRole{}
	if err := yaml.Unmarshal([]byte(yamlText), obj); err != nil {
		return fmt.Errorf("parse clusterrole: %w", err)
	}
	cur, err := c.client.RbacV1().ClusterRoles().Get(ctx, obj.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, err = c.client.RbacV1().ClusterRoles().Create(ctx, obj, metav1.CreateOptions{})
		return err
	}
	if err != nil {
		return err
	}
	cur.Rules, cur.Labels, cur.Annotations = obj.Rules, obj.Labels, obj.Annotations
	_, err = c.client.RbacV1().ClusterRoles().Update(ctx, cur, metav1.UpdateOptions{})
	return err
}

// applyClusterRoleBindingYAML 幂等下发 ClusterRoleBinding ✓。
func (c *Client) applyClusterRoleBindingYAML(ctx context.Context, yamlText string) error {
	obj := &rbacv1.ClusterRoleBinding{}
	if err := yaml.Unmarshal([]byte(yamlText), obj); err != nil {
		return fmt.Errorf("parse clusterrolebinding: %w", err)
	}
	cur, err := c.client.RbacV1().ClusterRoleBindings().Get(ctx, obj.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, err = c.client.RbacV1().ClusterRoleBindings().Create(ctx, obj, metav1.CreateOptions{})
		return err
	}
	if err != nil {
		return err
	}
	cur.RoleRef, cur.Subjects, cur.Labels, cur.Annotations = obj.RoleRef, obj.Subjects, obj.Labels, obj.Annotations
	_, err = c.client.RbacV1().ClusterRoleBindings().Update(ctx, cur, metav1.UpdateOptions{})
	return err
}
