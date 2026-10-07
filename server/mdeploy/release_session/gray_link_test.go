package releasesession

import (
	"strings"
	"testing"
)

// 用**真实排查到的现状**做反例：白名单已生效却 502 的那次，
// 自检必须报出"入口路由没挂插件 / 缺灰度路由 / 标记不一致 / 名单未统一"。
func TestEvaluateGrayLinkOnRealIncident(t *testing.T) {
	in := GrayLinkInput{
		ReleaseTag:          "rs-5315652c-1791119488",
		SessionTags:         []string{"rs-5315652c-1791119488", "rs-e8c4a7a1-1791119488"}, // 两个服务两个标记
		Services:            []string{"demo-shop-api-prod-serving", "demo-shop-web-prod"},
		WhitelistShared:     false,
		ServingEmptyAllowed: true, // 首次发布，正式槽 0/0 属预期
		Routes: []GrayRoute{
			// api：有入口路由但没插件；且没有 -gray 路由
			{Id: "demo-shop-api-prod-serving", Service: "demo-shop-api-prod-serving", HasAdmit: false},
			// web：入口路由有插件，也有 -gray 路由
			{Id: "demo-shop-web-prod", Service: "demo-shop-web-prod", HasAdmit: true},
			{Id: "demo-shop-web-prod--gray", Service: "demo-shop-web-prod", IsGray: true, MatchTag: "rs-e8c4a7a1-1791119488"},
		},
		Upstreams: []GrayUpstream{
			{Service: "demo-shop-web-prod", Gray: true, ReadyNodes: 1},
			{Service: "demo-shop-api-prod-serving", Gray: false, ReadyNodes: 0}, // 正式槽 0/0
		},
	}
	findings := EvaluateGrayLink(in)

	if GrayLinkReady(findings) {
		t.Fatal("该现状必须判定为「灰度不可测」")
	}
	need := map[GRAY_LINK_ISSUE]bool{
		GRAY_ISSUE_ROUTE_WITHOUT_ADMIT:    false,
		GRAY_ISSUE_MISSING_GRAY_ROUTE:     false,
		GRAY_ISSUE_TAG_MISMATCH:           false,
		GRAY_ISSUE_WHITELIST_NOT_SHARED:   false,
		GRAY_ISSUE_SERVING_UPSTREAM_EMPTY: false,
	}
	for _, f := range findings {
		need[f.Issue] = true
	}
	for issue, found := range need {
		if !found {
			t.Errorf("自检应报出 %s，实际结论：%+v", issue, findings)
		}
	}
	// 正式槽为空在"首次发布"阶段必须是**预期**（不阻断灰度自测）
	for _, f := range findings {
		if f.Issue == GRAY_ISSUE_SERVING_UPSTREAM_EMPTY {
			if !f.Expected || f.Fatal {
				t.Errorf("首次发布时正式槽为空应标为预期且不阻断，got %+v", f)
			}
		}
	}
}

// 反例：同一现状若发生在"版本升级"阶段（线上本该有旧版本在服务），
// 正式槽为空就是**故障**，必须阻断。
func TestServingEmptyIsFatalOnUpgrade(t *testing.T) {
	in := GrayLinkInput{
		ReleaseTag: "rs-1", SessionTags: []string{"rs-1"},
		Services: []string{"svc-a"}, WhitelistShared: true,
		ServingEmptyAllowed: false,
		Routes: []GrayRoute{
			{Id: "svc-a", Service: "svc-a", HasAdmit: true},
			{Id: "svc-a--gray", Service: "svc-a", IsGray: true, MatchTag: "rs-1"},
		},
		Upstreams: []GrayUpstream{
			{Service: "svc-a", Gray: true, ReadyNodes: 1},
			{Service: "svc-a", Gray: false, ReadyNodes: 0},
		},
	}
	findings := EvaluateGrayLink(in)
	if GrayLinkReady(findings) {
		t.Fatal("升级阶段正式槽为空必须是故障（线上服务中断）")
	}
	for _, f := range findings {
		if f.Issue == GRAY_ISSUE_SERVING_UPSTREAM_EMPTY && (f.Expected || !f.Fatal) {
			t.Fatalf("升级阶段该结论必须是故障，got %+v", f)
		}
	}
}

// 链路齐备时必须判定为可测（否则自检会变成噪声，被用户忽略）。
func TestGrayLinkReadyWhenEverythingWired(t *testing.T) {
	in := GrayLinkInput{
		ReleaseTag: "rs-9", SessionTags: []string{"rs-9", "rs-9"},
		Services: []string{"svc-a", "svc-b"}, WhitelistShared: true,
		Routes: []GrayRoute{
			{Id: "svc-a", Service: "svc-a", HasAdmit: true},
			{Id: "svc-a--gray", Service: "svc-a", IsGray: true, MatchTag: "rs-9", ManagedByMdeploy: true},
			{Id: "svc-b", Service: "svc-b", HasAdmit: true},
			{Id: "svc-b--gray", Service: "svc-b", IsGray: true, MatchTag: "rs-9", ManagedByMdeploy: true},
		},
		Upstreams: []GrayUpstream{
			{Service: "svc-a", Gray: true, ReadyNodes: 1},
			{Service: "svc-a", Gray: false, ReadyNodes: 1},
			{Service: "svc-b", Gray: true, ReadyNodes: 1},
			{Service: "svc-b", Gray: false, ReadyNodes: 1},
		},
		Slots: []GraySlotReachability{
			{Service: "svc-a", Kind: "node_port", ExternallyReachable: true, GatewayRef: "svc-a"},
			{Service: "svc-b", Kind: "node_port", ExternallyReachable: true, GatewayRef: "svc-b"},
		},
	}
	findings := EvaluateGrayLink(in)
	if !GrayLinkReady(findings) {
		t.Fatalf("齐备的链路必须判为可测，got %+v", findings)
	}
	if len(findings) != 0 {
		t.Fatalf("齐备时不应有任何结论，got %+v", findings)
	}
}

// I7：灰度槽必须对**网关**可达，否则平台连上游/路由都建不出来。
//
// 真实案例：同一个发版单里，web 的灰度槽是 NodePort（网关可达 ⇒ 灰度可用），
// 而 api 的灰度槽是 ClusterIP，网关却在集群外 ⇒ 上游与 `-gray` 路由根本没建，
// 用户看到的就是"白名单配了也没用、测试必然 502"。
func TestGraySlotMustBeReachableWhenGatewayOutsideCluster(t *testing.T) {
	base := GrayLinkInput{
		ReleaseTag: "rs-1", SessionTags: []string{"rs-1"},
		Services:        []string{"demo-shop-api-prod", "demo-shop-web-prod"},
		WhitelistShared: true, GatewayOutsideCluster: true,
		Routes: []GrayRoute{
			{Id: "demo-shop-api-prod-serving", Service: "demo-shop-api-prod", HasAdmit: true},
			{Id: "demo-shop-api-prod--gray", Service: "demo-shop-api-prod", IsGray: true, MatchTag: "rs-1", ManagedByMdeploy: true},
			{Id: "demo-shop-web-prod-serving", Service: "demo-shop-web-prod", HasAdmit: true},
			{Id: "demo-shop-web-prod--gray", Service: "demo-shop-web-prod", IsGray: true, MatchTag: "rs-1", ManagedByMdeploy: true},
		},
		Upstreams: []GrayUpstream{
			{Service: "demo-shop-api-prod", Gray: true, ReadyNodes: 1},
			{Service: "demo-shop-web-prod", Gray: true, ReadyNodes: 1},
		},
		Slots: []GraySlotReachability{
			{Service: "demo-shop-api-prod", Kind: "cluster_ip", ExternallyReachable: false, GatewayRef: "demo-shop-api-prod-serving"},
			{Service: "demo-shop-web-prod", Kind: "node_port", ExternallyReachable: true, GatewayRef: "demo-shop-web-prod"},
		},
	}
	findings := EvaluateGrayLink(base)
	if GrayLinkReady(findings) {
		t.Fatal("集群外网关 + ClusterIP 灰度槽必须判为不可测")
	}
	var found bool
	for _, f := range findings {
		if f.Issue == GRAY_ISSUE_SLOT_NOT_REACHABLE {
			found = true
			if f.Service != "demo-shop-api-prod" {
				t.Errorf("应指向不可达的那个服务，got %s", f.Service)
			}
			if !strings.Contains(f.Detail, "集群外") {
				t.Errorf("说明应点出根因（网关在集群外），got %s", f.Detail)
			}
		}
	}
	if !found {
		t.Fatalf("必须报出灰度槽不可达，got %+v", findings)
	}

	// 把槽改成 NodePort（网关可达）后必须恢复为可测 —— 证明这条判定的判据是对的
	base.Slots[0] = GraySlotReachability{Service: "demo-shop-api-prod", Kind: "node_port", ExternallyReachable: true, GatewayRef: "demo-shop-api-prod-serving"}
	if !GrayLinkReady(EvaluateGrayLink(base)) {
		t.Fatal("槽对网关可达后必须判为可测")
	}
}

// I8：资源齐备性。用**我这次手工补资源时撞到的两个校验**做用例：
//
//	(a) 灰度路由/上游缺平台托管标签 ⇒ 平台判定"不属于 mdeploy"；
//	(b) 槽的绑定缺 gateway_ref ⇒ 解析不出 APISIX 路由（"route id is empty"）。
func TestGrayLinkMissingManagedLabelsAndGatewayRef(t *testing.T) {
	in := GrayLinkInput{
		ReleaseTag: "rs-1", SessionTags: []string{"rs-1"},
		Services: []string{"demo-shop-api-prod"}, WhitelistShared: true,
		Routes: []GrayRoute{
			{Id: "demo-shop-api-prod-serving", Service: "demo-shop-api-prod", HasAdmit: true},
			// 我手工建的灰度路由：没带托管标签
			{Id: "demo-shop-api-prod-serving--gray", Service: "demo-shop-api-prod", IsGray: true, MatchTag: "rs-1", ManagedByMdeploy: false},
		},
		Upstreams: []GrayUpstream{{Service: "demo-shop-api-prod", Gray: true, ReadyNodes: 1}},
		Slots: []GraySlotReachability{
			// 我手工救回来的槽：暴露对了，但绑定里没有 gateway_ref
			{Service: "demo-shop-api-prod", Kind: "node_port", ExternallyReachable: true, GatewayRef: ""},
		},
	}
	findings := EvaluateGrayLink(in)
	need := map[GRAY_LINK_ISSUE]bool{
		GRAY_ISSUE_MISSING_MANAGED_LABELS: false,
		GRAY_ISSUE_MISSING_GATEWAY_REF:    false,
	}
	for _, f := range findings {
		need[f.Issue] = true
	}
	for issue, found := range need {
		if !found {
			t.Errorf("必须报出 %s，got %+v", issue, findings)
		}
	}
	if GrayLinkReady(findings) {
		t.Fatal("缺标签 / 缺 gateway_ref 时必须判为不可测")
	}

	// 补齐后必须恢复可测（证明判据正确、不会变成噪声）
	in.Routes[1].ManagedByMdeploy = true
	in.Slots[0].GatewayRef = "demo-shop-api-prod-serving"
	if !GrayLinkReady(EvaluateGrayLink(in)) {
		t.Fatalf("补齐后应判为可测，got %+v", EvaluateGrayLink(in))
	}
}
