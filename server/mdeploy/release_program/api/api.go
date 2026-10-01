package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&ReleaseProgramRestfulApiHandler{})
}

type ReleaseProgramRestfulApiHandler struct {
	ioc.ObjectImpl
	svc releaseprogram.Service
}

func (h *ReleaseProgramRestfulApiHandler) Name() string { return releaseprogram.APP_NAME }

func (h *ReleaseProgramRestfulApiHandler) Init() error {
	h.svc = releaseprogram.GetService()
	tags := []string{"全链路发布"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetCatalog).
		Doc("全链路发布字典").
		Notes("全链路发布字典。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(releaseprogram.ReleaseProgramCatalog{}).
		Returns(200, "OK", releaseprogram.ReleaseProgramCatalog{}))

	ws.Route(ws.GET("/link_templates").To(h.QueryLinkTemplate).
		Doc("链路模板列表").
		Notes("链路模板列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(LinkTemplateSet{}).
		Returns(200, "OK", LinkTemplateSet{}))

	ws.Route(ws.POST("/link_templates").To(h.CreateLinkTemplate).
		Doc("创建链路模板").
		Notes("创建链路模板。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Reads(releaseprogram.CreateLinkTemplateRequest{}).
		Writes(releaseprogram.LinkTemplate{}).
		Returns(200, "OK", releaseprogram.LinkTemplate{}))

	ws.Route(ws.GET("/link_templates/{id}").To(h.DescribeLinkTemplate).
		Doc("链路模板详情").
		Notes("链路模板详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "模板 Id")).
		Writes(releaseprogram.LinkTemplate{}).
		Returns(200, "OK", releaseprogram.LinkTemplate{}))

	ws.Route(ws.PUT("/link_templates/{id}").To(h.UpdateLinkTemplate).
		Doc("更新链路模板").
		Notes("更新链路模板。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Param(restful.PathParameter("id", "模板 Id")).
		Reads(releaseprogram.UpdateLinkTemplateRequest{}).
		Writes(releaseprogram.LinkTemplate{}).
		Returns(200, "OK", releaseprogram.LinkTemplate{}))

	ws.Route(ws.DELETE("/link_templates/{id}").To(h.DeleteLinkTemplate).
		Doc("删除链路模板").
		Notes("删除链路模板。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Param(restful.PathParameter("id", "模板 Id")).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("").To(h.QueryReleaseProgram).
		Doc("全链路发布列表").
		Notes("全链路发布列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(ReleaseProgramSet{}).
		Returns(200, "OK", ReleaseProgramSet{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeReleaseProgram).
		Doc("全链路发布详情").
		Notes("全链路发布详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "发布编排 Id")).
		Writes(releaseprogram.ReleaseProgramDetail{}).
		Returns(200, "OK", releaseprogram.ReleaseProgramDetail{}))

	ws.Route(ws.POST("").To(h.CreateReleaseProgram).
		Doc("创建全链路发布").
		Notes("创建全链路发布。须经发版单 open-execution；不对 API Key 直连开放。请使用用户会话或 PAT。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(releaseprogram.CreateReleaseProgramRequest{}).
		Writes(releaseprogram.ReleaseProgramDetail{}).
		Returns(200, "OK", releaseprogram.ReleaseProgramDetail{}))

	ws.Route(ws.POST("/{id}/complete").To(h.CompleteReleaseProgram).
		Doc("办结全链路发布").
		Notes("办结全链路发布。需鉴权并具备对应权限（见 x-perm）。已对 API Key 开放（须 release:write）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发布编排 Id")).
		Reads(releaseprogram.CompleteReleaseProgramRequest{}).
		Writes(releaseprogram.ReleaseProgramDetail{}).
		Returns(200, "OK", releaseprogram.ReleaseProgramDetail{}))

	ws.Route(ws.POST("/{id}/cancel").To(h.CancelReleaseProgram).
		Doc("取消全链路发布").
		Notes("取消全链路发布。需鉴权并具备对应权限（见 x-perm）。已对 API Key 开放（须 release:write）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发布编排 Id")).
		Reads(releaseprogram.CancelReleaseProgramRequest{}).
		Writes(releaseprogram.ReleaseProgramDetail{}).
		Returns(200, "OK", releaseprogram.ReleaseProgramDetail{}))

	ws.Route(ws.GET("/{id}/admit").To(h.DescribeAdmit).
		Doc("全链路白名单表单").
		Notes("返回入口网关的模式、key，以及本全链路已写入的规则。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "发布编排 Id")).
		Writes(releaseprogram.AdmitForm{}).
		Returns(200, "OK", releaseprogram.AdmitForm{}))

	ws.Route(ws.PUT("/{id}/admit").To(h.SaveAdmit).
		Doc("写入全链路白名单规则").
		Notes("保存即写入入口路由的网关清单。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发布编排 Id")).
		Reads(releaseprogram.SaveAdmitRequest{}).
		Writes(releaseprogram.AdmitForm{}).
		Returns(200, "OK", releaseprogram.AdmitForm{}))

	ws.Route(ws.POST("/{id}/admit/sync").To(h.SyncAdmit).
		Doc("立即同步入口网关的白名单").
		Notes("只发起同步。确认前规则不会变成已生效。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发布编排 Id")).
		Writes(gateway.AdmitSyncResult{}).
		Returns(200, "OK", gateway.AdmitSyncResult{}))

	ws.Route(ws.DELETE("/{id}/admit").To(h.MarkDeleteAdmit).
		Doc("标记删除全链路白名单规则").
		Notes("只标记删除。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发布编排 Id")).
		Writes(releaseprogram.AdmitForm{}).
		Returns(200, "OK", releaseprogram.AdmitForm{}))

	ws.Route(ws.PUT("/{id}/dye_policy").To(h.UpdateDyePolicy).
		Doc("更新入口准入").
		Notes("已停用。名单改在网关白名单规则里保存，空名单不会给全部请求盖标。需鉴权并具备对应权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发布编排 Id")).
		Reads(releaseprogram.UpdateDyePolicyRequest{}).
		Writes(releaseprogram.ReleaseProgramDetail{}).
		Returns(200, "OK", releaseprogram.ReleaseProgramDetail{}))

	ws.Route(ws.POST("/{id}/sync_entry_gateway").To(h.SyncEntryGateway).
		Doc("同步入口网关染色").
		Notes("同步入口网关染色。需鉴权并具备对应权限（见 x-perm）。已对 API Key 开放（须 release:write）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发布编排 Id")).
		Reads(releaseprogram.SyncEntryGatewayRequest{}).
		Writes(releaseprogram.ReleaseProgramDetail{}).
		Returns(200, "OK", releaseprogram.ReleaseProgramDetail{}))

	return nil
}

type ReleaseProgramSet struct {
	Total int64                                  `json:"total" description:"总数"`
	Items []*releaseprogram.ReleaseProgramDetail `json:"items" description:"列表项"`
}

type LinkTemplateSet struct {
	Total int64                          `json:"total" description:"总数"`
	Items []*releaseprogram.LinkTemplate `json:"items" description:"列表项"`
}
