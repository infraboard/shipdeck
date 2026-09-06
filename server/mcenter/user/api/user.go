package api

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/user"
	"time"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *UserRestfulApiHandler) QueryUser(r *restful.Request, w *restful.Response) {
	req := user.NewQueryUserRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}

	set, err := h.svc.QueryUser(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	items := make([]*UserView, 0, len(set.Items))
	for _, item := range set.Items {
		items = append(items, toUserView(item))
	}

	response.Success(w, &UserSet{
		Total: set.Total,
		Items: items,
	})
}

func (h *UserRestfulApiHandler) DescribeUser(r *restful.Request, w *restful.Response) {
	userId := r.PathParameter("id")
	if userId == "" {
		response.Failed(w, exception.NewBadRequest("user id is required"))
		return
	}

	ins, err := h.svc.DescribeUser(r.Request.Context(), user.NewDescribeUserRequestById(userId))
	if err != nil {
		response.Failed(w, err)
		return
	}

	roles, err := h.loadUserRoles(r, ins.Id)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, toUserProfileView(ins, roles))
}

func (h *UserRestfulApiHandler) CreateUser(r *restful.Request, w *restful.Response) {
	req := user.NewCreateUserRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}

	req.Provider = user.PROVIDER_LOCAL
	req.CreateType = user.CREATE_TYPE_ADMIN
	req.Type = user.TYPE_SUB
	req.Activate = true
	// EnabledApi 由请求体传入；未显式传递时 CreateUserRequest 默认 false，前端会传 true

	ins, err := h.svc.CreateUser(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// 方案 1：人类用户默认绑定全局 user（个人面）；超管另绑 admin
	if !ins.IsServiceAccount() {
		if err := h.ensureDefaultGlobalRoles(r.Request.Context(), ins); err != nil {
			response.Failed(w, err)
			return
		}
	}

	response.Success(w, toUserView(ins))
}

// ensureDefaultGlobalRoles 人类用户创建后写入全局 Policy（方案 1 身份闭环）。
func (h *UserRestfulApiHandler) ensureDefaultGlobalRoles(ctx context.Context, ins *user.User) error {
	if ins == nil || ins.Id == 0 {
		return nil
	}
	roleName := role.ROLE_USER
	if ins.IsAdmin {
		roleName = role.ROLE_ADMIN
	}
	rid, err := role.ResolveIDByName(ctx, roleName)
	if err != nil {
		return err
	}
	_, err = h.policySvc.CreatePolicy(ctx, &policy.CreatePolicyRequest{
		UserId:    ins.Id,
		RoleIds:   []uint64{rid},
		Namespace: "", // normalize → *
		Enabled:   true,
		Source:    policy.SourceSystem,
	})
	return err
}

func (h *UserRestfulApiHandler) UpdateUser(r *restful.Request, w *restful.Response) {
	req := user.NewUpdateUserRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.svc.UpdateUser(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, toUserView(ins))
}

func (h *UserRestfulApiHandler) DeleteUser(r *restful.Request, w *restful.Response) {
	req := user.NewDeleteUserRequest("")
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("parse id error, %s", err))
		return
	}
	if req.Id == "" {
		response.Failed(w, exception.NewBadRequest("user id is required"))
		return
	}

	ins, err := h.svc.DeleteUser(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, toUserView(ins))
}

type UserView struct {
	Id          uint64 `json:"id" description:"资源 Id"`
	UserName    string `json:"user_name" description:"user name"`
	NickName    string `json:"nick_name,omitempty" description:"nick name"`
	Description string `json:"description,omitempty" description:"描述"`
	IsAdmin     bool   `json:"is_admin" description:"is admin"`
	EnabledApi  bool   `json:"enabled_api" description:"enabled api"`
	Email       string `json:"email,omitempty" description:"邮箱"`
	Mobile      string `json:"mobile,omitempty" description:"mobile"`
}

type RoleRef struct {
	Id          uint64 `json:"id" description:"资源 Id"`
	Name        string `json:"name" description:"名称"`
	DisplayName string `json:"display_name,omitempty" description:"展示名称"`
	Description string `json:"description,omitempty" description:"描述"`
	Enabled     bool   `json:"enabled" description:"是否启用"`
	// Scope / Namespace：按绑定展开，避免跨空间扁平化误用
	Scope     string `json:"scope,omitempty" description:"Scope / Namespace：按绑定展开，避免跨空间扁平化误用"`
	Namespace string `json:"namespace,omitempty" description:"所属空间 code"`
}

type UserProfileView struct {
	Id          uint64     `json:"id" description:"资源 Id"`
	UserName    string     `json:"user_name" description:"user name"`
	NickName    string     `json:"nick_name,omitempty" description:"nick name"`
	Email       string     `json:"email,omitempty" description:"邮箱"`
	Mobile      string     `json:"mobile,omitempty" description:"mobile"`
	Description string     `json:"description,omitempty" description:"描述"`
	IsAdmin     bool       `json:"is_admin" description:"is admin"`
	EnabledApi  bool       `json:"enabled_api" description:"enabled api"`
	Activate    bool       `json:"activate" description:"activate"`
	CreatedAt   time.Time  `json:"created_at" description:"created 时间"`
	// Roles 管理端 DescribeUser 仍返回（按绑定展开）。GET /user/me 固定空数组，鉴权/画像勿依赖此字段。
	Roles []*RoleRef `json:"roles" description:"Roles 管理端 DescribeUser 仍返回（按绑定展开）。GET /user/me 固定空数组，鉴权/画像勿依赖此字段"`
}

type UserSet struct {
	Total int64       `json:"total" description:"总数"`
	Items []*UserView `json:"items" description:"列表项"`
}

func toUserView(u *user.User) *UserView {
	return &UserView{
		Id:          u.Id,
		UserName:    u.UserName,
		NickName:    u.NickName,
		Description: u.Description,
		IsAdmin:     u.IsAdmin,
		EnabledApi:  u.EnabledApi,
		Email:       u.Email,
		Mobile:      u.Mobile,
	}
}

func toUserProfileView(u *user.User, roles []*RoleRef) *UserProfileView {
	return &UserProfileView{
		Id:          u.Id,
		UserName:    u.UserName,
		NickName:    u.NickName,
		Email:       u.Email,
		Mobile:      u.Mobile,
		Description: u.Description,
		IsAdmin:     u.IsAdmin,
		EnabledApi:  u.EnabledApi,
		Activate:    u.Activate,
		CreatedAt:   u.CreatedAt,
		Roles:       roles,
	}
}
