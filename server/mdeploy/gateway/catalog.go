package gateway

import (
	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

type CatalogOption = catalog.Option

type GatewayCatalog struct {
	Engines    []*CatalogOption `json:"engines" description:"引擎枚举"`
	ShareModes []*CatalogOption `json:"share_modes" description:"共享模式枚举"`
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
	}
}
