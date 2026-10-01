package releaseprogram

import (
	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

type ReleaseProgramCatalog struct {
	Statuses      []*catalog.Option `json:"statuses" description:"状态枚举"`
	MemberStatus  []*catalog.Option `json:"member_statuses" description:"成员状态枚举"`
	Phases        []*catalog.Option `json:"phases" description:"阶段枚举"`
	DyeIdentities []*catalog.Option `json:"dye_identities" description:"入口准入身份来源"`
	DyeStrategies []*catalog.Option `json:"dye_strategies" description:"入口染色策略"`
	LinkTemplates []LinkTemplate    `json:"link_templates" description:"链接模版"`
}

func DefaultReleaseProgramCatalog() *ReleaseProgramCatalog {
	return &ReleaseProgramCatalog{
		Statuses: []*catalog.Option{
			catalog.Opt(string(PROGRAM_STATUS_RUNNING), "进行中"),
			catalog.Opt(string(PROGRAM_STATUS_COMPLETED), "已办结"),
			catalog.Opt(string(PROGRAM_STATUS_CANCELLED), "已取消"),
			catalog.Opt(string(PROGRAM_STATUS_FAILED), "失败"),
		},
		MemberStatus: []*catalog.Option{
			catalog.Opt(string(MEMBER_STATUS_PENDING), "待创建"),
			catalog.Opt(string(MEMBER_STATUS_ACTIVE), "进行中"),
			catalog.Opt(string(MEMBER_STATUS_VERIFIED), "已验证"),
			catalog.Opt(string(MEMBER_STATUS_COMPLETED), "已办结"),
			catalog.Opt(string(MEMBER_STATUS_FAILED), "失败"),
			catalog.Opt(string(MEMBER_STATUS_CANCELLED), "已取消"),
		},
		Phases: []*catalog.Option{
			catalog.Opt("bootstrap", "基础"),
			catalog.Opt("core", "核心"),
			catalog.Opt("edge", "入口"),
		},
		DyeIdentities: []*catalog.Option{
			catalog.Opt(dye.IdentityBearerJWT, "登录 token",
				catalog.Desc("从 Authorization 的 JWT 里取用户，客户端改不了这个身份"),
			),
			catalog.Opt(dye.IdentityHeader, "请求头（联调）",
				catalog.Desc("读指定请求头。调用方可以自己填写，只适合联调"),
			),
		},
		DyeStrategies: []*catalog.Option{
			catalog.Opt(dye.ModeNone, "不染色",
				catalog.Desc("已停用。白名单改在网关规则里保存，空名单不会盖标。"),
				catalog.Disabled(true),
			),
			catalog.Opt(dye.ModeAll, "经过入口的请求都进入",
				catalog.Desc("已停用。本轮没有「所有请求都盖标」。"),
				catalog.Disabled(true),
			),
			catalog.Opt(dye.RuleUserID, "用户 Id",
				catalog.Desc("只有名单里的用户进入这次全链路。身份从登录 token 或联调请求头解析。"),
			),
			catalog.Opt("account", "账号",
				catalog.Desc("按登录名匹配。尚未开放。"),
				catalog.Disabled(true),
			),
			catalog.Opt("ip", "IP 白名单",
				catalog.Desc("按客户端地址匹配。尚未开放。"),
				catalog.Disabled(true),
			),
			catalog.Opt("user_agent", "User-Agent",
				catalog.Desc("按 User-Agent 子串匹配。尚未开放。"),
				catalog.Disabled(true),
			),
			catalog.Opt("tenant", "租户 Namespace",
				catalog.Desc("按请求里的租户匹配，不是这次发布所属的空间。尚未开放。"),
				catalog.Disabled(true),
			),
			catalog.Opt("header", "指定请求头",
				catalog.Desc("按指定请求头匹配。头名不能是 x-release-tag。尚未开放。"),
				catalog.Disabled(true),
			),
			catalog.Opt("percent", "按用户稳定比例",
				catalog.Desc("同一个用户在这次发布里稳定进或不进，不改上游权重。尚未开放。"),
				catalog.Disabled(true),
			),
			catalog.Opt("cookie", "Cookie",
				catalog.Desc("按 Cookie 匹配。尚未开放。"),
				catalog.Disabled(true),
			),
		},
	}
}
