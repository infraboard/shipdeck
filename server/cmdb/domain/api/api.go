package api

import (
	"github.com/infraboard/shipdeck/server/cmdb/domain"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&DomainRestfulApiHandler{})
}

type DomainRestfulApiHandler struct {
	ioc.ObjectImpl
	svc domain.Service
}

func (h *DomainRestfulApiHandler) Name() string { return domain.APP_NAME }

func (h *DomainRestfulApiHandler) Init() error {
	h.svc = domain.GetService()
	tags := []string{"域名管理"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetCatalog).
		Doc("域名字典（提供商 / RR 类型 / 对账状态）").
		Notes("域名字典。无筛选参数；返回枚举供前端使用。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(domain.DomainCatalog{}).
		Returns(200, "OK", domain.DomainCatalog{}))

	ws.Route(ws.GET("/zones").To(h.QueryZones).
		Doc("Zone 列表").
		Notes("平台级 DNS Zone 列表。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("facility_ref", "DNS Facility Id").DataType("string")).
		Param(restful.QueryParameter("provider", "提供商").DataType("string")).
		Param(restful.QueryParameter("sync_status", "同步状态").DataType("string")).
		Writes(ZoneSet{}).
		Returns(200, "OK", ZoneSet{}))

	ws.Route(ws.POST("/zones").To(h.CreateZone).
		Doc("纳管 Zone").
		Notes("登记平台级 Zone（绑定 Facility kind=dns）；可选创建后立即 Pull。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainManage)).
		Reads(domain.CreateZoneRequest{}).
		Writes(domain.DomainZone{}).
		Returns(200, "OK", domain.DomainZone{}))

	ws.Route(ws.GET("/zones/{id}").To(h.DescribeZone).
		Doc("Zone 详情").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "Zone Id")).
		Writes(domain.DomainZone{}).
		Returns(200, "OK", domain.DomainZone{}))

	ws.Route(ws.DELETE("/zones/{id}").To(h.DeleteZone).
		Doc("删除 Zone 纳管（本地；不删云侧域名）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainManage)).
		Param(restful.PathParameter("id", "Zone Id")).
		Writes(domain.DomainZone{}).
		Returns(200, "OK", domain.DomainZone{}))

	ws.Route(ws.POST("/zones/{id}/sync").To(h.SyncZone).
		Doc("提交域名同步 Job（插件拉云；主仓不内嵌 SDK）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainManage)).
		Param(restful.PathParameter("id", "Zone Id")).
		Reads(domain.SyncZoneRequest{}).
		Writes(domain.SyncZoneResult{}).
		Returns(200, "OK", domain.SyncZoneResult{}))

	ws.Route(ws.POST("/zones/apply").To(h.ApplyZoneSync).
		Doc("插件入站：按 apex Apply Zone + RR 镜像（云商为准）").
		Notes("供 tencent_domain_sync 等资源同步插件调用；与 PUT /resource/upsert 同级为同步落库入口。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainManage)).
		Metadata(middleware.OpenAPI(true)).
		Reads(domain.ApplyZoneSyncRequest{}).
		Writes(domain.SyncZoneResult{}).
		Returns(200, "OK", domain.SyncZoneResult{}))

	ws.Route(ws.GET("/records").To(h.QueryRecords).
		Doc("解析记录列表").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("zone_id", "Zone Id（必填）").DataType("string").Required(true)).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("type", "RR 类型").DataType("string")).
		Param(restful.QueryParameter("phase", "相位").DataType("string")).
		Param(restful.QueryParameter("name", "主机记录").DataType("string")).
		Writes(RecordSet{}).
		Returns(200, "OK", RecordSet{}))

	ws.Route(ws.GET("/records/{id}").To(h.DescribeRecord).
		Doc("解析记录详情").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "记录 Id")).
		Writes(domain.DnsRecord{}).
		Returns(200, "OK", domain.DnsRecord{}))

	ws.Route(ws.GET("/resolve").To(h.ResolveHostname).
		Doc("按主机名解析本地纳管结果").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("host", "完整主机名").DataType("string").Required(true)).
		Writes(domain.ResolveHostnameResult{}).
		Returns(200, "OK", domain.ResolveHostnameResult{}))

	ws.Route(ws.POST("/check_gateway_hosts").To(h.CheckGatewayHosts).
		Doc("检查主机名是否解析到指定网关 dataplane").
		Notes("供 gateway routes / CD 就绪调用；不直连云商。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(domain.CheckGatewayHostsRequest{}).
		Writes(domain.HostCheckReport{}).
		Returns(200, "OK", domain.HostCheckReport{}))

	ws.Route(ws.GET("/bindings").To(h.QueryBindings).
		Doc("HostBinding 列表").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("hostname", "主机名").DataType("string")).
		Param(restful.QueryParameter("zone_id", "Zone Id").DataType("string")).
		Param(restful.QueryParameter("gateway_facility_ref", "网关设施").DataType("string")).
		Param(restful.QueryParameter("namespace", "空间").DataType("string")).
		Writes(BindingSet{}).
		Returns(200, "OK", BindingSet{}))

	ws.Route(ws.POST("/bindings").To(h.BindHostname).
		Doc("绑定主机名意图（元数据；不强制推云）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainManage)).
		Reads(domain.BindHostnameRequest{}).
		Writes(domain.HostBinding{}).
		Returns(200, "OK", domain.HostBinding{}))

	ws.Route(ws.DELETE("/bindings/{id}").To(h.UnbindHostname).
		Doc("解除 HostBinding（id 或 hostname）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbDomainManage)).
		Param(restful.PathParameter("id", "绑定 Id 或 hostname")).
		Writes(domain.HostBinding{}).
		Returns(200, "OK", domain.HostBinding{}))

	return nil
}

type ZoneSet struct {
	Total int64                `json:"total" description:"总数"`
	Items []*domain.DomainZone `json:"items" description:"列表"`
}

type RecordSet struct {
	Total int64               `json:"total" description:"总数"`
	Items []*domain.DnsRecord `json:"items" description:"列表"`
}

type BindingSet struct {
	Total int64                 `json:"total" description:"总数"`
	Items []*domain.HostBinding `json:"items" description:"列表"`
}
