package assistant

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

const maxCatalogPermissions = 128

// AICatalogCredential 当前鉴权主体的能力快照（MCP 启动 / catalog 自检）。
type AICatalogCredential struct {
	Kind            string   `json:"kind" description:"session | api_key | runtime_token | pat | anonymous"`
	Name            string   `json:"name,omitempty" description:"凭证显示名（API Key 等）"`
	SubjectName     string   `json:"subject_name,omitempty" description:"用户或 SA 用户名"`
	Scopes          []string `json:"scopes,omitempty" description:"API Key / PAT 勾选的能力码"`
	Roles           []string `json:"roles,omitempty" description:"当前空间有效角色名"`
	Permissions     []string `json:"permissions,omitempty" description:"当前空间有效能力（角色展开）"`
	PermissionsTotal int     `json:"permissions_total,omitempty" description:"有效能力总数（Permissions 可能被截断）"`
}

// AICatalogPermissionGuide 扩权指引（给 AI 转述管理员操作）。
type AICatalogPermissionGuide struct {
	Summary            string   `json:"summary"`
	ExpandSteps        []string `json:"expand_steps"`
	SetupDoc           string   `json:"setup_doc"`
	ScopeOptionsNote   string   `json:"scope_options_note"`
	AccessRequestHint  string   `json:"access_request_hint,omitempty"`
}

// DefaultPermissionGuide 内置扩权说明。
func DefaultPermissionGuide() *AICatalogPermissionGuide {
	return &AICatalogPermissionGuide{
		Summary: "可调 HTTP 接口 = 路由标注 open_to_api_key ∩ 服务账号角色能力 ∩ API Key scopes（scopes 须 ⊆ 角色能力）。",
		ExpandSteps: []string{
			"403 或 granted=false 时，先核对 search_openapi 返回的 perm 与 grant_blocker。",
			"联系空间管理员（ns_admin 或 mcenter.service_account:manage）。",
			"确认服务账号绑定 ai_reader 或含目标 perm 的角色。",
			"在「服务账号 → API Key」创建/编辑时勾选所需 scopes。",
			"重启 MCP 或重新 GET /assistant/catalog 确认 scopes 已生效。",
		},
		SetupDoc:         "server/ai/AI_READER_SETUP.md",
		ScopeOptionsNote: "管理员可在控制台 GET .../service_accounts/{sa_id}/api_keys/scope_options 查看各 perm 对应的开放接口（不对 API Key 开放）。",
		AccessRequestHint: "人类用户可在「设置 → 权限申请」提交角色申请；API Key 本身不能自助扩权，须管理员改 SA/Key。",
	}
}

// BuildCatalogCredential 从 ctx Token 解析凭证快照。
func BuildCatalogCredential(ctx context.Context) *AICatalogCredential {
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		return &AICatalogCredential{Kind: "anonymous"}
	}
	out := &AICatalogCredential{
		Kind:        catalogCredentialKind(tk),
		Name:        tk.CredentialName(),
		SubjectName: strings.TrimSpace(tk.UserName),
		Scopes:      append([]string(nil), tk.Scopes()...),
	}
	ns := tk.CurrentNamespace()
	eff, err := authz.ResolveEffectiveAuthzCached(ctx, tk, ns)
	if err != nil || eff == nil {
		return out
	}
	out.Roles = append([]string(nil), eff.Roles...)
	out.PermissionsTotal = len(eff.Permissions)
	if len(eff.Permissions) <= maxCatalogPermissions {
		out.Permissions = append([]string(nil), eff.Permissions...)
	} else {
		out.Permissions = append([]string(nil), eff.Permissions[:maxCatalogPermissions]...)
	}
	return out
}

func catalogCredentialKind(tk *token.Token) string {
	if tk == nil {
		return "anonymous"
	}
	switch tk.CredentialKind() {
	case token.CREDENTIAL_KIND_API_TOKEN:
		return "api_key"
	case token.CREDENTIAL_KIND_RUNTIME_TOKEN:
		return "runtime_token"
	case token.CREDENTIAL_KIND_PAT:
		return "pat"
	default:
		return "session"
	}
}
