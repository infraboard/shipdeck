package gateway

import (
	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

type CatalogOption = catalog.Option

type GatewayCatalog struct {
	Engines       []*CatalogOption `json:"engines" description:"引擎枚举"`
	ShareModes    []*CatalogOption `json:"share_modes" description:"共享模式枚举"`
	AdmitModes    []*CatalogOption `json:"admit_modes" description:"白名单模式"`
	AdmitStatuses []*CatalogOption `json:"admit_statuses" description:"规则同步状态"`
	AdmitSources  []*CatalogOption `json:"admit_sources" description:"规则来源"`
	AdmitDesireds []*CatalogOption `json:"admit_desireds" description:"规则期望"`
}

func DefaultGatewayCatalog() *GatewayCatalog {
	return &GatewayCatalog{
		Engines: []*CatalogOption{
			catalog.Opt(EngineAPISIX, "APISIX", catalog.Desc("独立 APISIX Admin API；第一期唯一引擎")),
		},
		ShareModes: []*CatalogOption{
			catalog.Opt(string(facility.SHARE_SHARED), "公共",
				catalog.Desc("当前环境默认入口；未钉设施时自动挑选（仅当恰好 1 套）")),
			catalog.Opt(string(facility.SHARE_NAMESPACE), "空间独占",
				catalog.Desc("绑定登记时的工作空间；必须显式填写 gateway_facility_ref，不会被默认 Pick")),
		},
		AdmitModes: []*CatalogOption{
			catalog.Opt(AdmitModeHeader, "请求头", catalog.Desc("用请求头里的用户标识判断谁进灰度")),
			catalog.Opt(AdmitModeJWT, "登录令牌", catalog.Desc("用登录令牌里的用户标识判断谁进灰度")),
			catalog.Opt(AdmitModeUserCenter, "用户中心", catalog.Desc("用用户中心里的成员标识判断谁进灰度")),
		},
		AdmitStatuses: []*CatalogOption{
			catalog.Opt(AdmitStatusPending, "未生效", catalog.Color("orangered")),
			catalog.Opt(AdmitStatusEffective, "已生效", catalog.Color("green")),
			catalog.Opt(AdmitStatusUpdatePending, "更新未生效", catalog.Color("orangered")),
			catalog.Opt(AdmitStatusDeletePending, "删除未生效", catalog.Color("orangered")),
			catalog.Opt(AdmitStatusDeleted, "已删除", catalog.Color("gray")),
		},
		AdmitSources: []*CatalogOption{
			catalog.Opt(AdmitSourceSession, "发布会话", catalog.Desc("单服务灰度。优先级低于全链路")),
			catalog.Opt(AdmitSourceProgram, "全链路", catalog.Desc("入口盖标。同一值与会话重叠时以这条为准")),
		},
		AdmitDesireds: []*CatalogOption{
			catalog.Opt(AdmitDesiredActive, "要生效"),
			catalog.Opt(AdmitDesiredDelete, "标记删除"),
		},
	}
}
