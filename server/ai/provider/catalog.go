package provider

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// Catalog 枚举选项（空间 mode / 厂商场景）；前端禁止再写死 OPTIONS。
type Catalog struct {
	SpaceLLMModes []catalog.Option `json:"space_llm_modes"`
	VendorPresets []VendorPreset   `json:"vendor_presets" description:"常用厂商场景：地址 + 推荐模型 + 文档"`
}

// VendorPreset 一条可一键填入的厂商出口模板。
type VendorPreset struct {
	ID           string            `json:"id"`
	Label        string            `json:"label"`
	Description  string            `json:"description,omitempty"`
	Badge        string            `json:"badge,omitempty"`
	Color        string            `json:"color,omitempty"`
	BaseURL      string            `json:"base_url"`
	DocsURL      string            `json:"docs_url,omitempty"`
	DocsLabel    string            `json:"docs_label,omitempty"`
	DefaultModel string            `json:"default_model,omitempty"`
	Models       []*catalog.Option `json:"models"`
}

// BuildCatalog 同源常量。
func BuildCatalog() *Catalog {
	return &Catalog{
		SpaceLLMModes: []catalog.Option{
			{
				Value:       SpaceLLMModePlatformDefault,
				Label:       "平台默认",
				Description: "跟随平台「模型接入」中的默认项；无目录则用启动配置",
			},
			{
				Value:       SpaceLLMModeProviderRef,
				Label:       "选用平台模型",
				Description: "从平台已接入的模型里选一条（不必自己填地址/密钥）",
			},
			{
				Value:       SpaceLLMModeCustom,
				Label:       "自定义",
				Description: "本空间自填服务地址、模型名与 Secret Id；留空字段仍继承平台",
			},
		},
		VendorPresets: []VendorPreset{
			{
				ID:           "deepseek",
				Label:        "DeepSeek",
				Description:  "官方 OpenAI 兼容端点，适合页内助手联调。",
				Badge:        "常用",
				Color:        "arcoblue",
				BaseURL:      "https://api.deepseek.com",
				DocsURL:      "https://api-docs.deepseek.com/zh-cn/quick_start/pricing",
				DocsLabel:    "DeepSeek 模型与价格",
				DefaultModel: "deepseek-v4-flash",
				Models: []*catalog.Option{
					catalog.Opt("deepseek-v4-flash", "V4 Flash（推荐）",
						catalog.Desc("默认思考模式；页内助手首选。上下文 1M。"),
						catalog.Group("recommended")),
					catalog.Opt("deepseek-v4-pro", "V4 Pro",
						catalog.Desc("更强推理；单价高于 Flash。")),
					catalog.Opt("deepseek-v4-flash-vision-exp", "V4 Flash Vision（实验）",
						catalog.Desc("图像理解实验模型；页内助手一般不需要。")),
				},
			},
			{
				ID:           "qwen",
				Label:        "通义兼容",
				Description:  "DashScope OpenAI 兼容模式。",
				BaseURL:      "https://dashscope.aliyuncs.com/compatible-mode",
				DocsURL:      "https://help.aliyun.com/zh/model-studio/getting-started/models",
				DocsLabel:    "通义模型列表",
				DefaultModel: "qwen-plus",
				Models: []*catalog.Option{
					catalog.Opt("qwen-plus", "qwen-plus（推荐）",
						catalog.Desc("效果与成本均衡，适合页内助手。"),
						catalog.Group("recommended")),
					catalog.Opt("qwen-turbo", "qwen-turbo",
						catalog.Desc("更快更便宜，适合短问答。")),
					catalog.Opt("qwen-max", "qwen-max",
						catalog.Desc("更强效果，成本更高。")),
					catalog.Opt("qwen-long", "qwen-long",
						catalog.Desc("超长上下文场景。")),
				},
			},
			{
				ID:           "litellm",
				Label:        "LiteLLM / 网关",
				Description:  "内网网关统一多模型入口；模型名以网关登记为准。",
				Badge:        "政企",
				Color:        "orangered",
				BaseURL:      "https://litellm.internal",
				DocsURL:      "https://docs.litellm.ai/docs/providers/openai_compatible",
				DocsLabel:    "LiteLLM OpenAI 兼容说明",
				DefaultModel: "",
				Models:       []*catalog.Option{},
			},
		},
	}
}
