package gateway

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
)

// TestSiteOfUsesPlatformEnvFlagOnly 网关归属只由环境的「平台自身环境」标记决定 ✓，
// **不许**按地址形态 / 环境类型 / 名字去猜 ✗（见 §10.0 ✓）。
func TestSiteOfUsesPlatformEnvFlagOnly(t *testing.T) {
	if got := SiteOf(nil); got != SITE_EXTERNAL {
		t.Fatalf("nil 环境应按外部处理（严格侧），got=%s", got)
	}

	external := environment.NewEnvironment(environment.CreateEnvironmentSpec{})
	if got := SiteOf(external); got != SITE_EXTERNAL {
		t.Fatalf("默认（未标平台自身环境）应按外部，got=%s", got)
	}

	platform := environment.NewEnvironment(environment.CreateEnvironmentSpec{})
	platform.IsPlatformEnv = true
	if got := SiteOf(platform); got != SITE_INTERNAL {
		t.Fatalf("标了平台自身环境应按内部，got=%s", got)
	}
	// 即使类型看着像"生产"，也不改变归属 ✓（判据只有标记 ✓）。
	platform.Type = environment.TYPE_PROD
	if got := SiteOf(platform); got != SITE_INTERNAL {
		t.Fatalf("归属不应受环境类型影响，got=%s", got)
	}
	// 反过来：标记为 false 时，即便名字像 dev 也按外部 ✓（常态 ✓）。
	dev := environment.NewEnvironment(environment.CreateEnvironmentSpec{})
	dev.Type = environment.TYPE_DEV
	dev.Name = "prod"
	if got := SiteOf(dev); got != SITE_EXTERNAL {
		t.Fatalf("未标平台自身环境一律外部，got=%s", got)
	}
}

// TestEntryAddressProblemExternalRejectsClusterDNS 被接入环境（**常态**）的对外入口
// **不能**是环境集群内 DNS ✗（真实症状：能点、点了没反应，见 A43 ✓）。
func TestEntryAddressProblemExternalRejectsClusterDNS(t *testing.T) {
	cases := []struct {
		name    string
		url     string
		wantBad bool
	}{
		{"Service DNS（本轮真因）", "http://apisix.shipdeck-gateway.svc:9080/payments", true},
		{"Service DNS 带 ns/svc", "http://apisix.shipdeck-gateway.svc.cluster.local:9080/", true},
		{"<svc>.<ns> 形态", "http://demo-shop-api-prod-gray.default:8080/", true},
		{"单段点域名（与平台同判据，按环境内处理）", "http://gw.internal:9080/", true},
		{"port_forward 隧道", "http://127.0.0.1:19080/payments", false},
		{"load_balancer 域名", "http://gw.example.com:9080/payments", false},
		{"公网 IP", "http://203.0.113.7:9080/payments", false},
		{"host.docker.internal", "http://host.docker.internal:30106/payments", false},
		{"空地址（另一类问题）", "", false},
		{"没有主机", "http:///payments", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := EntryAddressProblem(SITE_EXTERNAL, c.url)
			if c.wantBad && strings.TrimSpace(got) == "" {
				t.Fatalf("外部网关 + %s 应判为不可用入口", c.url)
			}
			if !c.wantBad && got != "" {
				t.Fatalf("外部网关 + %s 应通过，got=%s", c.url, got)
			}
		})
	}
}

// TestEntryAddressProblemDoesNotGuessIPRanges 刻意**不按 IP 段判** ✗：
// `10.x` / `192.168.x` 既可能是 ClusterIP ✓ 也可能是 **node IP** ✓
// ⇒ 拿它当判据会把正确的 `node_port` 入口一起挡住 ✗（误判比漏判更贵 ✗，与 A33「不许猜」同源 ✓）。
// 这条用例就是"防后人顺手加回来" ✓。
func TestEntryAddressProblemDoesNotGuessIPRanges(t *testing.T) {
	for _, url := range []string{
		"http://10.104.83.63:9080/payments", // 可能是 ClusterIP，也可能是 node IP
		"http://172.20.1.7:30880/payments",
		"http://192.168.1.10:9080/",
		"http://10.9.9.9:30880/payments",
		"http://[fd00::1]:19080/payments",
	} {
		if got := EntryAddressProblem(SITE_EXTERNAL, url); got != "" {
			t.Fatalf("地址判据不应猜 IP 段（%s 应放行，交给声明的暴露方式判），got=%s", url, got)
		}
	}
}

// TestEntryProblemForPlacementCatchesClusterIPByDeclaration
// 地址嗅探判不出的 ClusterIP 形态，由**声明的暴露方式**精确拦住 ✓（不靠猜 ✗）。
func TestEntryProblemForPlacementCatchesClusterIPByDeclaration(t *testing.T) {
	good := "http://gw.example.com:9080/payments"

	if got := EntryProblemForPlacement(SITE_EXTERNAL, good, true); strings.TrimSpace(got) == "" {
		t.Fatal("被接入环境 + 声明 cluster_ip 应被拦住（即便地址看着像域名）")
	}
	if got := EntryProblemForPlacement(SITE_EXTERNAL, good, false); got != "" {
		t.Fatalf("被接入环境 + 可达方式应通过，got=%s", got)
	}
	if got := EntryProblemForPlacement(SITE_INTERNAL, good, true); got != "" {
		t.Fatalf("平台自身环境 + cluster_ip 是正常形态，应通过，got=%s", got)
	}
	if got := EntryProblemForPlacement(SITE_INTERNAL, "http://apisix.shipdeck-gateway.svc:9080/", false); got != "" {
		t.Fatalf("平台自身环境的环境内 DNS 应通过，got=%s", got)
	}
}

// TestEntryAddressProblemInternalAcceptsClusterDNS Shipdeck 自身环境里，
// 环境内 DNS 就是网关的正常形态 ✓ ⇒ **不得**被判成不可用 ✗。
func TestEntryAddressProblemInternalAcceptsClusterDNS(t *testing.T) {
	for _, url := range []string{
		"http://apisix.shipdeck-gateway.svc:9080/version",
		"http://10.104.83.63:9080/version",
		"http://127.0.0.1:19080/version",
	} {
		if got := EntryAddressProblem(SITE_INTERNAL, url); got != "" {
			t.Fatalf("内部网关 + %s 应通过，got=%s", url, got)
		}
	}
}

// TestEntryAddressProblemReasonNamesTheFix 原因必须能指导修复 ✓（`disabled-button-reason` 约定 ✓）：
// 说清"是被接入环境 + 环境内地址"，并给出 port_forward / node_port / load_balancer 三条正路 ✓。
func TestEntryAddressProblemReasonNamesTheFix(t *testing.T) {
	got := EntryAddressProblem(SITE_EXTERNAL, "http://apisix.shipdeck-gateway.svc:9080/payments")
	for _, want := range []string{"被接入环境", "环境内 DNS", "port_forward", "node_port", "load_balancer"} {
		if !strings.Contains(got, want) {
			t.Fatalf("原因里应包含 %q，got=%s", want, got)
		}
	}
}
