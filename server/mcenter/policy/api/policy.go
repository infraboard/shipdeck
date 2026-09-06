package api

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/user"
	"strconv"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *PolicyRestfulApiHandler) QueryPolicy(r *restful.Request, w *restful.Response) {
	req := policy.NewQueryPolicyRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}

	set, err := h.svc.QueryPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	views := h.toPolicyViews(r.Request.Context(), set.Items, req.WithRole, req.WithUser)
	response.Success(w, &PolicySet{
		Total: set.Total,
		Items: views,
	})
}

func (h *PolicyRestfulApiHandler) DescribePolicy(r *restful.Request, w *restful.Response) {
	req := policy.NewDescribePolicyRequest()
	if err := req.SetIdByString(r.PathParameter("id")); err != nil {
		response.Failed(w, exception.NewBadRequest("parse id error, %s", err))
		return
	}

	ins, err := h.svc.DescribePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	views := h.toPolicyViews(r.Request.Context(), []*policy.Policy{ins}, true, true)
	if len(views) == 0 {
		response.Success(w, &PolicyView{Policy: *ins})
		return
	}
	response.Success(w, views[0])
}

func (h *PolicyRestfulApiHandler) CreatePolicy(r *restful.Request, w *restful.Response) {
	req := policy.NewCreatePolicyRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.svc.CreatePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *PolicyRestfulApiHandler) UpdatePolicy(r *restful.Request, w *restful.Response) {
	req := &policy.UpdatePolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Id == 0 {
		response.Failed(w, exception.NewBadRequest("id is required"))
		return
	}

	ins, err := h.svc.UpdatePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *PolicyRestfulApiHandler) DeletePolicy(r *restful.Request, w *restful.Response) {
	req := policy.NewDeletePolicyRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("parse id error, %s", err))
		return
	}

	ins, err := h.svc.DeletePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

type PolicyRoleRef struct {
	Id          uint64 `json:"id" description:"资源 Id"`
	Name        string `json:"name" description:"名称"`
	DisplayName string `json:"display_name,omitempty" description:"display name"`
	Description string `json:"description,omitempty" description:"描述"`
	Scope       string `json:"scope,omitempty" description:"scope"`
	Enabled     bool   `json:"enabled" description:"是否启用"`
}

type PolicyUserRef struct {
	Id       uint64 `json:"id" description:"资源 Id"`
	UserName string `json:"user_name" description:"user name"`
	NickName string `json:"nick_name,omitempty" description:"nick name"`
	IsAdmin  bool   `json:"is_admin" description:"is admin"`
}

type PolicyView struct {
	policy.Policy
	Roles []*PolicyRoleRef `json:"roles,omitempty" description:"roles"`
	User  *PolicyUserRef   `json:"user,omitempty" description:"user"`
}

type PolicySet struct {
	Total int64         `json:"total" description:"总数"`
	Items []*PolicyView `json:"items" description:"列表项"`
}

func (h *PolicyRestfulApiHandler) toPolicyViews(
	ctx context.Context,
	items []*policy.Policy,
	withRole bool,
	withUser bool,
) []*PolicyView {
	views := make([]*PolicyView, 0, len(items))
	roleCache := map[uint64]*PolicyRoleRef{}
	userCache := map[uint64]*PolicyUserRef{}

	for _, item := range items {
		item.EnsureRoleIds()
		view := &PolicyView{Policy: *item}

		if withRole && len(item.RoleIds) > 0 {
			view.Roles = make([]*PolicyRoleRef, 0, len(item.RoleIds))
			for _, roleId := range item.RoleIds {
				if cached, ok := roleCache[roleId]; ok {
					view.Roles = append(view.Roles, cached)
					continue
				}
				roleReq := role.NewDescribeRoleRequest()
				roleReq.SetId(roleId)
				if roleIns, err := h.roleSvc.DescribeRole(ctx, roleReq); err == nil {
					ref := &PolicyRoleRef{
						Id:          roleIns.Id,
						Name:        roleIns.Name,
						DisplayName: roleIns.DisplayName,
						Description: roleIns.Description,
						Scope:       roleIns.Scope,
						Enabled:     roleIns.IsEnabled(),
					}
					roleCache[roleId] = ref
					view.Roles = append(view.Roles, ref)
				}
			}
		}

		if withUser && item.UserId > 0 {
			if cached, ok := userCache[item.UserId]; ok {
				view.User = cached
			} else {
				userReq := &user.DescribeUserRequest{
					DescribeBy:    user.DESCRIBE_BY_ID,
					DescribeValue: strconv.FormatUint(item.UserId, 10),
				}
				if userIns, err := h.userSvc.DescribeUser(ctx, userReq); err == nil {
					ref := &PolicyUserRef{
						Id:       userIns.Id,
						UserName: userIns.UserName,
						NickName: userIns.NickName,
						IsAdmin:  userIns.IsAdmin,
					}
					userCache[item.UserId] = ref
					view.User = ref
				}
			}
		}

		views = append(views, view)
	}

	return views
}
