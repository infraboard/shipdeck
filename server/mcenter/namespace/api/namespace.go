package api

import (
	"context"
	"strconv"

	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/user"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *NamespaceRestfulApiHandler) QueryNamespace(r *restful.Request, w *restful.Response) {
	req := namespace.NewQueryNamespaceRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}

	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	// 无空间管理 / 平台资产配置权时，仅返回已加入空间，避免全表目录泄露
	if tk != nil && !h.canListAllNamespaces(ctx, tk) {
		allowed, err := h.resolveJoinedNamespaceCodes(ctx, tk.UserId)
		if err != nil {
			response.Failed(w, err)
			return
		}
		codes := make([]string, 0, len(allowed))
		for code := range allowed {
			codes = append(codes, code)
		}
		req.AddCodes(codes...)
		if len(req.Codes) == 0 {
			response.Success(w, &NamespaceSet{Total: 0, Items: []*NamespaceView{}})
			return
		}
	}

	set, err := h.svc.QueryNamespace(ctx, req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	withOwner := r.QueryParameter("with_owner") == "true"
	response.Success(w, &NamespaceSet{
		Total: set.Total,
		Items: h.toNamespaceViews(ctx, set.Items, withOwner),
	})
}

// canListAllNamespaces 全量空间目录：超管、空间管理、平台环境管理（Env 可见空间配置）。
func (h *NamespaceRestfulApiHandler) canListAllNamespaces(ctx context.Context, tk *token.Token) bool {
	if tk == nil {
		return false
	}
	if authz.IsEffectiveAdmin(ctx, tk) {
		return true
	}
	eff, err := authz.ResolveEffectiveAuthzCached(ctx, tk, tk.CurrentNamespace())
	if err != nil || eff == nil {
		return false
	}
	return authz.HasPermission(eff.Permissions, permission.PermMcenterNamespaceManage) ||
		authz.HasPermission(eff.Permissions, permission.PermCmdbEnvManage) ||
		authz.HasPermission(eff.Permissions, permission.PermMcenterSysconfigManage)
}

// requireNamespaceVisible 可读空间详情/成员名册：已加入、负责人、全量目录权或超管。
func (h *NamespaceRestfulApiHandler) requireNamespaceVisible(r *restful.Request, ns *namespace.Namespace) error {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		return exception.NewUnauthorized("请先登录")
	}
	if ns == nil {
		return exception.NewNotFound("namespace not found")
	}
	ctx := r.Request.Context()
	if h.canListAllNamespaces(ctx, tk) {
		return nil
	}
	if ns.IsOwner(tk.UserId) {
		return nil
	}
	allowed, err := h.resolveJoinedNamespaceCodes(ctx, tk.UserId)
	if err != nil {
		return err
	}
	if allowed[ns.Code] {
		return nil
	}
	return exception.NewPermissionDeny("无权查看该项目空间")
}

// requireNamespaceServiceAccountManage 在 path 空间校验服务账号管理权（避免仅校验当前会话空间）。
func (h *NamespaceRestfulApiHandler) requireNamespaceServiceAccountManage(r *restful.Request, ns *namespace.Namespace) error {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		return exception.NewUnauthorized("请先登录")
	}
	if ns == nil {
		return exception.NewNotFound("namespace not found")
	}
	ctx := r.Request.Context()
	if authz.IsEffectiveAdmin(ctx, tk) || ns.IsOwner(tk.UserId) {
		return nil
	}
	eff, err := authz.ResolveEffectiveAuthzCached(ctx, tk, ns.Code)
	if err != nil {
		return err
	}
	if authz.HasPermission(eff.Permissions, permission.PermMcenterServiceAccountManage) {
		return nil
	}
	return exception.NewPermissionDeny("无权管理该空间的服务账号")
}

// QueryMyNamespace 返回当前用户可切换的工作空间（含 default）
func (h *NamespaceRestfulApiHandler) QueryMyNamespace(r *restful.Request, w *restful.Response) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("请先登录"))
		return
	}

	ctx := r.Request.Context()
	allowed, err := h.resolveJoinedNamespaceCodes(ctx, tk.UserId)
	if err != nil {
		response.Failed(w, err)
		return
	}
	codes := make([]string, 0, len(allowed))
	for code := range allowed {
		codes = append(codes, code)
	}
	if len(codes) == 0 {
		response.Success(w, &NamespaceSet{Total: 0, Items: []*NamespaceView{}})
		return
	}

	req := namespace.NewQueryNamespaceRequest()
	req.PageSize = 1000
	enabled := true
	req.Enabled = &enabled
	req.AddCodes(codes...)

	set, err := h.svc.QueryNamespace(ctx, req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, &NamespaceSet{
		Total: set.Total,
		Items: h.toNamespaceViews(ctx, set.Items, false),
	})
}

// resolveJoinedNamespaceCodes 用户可切换的工作空间：default + 空间级授权 + 负责的空间。
// 全局授权（namespace=*）不展开为全部空间。
func (h *NamespaceRestfulApiHandler) resolveJoinedNamespaceCodes(ctx context.Context, userId uint64) (map[string]bool, error) {
	allowed := map[string]bool{
		namespace.DEFAULT_NS_NAME: true,
		namespace.SYSTEM_NS_CODE:  true,
	}

	pReq := policy.NewQueryPolicyRequest().AddUserId(userId).SetEnabled(true)
	pReq.PageSize = 1000
	pSet, err := h.policySvc.QueryPolicy(ctx, pReq)
	if err != nil {
		return nil, err
	}

	for _, p := range pSet.Items {
		if !p.IsEffective() {
			continue
		}
		if p.Namespace == "" || p.Namespace == namespace.GLOBAL_NS_NAME {
			continue
		}
		allowed[p.Namespace] = true
	}

	ownedReq := namespace.NewQueryNamespaceRequest()
	ownedReq.PageSize = 1000
	ownedReq.OwnerUserId = userId
	owned, err := h.svc.QueryNamespace(ctx, ownedReq)
	if err != nil {
		return nil, err
	}
	for _, item := range owned.Items {
		allowed[item.Code] = true
	}

	return allowed, nil
}

func (h *NamespaceRestfulApiHandler) DescribeNamespace(r *restful.Request, w *restful.Response) {
	req := namespace.NewDescribeNamespaceRequest()
	if err := req.SetIdByString(r.PathParameter("id")); err != nil {
		response.Failed(w, exception.NewBadRequest("parse id error, %s", err))
		return
	}

	ins, err := h.svc.DescribeNamespace(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := h.requireNamespaceVisible(r, ins); err != nil {
		response.Failed(w, err)
		return
	}

	views := h.toNamespaceViews(r.Request.Context(), []*namespace.Namespace{ins}, true)
	if len(views) == 0 {
		response.Success(w, &NamespaceView{Namespace: *ins})
		return
	}
	response.Success(w, views[0])
}

func (h *NamespaceRestfulApiHandler) CreateNamespace(r *restful.Request, w *restful.Response) {
	req := namespace.NewCreateNamespaceRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}

	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.UpdateBy = tk.UserName
		if req.OwnerUserId == 0 {
			req.OwnerUserId = tk.UserId
		}
	}

	ins, err := h.svc.CreateNamespace(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// 方案 1：负责人自动绑定空间业务运维（可管成员 + 空间业务能力）
	if ins.OwnerUserId > 0 {
		if err := h.ensureOwnerNamespaceRole(r.Request.Context(), ins); err != nil {
			del := namespace.NewDeleteNamespaceRequest()
			del.Id = ins.Id
			_, _ = h.svc.DeleteNamespace(r.Request.Context(), del)
			response.Failed(w, err)
			return
		}
	}

	response.Success(w, ins)
}

// ensureOwnerNamespaceRole 创建空间后为负责人写入 biz_ops（空间业务 + 成员管理）。
func (h *NamespaceRestfulApiHandler) ensureOwnerNamespaceRole(ctx context.Context, ns *namespace.Namespace) error {
	if ns == nil || ns.OwnerUserId == 0 || ns.Code == "" {
		return nil
	}
	rid, err := role.ResolveIDByName(ctx, role.ROLE_BIZ_OPS)
	if err != nil {
		return err
	}
	_, err = h.policySvc.CreatePolicy(ctx, &policy.CreatePolicyRequest{
		UserId:    ns.OwnerUserId,
		RoleIds:   []uint64{rid},
		Namespace: ns.Code,
		Enabled:   true,
		Source:    policy.SourceSystem,
	})
	return err
}

func (h *NamespaceRestfulApiHandler) UpdateNamespace(r *restful.Request, w *restful.Response) {
	req := namespace.NewUpdateNamespaceRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Id == 0 {
		response.Failed(w, exception.NewBadRequest("id is required"))
		return
	}

	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		if req.CreateBy == "" {
			req.CreateBy = tk.UserName
		}
	}

	ins, err := h.svc.UpdateNamespace(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) DeleteNamespace(r *restful.Request, w *restful.Response) {
	req := namespace.NewDeleteNamespaceRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("parse id error, %s", err))
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}

	ins, err := h.svc.DeleteNamespace(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

type NamespaceOwnerRef struct {
	Id       uint64 `json:"id" description:"资源 Id"`
	UserName string `json:"user_name" description:"user name"`
	NickName string `json:"nick_name,omitempty" description:"nick name"`
}

type NamespaceView struct {
	namespace.Namespace
	Owner *NamespaceOwnerRef `json:"owner,omitempty" description:"owner"`
}

type NamespaceSet struct {
	Total int64            `json:"total" description:"总数"`
	Items []*NamespaceView `json:"items" description:"列表项"`
}

func (h *NamespaceRestfulApiHandler) toNamespaceViews(
	ctx context.Context,
	items []*namespace.Namespace,
	withOwner bool,
) []*NamespaceView {
	views := make([]*NamespaceView, 0, len(items))
	ownerCache := map[uint64]*NamespaceOwnerRef{}

	for _, item := range items {
		view := &NamespaceView{Namespace: *item}
		if withOwner && item.OwnerUserId > 0 {
			if cached, ok := ownerCache[item.OwnerUserId]; ok {
				view.Owner = cached
			} else {
				userReq := &user.DescribeUserRequest{
					DescribeBy:    user.DESCRIBE_BY_ID,
					DescribeValue: strconv.FormatUint(item.OwnerUserId, 10),
				}
				if userIns, err := h.userSvc.DescribeUser(ctx, userReq); err == nil {
					ref := &NamespaceOwnerRef{
						Id:       userIns.Id,
						UserName: userIns.UserName,
						NickName: userIns.NickName,
					}
					ownerCache[item.OwnerUserId] = ref
					view.Owner = ref
				}
			}
		}
		views = append(views, view)
	}
	return views
}
