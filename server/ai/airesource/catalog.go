package airesource

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// ModuleCatalog 本模块字典（GET /ai_resource/catalog）。
type ModuleCatalog struct {
	Audiences  []*catalog.Option `json:"audiences"`
	Kinds      []*catalog.Option `json:"kinds"`
	Consumes   []*catalog.Option `json:"consumes"`
	Scopes     []*catalog.Option `json:"owner_scopes"`
	Bundles    []*catalog.Option `json:"bundles"`
	GrantHints []*catalog.Option `json:"grant_hints"`
	PinLayouts []PinLayout       `json:"pin_layouts"`
}

func DefaultModuleCatalog() *ModuleCatalog {
	return &ModuleCatalog{
		Audiences:  DefaultAudiences(),
		Kinds:      DefaultKinds(),
		Consumes:   DefaultConsumes(),
		Scopes:     DefaultOwnerScopes(),
		Bundles:    DefaultBundles(),
		GrantHints: DefaultGrantHints(),
		PinLayouts: DefaultPinLayouts(),
	}
}

func DefaultAudiences() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(AudienceAll, "全员", catalog.Desc("全项目都要遵守；新建空间覆盖默认项")),
		catalog.Opt(AudienceDev, "研发", catalog.Desc("开发规范 / 质量红线 / 改流水线定义")),
		catalog.Opt(AudienceTest, "测试", catalog.Desc("先看报告与门禁；核验批")),
		catalog.Opt(AudienceOps, "运维", catalog.Desc("发布与流量；高危等人批")),
	}
}

func DefaultKinds() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(KindStandard, "规范", catalog.Desc("钉到工作区的 rule；写代码时自动生效")),
		catalog.Opt(KindPlaybook, "提问手册", catalog.Desc("何时问 ShipDeck、何时回控制台"), catalog.Hint("默认现取")),
		catalog.Opt(KindSkill, "技能", catalog.Desc("按作业角色安装到工作区 skills 目录")),
		catalog.Opt(KindKnowledge, "运维知识", catalog.Desc("复用空间 Runbook，只读聚合，不在此表双写"), catalog.Hint("走运维知识页编辑")),
		catalog.Opt(KindMcpSnippet, "MCP 模板", catalog.Desc("额外 MCP 声明，无密钥；钉到 .shipdeck/mcp/，不覆盖用户接线文件")),
	}
}

func DefaultGrantHints() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt("needs_purpose=L2", "需要 L2", catalog.Desc("改流水线定义；只读 Key 请回控制台")),
		catalog.Opt("needs_purpose=L3", "需要 L3", catalog.Desc("切流量等高危；只读请回控制台")),
	}
}

func DefaultConsumes() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(ConsumeLive, "现取", catalog.Desc("每次会话检索，不写磁盘")),
		catalog.Opt(ConsumePin, "钉住", catalog.Desc("安装计划写入工作区；本机 Agent 按 path upsert")),
		catalog.Opt(ConsumeBoth, "现取且可钉", catalog.Desc("规范推荐")),
	}
}

func DefaultOwnerScopes() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(OwnerScopeRole, "角色基线", catalog.Desc("工种通用，平台可改；空间只读继承")),
		catalog.Opt(OwnerScopeNamespace, "本项目", catalog.Desc("空间覆盖，同名赢")),
	}
}
