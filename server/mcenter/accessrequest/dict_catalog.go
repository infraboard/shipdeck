package accessrequest

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// AccessRequestCatalog 权限申请字典。
type AccessRequestCatalog struct {
	Statuses    []*CatalogOption `json:"statuses" description:"状态枚举"`
	GrantTypes  []*CatalogOption `json:"grant_types"`
	ViewModes   []*CatalogOption `json:"view_modes"`
}

// DefaultAccessRequestCatalog 返回申请模块字典。
func DefaultAccessRequestCatalog() *AccessRequestCatalog {
	return &AccessRequestCatalog{
		Statuses: []*CatalogOption{
			catalog.Opt(StatusPending, "待审批", catalog.Color("orangered")),
			catalog.Opt(StatusApproved, "已同意", catalog.Color("green")),
			catalog.Opt(StatusRejected, "已拒绝", catalog.Color("red")),
			catalog.Opt(StatusCancelled, "已撤销", catalog.Color("gray")),
		},
		GrantTypes: []*CatalogOption{
			catalog.Opt("permanent", "长期"),
			catalog.Opt("temporary", "临时（指定到期）"),
		},
		ViewModes: []*CatalogOption{
			catalog.Opt("inbox", "待我处理"),
			catalog.Opt("mine", "我的申请"),
			catalog.Opt("all", "本空间全部"),
		},
	}
}
