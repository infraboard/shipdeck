package deployunit

import (
	"strings"
	"testing"
)

func TestComposeAccessExternalURL(t *testing.T) {
	got := ComposeAccess(ExposureSpec{ExternalURL: "https://shop.example/"}, "", true)
	if got.URL != "https://shop.example/" || got.Blocker != "" {
		t.Fatalf("%+v", got)
	}
}

func TestComposeAccessDataplane(t *testing.T) {
	got := ComposeAccess(ExposureSpec{PathPrefix: "shop", Hosts: []string{"shop.demo"}}, "https://gw.example", true)
	if got.URL != "https://gw.example/shop" || got.Host != "shop.demo" {
		t.Fatalf("%+v", got)
	}
}

func TestComposeAccessStripsRouteWildcard(t *testing.T) {
	got := ComposeAccess(ExposureSpec{PathPrefix: "/*"}, "http://127.0.0.1:19080", true)
	if got.URL != "http://127.0.0.1:19080/" {
		t.Fatalf("root %s", got.URL)
	}
	got = ComposeAccess(ExposureSpec{PathPrefix: "/payments*"}, "http://127.0.0.1:19080", true)
	if got.URL != "http://127.0.0.1:19080/payments" {
		t.Fatalf("prefix %s", got.URL)
	}
}

func TestComposeAccessWorker(t *testing.T) {
	got := ComposeAccess(ExposureSpec{}, "", false)
	if got.Blocker != AccessBlockerNotApplicable {
		t.Fatalf("%+v", got)
	}
}

func TestComposeAccessMissingGateway(t *testing.T) {
	got := ComposeAccess(ExposureSpec{Enabled: true}, "", true)
	if got.Blocker != AccessBlockerGatewayMissing {
		t.Fatalf("%+v", got)
	}
}

func TestAttachProbeKeepsBusinessURL(t *testing.T) {
	acc := ComposeAccess(ExposureSpec{PathPrefix: "/routes"}, "http://127.0.0.1:9080", true)
	AttachProbe(&acc, ResolveProbePath("", ""), acc.URL)
	if acc.URL != "http://127.0.0.1:9080/routes" {
		t.Fatalf("url=%s", acc.URL)
	}
	if acc.ProbePath != DefaultProbePath || acc.ProbeSource != ProbeSourceDefault || acc.ProbeEnforced {
		t.Fatalf("%+v", acc)
	}
	if acc.ProbeURL != "" {
		t.Fatalf("probe url should stay off a prefixed route, got %s", acc.ProbeURL)
	}
}

func TestAttachProbeVisibleWhenPrefixCoversPath(t *testing.T) {
	acc := ComposeAccess(ExposureSpec{PathPrefix: "/"}, "http://127.0.0.1:9080", true)
	AttachProbe(&acc, ResolveProbePath("", "/healthz"), acc.URL)
	if acc.ProbeURL != "http://127.0.0.1:9080/healthz" || !acc.ProbeEnforced || acc.ProbeSource != ProbeSourceService {
		t.Fatalf("%+v", acc)
	}
}

// TestAttachProbeUsesDataSourceNotDisplayHost 探活地址（**平台侧**探测 ✓）必须长在
// **地址来源**上 ✓，不能长在改写后的业务 Host 上 ✗（2026-10-08 真实踩到 ✓，A52 ✓）：
// 展示串 `http://pre.demo-worker-prod.local:29080/healthz` 要先把 `pre.…local` 解析出来 ✗，
// 而平台本机根本没有这个 DNS 记录 ✗ ⇒ 探测必然失败 ✗ —— 网关明明正常 ✓。
func TestAttachProbeUsesDataSourceNotDisplayHost(t *testing.T) {
	dataplane := "http://127.0.0.1:29080"
	exp := ExposureSpec{Enabled: true, Hosts: []string{"pre.demo-worker-prod.local"}, PathPrefix: "/*"}
	display, judge := ComposeEntry(exp, dataplane, true, true)
	if !strings.HasPrefix(display.URL, "http://pre.demo-worker-prod.local:29080/") {
		t.Fatalf("展示入口要按业务 Host 改写，got %s", display.URL)
	}
	AttachProbe(&display, ResolveProbePath("", "/healthz"), judge)
	if display.ProbeURL != "http://127.0.0.1:29080/healthz" {
		t.Fatalf("探活地址必须落在地址来源上，got %s", display.ProbeURL)
	}
	// `Host` 仍是业务域名 ✓（探测时由调用方带上 ✓）—— 探活地址与 Host 是两件事 ✓。
	if display.Host != "pre.demo-worker-prod.local" {
		t.Fatalf("host=%s", display.Host)
	}
}

// TestComposeCheckURLUsesDataSourceNotDisplayHost 连通测试要打的目标也必须取**地址来源** ✓ ——
// 这正是用户上报「所有部署单元都报网关入口不可达」的直接原因 ✗（见 A52 ✓）。
func TestComposeCheckURLUsesDataSourceNotDisplayHost(t *testing.T) {
	dataplane := "http://127.0.0.1:29080"
	exp := ExposureSpec{Enabled: true, Hosts: []string{"pre.demo-worker-prod.local"}, PathPrefix: "/*"}
	display, judge := ComposeEntry(exp, dataplane, true, true)
	got := ComposeCheckURL(judge, PublishedRouteURI(exp, display.URL), "/healthz", display.Host)
	if got != "http://127.0.0.1:29080/version" {
		t.Fatalf("连通测试目标必须落在地址来源上，got %s", got)
	}
	if strings.Contains(got, "pre.demo-worker-prod.local") {
		t.Fatalf("连通测试目标不该带业务域名（那是 Host 的事），got %s", got)
	}
}

// TestComposeCheckURLKeepsCatchAllOriginAndRootFallback 根路由不带 Host 时回落打 `/` ✓
// （裸 `/version` 会和别的服务撞车 ✗，见 A49 ✓）——回落也只能落在**地址来源**上 ✓。
func TestComposeCheckURLKeepsCatchAllOriginAndRootFallback(t *testing.T) {
	got := ComposeCheckURL("http://127.0.0.1:29080/", "/*", "/healthz", "")
	if got != "http://127.0.0.1:29080/" {
		t.Fatalf("got %s", got)
	}
}

func TestRewriteAccessURLHostKeepsPort(t *testing.T) {
	got := RewriteAccessURLHost("http://127.0.0.1:19080/payments", "pre.shop.xxx.com")
	if got != "http://pre.shop.xxx.com:19080/payments" {
		t.Fatalf("%s", got)
	}
}

// TestComposeEntryJudgesDataSourceNotDisplayHost 判据入口必须与**地址来源**同源 ✓，
// **不能**是"换过 Exposure Host 的展示串" ✗ —— 否则同一个网关、同一份数据面会因为
// 业务 Host 有几段而给出不同结论（真实踩到 ✓，A43 / A52 ✓）：
//   - `demo-worker-prod.local`（两段 ⇒ 形如 `<svc>.<ns>`）被误判成"环境内 DNS" ✗；
//   - `pre.demo-worker-prod.local`（三段）反而漏判 ✗。
func TestComposeEntryJudgesDataSourceNotDisplayHost(t *testing.T) {
	dataplane := "http://apisix.shipdeck-gateway.svc:9080"
	for _, host := range []string{"demo-worker-prod.local", "pre.demo-worker-prod.local"} {
		exp := ExposureSpec{Enabled: true, Hosts: []string{host}, PathPrefix: "/*"}
		display, judge := ComposeEntry(exp, dataplane, true, true)
		if judge != dataplane+"/" {
			t.Fatalf("判据入口必须是数据面地址（判到不到得了），host=%s got %s", host, judge)
		}
		if !strings.HasPrefix(display.URL, "http://"+host+":9080/") {
			t.Fatalf("展示入口要按业务 Host 改写，host=%s got %s", host, display.URL)
		}
	}
}

// TestComposeEntryExternalURLIsItsOwnJudge 显式 `external_url` 就是用户打开的入口 ✓
// ⇒ 它既是展示串、也是判据对象 ✓（此时没有 host 可改写 ✓）。
func TestComposeEntryExternalURLIsItsOwnJudge(t *testing.T) {
	display, judge := ComposeEntry(
		ExposureSpec{ExternalURL: "https://shop.example/"},
		"http://apisix.shipdeck-gateway.svc:9080", true, true,
	)
	if display.URL != "https://shop.example/" || judge != "https://shop.example/" {
		t.Fatalf("display=%+v judge=%s", display, judge)
	}
}

// TestComposeEntryGrayKeepsDataplaneDisplay 灰度槽的展示入口**不改写 host** ✓：
// 灰度入口 = 共享入口 + 灰度头 ✓；用槽自己（常从预发克隆来的）域名会指向没有路由的地址 ✗。
// 但 `Host` 仍要**如实带出** ✓（「带头发测试」按它发 Host ✓）。
func TestComposeEntryGrayKeepsDataplaneDisplay(t *testing.T) {
	exp := ExposureSpec{Enabled: true, Hosts: []string{"pre.gray.local"}, PathPrefix: "/payments*"}
	display, judge := ComposeEntry(exp, "http://127.0.0.1:29080", true, false)
	if display.URL != "http://127.0.0.1:29080/payments" || judge != display.URL {
		t.Fatalf("display=%+v judge=%s", display, judge)
	}
	if display.Host != "pre.gray.local" {
		t.Fatalf("Host 仍要如实带出（带头发测试用），got %s", display.Host)
	}
}

// TestComposeEntryNotServingKeepsBlocker 不接流（无南北向）时不该凭空算出一个入口 ✓：
// 展示串与判据入口都为空 ✓，阻断原因仍由 `ComposeAccess` 给出 ✓。
func TestComposeEntryNotServingKeepsBlocker(t *testing.T) {
	display, judge := ComposeEntry(ExposureSpec{Enabled: true}, "http://gw.example:9080", false, true)
	if display.Blocker != AccessBlockerNotApplicable || display.URL != "" || judge != "" {
		t.Fatalf("display=%+v judge=%s", display, judge)
	}
}

func TestPreReleaseAccessLooksLikeServingWhenExposed(t *testing.T) {
	u := &DeployUnit{
		CreateDeployUnitSpec: CreateDeployUnitSpec{
			ReleaseShape: SHAPE_PRE_RELEASE,
			SlotRole:     SLOT_PRE_RELEASE,
			Exposure:     ExposureSpec{Enabled: true, PathPrefix: "/*", Hosts: []string{"pre.shop.xxx.com"}},
		},
	}
	if !LooksLikeServing(u.Exposure, u.TrafficBinding) {
		t.Fatal("pre host entry is an HTTP entry")
	}
	got := ComposeAccess(u.Exposure, "http://127.0.0.1:19080", true)
	if got.Host != "pre.shop.xxx.com" || !strings.Contains(got.URL, "127.0.0.1:19080") {
		t.Fatalf("%+v", got)
	}
	if rew := RewriteAccessURLHost(got.URL, got.Host); !strings.Contains(rew, "pre.shop.xxx.com:19080") {
		t.Fatalf("%s", rew)
	}
}
