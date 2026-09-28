package deployunit

import "testing"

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
