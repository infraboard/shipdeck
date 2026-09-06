package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	spacereleasepolicy "github.com/infraboard/shipdeck/server/mdeploy/space_release_policy"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&SpaceReleasePolicyRestfulApiHandler{})
}

type SpaceReleasePolicyRestfulApiHandler struct {
	ioc.ObjectImpl
	svc spacereleasepolicy.Service
}

func (h *SpaceReleasePolicyRestfulApiHandler) Name() string { return spacereleasepolicy.APP_NAME }

func (h *SpaceReleasePolicyRestfulApiHandler) Init() error {
	h.svc = spacereleasepolicy.GetService()
	tags := []string{"空间发版策略"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/").To(h.Describe).
		Doc("查询空间发版策略").
		Notes("按 namespace（空间编码）查询；无记录返回空默认结构。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string").Required(true)).
		Writes(spacereleasepolicy.SpaceReleasePolicy{}).
		Returns(200, "OK", spacereleasepolicy.SpaceReleasePolicy{}))

	ws.Route(ws.PUT("/").To(h.Upsert).
		Doc("创建或更新空间发版策略").
		Notes("按 namespace upsert。approval_webhook_secret 省略则保留旧值。保存后清理 Namespace.extras 中 apprelease.* 键。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Metadata(middleware.OpenAPI(true)).
		Reads(spacereleasepolicy.UpsertSpaceReleasePolicyRequest{}).
		Writes(spacereleasepolicy.SpaceReleasePolicy{}).
		Returns(200, "OK", spacereleasepolicy.SpaceReleasePolicy{}))

	return nil
}

func (h *SpaceReleasePolicyRestfulApiHandler) Describe(r *restful.Request, w *restful.Response) {
	ns := r.QueryParameter("namespace")
	out, err := h.svc.DescribeByNamespace(r.Request.Context(), ns)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out.PrepareForResponse())
}

func (h *SpaceReleasePolicyRestfulApiHandler) Upsert(r *restful.Request, w *restful.Response) {
	req := &spacereleasepolicy.UpsertSpaceReleasePolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		if err2 := binding.JSON.Bind(r.Request, req); err2 != nil {
			response.Failed(w, err)
			return
		}
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
	}
	out, err := h.svc.Upsert(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out.PrepareForResponse())
}
