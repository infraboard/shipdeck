package deploytemplate

import (
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

// CatalogResponse GET /deploy_template/catalog
type CatalogResponse struct {
	Platforms      []*catalog.Option `json:"platforms" description:"平台枚举"`
	Kinds          []*catalog.Option `json:"kinds" description:"模板类型列表"` // 全部形态，带 group=platform
	Scopes         []*catalog.Option `json:"scopes" description:"范围枚举"`
	ContentFormats []*catalog.Option `json:"content_formats" description:"内容格式枚举"`
	Variables      []VariableDoc     `json:"variables" description:"变量列表"`
	Starters       []StarterMeta     `json:"starters" description:"起步模版列表"`
}

type VariableDoc struct {
	Path        string `json:"path" description:"路径"`
	Group       string `json:"group" description:"group"`
	Label       string `json:"label" description:"label"`
	Description string `json:"description,omitempty" description:"描述"`
	Example     string `json:"example,omitempty" description:"example"`
}

func BuildCatalog() (*CatalogResponse, error) {
	starters, err := loadStarters()
	if err != nil {
		starters = nil
	}
	return &CatalogResponse{
		Platforms:      PlatformOptions(),
		Kinds:          AllKindOptions(),
		Scopes:         ScopeOptions(),
		ContentFormats: ContentFormatOptions(),
		Variables:      builtinVariableDocs(),
		Starters:       starters,
	}, nil
}

func builtinVariableDocs() []VariableDoc {
	return []VariableDoc{
		{Path: ".Service.Name", Group: "Service", Label: "服务名（部署主体）", Description: "应用下的可独立构建/部署单元，如 devops-server", Example: "devops-server"},
		{Path: ".Service.Id", Group: "Service", Label: "服务 Id", Description: "服务唯一标识"},
		{Path: ".Service.DisplayName", Group: "Service", Label: "服务展示名"},
		{Path: ".Service.Language", Group: "Service", Label: "语言", Example: "go"},
		{Path: ".Service.TechStack", Group: "Service", Label: "技术栈", Example: "mcube"},
		{Path: ".App.Name", Group: "App", Label: "应用名（归属）", Description: "一个应用可包含多个服务；用于分组/归属标注，非 K8s 工作负载名", Example: "devops-platform"},
		{Path: ".App.Id", Group: "App", Label: "应用 Id", Description: "应用唯一标识"},
		{Path: ".App.DisplayName", Group: "App", Label: "应用展示名", Description: "应用对外展示名称"},
		{Path: ".Env.Name", Group: "Env", Label: "环境代码名", Example: "prod"},
		{Path: ".Env.DisplayName", Group: "Env", Label: "环境展示名"},
		{Path: ".Env.Type", Group: "Env", Label: "环境类型", Example: "prod"},
		{Path: ".Env.Region", Group: "Env", Label: "地域"},
		{Path: ".Unit.Name", Group: "Unit", Label: "部署单元名"},
		{Path: ".Unit.Platform", Group: "Unit", Label: "部署类型"},
		{Path: ".Unit.Kind", Group: "Unit", Label: "形态"},
		{Path: ".Target.K8sNamespace", Group: "Target", Label: "K8s Namespace"},
		{Path: ".Target.FacilityPool", Group: "Target", Label: "同构调度池"},
		{Path: ".Target.FacilityRef", Group: "Target", Label: "公共设施 Id"},
		{Path: ".Target.HostGroupId", Group: "Target", Label: "主机组 Id"},
		{Path: ".Target.Region", Group: "Target", Label: "云区域"},
		{Path: ".Workload.ArtifactRef", Group: "Workload", Label: "制品引用"},
		{Path: ".Workload.ArtifactTag", Group: "Workload", Label: "制品版本"},
		{Path: ".Workload.Image", Group: "Workload", Label: "完整镜像"},
		{Path: ".Workload.Replicas", Group: "Workload", Label: "副本数"},
		{Path: ".Exposure.Port", Group: "Exposure", Label: "服务端口"},
		{Path: ".Exposure.TargetPort", Group: "Exposure", Label: "容器端口"},
		{Path: ".Params.<name>", Group: "Params", Label: "模版参数"},
		{Path: ".Secrets.<key>.Id", Group: "Secrets", Label: "Secret Id"},
		{Path: ".Secrets.<key>.Name", Group: "Secrets", Label: "Secret 名"},
		{Path: ".Secrets.<key>.Value", Group: "Secrets", Label: "Secret 值（仅渲染；展示脱敏）"},
		{Path: ".Secrets.<key>.Metadata.<name>", Group: "Secrets", Label: "Secret metadata 字段"},
	}
}
