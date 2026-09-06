package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&RoleRestfulApiHandler{})
}

type RoleRestfulApiHandler struct {
	ioc.ObjectImpl

	svc     role.Service
	permSvc permission.Service
}

func (h *RoleRestfulApiHandler) Name() string {
	return "role"
}

func (h *RoleRestfulApiHandler) Init() error {
	h.svc = role.GetService()
	h.permSvc = permission.GetService()

	tags := []string{"角色管理"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.QueryRole).
		Doc("角色列表查询").
		Notes("角色列表查询。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterRoleManage)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("scope", "角色作用域: global | namespace").DataType("string")).
		Writes(RoleSet{}).
		Returns(200, "OK", RoleSet{}))

	// 更具体的路径须注册在 /{id} 之前
	ws.Route(ws.GET("/{id}/permissions").To(h.ListRolePermissions).
		Doc("角色能力矩阵").
		Notes("角色能力矩阵。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterRoleManage)).
		Param(restful.PathParameter("id", "Role Id")).
		Returns(200, "OK", nil))

	ws.Route(ws.PUT("/{id}/permissions").To(h.SetRolePermissions).
		Doc("设置自定义角色能力（内置角色禁止）").
		Notes("设置自定义角色能力（内置角色禁止）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterRoleManage)).
		Param(restful.PathParameter("id", "Role Id")).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("/{id}").To(h.DescribeRole).
		Doc("角色详情查询").
		Notes("角色详情查询。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterRoleManage)).
		Param(restful.PathParameter("id", "Role Id")).
		Writes(role.Role{}).
		Returns(200, "OK", role.Role{}))

	ws.Route(ws.POST("").To(h.CreateRole).
		Doc("创建角色").
		Notes("创建角色。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterRoleManage)).
		Reads(role.CreateRoleRequest{}).
		Writes(role.Role{}).
		Returns(200, "OK", role.Role{}))

	ws.Route(ws.PUT("").To(h.UpdateRole).
		Doc("更新角色").
		Notes("更新角色。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterRoleManage)).
		Reads(role.UpdateRoleRequest{}).
		Writes(role.Role{}).
		Returns(200, "OK", role.Role{}).
		Returns(404, "Not Found", nil))

	ws.Route(ws.DELETE("").To(h.DeleteRole).
		Doc("删除角色").
		Notes("删除角色。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterRoleManage)).
		Reads(role.DeleteRoleRequest{}).
		Writes(role.Role{}).
		Returns(200, "OK", role.Role{}).
		Returns(404, "Not Found", nil))

	return nil
}
