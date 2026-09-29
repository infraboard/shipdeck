package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/facility"

	"github.com/infraboard/mcube/v2/exception"
)

func (i *DomainServiceImpl) loadDNSFacility(ctx context.Context, facilityRef string) (*facility.Facility, error) {
	facilityRef = strings.TrimSpace(facilityRef)
	if facilityRef == "" {
		return nil, exception.NewBadRequest("facility_ref is required")
	}
	fac, err := facility.GetService().DescribeFacility(ctx, facility.NewDescribeFacilityRequest(facilityRef))
	if err != nil {
		return nil, err
	}
	if fac.Kind != facility.KIND_DNS {
		return nil, exception.NewBadRequest("facility %s kind=%s，期望 dns", facilityRef, fac.Kind)
	}
	if !fac.Enabled || fac.Status == facility.STATUS_DEPRECATED {
		return nil, exception.NewBadRequest("DNS 设施 %s 不可用", facilityRef)
	}
	return fac, nil
}
