package impl

import "testing"

func TestFirstEndpointPrefersPreEntry(t *testing.T) {
	ep := phaseEndpoints{
		ByID: map[string]string{
			"api": "https://pre.api.xxx.com/",
			"web": "https://pre.shop.xxx.com/",
		},
		ByName: map[string]string{"api": "https://pre.api.xxx.com/"},
	}
	subject := suiteSubject{Key: "app", Arts: []suiteArtifact{{ServiceID: "api"}}}
	got := firstEndpoint(ep, subject, "e2e", "pre", "web")
	if got != "https://pre.shop.xxx.com/" {
		t.Fatalf("got %q", got)
	}
	gotAPI := firstEndpoint(ep, subject, "api", "pre", "web")
	if gotAPI != "https://pre.api.xxx.com/" {
		t.Fatalf("service track got %q", gotAPI)
	}
}
