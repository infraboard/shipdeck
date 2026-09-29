package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/domain"
	"github.com/infraboard/shipdeck/server/cmdb/facility"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *DomainServiceImpl) CheckGatewayHosts(ctx context.Context, in *domain.CheckGatewayHostsRequest) (*domain.HostCheckReport, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	gwID := strings.TrimSpace(in.GatewayFacilityId)
	fac, err := facility.GetService().DescribeFacility(ctx, facility.NewDescribeFacilityRequest(gwID))
	if err != nil {
		return nil, err
	}
	if fac.Kind != facility.KIND_GATEWAY {
		return nil, exception.NewBadRequest("facility %s kind=%s，期望 gateway", gwID, fac.Kind)
	}

	expected := domain.DataplaneTargets(fac.DataplaneURL, fac.Host, fac.Port)
	report := &domain.HostCheckReport{
		GatewayFacilityId: gwID,
		DataplaneURL:      fac.DataplaneURL,
		ExpectedTargets:   expected,
		Items:             make([]domain.HostCheckItem, 0, len(in.Hosts)),
	}

	zones, err := i.allZones(ctx)
	if err != nil {
		return nil, err
	}

	seen := map[string]struct{}{}
	for _, h := range in.Hosts {
		host := domain.NormalizeHostname(h)
		if host == "" {
			continue
		}
		if _, ok := seen[host]; ok {
			continue
		}
		seen[host] = struct{}{}

		z := domain.MatchZoneForHost(host, zones)
		var records []*domain.DnsRecord
		if z != nil {
			if err := datasource.DBFromCtx(ctx).
				Where("zone_id = ? AND phase = ? AND fqdn = ?", z.Id, domain.PHASE_ACTIVE, host).
				Find(&records).Error; err != nil {
				return nil, err
			}
		}
		item := domain.EvaluateHostCheck(host, z, records, expected)
		report.Items = append(report.Items, item)
		if item.Status == domain.HOST_OK {
			report.OkCount++
		} else {
			report.ProblemCount++
		}
	}
	return report, nil
}
