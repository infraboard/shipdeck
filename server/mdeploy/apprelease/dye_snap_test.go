package apprelease

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"
)

func TestDyeAdmitSnapUnselected(t *testing.T) {
	mode, rule, count := DyeAdmitSnap(nil)
	if mode != "" || rule != "" || count != 0 {
		t.Fatalf("unselected %#v %#v %d", mode, rule, count)
	}
}

func TestDyeAdmitSnapUserID(t *testing.T) {
	mode, rule, count := DyeAdmitSnap(&dye.Policy{
		Identity: dye.Identity{From: dye.IdentityBearerJWT, JWTSecret: "s"},
		Rules: []dye.Rule{{
			Type:   "user_whitelist",
			Config: map[string]any{"uids": []any{"u2", "u1", ""}},
		}},
	})
	if mode != dye.ModeMatch || rule != dye.RuleUserID || count != 2 {
		t.Fatalf("mode=%s rule=%s count=%d", mode, rule, count)
	}
}

func TestDyeAdmitSnapNone(t *testing.T) {
	mode, rule, count := DyeAdmitSnap(&dye.Policy{Mode: dye.ModeNone})
	if mode != dye.ModeNone || rule != "" || count != 0 {
		t.Fatalf("mode=%s rule=%s count=%d", mode, rule, count)
	}
}
