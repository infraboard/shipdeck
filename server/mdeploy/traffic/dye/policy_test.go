package dye

import "testing"

func TestRenderUserWhitelist(t *testing.T) {
	got, err := RenderRoutePlugin(Policy{
		TagValue: "rs-7f753781-1790588676",
		Identity: Identity{From: IdentityBearerJWT, Claim: "sub"},
		Rules: []Rule{{
			Type:   "user_whitelist",
			Config: map[string]any{"uids": []any{"u2", "u1", "u1"}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	plugin, _ := got[PluginNameShipdeckDye].(map[string]any)
	if plugin["tag_header"] != "x-release-tag" || plugin["tag_value"] != "rs-7f753781-1790588676" {
		t.Fatalf("stamp %#v", plugin)
	}
	if plugin["combine"] != CombineAny {
		t.Fatalf("combine %#v", plugin["combine"])
	}
	rules, _ := plugin["rules"].([]any)
	rule, _ := rules[0].(map[string]any)
	uids, _ := rule["uids"].([]string)
	if rule["type"] != RuleUserID || len(uids) != 2 || uids[0] != "u1" || uids[1] != "u2" {
		t.Fatalf("rule %#v", rule)
	}
}

func TestUnselectedDoesNotAdmit(t *testing.T) {
	p := &Policy{}
	p.Normalize()
	if err := p.ValidateAdmit(); err == nil {
		t.Fatal("expected unselected policy to be rejected")
	}
}

func TestModeNoneClearsRules(t *testing.T) {
	p := &Policy{
		Mode:     ModeNone,
		Rules:    []Rule{{Type: RuleUserID, Config: map[string]any{"uids": []any{"u1"}}}},
		Identity: Identity{From: IdentityBearerJWT, JWTSecret: "secret"},
	}
	p.Normalize()
	if err := p.ValidateAdmit(); err != nil {
		t.Fatal(err)
	}
	if p.Mode != ModeNone || len(p.Rules) != 0 || p.Identity.JWTSecret != "" {
		t.Fatalf("none should drop rules and identity: %#v", p)
	}
}

func TestModeAllDoesNotRenderPlugin(t *testing.T) {
	_, err := RenderRoutePlugin(Policy{Mode: ModeAll, TagValue: "rs-1"})
	if err == nil {
		t.Fatal("expected all mode to skip the dye plugin")
	}
}

func TestRejectsUnknownRule(t *testing.T) {
	_, err := RenderRoutePlugin(Policy{
		TagValue: "rs-1",
		Rules:    []Rule{{Type: "percent", Config: map[string]any{"percent": 10}}},
	})
	if err == nil {
		t.Fatal("expected unknown type")
	}
}

func TestRetainAndRedactJWTSecret(t *testing.T) {
	prev := &Policy{Identity: Identity{JWTSecret: "kept"}}
	next := &Policy{Identity: Identity{From: IdentityBearerJWT}}
	RetainJWTSecret(prev, next)
	if next.Identity.JWTSecret != "kept" {
		t.Fatalf("secret not retained: %#v", next.Identity)
	}
	redacted := next.Redacted()
	if redacted.Identity.JWTSecret != "" || !redacted.Identity.JWTSecretSet {
		t.Fatalf("redact %#v", redacted.Identity)
	}
	if next.Identity.JWTSecret != "kept" {
		t.Fatal("redact mutated the stored secret")
	}
}

func TestBearerWithoutSecretIsNotExecutable(t *testing.T) {
	p := Policy{
		TagValue: "rs-1",
		Identity: Identity{From: IdentityBearerJWT, Claim: "sub"},
		Rules: []Rule{{
			Type:   "user_whitelist",
			Config: map[string]any{"uids": []any{"u1"}},
		}},
	}
	p.Normalize()
	if err := p.Executable(); err == nil {
		t.Fatal("expected missing jwt secret")
	}
}

func TestEmptyWhitelistRejected(t *testing.T) {
	_, err := RenderRoutePlugin(Policy{
		TagValue: "rs-1",
		Rules:    []Rule{{Type: "user_whitelist", Config: map[string]any{}}},
	})
	if err == nil {
		t.Fatal("expected empty whitelist error")
	}
}
