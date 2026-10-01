package authz

import "testing"

func TestBuildMenuTree_GuestLean(t *testing.T) {
	ui := BuildUIActions([]string{
		"mcenter.profile:read", "ui.authz:me", "mcenter.access_request:create",
	})
	tree := BuildMenuTree(ui)
	keys := map[string]bool{}
	for _, s := range tree {
		keys[s.Key] = true
	}
	if !keys["DashBoard"] || !keys["ProjectSystem"] || !keys["ProfileSystem"] {
		t.Fatal("guest should keep dashboard/project/profile")
	}
	if keys["DevelopSystem"] || keys["OpsSystem"] || keys["SettingsSystem"] {
		t.Fatal("guest must not see delivery/ops/settings systems")
	}
	var profile *MenuSystem
	for _, s := range tree {
		if s.Key == "ProfileSystem" {
			profile = s
			break
		}
	}
	if profile == nil {
		t.Fatal("missing profile")
	}
	leaf := map[string]bool{}
	var walk func([]*MenuNode)
	walk = func(nodes []*MenuNode) {
		for _, n := range nodes {
			if len(n.Children) == 0 {
				leaf[n.Key] = true
			} else {
				walk(n.Children)
			}
		}
	}
	walk(profile.Menus)
	if !leaf["MyAuthzPage"] || !leaf["AccessRequestList"] || !leaf["ProfilePage"] || !leaf["MyFavorites"] || !leaf["AccessTokenPage"] {
		t.Fatalf("profile leaves: %#v", leaf)
	}
}

func TestBuildMenuTree_ProfilePersonalAlwaysVisible(t *testing.T) {
	// 无任何 ui 能力时，个人中心全部入口仍应可见（不受空间隔离）
	tree := BuildMenuTree(map[string]bool{})
	var profile *MenuSystem
	for _, s := range tree {
		if s.Key == "ProfileSystem" {
			profile = s
			break
		}
	}
	if profile == nil {
		t.Fatal("missing profile")
	}
	leaf := map[string]bool{}
	for _, n := range profile.Menus {
		leaf[n.Key] = true
	}
	if !leaf["ProfilePage"] || !leaf["MyAuthzPage"] || !leaf["AccessRequestList"] || !leaf["AccessTokenPage"] {
		t.Fatalf("personal menus must stay visible: %#v", leaf)
	}
}

func TestBuildMenuTree_MemberHasDevelop(t *testing.T) {
	ui := BuildUIActions([]string{
		"flow.pipeline:read", "flow.task:read", "flow.application:read",
		"flow.artifact:read", "flow.template:read", "flow.event:read",
		"mdeploy.deploy:read", "mdeploy.release:read", "mdeploy.discovery:read",
	})
	tree := BuildMenuTree(ui)
	keys := map[string]bool{}
	for _, s := range tree {
		keys[s.Key] = true
	}
	if !keys["DevelopSystem"] || !keys["OpsSystem"] {
		t.Fatal("member browse pack should unlock develop/ops systems")
	}
	if keys["SettingsSystem"] {
		t.Fatal("member must not see settings")
	}
	leaf := map[string]bool{}
	var walk func([]*MenuNode)
	walk = func(nodes []*MenuNode) {
		for _, n := range nodes {
			if len(n.Children) == 0 {
				leaf[n.Key] = true
			} else {
				walk(n.Children)
			}
		}
	}
	for _, s := range tree {
		if s.Key == "OpsSystem" {
			walk(s.Menus)
		}
	}
	if !leaf["ReleaseSessionList"] || !leaf["ExecutionApprovalList"] {
		t.Fatalf("ops release pack should show 发布会话 and 执行审批: %#v", leaf)
	}
}

func TestBuildMenuTree_AgentReadIncludesGatewayBoard(t *testing.T) {
	ui := BuildUIActions([]string{"flow.agent:read"})
	tree := BuildMenuTree(ui)
	leaf := map[string]bool{}
	var walk func([]*MenuNode)
	walk = func(nodes []*MenuNode) {
		for _, n := range nodes {
			if len(n.Children) == 0 {
				leaf[n.Key] = true
			} else {
				walk(n.Children)
			}
		}
	}
	for _, s := range tree {
		if s.Key == "DevelopSystem" {
			walk(s.Menus)
		}
	}
	if !leaf["AgentList"] || !leaf["AgentGatewayBoard"] {
		t.Fatalf("agent read should show Agent 管理 and Agent 接入看板: %#v", leaf)
	}
}
