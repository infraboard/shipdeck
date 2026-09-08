package job

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// CategoryNode 一级分类 + 可选二级预置（插件市场货架树）。
type CategoryNode struct {
	Value       string           `json:"value" description:"值"`
	Label       string           `json:"label" description:"标签文案"`
	Description string           `json:"description,omitempty" description:"描述"`
	Hint        string           `json:"hint,omitempty" description:"提示"`
	Children    []*CatalogOption `json:"children,omitempty" description:"子节点"`
}

// EnumCatalog Job 状态 / 用途 / 能力分类等字典。
// 注意：GET /job/catalog 已用于 Runner 参数目录，本结构走 GET /job/enum-catalog。
type EnumCatalog struct {
	Statuses          []*CatalogOption    `json:"statuses" description:"状态枚举"`
	Purposes          []*CatalogOption    `json:"purposes" description:"purposes"`
	Categories        []*CategoryNode     `json:"categories" description:"产品细分"`
	StatusTransitions map[string][]string `json:"status_transitions" description:"status transitions"`
	ParamValueTypes   []*CatalogOption    `json:"param_value_types" description:"param value types"`
	OnFailurePolicies []*CatalogOption    `json:"on_failure_policies" description:"on failure policies"`
}

func categoryNode(value CATEGORY, label, hint string, children ...*CatalogOption) *CategoryNode {
	return &CategoryNode{
		Value:    string(value),
		Label:    label,
		Hint:     hint,
		Children: children,
	}
}

// DefaultEnumCatalog 返回 Job 枚举字典。
func DefaultEnumCatalog() *EnumCatalog {
	transitions := make(map[string][]string, len(AllowedStatusTransitions))
	for from, tos := range AllowedStatusTransitions {
		next := make([]string, 0, len(tos))
		for _, t := range tos {
			next = append(next, string(t))
		}
		transitions[string(from)] = next
	}

	return &EnumCatalog{
		Statuses: []*CatalogOption{
			catalog.Opt(string(STATUS_DRAFT), "草案"),
			catalog.Opt(string(STATUS_PUBLISHED), "已发布"),
			catalog.Opt(string(STATUS_DEPRECATED), "已废弃"),
		},
		Purposes: []*CatalogOption{
			catalog.Opt(string(PURPOSE_GENERAL), "通用", catalog.Hint("未限定具体场景")),
			catalog.Opt(string(PURPOSE_PIPELINE), "流水线", catalog.Hint("作为流水线步骤复用")),
			catalog.Opt(string(PURPOSE_BLUEPRINT), "蓝图", catalog.Hint("蓝图场景编排使用")),
			catalog.Opt(string(PURPOSE_SECRET_ROTATION), "密钥轮转", catalog.Hint("Secret 自动轮转任务")),
			catalog.Opt(string(PURPOSE_CRON), "定时任务", catalog.Hint("定时调度触发执行")),
		},
		Categories: []*CategoryNode{
			categoryNode(CATEGORY_SOURCE, "源码", "仓库克隆、依赖拉取、代码检出"),
			categoryNode(CATEGORY_ARTIFACT, "制品准备", "制品下载、镜像拉取、发布物准备"),
			categoryNode(CATEGORY_BUILD, "构建", "编译、镜像构建、打包",
				catalog.Opt("go", "Go"),
				catalog.Opt("java", "Java"),
				catalog.Opt("node", "Node.js"),
				catalog.Opt("python", "Python"),
				catalog.Opt("image", "镜像构建"),
				catalog.Opt("other", "其他"),
			),
			categoryNode(CATEGORY_TEST, "测试", "单测、集成测、质量门禁",
				catalog.Opt("unit", "单元测试"),
				catalog.Opt("integration", "集成测试"),
				catalog.Opt("e2e", "端到端"),
				catalog.Opt("code_quality", "代码质量"),
				catalog.Opt("other", "其他"),
			),
			categoryNode(CATEGORY_SECURITY, "安全", "扫描、签名、合规检查",
				catalog.Opt("sast", "SAST"),
				catalog.Opt("sca", "SCA"),
				catalog.Opt("image_scan", "镜像扫描"),
				catalog.Opt("other", "其他"),
			),
			categoryNode(CATEGORY_DEPLOY, "部署发布", "发布、回滚、环境变更",
				catalog.Opt("vm", "虚拟机"),
				catalog.Opt("container", "容器"),
				catalog.Opt("k8s", "Kubernetes"),
				catalog.Opt("serverless", "Serverless"),
				catalog.Opt("other", "其他"),
			),
			categoryNode(CATEGORY_NOTIFY, "通知", "IM / 邮件 / 工单回调"),
			categoryNode(CATEGORY_OPS, "运维与治理", "轮转、清理、同步、巡检"),
			categoryNode(CATEGORY_UTILITY, "通用工具", "脚本、等待、条件、杂项"),
			categoryNode(CATEGORY_OTHER, "其他", "未归类兜底"),
		},
		StatusTransitions: transitions,
		ParamValueTypes: []*CatalogOption{
			catalog.Opt(string(PARAM_VALUE_TYPE_TEXT), "文本"),
			catalog.Opt(string(PARAM_VALUE_TYPE_BOOLEAN), "布尔"),
			catalog.Opt(string(PARAM_VALUE_TYPE_ENUM), "枚举"),
			catalog.Opt(string(PARAM_VALUE_TYPE_JSON), "JSON"),
			catalog.Opt(string(PARAM_VALUE_TYPE_SECRET), "密钥"),
		},
		OnFailurePolicies: []*CatalogOption{
			catalog.Opt("block", "阻断", catalog.Hint("失败后中断主路径；Pipeline 终态由 DAG 流向决定")),
			catalog.Opt("continue", "继续", catalog.Hint("失败记为忽略执行，下游照常推进")),
			catalog.Opt("pause", "暂停审核", catalog.Hint("失败后进入待审核，人工放行/重试/终止")),
		},
	}
}

// CategoryLabelOf 一级分类展示名。
func CategoryLabelOf(value string) string {
	cat := string(NormalizeCategory(CATEGORY(value)))
	for _, c := range DefaultEnumCatalog().Categories {
		if c != nil && c.Value == cat {
			return c.Label
		}
	}
	if value != "" {
		return value
	}
	return "通用工具"
}

// SubcategoryLabelOf 在指定一级下查找二级展示名；未命中返回原值。
func SubcategoryLabelOf(category, subcategory string) string {
	sub := NormalizeSubcategory(subcategory)
	if sub == "" {
		return ""
	}
	cat := string(NormalizeCategory(CATEGORY(category)))
	for _, c := range DefaultEnumCatalog().Categories {
		if c == nil || c.Value != cat {
			continue
		}
		for _, ch := range c.Children {
			if ch != nil && ch.Value == sub {
				return ch.Label
			}
		}
	}
	return sub
}
