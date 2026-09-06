package api

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/infraboard/shipdeck/server/common"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/user"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

type NamespaceMemberRoleRef struct {
	Id          uint64 `json:"id" description:"资源 Id"`
	Name        string `json:"name" description:"名称"`
	DisplayName string `json:"display_name,omitempty" description:"展示名称"`
	Description string `json:"description,omitempty" description:"描述"`
	Scope       string `json:"scope,omitempty" description:"作用域"`
	Enabled     bool   `json:"enabled" description:"是否启用"`
}

type NamespaceMemberUserRef struct {
	Id       uint64 `json:"id" description:"资源 Id"`
	UserName string `json:"user_name" description:"user name"`
	NickName string `json:"nick_name,omitempty" description:"nick name"`
	IsAdmin  bool   `json:"is_admin" description:"is admin"`
}

type NamespaceMemberView struct {
	policy.Policy
	Roles []*NamespaceMemberRoleRef `json:"roles,omitempty" description:"角色列表"`
	User  *NamespaceMemberUserRef   `json:"user,omitempty" description:"user"`
}

type NamespaceMemberSet struct {
	Total int64                  `json:"total" description:"总数"`
	Items []*NamespaceMemberView `json:"items" description:"列表项"`
}

type NamespaceMemberOptions struct {
	Users           []*NamespaceMemberUserRef `json:"users" description:"用户列表"`
	Roles           []*NamespaceMemberRoleRef `json:"roles" description:"角色列表"`
	DefaultRoleId   uint64                    `json:"default_role_id,omitempty" description:"default role id（Id）"`
	DefaultRoleName string                    `json:"default_role_name,omitempty" description:"default role name"`
}

type AddNamespaceMemberRequest struct {
	UserId    uint64     `json:"user_id" description:"user Id"`
	RoleIds   []uint64   `json:"role_ids" description:"role Id 列表"`
	Enabled   *bool      `json:"enabled,omitempty" description:"是否启用"`
	ExpiredAt *time.Time `json:"expired_at,omitempty" description:"expired at"`
}

type UpdateNamespaceMemberRequest struct {
	Id        uint64     `json:"id" description:"资源 Id"`
	RoleIds   []uint64   `json:"role_ids" description:"role Id 列表"`
	Enabled   *bool      `json:"enabled,omitempty" description:"是否启用"`
	ExpiredAt *time.Time `json:"expired_at,omitempty" description:"expired at"`
}

type DeleteNamespaceMemberRequest struct {
	Id uint64 `json:"id" description:"资源 Id"`
}

// QueryNamespaceMembers 查询空间内用户授权（空间级策略）
func (h *NamespaceRestfulApiHandler) QueryNamespaceMembers(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceByPathID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := h.requireNamespaceVisible(r, ns); err != nil {
		response.Failed(w, err)
		return
	}

	ctx := r.Request.Context()
	req := policy.NewQueryPolicyRequest()
	req.PageSize = 1000
	req.Namespace = ns.Code
	set, err := h.policySvc.QueryPolicy(ctx, req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, h.aggregateMemberSet(ctx, set.Items))
}

// QueryNamespaceMemberOptions 添加成员时的用户/空间角色选项（负责人 / member_manage / 超管）
func (h *NamespaceRestfulApiHandler) QueryNamespaceMemberOptions(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceByPathID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := h.requireNamespaceMemberManage(r, ns); err != nil {
		response.Failed(w, err)
		return
	}

	ctx := r.Request.Context()
	userReq := user.NewQueryUserRequest()
	userReq.PageSize = 1000
	userSet, err := h.userSvc.QueryUser(ctx, userReq)
	if err != nil {
		response.Failed(w, err)
		return
	}

	roleReq := role.NewQueryRoleRequest()
	roleReq.PageSize = 1000
	roleReq.Scope = role.SCOPE_NAMESPACE
	roleSet, err := h.roleSvc.QueryRole(ctx, roleReq)
	if err != nil {
		response.Failed(w, err)
		return
	}

	users := make([]*NamespaceMemberUserRef, 0, len(userSet.Items))
	for _, u := range userSet.Items {
		users = append(users, &NamespaceMemberUserRef{
			Id:       u.Id,
			UserName: u.UserName,
			NickName: u.NickName,
			IsAdmin:  u.IsAdmin,
		})
	}

	roles := make([]*NamespaceMemberRoleRef, 0, len(roleSet.Items))
	var defaultRoleId uint64
	for _, item := range roleSet.Items {
		if !item.IsEnabled() {
			continue
		}
		roles = append(roles, &NamespaceMemberRoleRef{
			Id:          item.Id,
			Name:        item.Name,
			DisplayName: item.DisplayName,
			Description: item.Description,
			Scope:       item.Scope,
			Enabled:     item.IsEnabled(),
		})
		if item.Name == role.ROLE_MEMBER {
			defaultRoleId = item.Id
		}
	}
	sort.SliceStable(roles, func(i, j int) bool {
		return role.NamespaceRoleSortKey(roles[i].Name) < role.NamespaceRoleSortKey(roles[j].Name)
	})

	response.Success(w, &NamespaceMemberOptions{
		Users:           users,
		Roles:           roles,
		DefaultRoleId:   defaultRoleId,
		DefaultRoleName: role.ROLE_MEMBER,
	})
}

// AddNamespaceMember 将用户添加到空间并绑定空间角色（负责人 / member_manage / 超管）
func (h *NamespaceRestfulApiHandler) AddNamespaceMember(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceByPathID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := h.requireNamespaceMemberManage(r, ns); err != nil {
		response.Failed(w, err)
		return
	}

	req := &AddNamespaceMemberRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.UserId == 0 {
		response.Failed(w, exception.NewBadRequest("user_id is required"))
		return
	}
	if len(req.RoleIds) == 0 {
		rid, err := h.resolveBuiltinNamespaceRoleID(r.Request.Context(), role.ROLE_MEMBER)
		if err != nil {
			response.Failed(w, err)
			return
		}
		req.RoleIds = []uint64{rid}
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	ins, err := h.policySvc.CreatePolicy(r.Request.Context(), &policy.CreatePolicyRequest{
		UserId:    req.UserId,
		RoleIds:   req.RoleIds,
		Namespace: ns.Code,
		Enabled:   enabled,
		ExpiredAt: req.ExpiredAt,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}

	h.recordNamespaceMemberEvent(r, ns, event.TypeNamespaceMemberAdded, "添加空间成员", req.UserId)

	q := policy.NewQueryPolicyRequest()
	q.PageSize = 200
	q.Namespace = ns.Code
	q.AddUserId(req.UserId)
	set, err := h.policySvc.QueryPolicy(r.Request.Context(), q)
	if err != nil {
		response.Failed(w, err)
		return
	}
	views := h.aggregateMemberSet(r.Request.Context(), set.Items).Items
	if len(views) == 0 {
		response.Success(w, &NamespaceMemberView{Policy: *ins})
		return
	}
	response.Success(w, views[0])
}

// UpdateNamespaceMember 调整空间内用户角色集合（按成员策略 id 定位用户，整体替换角色）
func (h *NamespaceRestfulApiHandler) UpdateNamespaceMember(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceByPathID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := h.requireNamespaceMemberManage(r, ns); err != nil {
		response.Failed(w, err)
		return
	}

	req := &UpdateNamespaceMemberRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Id == 0 || len(req.RoleIds) == 0 {
		response.Failed(w, exception.NewBadRequest("id and role_ids are required"))
		return
	}

	ctx := r.Request.Context()
	descReq := policy.NewDescribePolicyRequest()
	descReq.SetId(req.Id)
	existing, err := h.policySvc.DescribePolicy(ctx, descReq)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if existing.Namespace != ns.Code {
		response.Failed(w, exception.NewBadRequest("policy does not belong to this namespace"))
		return
	}
	if ns.IsOwner(existing.UserId) && req.Enabled != nil && !*req.Enabled {
		response.Failed(w, exception.NewBadRequest("不能停用空间负责人的授权，请先转让负责人"))
		return
	}

	enabled := existing.Enabled
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	// 查出该用户在本空间全部授权，同步到目标角色集
	q := policy.NewQueryPolicyRequest()
	q.PageSize = 200
	q.Namespace = ns.Code
	q.AddUserId(existing.UserId)
	set, err := h.policySvc.QueryPolicy(ctx, q)
	if err != nil {
		response.Failed(w, err)
		return
	}
	want := map[uint64]struct{}{}
	for _, rid := range req.RoleIds {
		want[rid] = struct{}{}
	}
	have := map[uint64]*policy.Policy{}
	for _, p := range set.Items {
		p.EnsureRoleIds()
		have[p.RoleId] = p
	}

	for rid := range want {
		if p, ok := have[rid]; ok {
			if p.Enabled != enabled || (req.ExpiredAt != nil || p.ExpiredAt != nil) {
				upd := &policy.UpdatePolicyRequest{
					GetRequest: common.GetRequest{Id: p.Id},
					CreatePolicyRequest: policy.CreatePolicyRequest{
						RoleId:    rid,
						RoleIds:   []uint64{rid},
						UserId:    existing.UserId,
						Namespace: ns.Code,
						Enabled:   enabled,
						ExpiredAt: req.ExpiredAt,
						GrantType: p.GrantType,
						Source:    p.Source,
					},
				}
				if _, err := h.policySvc.UpdatePolicy(ctx, upd); err != nil {
					response.Failed(w, err)
					return
				}
			}
			continue
		}
		if _, err := h.policySvc.CreatePolicy(ctx, &policy.CreatePolicyRequest{
			RoleId:    rid,
			RoleIds:   []uint64{rid},
			UserId:    existing.UserId,
			Namespace: ns.Code,
			Enabled:   enabled,
			ExpiredAt: req.ExpiredAt,
		}); err != nil {
			response.Failed(w, err)
			return
		}
	}
	for rid, p := range have {
		if _, ok := want[rid]; ok {
			continue
		}
		del := policy.NewDeletePolicyRequest()
		del.SetId(p.Id)
		if _, err := h.policySvc.DeletePolicy(ctx, del); err != nil {
			response.Failed(w, err)
			return
		}
	}

	h.recordNamespaceMemberEvent(r, ns, event.TypeNamespaceMemberUpdated, "调整空间成员角色", existing.UserId)

	q2 := policy.NewQueryPolicyRequest()
	q2.PageSize = 200
	q2.Namespace = ns.Code
	q2.AddUserId(existing.UserId)
	set2, err := h.policySvc.QueryPolicy(ctx, q2)
	if err != nil {
		response.Failed(w, err)
		return
	}
	views := h.aggregateMemberSet(ctx, set2.Items).Items
	if len(views) == 0 {
		response.Success(w, &NamespaceMemberView{})
		return
	}
	response.Success(w, views[0])
}

// DeleteNamespaceMember 从空间移除用户全部授权（负责人 / member_manage / 超管）
func (h *NamespaceRestfulApiHandler) DeleteNamespaceMember(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceByPathID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := h.requireNamespaceMemberManage(r, ns); err != nil {
		response.Failed(w, err)
		return
	}

	req := &DeleteNamespaceMemberRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("parse body error, %s", err))
		return
	}
	if req.Id == 0 {
		response.Failed(w, exception.NewBadRequest("id is required"))
		return
	}

	ctx := r.Request.Context()
	descReq := policy.NewDescribePolicyRequest()
	descReq.SetId(req.Id)
	existing, err := h.policySvc.DescribePolicy(ctx, descReq)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if existing.Namespace != ns.Code {
		response.Failed(w, exception.NewBadRequest("policy does not belong to this namespace"))
		return
	}
	if ns.IsOwner(existing.UserId) {
		response.Failed(w, exception.NewBadRequest("不能移除空间负责人，请先在编辑空间中转让负责人"))
		return
	}

	q := policy.NewQueryPolicyRequest()
	q.PageSize = 200
	q.Namespace = ns.Code
	q.AddUserId(existing.UserId)
	set, err := h.policySvc.QueryPolicy(ctx, q)
	if err != nil {
		response.Failed(w, err)
		return
	}
	var last *policy.Policy
	for _, p := range set.Items {
		delReq := policy.NewDeletePolicyRequest()
		delReq.SetId(p.Id)
		ins, err := h.policySvc.DeletePolicy(ctx, delReq)
		if err != nil {
			response.Failed(w, err)
			return
		}
		last = ins
	}

	h.recordNamespaceMemberEvent(r, ns, event.TypeNamespaceMemberRemoved, "移除空间成员", existing.UserId)

	response.Success(w, last)
}

func (h *NamespaceRestfulApiHandler) recordNamespaceMemberEvent(
	r *restful.Request,
	ns *namespace.Namespace,
	typ, message string,
	memberUserID uint64,
) {
	if ns == nil {
		return
	}
	operator := ""
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		operator = tk.UserName
	}
	event.Record(r.Request.Context(), event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(typ).
		SetResourceKind(event.ResourceKindNamespace).
		SetResourceName(ns.Code).
		SetMessage(fmt.Sprintf("%s（user_id=%d）", message, memberUserID)).
		SetOperator(operator).
		SetLabel(event.LabelNamespaceID, strconv.FormatUint(ns.Id, 10)))
}

func (h *NamespaceRestfulApiHandler) resolveBuiltinNamespaceRoleID(ctx context.Context, name string) (uint64, error) {
	return role.ResolveIDByName(ctx, name)
}

func (h *NamespaceRestfulApiHandler) loadNamespaceByPathID(r *restful.Request) (*namespace.Namespace, error) {
	req := namespace.NewDescribeNamespaceRequest()
	if err := req.SetIdByString(r.PathParameter("id")); err != nil {
		return nil, exception.NewBadRequest("parse id error, %s", err)
	}
	return h.svc.DescribeNamespace(r.Request.Context(), req)
}

// requireNamespaceMemberManage 空间负责人、有效超管，或持有 member_manage 可管理成员。
func (h *NamespaceRestfulApiHandler) requireNamespaceMemberManage(r *restful.Request, ns *namespace.Namespace) error {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		return exception.NewUnauthorized("请先登录")
	}
	ctx := r.Request.Context()
	if authz.IsEffectiveAdmin(ctx, tk) || ns.IsOwner(tk.UserId) {
		return nil
	}
	eff, err := authz.ResolveEffectiveAuthzCached(ctx, tk, ns.Code)
	if err != nil {
		return err
	}
	if authz.HasPermission(eff.Permissions, permission.PermMcenterNamespaceMemberManage) {
		return nil
	}
	return exception.NewPermissionDeny("仅空间负责人、空间管理员或持有成员管理权限者可管理空间用户")
}

func (h *NamespaceRestfulApiHandler) aggregateMemberSet(ctx context.Context, items []*policy.Policy) *NamespaceMemberSet {
	views := h.toMemberViews(ctx, items)
	byUser := map[uint64]*NamespaceMemberView{}
	order := make([]uint64, 0)
	for _, v := range views {
		uid := v.UserId
		if existing, ok := byUser[uid]; ok {
			existing.RoleIds = mergeUint64(existing.RoleIds, v.RoleIds)
			existing.Roles = mergeRoleRefs(existing.Roles, v.Roles)
			// 代表行取最早创建的 policy id，便于后续更新定位
			if v.Id < existing.Id {
				existing.Id = v.Id
			}
			continue
		}
		cp := *v
		byUser[uid] = &cp
		order = append(order, uid)
	}
	out := make([]*NamespaceMemberView, 0, len(order))
	for _, uid := range order {
		out = append(out, byUser[uid])
	}
	return &NamespaceMemberSet{Total: int64(len(out)), Items: out}
}

func mergeUint64(a, b []uint64) []uint64 {
	seen := map[uint64]struct{}{}
	out := make([]uint64, 0, len(a)+len(b))
	for _, id := range append(a, b...) {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func mergeRoleRefs(a, b []*NamespaceMemberRoleRef) []*NamespaceMemberRoleRef {
	seen := map[uint64]struct{}{}
	out := make([]*NamespaceMemberRoleRef, 0, len(a)+len(b))
	for _, r := range append(a, b...) {
		if r == nil {
			continue
		}
		if _, ok := seen[r.Id]; ok {
			continue
		}
		seen[r.Id] = struct{}{}
		out = append(out, r)
	}
	return out
}

func (h *NamespaceRestfulApiHandler) toMemberViews(ctx context.Context, items []*policy.Policy) []*NamespaceMemberView {
	views := make([]*NamespaceMemberView, 0, len(items))
	roleCache := map[uint64]*NamespaceMemberRoleRef{}
	userCache := map[uint64]*NamespaceMemberUserRef{}

	for _, item := range items {
		item.EnsureRoleIds()
		view := &NamespaceMemberView{Policy: *item}

		if len(item.RoleIds) > 0 {
			view.Roles = make([]*NamespaceMemberRoleRef, 0, len(item.RoleIds))
			for _, roleId := range item.RoleIds {
				if cached, ok := roleCache[roleId]; ok {
					view.Roles = append(view.Roles, cached)
					continue
				}
				roleReq := role.NewDescribeRoleRequest()
				roleReq.SetId(roleId)
				if roleIns, err := h.roleSvc.DescribeRole(ctx, roleReq); err == nil {
					ref := &NamespaceMemberRoleRef{
						Id:          roleIns.Id,
						Name:        roleIns.Name,
						DisplayName: roleIns.DisplayName,
						Scope:       roleIns.Scope,
						Enabled:     roleIns.IsEnabled(),
					}
					roleCache[roleId] = ref
					view.Roles = append(view.Roles, ref)
				}
			}
		}

		if item.UserId > 0 {
			if cached, ok := userCache[item.UserId]; ok {
				view.User = cached
			} else {
				userReq := &user.DescribeUserRequest{
					DescribeBy:    user.DESCRIBE_BY_ID,
					DescribeValue: strconv.FormatUint(item.UserId, 10),
				}
				if userIns, err := h.userSvc.DescribeUser(ctx, userReq); err == nil {
					ref := &NamespaceMemberUserRef{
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
