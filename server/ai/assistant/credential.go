package assistant

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

const maxCatalogPermissions = 128

// AICatalogCredential 当前鉴权主体的能力快照（MCP 启动 / catalog 自检）。
type AICatalogCredential struct {
	Kind              string                      `json:"kind" description:"session | api_key | runtime_token | pat | anonymous"`
	Name              string                      `json:"name,omitempty" description:"凭证显示名（API Key 等）"`
	SubjectName       string                      `json:"subject_name,omitempty" description:"用户或 SA 用户名"`
	Scopes            []string                    `json:"scopes,omitempty" description:"API Key / PAT 勾选的能力码"`
	ScopeCapabilities []*AICatalogScopeCapability `json:"scope_capabilities,omitempty" description:"scopes 的中文能力说明（给 Agent 自述）"`
	Roles             []string                    `json:"roles,omitempty" description:"当前空间有效角色名"`
	Permissions       []string                    `json:"permissions,omitempty" description:"当前空间有效能力（角色展开）"`
	PermissionsTotal  int                         `json:"permissions_total,omitempty" description:"有效能力总数（Permissions 可能被截断）"`
	DebugSurface      bool                        `json:"debug_surface,omitempty" description:"AI Debug：非硬禁路由按 SA 有效能力开放，Key scopes 不再裁剪"`
}

// AICatalogScopeCapability 单条已勾选 scope 的产品化说明。
type AICatalogScopeCapability struct {
	Code        string `json:"code" description:"能力码"`
	DisplayName string `json:"display_name" description:"中文名"`
	Description string `json:"description,omitempty" description:"说明"`
}

// AICatalogPermissionGuide 扩权指引（给 AI 转述管理员操作）。
type AICatalogPermissionGuide struct {
	Summary           string   `json:"summary"`
	ExpandSteps       []string `json:"expand_steps"`
	SetupDoc          string   `json:"setup_doc"`
	ScopeOptionsNote  string   `json:"scope_options_note"`
	AccessRequestHint string   `json:"access_request_hint,omitempty"`
}

// DefaultPermissionGuide 内置扩权说明。
func DefaultPermissionGuide() *AICatalogPermissionGuide {
	return &AICatalogPermissionGuide{
		Summary: "可调 HTTP 接口 = 路由标注 open_to_api_key ∩ 服务账号角色能力 ∩ API Key scopes（scopes 须 ⊆ 角色能力）。",
		ExpandSteps: []string{
			"问「我有哪些能力」时先调 MCP get_my_capabilities（或 GET /assistant/catalog），看 scope_capabilities 中文说明。",
			"403 或 granted=false 时，先核对 search_openapi 返回的 perm 与 grant_blocker。",
			"联系空间管理员（ns_admin 或 mcenter.service_account:manage）。",
			"确认服务账号绑定 ai_reader 或含目标 perm 的角色。",
			"在「服务账号 → API Key」创建/编辑时勾选所需 scopes（须含对应开放接口，如查看 Job）。",
			"重启 MCP 或重新 GET /assistant/catalog 确认 scopes 已生效。",
		},
		SetupDoc:          "server/ai/AI_READER_SETUP.md",
		ScopeOptionsNote:  "管理员可在控制台 API Key 表单/详情查看各 scope 对应的开放接口列表。",
		AccessRequestHint: "人类用户可在「设置 → 权限申请」提交角色申请；API Key 本身不能自助扩权，须管理员改 SA/Key。",
	}
}

// DebugPermissionGuide AI Debug 模式下的能力说明。
func DebugPermissionGuide() *AICatalogPermissionGuide {
	return &AICatalogPermissionGuide{
		Summary: "Debug 模式：非硬禁路由按 SA 有效能力开放（含环境/设施/资源只读注入）；Key scopes 不再裁剪。仍禁止 Secret / 自管 SA / 页内 chat。标了 required_approval 的高危写仍须审批票。",
		ExpandSteps: []string{
			"本 Key 已开 AI Debug（仅系统管理员可绑定）。search_openapi 中 not_open_to_api_key 应不再挡住非硬禁写接口。",
			"高危流量切换等仍可能返回执行审批；带 ticket 重放后再落地。",
			"要关掉 Debug：请系统管理员从智能体上移除 ai_debug。",
		},
		SetupDoc:          "server/ai/AI_READER_SETUP.md",
		ScopeOptionsNote:  "Debug 下 catalog.scopes 展示 SA 有效能力（含注入的 cmdb.*:read），不以签发时勾选为准。",
		AccessRequestHint: "Debug 只能由系统管理员绑定；空间管理员不能自行开启。",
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
	out.ScopeCapabilities = buildScopeCapabilities(out.Scopes)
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
	if authz.HasAgentDebug(eff) {
		out.DebugSurface = true
		out.Scopes = append([]string(nil), out.Permissions...)
		out.ScopeCapabilities = buildScopeCapabilities(out.Scopes)
	}
	return out
}

func buildScopeCapabilities(scopes []string) []*AICatalogScopeCapability {
	if len(scopes) == 0 {
		return nil
	}
	byCode := map[string]permission.Spec{}
	for _, s := range permission.BuiltinPermissions() {
		byCode[s.Code] = s
	}
	out := make([]*AICatalogScopeCapability, 0, len(scopes))
	for _, code := range scopes {
		code = strings.TrimSpace(code)
		if code == "" {
			continue
		}
		cap := &AICatalogScopeCapability{Code: code, DisplayName: code}
		if s, ok := byCode[code]; ok {
			if s.DisplayName != "" {
				cap.DisplayName = s.DisplayName
			}
			cap.Description = s.Description
		}
		out = append(out, cap)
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
