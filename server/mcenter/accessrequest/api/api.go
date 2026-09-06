package api

import (
	"context"
	"fmt"
	"sort"

	"github.com/infraboard/shipdeck/server/mcenter/accessrequest"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/mcenter/user"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&AccessRequestRestfulApiHandler{})
}

type AccessRequestRestfulApiHandler struct {
	ioc.ObjectImpl
	svc     accessrequest.Service
	roleSvc role.Service
	nsSvc   namespace.Service
	userSvc user.Service
	permSvc permission.Service
}

func (h *AccessRequestRestfulApiHandler) Name() string { return "access_request" }

func (h *AccessRequestRestfulApiHandler) Init() error {
	h.svc = accessrequest.GetService()
	h.roleSvc = role.GetService()
	h.nsSvc = namespace.GetService()
	h.userSvc = user.GetService()
	h.permSvc = permission.GetService()

	tags := []string{"权限申请"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.Catalog).
		Doc("权限申请字典（状态/授权类型）").
		Notes("权限申请字典（状态/授权类型）。返回枚举/选项目录。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("").To(h.Query).
		Doc("权限申请列表").
		Notes("权限申请列表。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.QueryParameter("namespace", "空间").DataType("string")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Param(restful.QueryParameter("mine", "仅我的申请").DataType("boolean")).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("/role_options").To(h.RoleOptions).
		Doc("可申请的角色选项（含能力摘要；空间角色 + 全局角色只读列表）").
		Notes("可申请的角色选项（含能力摘要；空间角色 + 全局角色只读列表）。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string")).
		Returns(200, "OK", nil))

	ws.Route(ws.POST("").To(h.Create).
		Doc("提交权限申请").
		Notes("提交权限申请。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterAccessRequestCreate)).
		Reads(accessrequest.CreateAccessRequest{}).
		Returns(200, "OK", accessrequest.AccessRequest{}))

	ws.Route(ws.POST("/{id}/approve").To(h.Approve).
		Doc("同意申请").
		Notes("同意申请。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.PathParameter("id", "申请单 Id")).
		Returns(200, "OK", accessrequest.AccessRequest{}))

	ws.Route(ws.POST("/{id}/reject").To(h.Reject).
		Doc("拒绝申请").
		Notes("拒绝申请。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.PathParameter("id", "申请单 Id")).
		Returns(200, "OK", accessrequest.AccessRequest{}))

	ws.Route(ws.POST("/{id}/cancel").To(h.Cancel).
		Doc("撤销申请").
		Notes("撤销申请。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Param(restful.PathParameter("id", "申请单 Id")).
		Returns(200, "OK", accessrequest.AccessRequest{}))

	return nil
}

// AccessRequestView 列表/详情展示（含申请人与角色可读名）。
type AccessRequestView struct {
	*accessrequest.AccessRequest
	ApplicantName        string `json:"applicant_name,omitempty"`
	ApplicantNickName    string `json:"applicant_nick_name,omitempty"`
	TargetRoleName       string `json:"target_role_name,omitempty"`
	TargetRoleDisplayName string `json:"target_role_display_name,omitempty"`
}

func (h *AccessRequestRestfulApiHandler) Catalog(r *restful.Request, w *restful.Response) {
	response.Success(w, accessrequest.DefaultAccessRequestCatalog())
}

func (h *AccessRequestRestfulApiHandler) Create(r *restful.Request, w *restful.Response) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("请先登录"))
		return
	}
	req := accessrequest.NewCreateAccessRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ApplicantId = tk.UserId
	if req.Namespace == "" {
		req.Namespace = tk.CurrentNamespace()
	}
	if err := h.ensureRoleAppliable(r.Request.Context(), req.TargetRoleId); err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.svc.Create(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

type roleOption struct {
	Id              uint64   `json:"id" description:"资源 Id"`
	Name            string   `json:"name" description:"名称"`
	DisplayName     string   `json:"display_name" description:"展示名称"`
	Scope           string   `json:"scope" description:"作用域"`
	Description     string   `json:"description,omitempty" description:"描述"`
	Capabilities    []string `json:"capabilities,omitempty"` // 人话能力列表（申请/审批预览；前端可折叠）
	CapabilityTotal int      `json:"capability_total"`
	HasWildcard     bool     `json:"has_wildcard"`
}

func (h *AccessRequestRestfulApiHandler) RoleOptions(r *restful.Request, w *restful.Response) {
	req := role.NewQueryRoleRequest()
	req.PageSize = 500
	set, err := h.roleSvc.QueryRole(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	labelByCode := map[string]string{}
	for _, s := range permission.BuiltinPermissions() {
		labelByCode[s.Code] = s.DisplayName
	}
	out := make([]*roleOption, 0, len(set.Items))
	ctx := r.Request.Context()
	for _, item := range set.Items {
		if !item.IsEnabled() {
			continue
		}
		if isPrivilegedRoleName(item.Name) {
			continue
		}
		opt := &roleOption{
			Id:          item.Id,
			Name:        item.Name,
			DisplayName: item.DisplayName,
			Scope:       item.Scope,
			Description: item.Description,
		}
		codes, err := h.permSvc.ListRolePermissions(ctx, permission.NewListRolePermissionsRequest(item.Id))
		if err == nil {
			opt.CapabilityTotal = len(codes)
			for _, code := range codes {
				if code == permission.PermAll {
					opt.HasWildcard = true
					continue
				}
				label := labelByCode[code]
				if label == "" {
					label = code
				}
				opt.Capabilities = append(opt.Capabilities, label)
			}
			if opt.HasWildcard {
				opt.Capabilities = []string{"平台全部能力（超管级）"}
				opt.CapabilityTotal = 1
			}
		}
		out = append(out, opt)
	}
	sort.SliceStable(out, func(i, j int) bool {
		si, sj := role.NamespaceRoleSortKey(out[i].Name), role.NamespaceRoleSortKey(out[j].Name)
		if si != sj {
			return si < sj
		}
		return out[i].Name < out[j].Name
	})
	response.Success(w, map[string]any{"items": out, "total": len(out)})
}

func (h *AccessRequestRestfulApiHandler) Query(r *restful.Request, w *restful.Response) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("请先登录"))
		return
	}
	req := accessrequest.NewQueryAccessRequest()
	_ = binding.Query.Bind(r.Request, req)
	ctx := r.Request.Context()
	mineOnly := r.QueryParameter("mine") == "true"
	if mineOnly {
		req.ApplicantId = tk.UserId
	} else if !authz.IsEffectiveAdmin(ctx, tk) {
		ns := req.Namespace
		if ns == "" {
			ns = tk.CurrentNamespace()
			req.Namespace = ns
		}
		if err := h.ensureCanListNamespace(ctx, tk, ns); err != nil {
			response.Failed(w, err)
			return
		}
	}
	if req.PageSize == 0 {
		req.PageSize = 50
	}
	set, err := h.svc.Query(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	views := h.enrichViews(ctx, set.Items)
	response.Success(w, map[string]any{"total": set.Total, "items": views})
}

func (h *AccessRequestRestfulApiHandler) enrichViews(ctx context.Context, items []*accessrequest.AccessRequest) []*AccessRequestView {
	out := make([]*AccessRequestView, 0, len(items))
	if len(items) == 0 {
		return out
	}
	userIDs := make([]uint64, 0)
	roleIDs := make([]uint64, 0)
	seenU := map[uint64]struct{}{}
	seenR := map[uint64]struct{}{}
	for _, it := range items {
		if it == nil {
			continue
		}
		if _, ok := seenU[it.ApplicantId]; !ok && it.ApplicantId > 0 {
			seenU[it.ApplicantId] = struct{}{}
			userIDs = append(userIDs, it.ApplicantId)
		}
		if _, ok := seenR[it.TargetRoleId]; !ok && it.TargetRoleId > 0 {
			seenR[it.TargetRoleId] = struct{}{}
			roleIDs = append(roleIDs, it.TargetRoleId)
		}
	}
	userMap := map[uint64]*user.User{}
	if len(userIDs) > 0 {
		uq := user.NewQueryUserRequest()
		uq.PageSize = 500
		uq.AddUser(userIDs...)
		if uset, err := h.userSvc.QueryUser(ctx, uq); err == nil {
			for _, u := range uset.Items {
				userMap[u.Id] = u
			}
		}
	}
	roleMap := map[uint64]*role.Role{}
	if len(roleIDs) > 0 {
		if rset, err := h.roleSvc.QueryRole(ctx, role.NewQueryRoleRequest().AddRoleId(roleIDs...)); err == nil {
			for _, rr := range rset.Items {
				roleMap[rr.Id] = rr
			}
		}
	}
	for _, it := range items {
		if it == nil {
			continue
		}
		v := &AccessRequestView{AccessRequest: it}
		if u := userMap[it.ApplicantId]; u != nil {
			v.ApplicantName = u.UserName
			v.ApplicantNickName = u.NickName
		} else if it.ApplicantId > 0 {
			v.ApplicantName = fmt.Sprintf("用户#%d", it.ApplicantId)
		}
		if rr := roleMap[it.TargetRoleId]; rr != nil {
			v.TargetRoleName = rr.Name
			v.TargetRoleDisplayName = rr.DisplayName
			if v.TargetRoleDisplayName == "" {
				v.TargetRoleDisplayName = rr.Name
			}
		}
		out = append(out, v)
	}
	return out
}

func (h *AccessRequestRestfulApiHandler) Approve(r *restful.Request, w *restful.Response) {
	h.review(r, w, true)
}

func (h *AccessRequestRestfulApiHandler) Reject(r *restful.Request, w *restful.Response) {
	h.review(r, w, false)
}

func (h *AccessRequestRestfulApiHandler) review(r *restful.Request, w *restful.Response, approve bool) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("请先登录"))
		return
	}
	req := &accessrequest.ReviewAccessRequest{}
	_ = r.ReadEntity(req)
	if err := req.SetIdByString(r.PathParameter("id")); err != nil {
		response.Failed(w, exception.NewBadRequest("parse id error, %s", err))
		return
	}
	desc := &accessrequest.DescribeAccessRequest{}
	desc.SetId(req.Id)
	ins, err := h.svc.Describe(r.Request.Context(), desc)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := h.ensureCanReview(r, tk, ins); err != nil {
		response.Failed(w, err)
		return
	}
	if approve {
		if err := h.ensureRoleAppliable(r.Request.Context(), ins.TargetRoleId); err != nil {
			response.Failed(w, err)
			return
		}
	}
	var out *accessrequest.AccessRequest
	if approve {
		out, err = h.svc.Approve(r.Request.Context(), req, tk.UserId)
	} else {
		out, err = h.svc.Reject(r.Request.Context(), req, tk.UserId)
	}
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AccessRequestRestfulApiHandler) Cancel(r *restful.Request, w *restful.Response) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("请先登录"))
		return
	}
	req := &accessrequest.CancelAccessRequest{}
	if err := req.SetIdByString(r.PathParameter("id")); err != nil {
		response.Failed(w, exception.NewBadRequest("parse id error, %s", err))
		return
	}
	ins, err := h.svc.Cancel(r.Request.Context(), req, tk.UserId)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *AccessRequestRestfulApiHandler) ensureCanReview(r *restful.Request, tk *token.Token, ins *accessrequest.AccessRequest) error {
	ctx := r.Request.Context()
	if authz.IsEffectiveAdmin(ctx, tk) {
		return nil
	}
	if ins.Namespace == namespace.GLOBAL_NS_NAME {
		return exception.NewPermissionDeny("仅全局管理员可审批全局角色申请")
	}
	return h.ensureCanListNamespace(ctx, tk, ins.Namespace)
}

func (h *AccessRequestRestfulApiHandler) ensureCanListNamespace(ctx context.Context, tk *token.Token, nsCode string) error {
	if authz.IsEffectiveAdmin(ctx, tk) {
		return nil
	}
	nsReq := namespace.NewQueryNamespaceRequest()
	nsReq.PageSize = 20
	nsReq.OwnerUserId = tk.UserId
	set, err := h.nsSvc.QueryNamespace(ctx, nsReq)
	if err != nil {
		return err
	}
	for _, ns := range set.Items {
		if ns.Code == nsCode {
			return nil
		}
	}
	eff, err := authz.ResolveEffectiveAuthzCached(ctx, tk, nsCode)
	if err != nil {
		return err
	}
	if authz.HasPermission(eff.Permissions, permission.PermMcenterAccessRequestReview) ||
		authz.HasPermission(eff.Permissions, permission.PermMcenterNamespaceMemberManage) {
		return nil
	}
	return exception.NewPermissionDeny("无权查看或审批该空间的权限申请")
}

func (h *AccessRequestRestfulApiHandler) ensureRoleAppliable(ctx context.Context, roleID uint64) error {
	if roleID == 0 {
		return exception.NewBadRequest("target_role_id is required")
	}
	rReq := role.NewDescribeRoleRequest()
	rReq.SetId(roleID)
	item, err := h.roleSvc.DescribeRole(ctx, rReq)
	if err != nil {
		return err
	}
	if isPrivilegedRoleName(item.Name) {
		return exception.NewBadRequest("不可申请或审批超管角色")
	}
	return nil
}

func isPrivilegedRoleName(name string) bool {
	return name == role.ROLE_ADMIN
}
