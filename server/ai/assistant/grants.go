package assistant

import (
	"context"
	"strings"

	shipapidoc "github.com/infraboard/shipdeck/server/docs/apidoc"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// EnrichOpenAPISearchWithGrants 为检索结果标注当前凭证是否可调用。
func EnrichOpenAPISearchWithGrants(ctx context.Context, out *OpenAPISearchResponse) {
	if out == nil {
		return
	}
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		return
	}
	eff, err := authz.ResolveEffectiveAuthzCached(ctx, tk, tk.CurrentNamespace())
	if err != nil || eff == nil {
		return
	}
	cred := BuildCatalogCredential(ctx)
	if cred != nil {
		out.Credential = &shipapidoc.OpenAPISearchCredential{
			Kind:   cred.Kind,
			Scopes: append([]string(nil), cred.Scopes...),
			Roles:  append([]string(nil), cred.Roles...),
		}
	}
	granted := 0
	for i := range out.Items {
		ok, blocker := canCallOpenAPI(tk, eff, out.Items[i])
		out.Items[i].Granted = ok
		out.Items[i].GrantBlocker = blocker
		if ok {
			granted++
		}
	}
	out.GrantedReturned = granted
}

func canCallOpenAPI(tk *token.Token, eff *authz.EffectiveAuthz, op shipapidoc.OpenAPIOperationSummary) (bool, string) {
	if tk == nil || eff == nil {
		return false, "unauthenticated"
	}
	perm := strings.TrimSpace(op.Perm)

	if !tk.IsAPIToken() && tk.IsAdmin && (!tk.IsPAT() || len(tk.Scopes()) == 0) {
		return true, ""
	}
	if !tk.IsAPIToken() && eff.IsAdmin && (!tk.IsPAT() || len(tk.Scopes()) == 0) {
		return true, ""
	}

	if tk.IsAPIToken() && !op.OpenToAPIKey {
		if !authz.APIKeyDebugOpensRoute(eff, perm) {
			return false, "not_open_to_api_key"
		}
	}

	if !authz.HasPermission(eff.Permissions, perm) {
		if tk.IsAPIToken() || tk.IsPAT() {
			return false, "missing_role_perm"
		}
		return false, "missing_perm"
	}

	if tk.IsAPIToken() && authz.HasAgentDebug(eff) {
		return true, ""
	}

	scopes := tk.Scopes()
	if (tk.IsAPIToken() || tk.IsPAT()) && len(scopes) > 0 && !authz.HasPermission(scopes, perm) {
		return false, "missing_scope"
	}

	return true, ""
}
