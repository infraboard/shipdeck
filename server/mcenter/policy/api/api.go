package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/mcenter/user"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&PolicyRestfulApiHandler{})
}

type PolicyRestfulApiHandler struct {
	ioc.ObjectImpl

	svc      policy.Service
	roleSvc  role.Service
	userSvc  user.Service
}

func (h *PolicyRestfulApiHandler) Name() string {
	return "policy"
}

func (h *PolicyRestfulApiHandler) Init() error {
	h.svc = policy.GetService()
	h.roleSvc = role.GetService()
	h.userSvc = user.GetService()

	tags := []string{"策略授权"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.QueryPolicy).
		Doc("策略列表查询").
		Notes("策略列表查询。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterPolicyManage)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("role_ids", "角色ID列表").DataType("integer")).
		Param(restful.QueryParameter("user_ids", "用户ID列表").DataType("integer")).
		Param(restful.QueryParameter("namespace", "空间编码，全局为 *").DataType("string")).
		Param(restful.QueryParameter("with_role", "附带角色信息").DataType("boolean")).
		Param(restful.QueryParameter("with_user", "附带用户信息").DataType("boolean")).
		Writes(PolicySet{}).
		Returns(200, "OK", PolicySet{}))

	ws.Route(ws.GET("/{id}").To(h.DescribePolicy).
		Doc("策略详情查询").
		Notes("策略详情查询。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterPolicyManage)).
		Param(restful.PathParameter("id", "Policy Id")).
		Writes(PolicyView{}).
		Returns(200, "OK", PolicyView{}))

	ws.Route(ws.POST("").To(h.CreatePolicy).
		Doc("创建策略授权").
		Notes("创建策略授权。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterPolicyManage)).
		Reads(policy.CreatePolicyRequest{}).
		Writes(policy.Policy{}).
		Returns(200, "OK", policy.Policy{}))

	ws.Route(ws.PUT("").To(h.UpdatePolicy).
		Doc("更新策略授权").
		Notes("更新策略授权。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterPolicyManage)).
		Reads(policy.UpdatePolicyRequest{}).
		Writes(policy.Policy{}).
		Returns(200, "OK", policy.Policy{}))

	ws.Route(ws.DELETE("").To(h.DeletePolicy).
		Doc("删除策略授权").
		Notes("删除策略授权。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterPolicyManage)).
		Reads(policy.DeletePolicyRequest{}).
		Writes(policy.Policy{}).
		Returns(200, "OK", policy.Policy{}).
		Returns(404, "Not Found", nil))

	return nil
}
