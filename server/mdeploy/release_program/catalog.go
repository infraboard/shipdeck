package releaseprogram

import "github.com/infraboard/shipdeck/server/pkg/catalog"

type ReleaseProgramCatalog struct {
	Statuses      []*catalog.Option `json:"statuses" description:"状态枚举"`
	MemberStatus  []*catalog.Option `json:"member_statuses" description:"成员状态枚举"`
	Phases        []*catalog.Option `json:"phases" description:"阶段枚举"`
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
	}
}
