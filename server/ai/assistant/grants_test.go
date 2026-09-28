package assistant

import (
	"testing"

	shipapidoc "github.com/infraboard/shipdeck/server/docs/apidoc"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

func TestCanCallOpenAPI(t *testing.T) {
	t.Cleanup(authz.SetAgentDebugEnabledForTest(true))
	aiReaderPerms := []string{"flow.task:read", "ai.assistant:read"}
	opOpen := shipapidoc.OpenAPIOperationSummary{
		Path:         "/task/{id}",
		Method:       "GET",
		OpenToAPIKey: true,
		Perm:         "flow.task:read",
	}
	opClosed := shipapidoc.OpenAPIOperationSummary{
		Path:         "/admin/x",
		Method:       "GET",
		OpenToAPIKey: false,
		Perm:         "mcenter.user:manage",
	}
	opFacility := shipapidoc.OpenAPIOperationSummary{
		Path:         "/facility",
		Method:       "GET",
		OpenToAPIKey: true,
		Perm:         "cmdb.facility:read",
	}

	tkKey := &token.Token{
		Source: token.SOURCE_API,
		Extras: map[string]string{token.EXTRA_CREDENTIAL_KIND: token.CREDENTIAL_KIND_API_TOKEN},
	}
	tkKey.SetScopes([]string{"flow.task:read", "ai.assistant:read"})
	eff := &authz.EffectiveAuthz{Roles: []string{"ai_reader"}, Permissions: aiReaderPerms}

	opClosedRelease := shipapidoc.OpenAPIOperationSummary{
		Path:         "/application_release",
		Method:       "POST",
		OpenToAPIKey: false,
		Perm:         "mdeploy.release:write",
	}
	opEnv := shipapidoc.OpenAPIOperationSummary{
		Path:         "/environment",
		Method:       "GET",
		OpenToAPIKey: true,
		Perm:         "cmdb.env:read",
	}
	debugPerms := []string{"mdeploy.release:write", "ai.assistant:read"}
	tkDebug := &token.Token{
		Source: token.SOURCE_API,
		Extras: map[string]string{token.EXTRA_CREDENTIAL_KIND: token.CREDENTIAL_KIND_API_TOKEN},
	}
	tkDebug.SetScopes([]string{"mdeploy.release:write", "ai.assistant:read"})
	tkDebugNarrow := &token.Token{
		Source: token.SOURCE_API,
		Extras: map[string]string{token.EXTRA_CREDENTIAL_KIND: token.CREDENTIAL_KIND_API_TOKEN},
	}
	tkDebugNarrow.SetScopes([]string{"ai.assistant:read"})
	effDebug := &authz.EffectiveAuthz{Roles: []string{"ai_debug"}, Permissions: debugPerms}
	effDebugExtras := &authz.EffectiveAuthz{
		Roles:       []string{"ai_debug"},
		Permissions: append(append([]string{}, debugPerms...), "cmdb.env:read"),
	}

	cases := []struct {
		name    string
		tk      *token.Token
		eff     *authz.EffectiveAuthz
		op      shipapidoc.OpenAPIOperationSummary
		wantOK  bool
		blocker string
	}{
		{"key granted", tkKey, eff, opOpen, true, ""},
		{"key not open", tkKey, eff, opClosed, false, "not_open_to_api_key"},
		{"key missing role perm", tkKey, eff, opFacility, false, "missing_role_perm"},
		{"debug opens closed write", tkDebug, effDebug, opClosedRelease, true, ""},
		{"debug still needs perm", tkDebug, effDebug, opFacility, false, "missing_role_perm"},
		{"debug + extras grants env", tkDebug, effDebugExtras, opEnv, true, ""},
		{"debug skips missing scope", tkDebugNarrow, effDebug, opClosedRelease, true, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok, blocker := canCallOpenAPI(c.tk, c.eff, c.op)
			if ok != c.wantOK || blocker != c.blocker {
				t.Fatalf("got ok=%v blocker=%q want ok=%v blocker=%q", ok, blocker, c.wantOK, c.blocker)
			}
		})
	}
}
