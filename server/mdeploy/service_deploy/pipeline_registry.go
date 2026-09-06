package servicedeploy

import (
	"fmt"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

const (
	// AnnotationPipelineTemplate 部署单元上可声明默认流水线模板 Id
	AnnotationPipelineTemplate = "mdeploy.io/pipeline_template_id"
	// AnnotationPipelineTemplateLegacy 兼容短键
	AnnotationPipelineTemplateLegacy = "pipeline_template_id"
)

// defaultPipelineTemplates 按 (platform, kind, strategy) 解析默认模板。
// 运维可在进程启动前通过 RegisterDefaultPipelineTemplate 注入，或写在 DeployUnit.Annotations。
var defaultPipelineTemplates = map[string]string{}

// RegisterDefaultPipelineTemplate 注册默认 Pipeline 模板（template id）。
func RegisterDefaultPipelineTemplate(platform deployunit.PLATFORM, kind deployunit.UNIT_KIND, strategy DEPLOY_STRATEGY, templateID string) {
	templateID = strings.TrimSpace(templateID)
	if templateID == "" {
		return
	}
	defaultPipelineTemplates[pipelineRegistryKey(platform, kind, strategy)] = templateID
}

func pipelineRegistryKey(platform deployunit.PLATFORM, kind deployunit.UNIT_KIND, strategy DEPLOY_STRATEGY) string {
	return fmt.Sprintf("%s/%s/%s", platform, kind, strategy)
}

// ResolvePipelineTemplateID 解析本次部署使用的模板 Id：
// 显式 PipelineId > Unit Annotation > 注册表 (platform, kind, strategy)。
func ResolvePipelineTemplateID(unit *deployunit.DeployUnit, strategy DEPLOY_STRATEGY, explicit string) string {
	if v := strings.TrimSpace(explicit); v != "" {
		return v
	}
	if unit != nil {
		if unit.Annotations != nil {
			if v := strings.TrimSpace(unit.Annotations[AnnotationPipelineTemplate]); v != "" {
				return v
			}
			if v := strings.TrimSpace(unit.Annotations[AnnotationPipelineTemplateLegacy]); v != "" {
				return v
			}
		}
		if v := strings.TrimSpace(defaultPipelineTemplates[pipelineRegistryKey(unit.Platform, unit.Kind, strategy)]); v != "" {
			return v
		}
		// 回退：同平台+形态、策略通配
		if v := strings.TrimSpace(defaultPipelineTemplates[pipelineRegistryKey(unit.Platform, unit.Kind, "")]); v != "" {
			return v
		}
	}
	return ""
}
