package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&TrafficRestfulApiHandler{})
}

type TrafficRestfulApiHandler struct {
	ioc.ObjectImpl
	svc traffic.Service
}

func (h *TrafficRestfulApiHandler) Name() string { return traffic.APP_NAME }

func (h *TrafficRestfulApiHandler) Init() error {
	h.svc = traffic.GetService()
	tags := []string{"流量控制"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetCatalog).
		Doc("流量字典（provider / 灰度 Header）").
		Notes("流量字典（provider / 灰度 Header）。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployTrafficRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(traffic.TrafficCatalog{}).
		Returns(200, "OK", traffic.TrafficCatalog{}))

	ws.Route(ws.GET("/observe").To(h.ObserveTraffic).
		Doc("观测网关当前槽位权重").
		Notes("观测网关当前槽位权重。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployTrafficWrite)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("service_id", "服务 Id").DataType("string").Required(true)).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string").Required(true)).
		Param(restful.QueryParameter("lane_id", "泳道 Id").DataType("string").Required(true)).
		Writes(traffic.ObserveResult{}).
		Returns(200, "OK", traffic.ObserveResult{}))

	ws.Route(ws.POST("/switch").To(h.SwitchTraffic).
		Doc("蓝绿切流（Debug/直调）").
		Notes("蓝绿切流（Debug/直调）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployTrafficWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredApproval(true)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(traffic.SwitchTrafficRequest{}).
		Writes(traffic.TrafficOp{}).
		Returns(200, "OK", traffic.TrafficOp{}))

	ws.Route(ws.POST("/promote").To(h.PromoteWeight).
		Doc("金丝雀调权（Debug/直调）").
		Notes("金丝雀调权（Debug/直调）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployTrafficWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredApproval(true)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(traffic.PromoteWeightRequest{}).
		Writes(traffic.TrafficOp{}).
		Returns(200, "OK", traffic.TrafficOp{}))

	ws.Route(ws.POST("/whitelist").To(h.ApplyWhitelist).
		Doc("灰度白名单（Debug/直调）").
		Notes("灰度白名单（Debug/直调）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployTrafficWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredApproval(true)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(traffic.ApplyWhitelistRequest{}).
		Writes(traffic.TrafficOp{}).
		Returns(200, "OK", traffic.TrafficOp{}))

	ws.Route(ws.GET("").To(h.QueryTrafficOp).
		Doc("查询流量操作账本").
		Notes("按 release_session_id / 服务 / 泳道查询 TrafficOp 审计记录。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployTrafficRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("release_session_id", "发布会话 Id").DataType("string")).
		Param(restful.QueryParameter("service_id", "服务 Id").DataType("string")).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Param(restful.QueryParameter("lane_id", "泳道 Id").DataType("string")).
		Param(restful.QueryParameter("page_size", "分页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("/{id}").To(h.DescribeTrafficOp).
		Doc("TrafficOp 详情").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployTrafficRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "TrafficOp Id").DataType("string")).
		Writes(traffic.TrafficOp{}).
		Returns(200, "OK", traffic.TrafficOp{}))

	return nil
}

func (h *TrafficRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, traffic.DefaultTrafficCatalog())
}

func (h *TrafficRestfulApiHandler) bindOperator(r *restful.Request, namespace *string, operator *string) {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if operator != nil {
			*operator = tk.UserName
		}
		if namespace != nil {
			*namespace = tk.CurrentNamespace()
		}
	}
}

func (h *TrafficRestfulApiHandler) SwitchTraffic(r *restful.Request, w *restful.Response) {
	req := &traffic.SwitchTrafficRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	h.bindOperator(r, &req.Namespace, &req.Operator)
	out, err := h.svc.SwitchTraffic(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *TrafficRestfulApiHandler) PromoteWeight(r *restful.Request, w *restful.Response) {
	req := &traffic.PromoteWeightRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	h.bindOperator(r, &req.Namespace, &req.Operator)
	out, err := h.svc.PromoteWeight(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *TrafficRestfulApiHandler) ApplyWhitelist(r *restful.Request, w *restful.Response) {
	req := &traffic.ApplyWhitelistRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	h.bindOperator(r, &req.Namespace, &req.Operator)
	out, err := h.svc.ApplyWhitelist(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *TrafficRestfulApiHandler) ObserveTraffic(r *restful.Request, w *restful.Response) {
	req := &traffic.ObserveTrafficRequest{
		ServiceId:     r.QueryParameter("service_id"),
		EnvironmentId: r.QueryParameter("environment_id"),
		LaneId:        r.QueryParameter("lane_id"),
	}
	h.bindOperator(r, &req.Namespace, nil)
	out, err := h.svc.ObserveTraffic(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *TrafficRestfulApiHandler) QueryTrafficOp(r *restful.Request, w *restful.Response) {
	req := traffic.NewQueryTrafficOpRequestFromHTTP(r.Request)
	h.bindOperator(r, &req.Namespace, nil)
	out, err := h.svc.QueryTrafficOp(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *TrafficRestfulApiHandler) DescribeTrafficOp(r *restful.Request, w *restful.Response) {
	req := &traffic.DescribeTrafficOpRequest{TrafficOpId: r.PathParameter("id")}
	h.bindOperator(r, &req.Namespace, nil)
	out, err := h.svc.DescribeTrafficOp(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
