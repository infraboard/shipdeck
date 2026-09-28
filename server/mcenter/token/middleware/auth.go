// Package middleware 提供全站统一的 HTTP 鉴权 Filter（挂在 gorestful.RootRouter）。
//
// 设计约束（见 mcenter/AUTHZ_DESIGN.md §1.1 / §4.3）：
//   - 平台 RBAC / 能力判定只在本中间件 + 各模块 api Handler；
//   - 业务 impl 与模块间内部调用不得依赖本包做放行/拒绝；
//   - 其它模块对接：Metadata(Auth) / RequiredPerm / Required / OpenAPI；
//   - 不为 mcenter 单独再注册一套 Filter。
package middleware

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/endpoint"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/usage"
	"slices"
	"strings"
	"time"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
	"github.com/infraboard/mcube/v2/ioc/config/log"

	"github.com/rs/zerolog"
)

func init() {
	ioc.Config().Registry(&Checker{})
}

func Auth(v bool) (string, bool) {
	return endpoint.META_REQUIRED_AUTH_KEY, v
}

// Required 声明接口所需业务角色（OR）。
// Deprecated: 新接口请用 RequiredPerm；P5 后路由不应再依赖角色名。
func Required(roles ...string) (string, []string) {
	return endpoint.META_REQUIRED_ROLE_KEY, roles
}

// RequiredAPI 声明业务角色，并标记该接口对 API Token 开放。
// Deprecated: 请用 RequiredPerm + OpenAPI(true)。
func RequiredAPI(roles ...string) (string, []string) {
	out := make([]string, 0, len(roles)+1)
	out = append(out, roles...)
	if !slices.Contains(out, role.ROLE_API) {
		out = append(out, role.ROLE_API)
	}
	return endpoint.META_REQUIRED_ROLE_KEY, out
}

// RequiredPerm 声明接口所需能力码。
func RequiredPerm(perm string) (string, string) {
	return endpoint.META_PERM_KEY, perm
}

// OpenAPI 标记接口对 API Key 开放（替代 ROLE_API）。
func OpenAPI(v bool) (string, bool) {
	return endpoint.META_OPEN_TO_API_KEY, v
}

// RequiredAudit 声明接口须记操作审计。
func RequiredAudit(v bool) (string, bool) {
	return endpoint.META_REQUIRED_AUDIT_KEY, v
}

// RequiredApproval 声明接口须执行审批后才落地（通用；空间不可关）。
func RequiredApproval(v bool) (string, bool) {
	return endpoint.META_REQUIRED_APPROVAL_KEY, v
}

// ApprovalActions 同一路由仅这些 JSON action 走执行审批（逗号分隔，配合 RequiredApproval）。
func ApprovalActions(actions ...string) (string, string) {
	return endpoint.META_APPROVAL_ACTIONS_KEY, strings.Join(actions, ",")
}

type Checker struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	token  token.Service
	policy policy.Service
	role   role.Service
}

func (c *Checker) Name() string {
	return "auth_middleware"
}

func (c *Checker) Init() error {
	c.log = log.Sub(c.Name())
	c.token = token.GetService()
	c.policy = policy.GetService()
	c.role = role.GetService()

	gorestful.RootRouter().Filter(c.Check)
	return nil
}

func (c *Checker) Check(r *restful.Request, w *restful.Response, next *restful.FilterChain) {
	selected := r.SelectedRoute()
	if selected == nil {
		next.ProcessFilter(r, w)
		return
	}
	route := endpoint.NewEntryFromRestRouteReader(selected)
	if route == nil {
		next.ProcessFilter(r, w)
		return
	}

	var track *token.Token
	if route.RequiredAuth {
		tk, err := c.CheckToken(r)
		if err != nil {
			response.Failed(w, err)
			return
		}

		ctx := context.WithValue(r.Request.Context(), token.CTX_TOKEN_KEY, tk)
		r.Request = r.Request.WithContext(ctx)
		if isUsageTrackedAPIKey(tk) {
			track = tk
		}

		if err := c.CheckAPIAccess(ctx, tk, route); err != nil {
			observeAPIKeyDeny(r, track, route)
			response.Failed(w, err)
			return
		}

		// 双轨：优先能力码，否则回退角色名
		if route.HasRequiredPerm() {
			if err := c.CheckPerm(ctx, tk, route); err != nil {
				observeAPIKeyDeny(r, track, route)
				response.Failed(w, err)
				return
			}
		} else if route.HasRequiredRole() {
			if err := c.CheckRole(ctx, tk, route); err != nil {
				observeAPIKeyDeny(r, track, route)
				response.Failed(w, err)
				return
			}
		}
	}

	if route.RequiredApproval {
		if handled := c.InterceptRequiredApproval(r, w, route); handled {
			if route.RequiredAudit {
				RecordRequiredAudit(r, w, route)
			}
			return
		}
	}

	next.ProcessFilter(r, w)
	if route.RequiredAudit {
		RecordRequiredAudit(r, w, route)
	} else if shouldOptInReadAudit(r, route) {
		RecordOptInReadAudit(r, w, route)
	}
	if track != nil {
		observeAPIKeyRequest(r, w, track, route)
	}
}

func isUsageTrackedAPIKey(tk *token.Token) bool {
	return tk != nil && tk.IsAPICredential() && tk.CredentialKind() == token.CREDENTIAL_KIND_API_TOKEN
}

// shouldOptInReadAudit：API Key + OpenAPI 路由 + Key 开启 audit_reads（W2）。
func shouldOptInReadAudit(r *restful.Request, route *endpoint.RouteEntry) bool {
	if route == nil || !route.OpenToAPIKey {
		return false
	}
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil || !tk.IsAPICredential() || !tk.AuditReadsEnabled() {
		return false
	}
	return true
}

func observeAPIKeyDeny(r *restful.Request, tk *token.Token, route *endpoint.RouteEntry) {
	if tk == nil {
		return
	}
	usage.GetRecorder().Observe(usage.Event{
		TokenID:   tk.Id,
		Namespace: tk.NamespaceName,
		Kind:      token.CREDENTIAL_KIND_API_TOKEN,
		Denied:    true,
		Method:    routeMethod(route),
		Path:      routePath(route),
		IP:        usage.ClientIP(r.Request),
		UserAgent: r.Request.UserAgent(),
		At:        time.Now(),
	})
}

func observeAPIKeyRequest(r *restful.Request, w *restful.Response, tk *token.Token, route *endpoint.RouteEntry) {
	if tk == nil {
		return
	}
	// go-restful 未显式 WriteHeader 时 StatusCode 可能为 0，按成功 200 计。
	status := 200
	if w != nil {
		if code := w.StatusCode(); code > 0 {
			status = code
		}
	}
	usage.GetRecorder().Observe(usage.Event{
		TokenID:   tk.Id,
		Namespace: tk.NamespaceName,
		Kind:      token.CREDENTIAL_KIND_API_TOKEN,
		Status:    status,
		Method:    routeMethod(route),
		Path:      routePath(route),
		IP:        usage.ClientIP(r.Request),
		UserAgent: r.Request.UserAgent(),
		At:        time.Now(),
	})
}

func routeMethod(route *endpoint.RouteEntry) string {
	if route == nil {
		return ""
	}
	return route.Method
}

func routePath(route *endpoint.RouteEntry) string {
	if route == nil {
		return ""
	}
	return route.Path
}

func (c *Checker) CheckAPIAccess(ctx context.Context, tk *token.Token, route *endpoint.RouteEntry) error {
	if tk == nil || !tk.IsAPIToken() {
		return nil
	}
	if routeAllowsAPIAccess(route) {
		return nil
	}
	if c.apiKeyDebugOpens(ctx, tk, route) {
		return nil
	}
	return exception.NewPermissionDeny("该接口未对 API Token 开放，请使用已标注 OpenAPI / ROLE_API 的接口，或改用 PAT / 浏览器会话")
}

func (c *Checker) apiKeyDebugOpens(ctx context.Context, tk *token.Token, route *endpoint.RouteEntry) bool {
	if tk == nil || route == nil {
		return false
	}
	eff, err := authz.ResolveEffectiveAuthzCached(ctx, tk, tk.CurrentNamespace())
	if err != nil || eff == nil {
		return false
	}
	return authz.APIKeyDebugOpensRoute(eff, route.Perm)
}

func routeAllowsAPIAccess(route *endpoint.RouteEntry) bool {
	if route == nil {
		return false
	}
	if route.OpenToAPIKey {
		return true
	}
	for _, name := range route.RequiredRole {
		if role.IsAPIAccessMarker(name) {
			return true
		}
	}
	return false
}

func permissionRoles(required []string) []string {
	out := make([]string, 0, len(required))
	for _, name := range required {
		if role.IsAPIAccessMarker(name) {
			continue
		}
		out = append(out, name)
	}
	return out
}

func (c *Checker) CheckPerm(ctx context.Context, tk *token.Token, route *endpoint.RouteEntry) error {
	required := route.Perm
	if required == "" {
		return nil
	}
	// 会话超管旁路；API Key 永不旁路。PAT 若带 scopes 则按缩小权限校验。
	if !tk.IsAPIToken() && tk.IsAdmin && (!tk.IsPAT() || len(tk.Scopes()) == 0) {
		return nil
	}
	eff, err := authz.ResolveEffectiveAuthzCached(ctx, tk, tk.CurrentNamespace())
	if err != nil {
		return err
	}
	// 持有 admin 角色 / * 但 token.is_admin 未置位时，会话侧同样旁路
	if !tk.IsAPIToken() && eff.IsAdmin && (!tk.IsPAT() || len(tk.Scopes()) == 0) {
		return nil
	}
	if !authz.HasPermission(eff.Permissions, required) {
		return exception.NewPermissionDeny("缺少权限 %s（空间 %s）", required, tk.CurrentNamespace())
	}
	if tk.IsAPIToken() {
		if !authz.HasAgentDebug(eff) {
			scopes := tk.Scopes()
			if len(scopes) > 0 && !authz.HasPermission(scopes, required) {
				return exception.NewPermissionDeny("API Key scopes 不包含 %s", required)
			}
		}
	}
	if tk.IsPAT() {
		scopes := tk.Scopes()
		if len(scopes) > 0 && !authz.HasPermission(scopes, required) {
			return exception.NewPermissionDeny("PAT scopes 不包含 %s", required)
		}
	}
	return nil
}

func (c *Checker) CheckRole(ctx context.Context, tk *token.Token, route *endpoint.RouteEntry) error {
	if tk.IsAdmin {
		return nil
	}

	permRoles := permissionRoles(route.RequiredRole)
	if len(permRoles) == 0 {
		return nil
	}

	currentNs := tk.CurrentNamespace()

	policies, err := c.policy.QueryPolicy(ctx, policy.NewQueryPolicyRequest().
		AddUserId(tk.UserId).
		SetEnabled(true))
	if err != nil {
		return err
	}

	roleIds := make([]uint64, 0, len(policies.Items))
	for _, p := range policies.Items {
		if !p.IsEffective() {
			continue
		}
		if p.Namespace == namespace.GLOBAL_NS_NAME || p.Namespace == currentNs {
			p.EnsureRoleIds()
			roleIds = append(roleIds, p.RoleIds...)
		}
	}

	if len(roleIds) == 0 {
		return exception.NewPermissionDeny("当前空间 %s 无权限访问", currentNs)
	}

	roles, err := c.role.QueryRole(ctx, role.NewQueryRoleRequest().AddRoleId(roleIds...))
	if err != nil {
		return err
	}

	for _, r := range roles.Items {
		if !r.IsEnabled() {
			continue
		}
		if !slices.Contains(permRoles, r.Name) {
			continue
		}
		if r.IsNamespaceScope() {
			if c.hasNamespacePolicy(policies.Items, r.Id, currentNs) {
				return nil
			}
			continue
		}
		return nil
	}

	return exception.NewPermissionDeny("当前空间 %s 无权限访问", currentNs)
}

func (c *Checker) hasNamespacePolicy(items []*policy.Policy, roleId uint64, ns string) bool {
	for _, p := range items {
		if p.Namespace == ns && p.IsEffective() && p.HasRole(roleId) {
			return true
		}
	}
	return false
}

func (c *Checker) CheckToken(r *restful.Request) (*token.Token, error) {
	v := token.GetAccessTokenFromHTTP(r.Request)
	if v == "" {
		return nil, exception.NewUnauthorized("请先登录")
	}

	tk, err := c.token.ValiateToken(r.Request.Context(), token.NewValiateTokenRequest(v))
	if err != nil {
		return nil, err
	}
	return tk, nil
}
