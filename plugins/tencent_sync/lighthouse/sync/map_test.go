package sync

import (
	"testing"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	lighthouse "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/lighthouse/v20200324"
)

func TestMapInstance(t *testing.T) {
	ins := &lighthouse.Instance{
		InstanceId:            common.StringPtr("lhins-dxvcse1s"),
		InstanceName:          common.StringPtr("Docker CE-MyRb"),
		InstanceState:         common.StringPtr("RUNNING"),
		Zone:                  common.StringPtr("ap-shanghai-2"),
		CPU:                   common.Int64Ptr(2),
		Memory:                common.Int64Ptr(2),
		BlueprintId:           common.StringPtr("lhbp-b46k6f98"),
		OsName:                common.StringPtr("Ubuntu Server 24.04 LTS 64bit"),
		Uuid:                  common.StringPtr("dd452294-6c06-4d4e-ab5f-b5d74404b863"),
		InstanceChargeType:    common.StringPtr("PREPAID"),
		RenewFlag:             common.StringPtr("NOTIFY_AND_MANUAL_RENEW"),
		InstanceRestrictState: common.StringPtr("NORMAL"),
		CreatedTime:           common.StringPtr("2025-03-02T09:54:10Z"),
		ExpiredTime:           common.StringPtr("2027-03-02T09:54:10Z"),
		LatestOperation:       common.StringPtr("RenewInstances"),
		LatestOperationState:  common.StringPtr("SUCCESS"),
		PrivateAddresses: []*string{
			common.StringPtr("10.0.4.9"),
		},
		PublicAddresses: []*string{
			common.StringPtr("122.51.31.227"),
		},
		Tags: []*lighthouse.Tag{
			{Key: common.StringPtr("Owner"), Value: common.StringPtr("ops")},
		},
	}
	cfg := &Config{
		EnvironmentID: "env-1",
		Region:        "ap-shanghai",
		SyncBy:        "lighthouse_sync",
	}

	body := MapInstance(ins, cfg)
	if body == nil {
		t.Fatal("expected body")
	}
	if body.ExternalID != "lhins-dxvcse1s" {
		t.Fatalf("external_id=%s", body.ExternalID)
	}
	if body.ID != "dd452294-6c06-4d4e-ab5f-b5d74404b863" {
		t.Fatalf("id=%s", body.ID)
	}
	if body.Phase != "running" {
		t.Fatalf("phase=%s", body.Phase)
	}
	if body.Message != "RUNNING（运行中）" {
		t.Fatalf("message=%s", body.Message)
	}
	if body.RestrictState != "normal" {
		t.Fatalf("restrict_state=%s", body.RestrictState)
	}
	if body.ChargeType != "prepaid" || body.RenewFlag != "manual" {
		t.Fatalf("charge/renew=%s/%s", body.ChargeType, body.RenewFlag)
	}
	if body.Attrs["latest_operation"] != "RenewInstances" {
		t.Fatalf("attrs latest_operation=%v", body.Attrs)
	}
	if body.Labels["cloud.tag.owner"] != "ops" {
		t.Fatalf("labels=%v", body.Labels)
	}
	if len(body.Addresses) != 2 || !body.Addresses[0].Primary {
		t.Fatalf("addresses=%+v", body.Addresses)
	}
}

func TestMapPhase(t *testing.T) {
	cases := map[string]string{
		"PENDING":           "pending",
		"LAUNCH_FAILED":     "failed",
		"RUNNING":           "running",
		"STOPPED":           "stopped",
		"STARTING":          "starting",
		"STOPPING":          "stopping",
		"REBOOTING":         "rebooting",
		"SHUTDOWN":          "terminating",
		"TERMINATING":       "terminating",
		"DELETING":          "terminating",
		"FREEZING":          "freezing",
		"ENTER_RESCUE_MODE": "rescue",
		"RESCUE_MODE":       "rescue",
		"EXIT_RESCUE_MODE":  "rescue",
		"":                  "unknown",
		"SOMETHING_NEW":     "unknown",
	}
	for in, want := range cases {
		if got := mapPhase(in); got != want {
			t.Fatalf("mapPhase(%q)=%q want %q", in, got, want)
		}
	}
}

func TestNormalizeServerURL(t *testing.T) {
	cases := map[string]string{
		"http://127.0.0.1:8010":                       "http://127.0.0.1:8010/api/devops-server/v1",
		"http://127.0.0.1:8010/":                      "http://127.0.0.1:8010/api/devops-server/v1",
		"http://127.0.0.1:8010/api/devops-server/v1":  "http://127.0.0.1:8010/api/devops-server/v1",
		"http://127.0.0.1:8010/api/devops-server/v1/": "http://127.0.0.1:8010/api/devops-server/v1",
	}
	for in, want := range cases {
		if got := normalizeServerURL(in); got != want {
			t.Fatalf("normalizeServerURL(%q)=%q want %q", in, got, want)
		}
	}
}

func TestParseInstanceIDs(t *testing.T) {
	got := ParseInstanceIDs(" lhins-a, lhins-b;lhins-a\nlhins-c ")
	if len(got) != 3 || got[0] != "lhins-a" || got[1] != "lhins-b" || got[2] != "lhins-c" {
		t.Fatalf("got=%v", got)
	}
	if ParseInstanceIDs("") != nil {
		t.Fatal("empty should be nil")
	}
}

func TestMapDeletedInstance(t *testing.T) {
	cfg := &Config{EnvironmentID: "env-1", Region: "ap-shanghai", SyncBy: "sync"}
	body := MapDeletedInstance("lhins-gone", cfg)
	if body == nil || body.Phase != "deleted" || body.ExternalID != "lhins-gone" {
		t.Fatalf("body=%+v", body)
	}
	if body.Attrs["cloud.absent"] != "true" {
		t.Fatalf("attrs=%v", body.Attrs)
	}
}

func TestMapChargeAndRenew(t *testing.T) {
	if got := mapChargeType("PREPAID"); got != "prepaid" {
		t.Fatalf("got=%q", got)
	}
	if got := mapRenewFlag("NOTIFY_AND_AUTO_RENEW"); got != "auto" {
		t.Fatalf("got=%q", got)
	}
}
