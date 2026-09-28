package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&ReleaseSessionRestfulApiHandler{})
}

type ReleaseSessionRestfulApiHandler struct {
	ioc.ObjectImpl
	svc          releasesession.Service
	discoverySvc discovery.Service
}

func (h *ReleaseSessionRestfulApiHandler) Name() string { return releasesession.APP_NAME }

func (h *ReleaseSessionRestfulApiHandler) Init() error {
	h.svc = releasesession.GetService()
	h.discoverySvc = discovery.GetService()
	tags := []string{"发布会话"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetReleaseSessionCatalog).
		Doc("发布会话字典").
		Notes("发布会话字典。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(releasesession.ReleaseSessionCatalog{}).
		Returns(200, "OK", releasesession.ReleaseSessionCatalog{}))

	ws.Route(ws.GET("").To(h.QueryReleaseSession).
		Doc("发布会话列表").
		Notes("发布会话列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("service_id", "服务 Id").DataType("string")).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Param(restful.QueryParameter("lane_id", "泳道 Id").DataType("string")).
		Param(restful.QueryParameter("deploy_unit_id", "直发会话部署单元 Id").DataType("string")).
		Param(restful.QueryParameter("pipeline_task_id", "流水线运行 Id").DataType("string")).
		Param(restful.QueryParameter("session_type", "会话类型").DataType("string")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Param(restful.QueryParameter("active_only", "仅进行中/等待操作").DataType("boolean")).
		Writes(ReleaseSessionSet{}).
		Returns(200, "OK", ReleaseSessionSet{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeReleaseSession).
		Doc("发布会话详情").
		Notes("发布会话详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "发布会话 Id")).
		Writes(releasesession.ReleaseSession{}).
		Returns(200, "OK", releasesession.ReleaseSession{}))

	ws.Route(ws.POST("").To(h.CreateReleaseSession).
		Doc("创建发布会话").
		Notes("创建发布会话。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(releasesession.CreateReleaseSessionRequest{}).
		Writes(releasesession.ReleaseSession{}).
		Returns(200, "OK", releasesession.ReleaseSession{}))

	ws.Route(ws.GET("/{id}/inject_preview").To(h.InjectPreview).
		Doc("预览本会话部署染色 env").
		Notes("预览本会话部署染色 env。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "发布会话 Id")).
		Param(restful.QueryParameter("deploy_unit_id", "部署单元 Id").DataType("string").Required(true)).
		Param(restful.QueryParameter("namespace", "工作空间").DataType("string")).
		Writes(discovery.InjectPreview{}).
		Returns(200, "OK", discovery.InjectPreview{}))

	ws.Route(ws.POST("/{id}/action").To(h.ExecuteSessionAction).
		Doc("执行发布会话动作").
		Notes("切流三类动作（switch_traffic / promote_weight / apply_whitelist）须执行审批；deploy.roll / ack_verify 等不拦截。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Metadata(middleware.RequiredApproval(true)).
		Metadata(middleware.ApprovalActions("switch_traffic", "promote_weight", "apply_whitelist")).
		Param(restful.PathParameter("id", "发布会话 Id")).
		Reads(releasesession.ExecuteSessionActionRequest{}).
		Writes(releasesession.SessionActionResult{}).
		Returns(200, "OK", releasesession.SessionActionResult{}))

	ws.Route(ws.POST("/{id}/complete").To(h.CompleteReleaseSession).
		Doc("办结发布会话").
		Notes("办结发布会话。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发布会话 Id")).
		Reads(releasesession.CompleteReleaseSessionRequest{}).
		Writes(releasesession.ReleaseSession{}).
		Returns(200, "OK", releasesession.ReleaseSession{}))

	ws.Route(ws.POST("/{id}/cancel").To(h.CancelReleaseSession).
		Doc("取消发布会话").
		Notes("取消发布会话。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发布会话 Id")).
		Reads(releasesession.CancelReleaseSessionRequest{}).
		Writes(releasesession.ReleaseSession{}).
		Returns(200, "OK", releasesession.ReleaseSession{}))

	ws.Route(ws.POST("/{id}/fail").To(h.FailReleaseSession).
		Doc("标记发布会话失败").
		Notes("标记发布会话失败。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发布会话 Id")).
		Reads(releasesession.FailReleaseSessionRequest{}).
		Writes(releasesession.ReleaseSession{}).
		Returns(200, "OK", releasesession.ReleaseSession{}))

	return nil
}

type ReleaseSessionSet struct {
	Total int64                            `json:"total" description:"总数"`
	Items []*releasesession.ReleaseSession `json:"items" description:"列表项"`
}
