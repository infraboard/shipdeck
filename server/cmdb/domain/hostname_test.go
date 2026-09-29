package domain

import "testing"

func TestNormalizeAndMatchZone(t *testing.T) {
	zones := []*DomainZone{
		{Id: "1", Apex: "example.com"},
		{Id: "2", Apex: "api.example.com"},
	}
	z := MatchZoneForHost("www.api.example.com", zones)
	if z == nil || z.Id != "2" {
		t.Fatalf("want longest suffix api.example.com, got %+v", z)
	}
	z = MatchZoneForHost("blog.example.com", zones)
	if z == nil || z.Id != "1" {
		t.Fatalf("want example.com, got %+v", z)
	}
	if MatchZoneForHost("other.org", zones) != nil {
		t.Fatal("expected nil")
	}
}

func TestEvaluateHostCheck(t *testing.T) {
	zone := &DomainZone{Id: "z1", Apex: "example.com"}
	recs := []*DnsRecord{
		{Name: "api", Type: RR_A, Value: "1.2.3.4", FQDN: "api.example.com", Phase: PHASE_ACTIVE, Enabled: true, TTL: 300},
	}
	item := EvaluateHostCheck("api.example.com", zone, recs, []string{"1.2.3.4"})
	if item.Status != HOST_OK {
		t.Fatalf("status=%s msg=%s", item.Status, item.Message)
	}
	item = EvaluateHostCheck("api.example.com", zone, recs, []string{"9.9.9.9"})
	if item.Status != HOST_DRIFT {
		t.Fatalf("want drift, got %s", item.Status)
	}
	item = EvaluateHostCheck("missing.example.com", zone, nil, []string{"1.2.3.4"})
	if item.Status != HOST_MISSING {
		t.Fatalf("want missing, got %s", item.Status)
	}
	item = EvaluateHostCheck("x.other.com", nil, nil, []string{"1.2.3.4"})
	if item.Status != HOST_NO_ZONE {
		t.Fatalf("want no_zone, got %s", item.Status)
	}
}

func TestDataplaneTargets(t *testing.T) {
	got := DataplaneTargets("https://gw.prod.example.com:443/", "", 0)
	if len(got) != 1 || got[0] != "gw.prod.example.com" {
		t.Fatalf("got %#v", got)
	}
}

func TestRecordFQDN(t *testing.T) {
	if RecordFQDN("@", "example.com") != "example.com" {
		t.Fatal("@")
	}
	if RecordFQDN("www", "example.com") != "www.example.com" {
		t.Fatal("www")
	}
}

func TestValuesMatchTarget(t *testing.T) {
	if !ValuesMatchTarget([]string{"1.2.3.4"}, []string{"1.2.3.4"}) {
		t.Fatal("exact IP")
	}
	if !ValuesMatchTarget([]string{"gw.example.com"}, []string{"gw.example.com"}) {
		t.Fatal("exact host")
	}
	if !ValuesMatchTarget([]string{"a.gw.example.com"}, []string{"gw.example.com"}) {
		t.Fatal("cname child of target")
	}
	// 禁止父域误命中子域期望
	if ValuesMatchTarget([]string{"example.com"}, []string{"gw.example.com"}) {
		t.Fatal("parent must not match child expected")
	}
	if ValuesMatchTarget([]string{"9.9.9.9"}, []string{"1.2.3.4"}) {
		t.Fatal("mismatch")
	}
}
