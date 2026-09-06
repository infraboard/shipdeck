package awsmanifest

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ManifestDoc 单份 AWS 部署文档（JSON 正文存在 YAML 字段以复用 API）。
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

// StaticValidateManifests 对 AwsLambda / AwsCfnStack JSON 执行静态校验。
func StaticValidateManifests(docs []ManifestDoc) (*ManifestValidateResult, error) {
	res := &ManifestValidateResult{OK: true, DryRunLevel: "static"}
	if len(docs) == 0 {
		res.OK = false
		res.Errors = append(res.Errors, ManifestValidationError{
			DocKind: "AwsManifest",
			Message: "至少提供一份部署文档",
		})
		return res, nil
	}
	for _, doc := range docs {
		kind := strings.ToLower(strings.TrimSpace(doc.Kind))
		body := strings.TrimSpace(doc.YAML)
		if kind == "" {
			if inferred, err := inferManifestKind(body); err == nil {
				kind = strings.ToLower(inferred)
			}
		}
		switch kind {
		case "awslambda", "aws_lambda", "lambda", "":
			if err := validateAwsLambdaJSON(body); err != nil {
				res.OK = false
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "AwsLambda",
					Message: err.Error(),
				})
			}
		case "awscfnstack", "aws_cfn_stack", "cfnstack", "cfn_stack", "cloudformation":
			if err := validateAwsCfnStackJSON(body); err != nil {
				res.OK = false
				res.Errors = append(res.Errors, ManifestValidationError{
					DocKind: "AwsCfnStack",
					Message: err.Error(),
				})
			}
		default:
			res.Warnings = append(res.Warnings, fmt.Sprintf("暂不支持校验的文档类型: %s", doc.Kind))
		}
	}
	return res, nil
}

func validateAwsLambdaJSON(content string) error {
	doc, err := parseAwsLambdaManifest(content)
	if err != nil {
		return err
	}
	if strings.TrimSpace(doc.Metadata.Name) == "" {
		return fmt.Errorf("metadata.name 不能为空")
	}
	if strings.TrimSpace(doc.Spec.FunctionName) == "" {
		return fmt.Errorf("spec.function_name 不能为空")
	}
	if strings.TrimSpace(doc.Spec.Runtime) == "" {
		return fmt.Errorf("spec.runtime 不能为空")
	}
	if strings.TrimSpace(doc.Spec.Handler) == "" {
		return fmt.Errorf("spec.handler 不能为空")
	}
	if doc.Spec.MemorySize <= 0 {
		return fmt.Errorf("spec.memory_size 必须大于 0")
	}
	if doc.Spec.Timeout <= 0 {
		return fmt.Errorf("spec.timeout 必须大于 0")
	}
	if strings.TrimSpace(doc.Spec.Region) == "" {
		return fmt.Errorf("spec.region 不能为空")
	}
	return nil
}

func validateAwsCfnStackJSON(content string) error {
	doc, err := parseAwsCfnStackManifest(content)
	if err != nil {
		return err
	}
	if strings.TrimSpace(doc.Metadata.Name) == "" {
		return fmt.Errorf("metadata.name 不能为空")
	}
	if strings.TrimSpace(doc.Spec.StackName) == "" {
		return fmt.Errorf("spec.stack_name 不能为空")
	}
	if strings.TrimSpace(doc.Spec.Region) == "" {
		return fmt.Errorf("spec.region 不能为空")
	}
	if strings.TrimSpace(doc.Spec.TemplateURL) == "" {
		return fmt.Errorf("spec.template_url 不能为空")
	}
	return nil
}

type awsLambdaManifest struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind" description:"类型/形态"`
	Metadata   struct {
		Name string `json:"name" description:"名称"`
	} `json:"metadata"`
	Spec struct {
		FunctionName string `json:"function_name"`
		Runtime      string `json:"runtime" description:"运行时信息"`
		Handler      string `json:"handler"`
		MemorySize   int    `json:"memory_size"`
		Timeout      int    `json:"timeout"`
		Region       string `json:"region"`
		AccountRef   string `json:"account_ref"`
		Artifact     struct {
			Ref string `json:"ref"`
			Tag string `json:"tag"`
		} `json:"artifact"`
	} `json:"spec"`
}

type awsCfnStackManifest struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind" description:"类型/形态"`
	Metadata   struct {
		Name string `json:"name" description:"名称"`
	} `json:"metadata"`
	Spec struct {
		StackName   string            `json:"stack_name"`
		Region      string            `json:"region"`
		AccountRef  string            `json:"account_ref"`
		TemplateURL string            `json:"template_url" description:"template URL"`
		Parameters  map[string]string `json:"parameters"`
	} `json:"spec"`
}

func parseAwsLambdaManifest(content string) (*awsLambdaManifest, error) {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return nil, fmt.Errorf("Lambda manifest 不能为空")
	}
	doc := &awsLambdaManifest{}
	if err := json.Unmarshal([]byte(raw), doc); err != nil {
		return nil, fmt.Errorf("解析 Lambda manifest: %w", err)
	}
	if doc.APIVersion == "" {
		doc.APIVersion = "mdeploy.devops/v1"
	}
	if doc.Kind == "" {
		doc.Kind = "AwsLambda"
	}
	return doc, nil
}

func parseAwsCfnStackManifest(content string) (*awsCfnStackManifest, error) {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return nil, fmt.Errorf("CloudFormation manifest 不能为空")
	}
	doc := &awsCfnStackManifest{}
	if err := json.Unmarshal([]byte(raw), doc); err != nil {
		return nil, fmt.Errorf("解析 CloudFormation manifest: %w", err)
	}
	if doc.APIVersion == "" {
		doc.APIVersion = "mdeploy.devops/v1"
	}
	if doc.Kind == "" {
		doc.Kind = "AwsCfnStack"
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
	if err := json.Unmarshal([]byte(raw), &meta); err != nil {
		return "", err
	}
	return strings.TrimSpace(meta.Kind), nil
}

// EnsureAwsLambda 解析 AwsLambda JSON。
func EnsureAwsLambda(content string) (*awsLambdaManifest, error) {
	return parseAwsLambdaManifest(content)
}

// EnsureAwsCfnStack 解析 AwsCfnStack JSON。
func EnsureAwsCfnStack(content string) (*awsCfnStackManifest, error) {
	return parseAwsCfnStackManifest(content)
}
