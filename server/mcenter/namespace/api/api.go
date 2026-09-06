package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/serviceaccount"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/mcenter/user"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&NamespaceRestfulApiHandler{})
}

type NamespaceRestfulApiHandler struct {
	ioc.ObjectImpl

	svc       namespace.Service
	userSvc   user.Service
	policySvc policy.Service
	roleSvc   role.Service
	saSvc     serviceaccount.Service
}

func (h *NamespaceRestfulApiHandler) Name() string {
	return namespace.AppName
}

func (h *NamespaceRestfulApiHandler) Init() error {
	h.svc = namespace.GetService()
	h.userSvc = user.GetService()
	h.policySvc = policy.GetService()
	h.roleSvc = role.GetService()
	h.saSvc = serviceaccount.GetService()

	tags := []string{"项目空间"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.QueryNamespace).
		Doc("项目空间列表").
		Notes("项目空间列表。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("enabled", "是否启用").DataType("boolean")).
		Param(restful.QueryParameter("owner_user_id", "负责人ID").DataType("integer")).
		Param(restful.QueryParameter("with_owner", "附带负责人信息").DataType("boolean")).
		Writes(NamespaceSet{}).
		Returns(200, "OK", NamespaceSet{}))

	ws.Route(ws.GET("/mine").To(h.QueryMyNamespace).
		Doc("我加入的项目空间").
		Notes("我加入的项目空间。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Writes(NamespaceSet{}).
		Returns(200, "OK", NamespaceSet{}))

	ws.Route(ws.GET("/{id}/members/options").To(h.QueryNamespaceMemberOptions).
		Doc("空间用户管理选项（用户与空间角色）").
		Notes("空间用户管理选项（用户与空间角色）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Writes(NamespaceMemberOptions{}).
		Returns(200, "OK", NamespaceMemberOptions{}))

	ws.Route(ws.GET("/{id}/members").To(h.QueryNamespaceMembers).
		Doc("空间用户列表").
		Notes("空间用户列表。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Writes(NamespaceMemberSet{}).
		Returns(200, "OK", NamespaceMemberSet{}))

	ws.Route(ws.POST("/{id}/members").To(h.AddNamespaceMember).
		Doc("添加空间用户").
		Notes("添加空间用户。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Reads(AddNamespaceMemberRequest{}).
		Writes(NamespaceMemberView{}).
		Returns(200, "OK", NamespaceMemberView{}))

	ws.Route(ws.PUT("/{id}/members").To(h.UpdateNamespaceMember).
		Doc("更新空间用户角色").
		Notes("更新空间用户角色。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Reads(UpdateNamespaceMemberRequest{}).
		Writes(NamespaceMemberView{}).
		Returns(200, "OK", NamespaceMemberView{}))

	ws.Route(ws.DELETE("/{id}/members").To(h.DeleteNamespaceMember).
		Doc("移除空间用户").
		Notes("移除空间用户。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Reads(DeleteNamespaceMemberRequest{}).
		Writes(policy.Policy{}).
		Returns(200, "OK", policy.Policy{}))

	h.registerServiceAccountRoutes(ws)

	ws.Route(ws.GET("/{id}").To(h.DescribeNamespace).
		Doc("项目空间详情").
		Notes("项目空间详情。路径参数见 Path。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Writes(NamespaceView{}).
		Returns(200, "OK", NamespaceView{}))

	ws.Route(ws.POST("").To(h.CreateNamespace).
		Doc("创建项目空间").
		Notes("创建项目空间。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Reads(namespace.CreateNamespaceRequest{}).
		Writes(namespace.Namespace{}).
		Returns(200, "OK", namespace.Namespace{}))

	ws.Route(ws.PUT("").To(h.UpdateNamespace).
		Doc("更新项目空间").
		Notes("更新项目空间。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Reads(namespace.UpdateNamespaceRequest{}).
		Writes(namespace.Namespace{}).
		Returns(200, "OK", namespace.Namespace{}))

	ws.Route(ws.DELETE("").To(h.DeleteNamespace).
		Doc("删除项目空间").
		Notes("删除项目空间。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Reads(namespace.DeleteNamespaceRequest{}).
		Writes(namespace.Namespace{}).
		Returns(200, "OK", namespace.Namespace{}).
		Returns(404, "Not Found", nil))

	return nil
}
