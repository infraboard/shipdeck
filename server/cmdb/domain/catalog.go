package domain

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// DomainCatalog 前端筛选项唯一数据源。
type DomainCatalog struct {
	Providers   []*catalog.Option `json:"providers" description:"DNS 提供商"`
	SyncStatus  []*catalog.Option `json:"sync_status" description:"同步状态"`
	RecordTypes []*catalog.Option `json:"record_types" description:"RR 类型"`
	RecordPhase []*catalog.Option `json:"record_phase" description:"记录相位"`
	HostCheck   []*catalog.Option `json:"host_check_status" description:"网关 Host 对账状态"`
}

func DefaultDomainCatalog() *DomainCatalog {
	return &DomainCatalog{
		Providers: []*catalog.Option{
			catalog.Opt(string(PROVIDER_TENCENT), "腾讯云 DNSPod"),
			catalog.Opt(string(PROVIDER_OTHER), "其他"),
		},
		SyncStatus: []*catalog.Option{
			catalog.Opt(string(SYNC_NEVER), "未同步"),
			catalog.Opt(string(SYNC_OK), "成功"),
			catalog.Opt(string(SYNC_FAILED), "失败"),
			catalog.Opt(string(SYNC_RUNNING), "同步中"),
		},
		RecordTypes: []*catalog.Option{
			catalog.Opt(RR_A, "A"),
			catalog.Opt(RR_AAAA, "AAAA"),
			catalog.Opt(RR_CNAME, "CNAME"),
			catalog.Opt(RR_TXT, "TXT"),
			catalog.Opt(RR_MX, "MX"),
			catalog.Opt(RR_NS, "NS"),
			catalog.Opt(RR_SRV, "SRV"),
		},
		RecordPhase: []*catalog.Option{
			catalog.Opt(string(PHASE_ACTIVE), "活跃"),
			catalog.Opt(string(PHASE_MISSING), "云侧缺失"),
		},
		HostCheck: []*catalog.Option{
			catalog.Opt(string(HOST_OK), "已解析到网关"),
			catalog.Opt(string(HOST_MISSING), "无解析记录"),
			catalog.Opt(string(HOST_DRIFT), "解析漂移"),
			catalog.Opt(string(HOST_NO_ZONE), "未纳管 Zone"),
			catalog.Opt(string(HOST_UNKNOWN), "未知"),
		},
	}
}
