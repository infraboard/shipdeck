package traffic

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"
)

func TestApplyEntryDyeNilKeepsStamp(t *testing.T) {
	route := &RouteContext{Provider: deployunit.TRAFFIC_PROVIDER_APISIX}
	tag, err := ApplyEntryDye(route, nil, "rs-1")
	if err != nil || tag != "rs-1" || route.Dye != nil {
		t.Fatalf("tag=%q dye=%#v err=%v", tag, route.Dye, err)
	}
}

func TestApplyEntryDyeUnselectedRejected(t *testing.T) {
	route := &RouteContext{Provider: deployunit.TRAFFIC_PROVIDER_APISIX}
	_, err := ApplyEntryDye(route, &dye.Policy{}, "rs-1")
	if err == nil {
		t.Fatal("expected unselected policy to be rejected")
	}
}

func TestApplyEntryDyeNoneClears(t *testing.T) {
	route := &RouteContext{Provider: deployunit.TRAFFIC_PROVIDER_APISIX}
	tag, err := ApplyEntryDye(route, &dye.Policy{Mode: dye.ModeNone}, "rs-1")
	if err != nil || tag != "" || route.Dye != nil {
		t.Fatalf("tag=%q dye=%#v err=%v", tag, route.Dye, err)
	}
}

func TestApplyEntryDyeAllSkipsPlugin(t *testing.T) {
	route := &RouteContext{Provider: deployunit.TRAFFIC_PROVIDER_APISIX}
	tag, err := ApplyEntryDye(route, &dye.Policy{Mode: dye.ModeAll}, "rs-1")
	if err != nil || tag != "rs-1" || route.Dye != nil {
		t.Fatalf("tag=%q dye=%#v err=%v", tag, route.Dye, err)
	}
}

func TestApplyEntryDyeLegacyWhitelistBecomesUserID(t *testing.T) {
	route := &RouteContext{Provider: deployunit.TRAFFIC_PROVIDER_APISIX}
	tag, err := ApplyEntryDye(route, &dye.Policy{
		Identity: dye.Identity{From: dye.IdentityBearerJWT, JWTSecret: "secret"},
		Rules: []dye.Rule{{
			Type:   "user_whitelist",
			Config: map[string]any{"uids": []any{"u1"}},
		}},
	}, "rs-1")
	if err != nil || tag != "rs-1" || route.Dye == nil {
		t.Fatalf("tag=%q dye=%#v err=%v", tag, route.Dye, err)
	}
	if route.Dye.Mode != dye.ModeMatch || route.Dye.Rules[0].Type != dye.RuleUserID {
		t.Fatalf("migrated %#v", route.Dye)
	}
}

func TestApplyEntryDyeMatchRequiresSecret(t *testing.T) {
	route := &RouteContext{Provider: deployunit.TRAFFIC_PROVIDER_APISIX}
	_, err := ApplyEntryDye(route, &dye.Policy{
		Mode:     dye.ModeMatch,
		Identity: dye.Identity{From: dye.IdentityBearerJWT},
		Rules: []dye.Rule{{
			Type:   dye.RuleUserID,
			Config: map[string]any{"uids": []any{"u1"}},
		}},
	}, "rs-1")
	if err == nil {
		t.Fatal("expected missing jwt secret")
	}
	if route.Dye != nil {
		t.Fatal("match without secret must not install the plugin")
	}
}
