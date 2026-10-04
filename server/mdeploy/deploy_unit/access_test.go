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
	AttachProbe(&acc, ResolveProbePath("", ""))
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
	AttachProbe(&acc, ResolveProbePath("", "/healthz"))
	if acc.ProbeURL != "http://127.0.0.1:9080/healthz" || !acc.ProbeEnforced || acc.ProbeSource != ProbeSourceService {
		t.Fatalf("%+v", acc)
	}
}

func TestRewriteAccessURLHostKeepsPort(t *testing.T) {
	got := RewriteAccessURLHost("http://127.0.0.1:19080/payments", "pre.shop.xxx.com")
	if got != "http://pre.shop.xxx.com:19080/payments" {
		t.Fatalf("%s", got)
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
