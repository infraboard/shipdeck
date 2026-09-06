package facility_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
)

func TestEffectiveShareMode_NamespaceAndLegacy(t *testing.T) {
	cases := []struct {
		in   facility.SHARE_MODE
		want facility.SHARE_MODE
	}{
		{"", facility.SHARE_SHARED},
		{facility.SHARE_SHARED, facility.SHARE_SHARED},
		{facility.SHARE_NAMESPACE, facility.SHARE_NAMESPACE},
		{facility.SHARE_DEDICATED, facility.SHARE_NAMESPACE},
	}
	for _, c := range cases {
		f := &facility.Facility{CreateFacilitySpec: facility.CreateFacilitySpec{
			UpdateFacilitySpec: facility.UpdateFacilitySpec{ShareMode: c.in},
		}}
		if got := f.EffectiveShareMode(); got != c.want {
			t.Fatalf("in=%q got=%q want=%q", c.in, got, c.want)
		}
	}
}

func TestAssertGatewayAllowsNamespace(t *testing.T) {
	shared := &facility.Facility{
		CreateFacilitySpec: facility.CreateFacilitySpec{
			Name: "gw-shared",
			UpdateFacilitySpec: facility.UpdateFacilitySpec{
				ShareMode: facility.SHARE_SHARED,
			},
		},
	}
	if err := facility.AssertGatewayAllowsNamespace(shared, "other"); err != nil {
		t.Fatalf("shared should allow any ns: %v", err)
	}

	nsGw := &facility.Facility{
		CreateFacilitySpec: facility.CreateFacilitySpec{
			Namespace: "team-a",
			Name:      "gw-ns",
			UpdateFacilitySpec: facility.UpdateFacilitySpec{
				ShareMode: facility.SHARE_NAMESPACE,
			},
		},
	}
	if err := facility.AssertGatewayAllowsNamespace(nsGw, "team-a"); err != nil {
		t.Fatalf("same ns: %v", err)
	}
	if err := facility.AssertGatewayAllowsNamespace(nsGw, "team-b"); err == nil {
		t.Fatal("expected reject other namespace")
	}
	legacy := &facility.Facility{
		CreateFacilitySpec: facility.CreateFacilitySpec{
			Namespace: "team-a",
			Name:      "gw-legacy",
			UpdateFacilitySpec: facility.UpdateFacilitySpec{
				ShareMode: facility.SHARE_DEDICATED,
			},
		},
	}
	if err := facility.AssertGatewayAllowsNamespace(legacy, "team-a"); err != nil {
		t.Fatalf("legacy dedicated as namespace: %v", err)
	}
}
