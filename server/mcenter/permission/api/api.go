package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&PermissionRestfulApiHandler{})
}

type PermissionRestfulApiHandler struct {
	ioc.ObjectImpl
	svc permission.Service
}

func (h *PermissionRestfulApiHandler) Name() string { return "permission" }

func (h *PermissionRestfulApiHandler) Init() error {
	h.svc = permission.GetService()
	tags := []string{"能力目录"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.Catalog).
		Doc("能力/缺权引导/内置角色字典").
		Notes("能力/缺权引导/内置角色字典。返回枚举/选项目录。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Writes(permission.PermissionCatalog{}).
		Returns(200, "OK", permission.PermissionCatalog{}))

	ws.Route(ws.GET("").To(h.QueryPermission).
		Doc("能力点列表").
		Notes("能力点列表。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterPermissionRead)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("domain", "模块域").DataType("string")).
		Param(restful.QueryParameter("scope", "作用域").DataType("string")).
		Returns(200, "OK", nil))

	return nil
}

func (h *PermissionRestfulApiHandler) Catalog(r *restful.Request, w *restful.Response) {
	response.Success(w, permission.DefaultPermissionCatalog())
}

func (h *PermissionRestfulApiHandler) QueryPermission(r *restful.Request, w *restful.Response) {
	req := permission.NewQueryPermissionRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.PageSize == 0 {
		req.PageSize = 500
	}
	set, err := h.svc.QueryPermission(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}
