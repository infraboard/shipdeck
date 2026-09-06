package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&AuthzRestfulApiHandler{})
}

type AuthzRestfulApiHandler struct {
	ioc.ObjectImpl
}

func (h *AuthzRestfulApiHandler) Name() string { return "authz" }

func (h *AuthzRestfulApiHandler) Init() error {
	tags := []string{"授权上下文"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/me").To(h.DescribeMe).
		Doc("当前用户在指定空间的有效角色与能力").
		Notes("当前用户在指定空间的有效角色与能力。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.QueryParameter("namespace", "空间编码，缺省为当前 Token 空间").DataType("string")).
		Writes(authz.EffectiveAuthz{}).
		Returns(200, "OK", authz.EffectiveAuthz{}))

	ws.Route(ws.GET("/me/overview").To(h.DescribeMeOverview).
		Doc("当前用户跨空间角色总览（全局角色 + 各空间角色；仅展示，不作鉴权）").
		Notes("当前用户跨空间角色总览（全局角色 + 各空间角色；仅展示，不作鉴权）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Writes(authz.AuthzOverview{}).
		Returns(200, "OK", authz.AuthzOverview{}))

	ws.Route(ws.POST("/ui_preview").To(h.PreviewUI).
		Doc("按能力码推算可见菜单（角色编辑预览，不落库）").
		Notes("按能力码推算可见菜单（角色编辑预览，不落库）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterRoleManage)).
		Reads(uiPreviewBody{}).
		Writes(authz.UIPreview{}).
		Returns(200, "OK", authz.UIPreview{}))

	return nil
}

type uiPreviewBody struct {
	PermCodes []string `json:"perm_codes" description:"perm codes"`
}

func (h *AuthzRestfulApiHandler) PreviewUI(r *restful.Request, w *restful.Response) {
	var body uiPreviewBody
	if err := r.ReadEntity(&body); err != nil {
		response.Failed(w, exception.NewBadRequest("invalid body: %s", err))
		return
	}
	response.Success(w, authz.PreviewUI(body.PermCodes))
}

func (h *AuthzRestfulApiHandler) DescribeMe(r *restful.Request, w *restful.Response) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("请先登录"))
		return
	}
	ns := r.QueryParameter("namespace")
	if ns != "" && !authz.CanInspectNamespace(r.Request.Context(), tk, ns) {
		response.Failed(w, exception.NewPermissionDeny("无权查看该空间的授权概览"))
		return
	}
	out, err := authz.ResolveEffectiveAuthzCached(r.Request.Context(), tk, ns)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AuthzRestfulApiHandler) DescribeMeOverview(r *restful.Request, w *restful.Response) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("请先登录"))
		return
	}
	out, err := authz.ResolveAuthzOverview(r.Request.Context(), tk)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
