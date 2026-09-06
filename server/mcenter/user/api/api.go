package api

import (
	"fmt"
	"strconv"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/mcenter/user"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&UserRestfulApiHandler{})
}

type UserRestfulApiHandler struct {
	ioc.ObjectImpl
	svc       user.Service
	policySvc policy.Service
	roleSvc   role.Service
}

func (h *UserRestfulApiHandler) Name() string {
	return "user"
}

func (h *UserRestfulApiHandler) Init() error {
	h.svc = user.GetService()
	h.policySvc = policy.GetService()
	h.roleSvc = role.GetService()

	tags := []string{"用户管理"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.QueryUser).
		Doc("用户列表查询").
		Notes("用户列表查询。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterUserManage)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Writes(UserSet{}).
		Returns(200, "OK", UserSet{}))

	ws.Route(ws.GET("/me").To(h.DescribeMe).
		Doc("当前用户个人信息").
		Notes("当前用户个人信息。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Writes(UserProfileView{}).
		Returns(200, "OK", UserProfileView{}))

	ws.Route(ws.PUT("/password").To(h.ChangePassword).
		Doc("修改当前用户密码").
		Notes("修改当前用户密码。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Reads(user.ChangePasswordRequest{}).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("/{id}").To(h.DescribeUser).
		Doc("用户详情查询").
		Notes("用户详情查询。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterUserManage)).
		Param(restful.PathParameter("id", "User Id")).
		Writes(UserProfileView{}).
		Returns(200, "OK", UserProfileView{}))

	ws.Route(ws.POST("").To(h.CreateUser).
		Doc("创建用户").
		Notes("创建用户。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterUserManage)).
		Reads(user.CreateUserRequest{}).
		Writes(UserView{}).
		Returns(200, "OK", UserView{}))

	ws.Route(ws.PUT("").To(h.UpdateUser).
		Doc("更新用户").
		Notes("更新用户。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterUserManage)).
		Reads(user.UpdateUserRequest{}).
		Writes(UserView{}).
		Returns(200, "OK", UserView{}).
		Returns(404, "Not Found", nil))

	ws.Route(ws.DELETE("").To(h.DeleteUser).
		Doc("删除用户").
		Notes("删除用户。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterUserManage)).
		Reads(user.DeleteUserRequest{}).
		Writes(UserView{}).
		Returns(200, "OK", UserView{}).
		Returns(404, "Not Found", nil))

	return nil
}

func currentUserID(r *restful.Request) (uint64, error) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		return 0, exception.NewUnauthorized("请先登录")
	}
	return tk.UserId, nil
}

func (h *UserRestfulApiHandler) loadUserRoles(r *restful.Request, userId uint64) ([]*RoleRef, error) {
	pq := policy.NewQueryPolicyRequest().AddUserId(userId).SetEnabled(true)
	pq.PageSize = 500
	policies, err := h.policySvc.QueryPolicy(r.Request.Context(), pq)
	if err != nil {
		return nil, err
	}

	if len(policies.Items) == 0 {
		return []*RoleRef{}, nil
	}

	roleIds := make([]uint64, 0, len(policies.Items))
	for _, p := range policies.Items {
		if p == nil || !p.IsEffective() {
			continue
		}
		p.EnsureRoleIds()
		if p.RoleId > 0 {
			roleIds = append(roleIds, p.RoleId)
		}
	}

	roles, err := h.roleSvc.QueryRole(r.Request.Context(), role.NewQueryRoleRequest().AddRoleId(roleIds...))
	if err != nil {
		return nil, err
	}
	roleMap := map[uint64]*role.Role{}
	for _, item := range roles.Items {
		if item != nil && item.IsEnabled() {
			roleMap[item.Id] = item
		}
	}

	refs := make([]*RoleRef, 0, len(policies.Items))
	seen := map[string]struct{}{}
	for _, p := range policies.Items {
		if p == nil || !p.IsEffective() {
			continue
		}
		p.EnsureRoleIds()
		item := roleMap[p.RoleId]
		if item == nil {
			continue
		}
		ns := p.Namespace
		if p.IsGlobalNamespace() {
			ns = namespace.GLOBAL_NS_NAME
		}
		key := fmt.Sprintf("%d|%s", item.Id, ns)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		dn := item.DisplayName
		if dn == "" {
			dn = item.Name
		}
		refs = append(refs, &RoleRef{
			Id:          item.Id,
			Name:        item.Name,
			DisplayName: dn,
			Description: item.Description,
			Enabled:     item.IsEnabled(),
			Scope:       item.Scope,
			Namespace:   ns,
		})
	}
	return refs, nil
}

func (h *UserRestfulApiHandler) DescribeMe(r *restful.Request, w *restful.Response) {
	userId, err := currentUserID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}

	descReq := &user.DescribeUserRequest{
		DescribeBy:    user.DESCRIBE_BY_ID,
		DescribeValue: strconv.FormatUint(userId, 10),
	}
	ins, err := h.svc.DescribeUser(r.Request.Context(), descReq)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// /user/me 不再下发 roles，避免误作鉴权；完整画像用 /authz/me/overview，当前空间用 /authz/me。
	// 管理端查他人仍走 DescribeUser + loadUserRoles（含 scope/namespace）。
	response.Success(w, toUserProfileView(ins, []*RoleRef{}))
}

func (h *UserRestfulApiHandler) ChangePassword(r *restful.Request, w *restful.Response) {
	userId, err := currentUserID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}

	req := user.NewChangePasswordRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.UserId = userId

	if err := h.svc.ChangePassword(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, nil)
}
