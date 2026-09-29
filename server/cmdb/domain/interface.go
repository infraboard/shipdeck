package domain

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

// Service 域名管理对外唯一入口（gateway / deploy_unit 等只依赖本接口）。
type Service interface {
	QueryZones(context.Context, *QueryZoneRequest) (*types.Set[*DomainZone], error)
	DescribeZone(context.Context, string) (*DomainZone, error)
	CreateZone(context.Context, *CreateZoneRequest) (*DomainZone, error)
	DeleteZone(context.Context, string, string) (*DomainZone, error)
	// SyncZone 提交资源同步 Job（插件执行拉云）；不在进程内调云商 SDK。
	SyncZone(context.Context, *SyncZoneRequest) (*SyncZoneResult, error)
	// ApplyZoneSync 插件入站：以云为准回写 Zone + RR 镜像（2A）。
	ApplyZoneSync(context.Context, *ApplyZoneSyncRequest) (*SyncZoneResult, error)

	QueryRecords(context.Context, *QueryRecordRequest) (*types.Set[*DnsRecord], error)
	DescribeRecord(context.Context, string) (*DnsRecord, error)
	UpsertRecord(context.Context, *UpsertRecordRequest) (*DnsRecord, error)
	DeleteRecord(context.Context, *DeleteRecordRequest) (*DnsRecord, error)

	ResolveHostname(context.Context, *ResolveHostnameRequest) (*ResolveHostnameResult, error)
	CheckGatewayHosts(context.Context, *CheckGatewayHostsRequest) (*HostCheckReport, error)

	BindHostname(context.Context, *BindHostnameRequest) (*HostBinding, error)
	UnbindHostname(context.Context, string) (*HostBinding, error)
	QueryBindings(context.Context, *QueryBindingRequest) (*types.Set[*HostBinding], error)
}
