package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	spacebuildpolicy "github.com/infraboard/shipdeck/server/flow/space_build_policy"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&SpaceBuildPolicyRestfulApiHandler{})
}

type SpaceBuildPolicyRestfulApiHandler struct {
	ioc.ObjectImpl
	svc spacebuildpolicy.Service
}

func (h *SpaceBuildPolicyRestfulApiHandler) Name() string { return spacebuildpolicy.APP_NAME }

func (h *SpaceBuildPolicyRestfulApiHandler) Init() error {
	h.svc = spacebuildpolicy.GetService()
	tags := []string{"空间构建策略"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/").To(h.Describe).
		Doc("查询空间构建策略").
		Notes("按 namespace（空间编码）查询；无记录返回空默认结构。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowApplicationRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string").Required(true)).
		Writes(spacebuildpolicy.SpaceBuildPolicy{}).
		Returns(200, "OK", spacebuildpolicy.SpaceBuildPolicy{}))

	ws.Route(ws.PUT("/").To(h.Upsert).
		Doc("创建或更新空间构建策略").
		Notes("按 namespace upsert。不替代服务级 language/Dockerfile 等字段。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Metadata(middleware.OpenAPI(true)).
		Reads(spacebuildpolicy.UpsertSpaceBuildPolicyRequest{}).
		Writes(spacebuildpolicy.SpaceBuildPolicy{}).
		Returns(200, "OK", spacebuildpolicy.SpaceBuildPolicy{}))

	return nil
}

func (h *SpaceBuildPolicyRestfulApiHandler) Describe(r *restful.Request, w *restful.Response) {
	out, err := h.svc.DescribeByNamespace(r.Request.Context(), r.QueryParameter("namespace"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *SpaceBuildPolicyRestfulApiHandler) Upsert(r *restful.Request, w *restful.Response) {
	req := &spacebuildpolicy.UpsertSpaceBuildPolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
	}
	out, err := h.svc.Upsert(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
