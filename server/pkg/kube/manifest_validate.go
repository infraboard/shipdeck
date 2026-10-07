package kube

import (
	"context"
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/yaml"
)

// ManifestValidationError 单条校验错误。
type ManifestValidationError struct {
	DocKind string `json:"doc_kind,omitempty" description:"doc kind"`
	Field   string `json:"field,omitempty" description:"field"`
	Message string `json:"message" description:"说明信息"`
	Line    int    `json:"line,omitempty" description:"line"`
}

// ManifestValidateResult dry-run / 静态校验结果。
type ManifestValidateResult struct {
	OK               bool                      `json:"ok"`
	ClusterReachable bool                      `json:"cluster_reachable"`
	DryRunLevel      string                    `json:"dry_run_level"` // server | static | none
	Errors           []ManifestValidationError `json:"errors,omitempty"`
	Warnings         []string                  `json:"warnings,omitempty"`
}

// WorkloadManifestDoc 单份 YAML 文档。
type WorkloadManifestDoc struct {
	Kind string `json:"kind" description:"类型/形态"`
	YAML string `json:"yaml" description:"yaml"`
}

// DryRunManifests 对 Deployment / StatefulSet / Service / Ingress YAML 执行静态 + 集群 dry-run。
func (c *Client) DryRunManifests(ctx context.Context, namespace string, docs []WorkloadManifestDoc) (*ManifestValidateResult, error) {
	res := &ManifestValidateResult{DryRunLevel: "static"}
	if len(docs) == 0 {
		res.Errors = append(res.Errors, ManifestValidationError{Message: "至少提供一份配置文档"})
		return res, nil
	}

	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}

	for _, doc := range docs {
		kind := strings.TrimSpace(doc.Kind)
		yamlText := strings.TrimSpace(doc.YAML)
		if yamlText == "" {
			res.Errors = append(res.Errors, ManifestValidationError{
				DocKind: kind,
				Message: "YAML 内容不能为空",
			})
			continue
		}
		switch strings.ToLower(kind) {
		case "deployment", "":
			if err := validateDeploymentYAML(yamlText, ns); err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "Deployment",
					Message: err.Error(),
				})
			}
		case "statefulset":
			if err := validateStatefulSetYAML(yamlText, ns); err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "StatefulSet",
					Message: err.Error(),
				})
			}
		case "service":
			if err := validateServiceYAML(yamlText, ns); err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "Service",
					Message: err.Error(),
				})
			}
		case "ingress":
			if err := validateIngressYAML(yamlText, ns); err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "Ingress",
					Message: err.Error(),
				})
			}
		case "configmap":
			if err := validateConfigMapYAML(yamlText, ns); err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "ConfigMap",
					Message: err.Error(),
				})
			}
		case "secret":
			if err := validateSecretYAML(yamlText, ns); err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "Secret",
					Message: err.Error(),
				})
			}
		case "persistentvolumeclaim":
			if err := validatePersistentVolumeClaimYAML(yamlText, ns); err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "PersistentVolumeClaim",
					Message: err.Error(),
				})
			}
		default:
			if inferred, inferErr := inferManifestKind(yamlText); inferErr == nil && inferred != "" {
				res.Warnings = append(res.Warnings, fmt.Sprintf("文档类型 %q 将按 %s 校验", kind, inferred))
			} else {
				res.Warnings = append(res.Warnings, fmt.Sprintf("暂不支持 dry-run 的文档类型: %s", kind))
			}
		}
	}

	if len(res.Errors) > 0 {
		return res, nil
	}

	if c == nil || c.client == nil {
		res.Warnings = append(res.Warnings, "未连接目标集群，仅完成静态校验")
		res.OK = true
		res.DryRunLevel = "static"
		return res, nil
	}

	res.ClusterReachable = true
	res.DryRunLevel = "server"
	dryOpts := metav1.CreateOptions{DryRun: []string{metav1.DryRunAll}}

	for _, doc := range docs {
		kind := strings.ToLower(strings.TrimSpace(doc.Kind))
		yamlText := strings.TrimSpace(doc.YAML)
		if kind == "" {
			if inferred, err := inferManifestKind(yamlText); err == nil {
				kind = strings.ToLower(inferred)
			} else {
				kind = "deployment"
			}
		}
		switch kind {
		case "deployment":
			dep, err := parseDeploymentManifest(yamlText)
			if err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{DocKind: "Deployment", Message: err.Error()})
				continue
			}
			if strings.TrimSpace(dep.Namespace) == "" {
				dep.Namespace = ns
			}
			_, err = c.client.AppsV1().Deployments(dep.Namespace).Create(ctx, dep, dryOpts)
			if err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "Deployment",
					Message: fmt.Sprintf("集群校验失败: %v", err),
				})
			}
		case "statefulset":
			sts, err := parseStatefulSetManifest(yamlText)
			if err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{DocKind: "StatefulSet", Message: err.Error()})
				continue
			}
			if strings.TrimSpace(sts.Namespace) == "" {
				sts.Namespace = ns
			}
			_, err = c.client.AppsV1().StatefulSets(sts.Namespace).Create(ctx, sts, dryOpts)
			if err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "StatefulSet",
					Message: fmt.Sprintf("集群校验失败: %v", err),
				})
			}
		case "service":
			svc, err := parseServiceManifest(yamlText)
			if err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{DocKind: "Service", Message: err.Error()})
				continue
			}
			if strings.TrimSpace(svc.Namespace) == "" {
				svc.Namespace = ns
			}
			_, err = c.client.CoreV1().Services(svc.Namespace).Create(ctx, svc, dryOpts)
			if err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "Service",
					Message: fmt.Sprintf("集群校验失败: %v", err),
				})
			}
		case "ingress":
			ing, err := parseIngressManifest(yamlText)
			if err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{DocKind: "Ingress", Message: err.Error()})
				continue
			}
			if strings.TrimSpace(ing.Namespace) == "" {
				ing.Namespace = ns
			}
			_, err = c.client.NetworkingV1().Ingresses(ing.Namespace).Create(ctx, ing, dryOpts)
			if err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "Ingress",
					Message: fmt.Sprintf("集群校验失败: %v", err),
				})
			}
		case "configmap":
			cm := &corev1.ConfigMap{}
			if err := yaml.Unmarshal([]byte(yamlText), cm); err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{DocKind: "ConfigMap", Message: err.Error()})
				continue
			}
			if strings.TrimSpace(cm.Namespace) == "" {
				cm.Namespace = ns
			}
			_, err := c.client.CoreV1().ConfigMaps(cm.Namespace).Create(ctx, cm, dryOpts)
			if err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "ConfigMap",
					Message: fmt.Sprintf("集群校验失败: %v", err),
				})
			}
		case "secret":
			sec := &corev1.Secret{}
			if err := yaml.Unmarshal([]byte(yamlText), sec); err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{DocKind: "Secret", Message: err.Error()})
				continue
			}
			if strings.TrimSpace(sec.Namespace) == "" {
				sec.Namespace = ns
			}
			_, err := c.client.CoreV1().Secrets(sec.Namespace).Create(ctx, sec, dryOpts)
			if err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "Secret",
					Message: fmt.Sprintf("集群校验失败: %v", err),
				})
			}
		case "persistentvolumeclaim":
			pvc := &corev1.PersistentVolumeClaim{}
			if err := yaml.Unmarshal([]byte(yamlText), pvc); err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{DocKind: "PersistentVolumeClaim", Message: err.Error()})
				continue
			}
			if strings.TrimSpace(pvc.Namespace) == "" {
				pvc.Namespace = ns
			}
			_, err := c.client.CoreV1().PersistentVolumeClaims(pvc.Namespace).Create(ctx, pvc, dryOpts)
			if err != nil {
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "PersistentVolumeClaim",
					Message: fmt.Sprintf("集群校验失败: %v", err),
				})
			}
		}
	}

	res.OK = len(res.Errors) == 0
	return res, nil
}

// StaticDryRunManifests 无集群客户端时的静态校验。
func StaticDryRunManifests(namespace string, docs []WorkloadManifestDoc) (*ManifestValidateResult, error) {
	return (&Client{}).DryRunManifests(context.Background(), namespace, docs)
}

func validateDeploymentYAML(content, defaultNS string) error {
	dep, err := parseDeploymentManifest(content)
	if err != nil {
		return err
	}
	if strings.TrimSpace(dep.Name) == "" {
		return fmt.Errorf("metadata.name 不能为空")
	}
	if dep.Spec.Selector == nil || len(dep.Spec.Selector.MatchLabels) == 0 {
		return fmt.Errorf("spec.selector.matchLabels 不能为空")
	}
	if len(dep.Spec.Template.Spec.Containers) == 0 {
		return fmt.Errorf("至少需要一个容器")
	}
	if strings.TrimSpace(dep.Namespace) == "" && strings.TrimSpace(defaultNS) == "" {
		return fmt.Errorf("namespace 不能为空")
	}
	return nil
}

func validateServiceYAML(content, defaultNS string) error {
	svc, err := parseServiceManifest(content)
	if err != nil {
		return err
	}
	if strings.TrimSpace(svc.Name) == "" {
		return fmt.Errorf("metadata.name 不能为空")
	}
	if strings.TrimSpace(svc.Namespace) == "" && strings.TrimSpace(defaultNS) == "" {
		return fmt.Errorf("namespace 不能为空")
	}
	return nil
}

func validateConfigMapYAML(content, defaultNS string) error {
	cm := &corev1.ConfigMap{}
	if err := yaml.Unmarshal([]byte(strings.TrimSpace(content)), cm); err != nil {
		return fmt.Errorf("解析 ConfigMap 失败: %w", err)
	}
	if strings.TrimSpace(cm.Name) == "" {
		return fmt.Errorf("metadata.name 不能为空")
	}
	if strings.TrimSpace(cm.Namespace) == "" && strings.TrimSpace(defaultNS) == "" {
		return fmt.Errorf("namespace 不能为空")
	}
	return nil
}

func validateSecretYAML(content, defaultNS string) error {
	sec := &corev1.Secret{}
	if err := yaml.Unmarshal([]byte(strings.TrimSpace(content)), sec); err != nil {
		return fmt.Errorf("解析 Secret 失败: %w", err)
	}
	if strings.TrimSpace(sec.Name) == "" {
		return fmt.Errorf("metadata.name 不能为空")
	}
	if strings.TrimSpace(sec.Namespace) == "" && strings.TrimSpace(defaultNS) == "" {
		return fmt.Errorf("namespace 不能为空")
	}
	return nil
}

func validatePersistentVolumeClaimYAML(content, defaultNS string) error {
	pvc := &corev1.PersistentVolumeClaim{}
	if err := yaml.Unmarshal([]byte(strings.TrimSpace(content)), pvc); err != nil {
		return fmt.Errorf("解析 PersistentVolumeClaim 失败: %w", err)
	}
	if strings.TrimSpace(pvc.Name) == "" {
		return fmt.Errorf("metadata.name 不能为空")
	}
	if strings.TrimSpace(pvc.Namespace) == "" && strings.TrimSpace(defaultNS) == "" {
		return fmt.Errorf("namespace 不能为空")
	}
	return nil
}

func parseServiceManifest(content string) (*corev1.Service, error) {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return nil, fmt.Errorf("service manifest is empty")
	}
	svc := &corev1.Service{}
	if err := yaml.Unmarshal([]byte(raw), svc); err != nil {
		return nil, fmt.Errorf("parse service manifest: %w", err)
	}
	if strings.TrimSpace(svc.Name) == "" {
		return nil, fmt.Errorf("service metadata.name is required")
	}
	if svc.APIVersion == "" {
		svc.APIVersion = "v1"
	}
	if svc.Kind == "" {
		svc.Kind = "Service"
	}
	return svc, nil
}

// EnsureDeployment 解析 Deployment YAML。
func EnsureDeployment(content string) (*appsv1.Deployment, error) {
	return parseDeploymentManifest(content)
}

// EnsureService 解析 Service YAML。
func EnsureService(content string) (*corev1.Service, error) {
	return parseServiceManifest(content)
}

func validateStatefulSetYAML(content, defaultNS string) error {
	sts, err := parseStatefulSetManifest(content)
	if err != nil {
		return err
	}
	if strings.TrimSpace(sts.Name) == "" {
		return fmt.Errorf("metadata.name 不能为空")
	}
	if sts.Spec.Selector == nil || len(sts.Spec.Selector.MatchLabels) == 0 {
		return fmt.Errorf("spec.selector.matchLabels 不能为空")
	}
	if strings.TrimSpace(sts.Spec.ServiceName) == "" {
		return fmt.Errorf("spec.serviceName 不能为空")
	}
	if len(sts.Spec.Template.Spec.Containers) == 0 {
		return fmt.Errorf("至少需要一个容器")
	}
	if strings.TrimSpace(sts.Namespace) == "" && strings.TrimSpace(defaultNS) == "" {
		return fmt.Errorf("namespace 不能为空")
	}
	return nil
}

func validateIngressYAML(content, defaultNS string) error {
	ing, err := parseIngressManifest(content)
	if err != nil {
		return err
	}
	if strings.TrimSpace(ing.Name) == "" {
		return fmt.Errorf("metadata.name 不能为空")
	}
	if len(ing.Spec.Rules) == 0 {
		return fmt.Errorf("spec.rules 不能为空")
	}
	if strings.TrimSpace(ing.Namespace) == "" && strings.TrimSpace(defaultNS) == "" {
		return fmt.Errorf("namespace 不能为空")
	}
	return nil
}

func parseStatefulSetManifest(content string) (*appsv1.StatefulSet, error) {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return nil, fmt.Errorf("statefulset manifest is empty")
	}
	sts := &appsv1.StatefulSet{}
	if err := yaml.Unmarshal([]byte(raw), sts); err != nil {
		return nil, fmt.Errorf("parse statefulset manifest: %w", err)
	}
	if sts.APIVersion == "" {
		sts.APIVersion = "apps/v1"
	}
	if sts.Kind == "" {
		sts.Kind = "StatefulSet"
	}
	return sts, nil
}

func parseIngressManifest(content string) (*networkingv1.Ingress, error) {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return nil, fmt.Errorf("ingress manifest is empty")
	}
	ing := &networkingv1.Ingress{}
	if err := yaml.Unmarshal([]byte(raw), ing); err != nil {
		return nil, fmt.Errorf("parse ingress manifest: %w", err)
	}
	if ing.APIVersion == "" {
		ing.APIVersion = "networking.k8s.io/v1"
	}
	if ing.Kind == "" {
		ing.Kind = "Ingress"
	}
	return ing, nil
}

func inferManifestKind(content string) (string, error) {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return "", fmt.Errorf("empty")
	}
	meta := struct {
		Kind string `json:"kind" description:"类型/形态"`
	}{}
	if err := yaml.Unmarshal([]byte(raw), &meta); err != nil {
		return "", err
	}
	return strings.TrimSpace(meta.Kind), nil
}

// EnsureStatefulSet 解析 StatefulSet YAML。
func EnsureStatefulSet(content string) (*appsv1.StatefulSet, error) {
	return parseStatefulSetManifest(content)
}
