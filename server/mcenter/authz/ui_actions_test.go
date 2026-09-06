package authz

import "testing"

func TestBuildUIActions_SettingsViewDerived(t *testing.T) {
	out := BuildUIActions([]string{"mcenter.user:manage"})
	if !out["ui.settings:user"] {
		t.Fatal("expected ui.settings:user")
	}
	if !out["ui.settings:view"] {
		t.Fatal("expected ui.settings:view derived from settings child")
	}
}

func TestBuildUIActions_AccessRequestReview(t *testing.T) {
	out := BuildUIActions([]string{"mcenter.access_request:review"})
	if !out["ui.authz:access_request"] {
		t.Fatal("review should unlock access_request UI")
	}
	if out["ui.settings:view"] {
		t.Fatal("access_request must not unlock settings top nav")
	}
}

func TestBuildUIActions_AccessRequestCreate_NoSettings(t *testing.T) {
	out := BuildUIActions([]string{"mcenter.access_request:create"})
	if !out["ui.authz:access_request"] {
		t.Fatal("create should unlock access_request UI")
	}
	if out["ui.settings:view"] {
		t.Fatal("ordinary applicants must not see settings top nav")
	}
}

func TestBuildUIActions_Wildcard(t *testing.T) {
	out := BuildUIActions([]string{"*"})
	if !out["ui.flow:pipeline"] || !out["ui.mdeploy:deploy"] {
		t.Fatal("wildcard should unlock business UI actions")
	}
}

func TestBuildUIActions_FlowEventRead_NoSettings(t *testing.T) {
	out := BuildUIActions([]string{"flow.event:read"})
	if !out["ui.flow:event"] {
		t.Fatal("expected ui.flow:event")
	}
	if out["ui.settings:view"] || out["ui.settings:event"] {
		t.Fatal("flow.event:read must not unlock settings top nav")
	}
}

func TestBuildUIActions_GuestVsUserMenuGap(t *testing.T) {
	guest := BuildUIActions([]string{
		"mcenter.profile:read", "ui.authz:me", "mcenter.access_request:create",
	})
	user := BuildUIActions([]string{
		"mcenter.profile:read", "mcenter.profile:write", "ui.authz:me",
		"mcenter.access_request:create", "mcenter.token_credential:manage",
		"flow.pipeline:read", "flow.task:read", "flow.application:read",
		"flow.artifact:read", "flow.template:read", "flow.event:read",
		"mdeploy.release:read", "mdeploy.deploy:read", "mdeploy.discovery:read",
		"cmdb.env:read", "cmdb.resource:read",
	})

	if guest["ui.flow:pipeline"] || guest["ui.mdeploy:deploy"] || guest["ui.cmdb:env"] {
		t.Fatal("guest must not see delivery/ops/asset menus")
	}
	if !guest["ui.authz:me"] || !guest["ui.authz:access_request"] {
		t.Fatal("guest should see 我的权限 / 我的申请")
	}
	if !user["ui.flow:pipeline"] || !user["ui.mdeploy:deploy"] || !user["ui.cmdb:env"] {
		t.Fatal("user should see delivery/ops/asset browse menus")
	}
	if user["ui.flow:job"] || user["ui.flow:agent"] || user["ui.flow:crontab"] || user["ui.flow:trigger"] {
		t.Fatal("baseline user should not see job/agent/crontab/trigger (need biz roles)")
	}
	if user["ui.settings:view"] {
		t.Fatal("baseline user must not see settings top nav")
	}
}

func TestPreviewUI_GuestMenus(t *testing.T) {
	p := PreviewUI([]string{
		"mcenter.profile:read", "ui.authz:me", "mcenter.access_request:create",
	})
	if len(p.VisibleMenus) == 0 {
		t.Fatal("guest should have some visible menus")
	}
	for _, m := range p.VisibleMenus {
		if m.Group == "flow" || m.Group == "mdeploy" || m.Group == "cmdb" {
			t.Fatalf("guest must not see %s menu %s", m.Group, m.Code)
		}
	}
	if !p.UIActions["ui.authz:me"] {
		t.Fatal("expected 我的权限")
	}
}

func TestHasPermission(t *testing.T) {
	if !HasPermission([]string{"a", "*"}, "x") {
		t.Fatal("* should match")
	}
	if HasPermission([]string{"a"}, "b") {
		t.Fatal("should not match")
	}
}
