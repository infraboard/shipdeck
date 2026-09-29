package sync

import "testing"

func TestMapDomain(t *testing.T) {
	cfg := &Config{EnvironmentID: "env-1", Region: "ap-guangzhou", SyncBy: "ut"}
	body := MapDomain(cfg, CloudDomain{
		DomainID:   "domain-8bzpdbzq",
		DomainName: "mcube.top",
		BuyStatus:  "ok",
		CreateDate: "2024-01-08",
		ExpireDate: "2027-01-08",
		AutoRenew:  1,
		Tld:        ".top",
	})
	if body.Type != "domain" || body.Category != "tencent_domain" || body.Vendor != "tencent" {
		t.Fatalf("unexpected type fields: %+v", body)
	}
	if body.ExternalID != "domain-8bzpdbzq" || body.Name != "mcube.top" {
		t.Fatalf("ids: %+v", body)
	}
	if body.RenewFlag != "auto" || body.Phase != "running" {
		t.Fatalf("status: %+v", body)
	}
}

func TestParseDomainNames(t *testing.T) {
	got := ParseDomainNames("mcube.top, mdev.group")
	if len(got) != 2 || got[0] != "mcube.top" || got[1] != "mdev.group" {
		t.Fatalf("%v", got)
	}
}
