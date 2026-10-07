package kube

import (
	"fmt"
	"strings"

	"sigs.k8s.io/yaml"
)

// WorkloadName 从一组清单里取出工作负载的 metadata.name 与第一个容器名。
//
// 为什么这件事必须由清单决定：Deployment 打补丁时会把 Pod 模板标签改写为
// `app.kubernetes.io/name=<部署名>`，而同一份清单里 Service 的 selector 用的正是这个标签。
// 一旦「平台认定的部署名」与「清单里的部署名」不一致，Service 就会选不到 Pod ——
// 表现为部署成功、Pod Running、但访问不通，且没有任何报错。
func WorkloadName(docs []WorkloadManifestDoc) (deploymentName, containerName string, err error) {
	for _, doc := range docs {
		switch NormalizeManifestKind(doc.Kind) {
		case ManifestKindDeployment, ManifestKindStatefulSet:
		default:
			continue
		}
		var head struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Spec struct {
				Template struct {
					Spec struct {
						Containers []struct {
							Name string `json:"name"`
						} `json:"containers"`
					} `json:"spec"`
				} `json:"template"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal([]byte(doc.YAML), &head); err != nil {
			return "", "", fmt.Errorf("解析 %s 清单: %w", doc.Kind, err)
		}
		name := strings.TrimSpace(head.Metadata.Name)
		if name == "" {
			return "", "", fmt.Errorf("%s 清单缺少 metadata.name", doc.Kind)
		}
		cn := ""
		if cs := head.Spec.Template.Spec.Containers; len(cs) > 0 {
			cn = strings.TrimSpace(cs[0].Name)
		}
		return name, cn, nil
	}
	return "", "", fmt.Errorf("清单里没有 Deployment / StatefulSet")
}

// ServiceSelectorsMatchWorkload 检查清单内 Service 的 selector 是否与工作负载名一致。
//
// 返回不一致的 Service 名列表（空表示一致）。用于在「保存清单」时就把这类问题拦在前面，
// 而不是等部署完发现访问不通。
func ServiceSelectorsMatchWorkload(docs []WorkloadManifestDoc, workloadName string) ([]string, error) {
	workloadName = strings.TrimSpace(workloadName)
	if workloadName == "" {
		return nil, nil
	}
	var bad []string
	for _, doc := range docs {
		if NormalizeManifestKind(doc.Kind) != ManifestKindService {
			continue
		}
		var svc struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Spec struct {
				Selector map[string]string `json:"selector"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal([]byte(doc.YAML), &svc); err != nil {
			return nil, fmt.Errorf("解析 Service 清单: %w", err)
		}
		for k, v := range svc.Spec.Selector {
			// 只校验平台会改写的那类标签；其他选择器标签（如自定义 app）不强制一致。
			if k != "app.kubernetes.io/name" && k != "app" {
				continue
			}
			if strings.TrimSpace(v) != workloadName {
				bad = append(bad, fmt.Sprintf("%s(selector %s=%s)", svc.Metadata.Name, k, v))
				break
			}
		}
	}
	return bad, nil
}

// ServiceNames 取出清单里所有 Service 的 metadata.name（按出现顺序）。
//
// 用途：系统组件登记设施时，不能假设"Service 一定叫某个固定名字"，
// 也不该假设"最后一步就是入口" —— 应当从清单里读出来。
func ServiceNames(docs []WorkloadManifestDoc) ([]string, error) {
	var out []string
	for _, doc := range docs {
		if NormalizeManifestKind(doc.Kind) != ManifestKindService {
			continue
		}
		var head struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
		}
		if err := yaml.Unmarshal([]byte(doc.YAML), &head); err != nil {
			return nil, fmt.Errorf("解析 Service 清单: %w", err)
		}
		if name := strings.TrimSpace(head.Metadata.Name); name != "" {
			out = append(out, name)
		}
	}
	return out, nil
}

// WorkloadReplicas 取清单里工作负载声明的副本数；未声明时返回 ok=false。
//
// 用途：平台记账（单元期望副本）必须与清单一致 —— 否则会出现
// 「清单写 replicas: 1，平台记 0，最后把 Deployment 打成 0 副本」这类静默不一致。
func WorkloadReplicas(docs []WorkloadManifestDoc) (int32, bool, error) {
	for _, doc := range docs {
		switch NormalizeManifestKind(doc.Kind) {
		case ManifestKindDeployment, ManifestKindStatefulSet:
		default:
			continue
		}
		var head struct {
			Spec struct {
				Replicas *int32 `json:"replicas"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal([]byte(doc.YAML), &head); err != nil {
			return 0, false, fmt.Errorf("解析 %s 副本数: %w", doc.Kind, err)
		}
		if head.Spec.Replicas == nil {
			return 0, false, nil
		}
		return *head.Spec.Replicas, true, nil
	}
	return 0, false, nil
}

// ServiceType 取清单里第一个 Service 的 type（未声明时按 k8s 默认 ClusterIP）。
func ServiceType(docs []WorkloadManifestDoc) (string, bool, error) {
	for _, doc := range docs {
		if NormalizeManifestKind(doc.Kind) != ManifestKindService {
			continue
		}
		var head struct {
			Spec struct {
				Type string `json:"type"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal([]byte(doc.YAML), &head); err != nil {
			return "", false, fmt.Errorf("解析 Service 类型: %w", err)
		}
		t := strings.TrimSpace(head.Spec.Type)
		if t == "" {
			t = "ClusterIP"
		}
		return t, true, nil
	}
	return "", false, nil
}
