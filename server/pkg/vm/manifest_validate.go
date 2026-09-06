package vm

import (
	"fmt"
	"strings"

	"sigs.k8s.io/yaml"
)

// ManifestDoc 单份 VM 部署文档。
type ManifestDoc struct {
	Kind string
	YAML string
}

// ManifestValidationError 校验错误。
type ManifestValidationError struct {
	DocKind string `json:"doc_kind" description:"doc kind"`
	Message string `json:"message" description:"说明信息"`
}

// ManifestValidateResult 静态校验结果。
type ManifestValidateResult struct {
	OK          bool
	DryRunLevel string
	Errors      []ManifestValidationError
	Warnings    []string
}

// StaticValidateManifests 对 VmInstanceGroup YAML 执行静态校验。
func StaticValidateManifests(docs []ManifestDoc) (*ManifestValidateResult, error) {
	res := &ManifestValidateResult{OK: true, DryRunLevel: "static"}
	if len(docs) == 0 {
		res.OK = false
		res.Errors = append(res.Errors, ManifestValidationError{
			DocKind: "VmInstanceGroup",
			Message: "至少提供一份实例组文档",
		})
		return res, nil
	}
	for _, doc := range docs {
		kind := strings.ToLower(strings.TrimSpace(doc.Kind))
		yamlText := strings.TrimSpace(doc.YAML)
		if kind == "" {
			if inferred, err := inferManifestKind(yamlText); err == nil {
				kind = strings.ToLower(inferred)
			}
		}
		switch kind {
		case "vminstancegroup", "vm_instance_group", "instance_group", "":
			if err := validateVmInstanceGroupYAML(yamlText); err != nil {
				res.OK = false
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "VmInstanceGroup",
					Message: err.Error(),
				})
			}
		default:
			res.Warnings = append(res.Warnings, fmt.Sprintf("暂不支持校验的文档类型: %s", doc.Kind))
		}
	}
	return res, nil
}

func validateVmInstanceGroupYAML(content string) error {
	doc, err := parseVmInstanceGroupManifest(content)
	if err != nil {
		return err
	}
	if strings.TrimSpace(doc.Metadata.Name) == "" {
		return fmt.Errorf("metadata.name 不能为空")
	}
	if doc.Spec.DesiredCount < 0 {
		return fmt.Errorf("spec.desired_count 不能为负数")
	}
	if strings.TrimSpace(doc.Spec.HostGroupID) == "" {
		return fmt.Errorf("spec.host_group_id 不能为空")
	}
	ref := strings.TrimSpace(doc.Spec.Artifact.Ref)
	if ref == "" {
		return fmt.Errorf("spec.artifact.ref 不能为空")
	}
	return nil
}

type vmInstanceGroupManifest struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind" description:"类型/形态"`
	Metadata   struct {
		Name string `json:"name" description:"名称"`
	} `json:"metadata"`
	Spec struct {
		DesiredCount int `json:"desired_count"`
		HostGroupID  string `json:"host_group_id" description:"host group Id"`
		Artifact     struct {
			Ref string `json:"ref"`
			Tag string `json:"tag"`
		} `json:"artifact"`
		Healthcheck struct {
			Type string `json:"type"`
			Port int    `json:"port"`
		} `json:"healthcheck"`
	} `json:"spec"`
}

func parseVmInstanceGroupManifest(content string) (*vmInstanceGroupManifest, error) {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return nil, fmt.Errorf("实例组 manifest 不能为空")
	}
	doc := &vmInstanceGroupManifest{}
	if err := yaml.Unmarshal([]byte(raw), doc); err != nil {
		return nil, fmt.Errorf("解析实例组 manifest: %w", err)
	}
	if doc.APIVersion == "" {
		doc.APIVersion = "mdeploy.devops/v1"
	}
	if doc.Kind == "" {
		doc.Kind = "VmInstanceGroup"
	}
	return doc, nil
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

// EnsureVmInstanceGroup 解析 VmInstanceGroup YAML。
func EnsureVmInstanceGroup(content string) (*vmInstanceGroupManifest, error) {
	return parseVmInstanceGroupManifest(content)
}
