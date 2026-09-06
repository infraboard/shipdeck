package facility_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
)

func gw(id, mode string, status facility.STATUS) *facility.Facility {
	return &facility.Facility{
		Id: id,
		CreateFacilitySpec: facility.CreateFacilitySpec{
			UpdateFacilitySpec: facility.UpdateFacilitySpec{
				ShareMode: facility.SHARE_MODE(mode),
				Status:    status,
			},
		},
	}
}

func TestFilterUsableSharedGateways(t *testing.T) {
	items := []*facility.Facility{
		gw("a", string(facility.SHARE_SHARED), facility.STATUS_ACTIVE),
		gw("b", string(facility.SHARE_NAMESPACE), facility.STATUS_ACTIVE),
		gw("c", string(facility.SHARE_SHARED), facility.STATUS_DEPRECATED),
		gw("d", string(facility.SHARE_SHARED), facility.STATUS_MAINTENANCE),
		gw("e", string(facility.SHARE_DEDICATED), facility.STATUS_ACTIVE), // 归一为 namespace
		gw("f", "", facility.STATUS_ACTIVE),                               // 默认 shared
		nil,
	}
	got := facility.FilterUsableSharedGateways(items)
	if len(got) != 2 || got[0].Id != "a" || got[1].Id != "f" {
		ids := make([]string, 0, len(got))
		for _, g := range got {
			ids = append(ids, g.Id)
		}
		t.Fatalf("got=%v", ids)
	}
}

func TestPickSharedGateway(t *testing.T) {
	one := []*facility.Facility{gw("only", string(facility.SHARE_SHARED), facility.STATUS_ACTIVE)}
	ins, err := facility.PickSharedGateway("env-1", one)
	if err != nil || ins == nil || ins.Id != "only" {
		t.Fatalf("one: ins=%v err=%v", ins, err)
	}

	_, err = facility.PickSharedGateway("env-1", nil)
	if err == nil || !facility.IsNoSharedGateway(err) {
		t.Fatalf("zero: err=%v", err)
	}

	many := []*facility.Facility{
		gw("g1", string(facility.SHARE_SHARED), facility.STATUS_ACTIVE),
		gw("g2", string(facility.SHARE_SHARED), facility.STATUS_ACTIVE),
	}
	_, err = facility.PickSharedGateway("env-1", many)
	if err == nil || !facility.IsMultipleSharedGateways(err) {
		t.Fatalf("many: err=%v", err)
	}
}
