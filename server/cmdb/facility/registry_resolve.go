package facility

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// ServiceRegistryAccess 解析后的服务注册中心接入信息。
type ServiceRegistryAccess struct {
	FacilityID string
	Provider   string
	Endpoint   string
	Labels     map[string]string
	Credential []byte
	Facility   *Facility
}

// ResolveServiceRegistryAccess 按设施 Id 解析注册中心连接信息（无环境 Pick）。
func ResolveServiceRegistryAccess(ctx context.Context, facilityID string) (*ServiceRegistryAccess, error) {
	facilityID = strings.TrimSpace(facilityID)
	if facilityID == "" {
		return nil, exception.NewBadRequest("registry_facility_ref is required")
	}
	ins, err := GetService().DescribeFacility(ctx, NewDescribeFacilityRequest(facilityID))
	if err != nil {
		return nil, err
	}
	if ins.Kind != KIND_SERVICE_REGISTRY {
		return nil, exception.NewBadRequest("facility %s 不是服务注册中心（kind=service_registry）", facilityID)
	}
	if !ins.Enabled || ins.Status == STATUS_DEPRECATED {
		return nil, exception.NewBadRequest("设施 %s 不可用", facilityID)
	}
	endpoint, cred, err := loadFacilityCredential(ctx, ins)
	if err != nil {
		return nil, err
	}
	provider := strings.ToLower(strings.TrimSpace(ins.Provider))
	if provider == "" {
		provider = ProviderNacos
	}
	if !isValidServiceRegistryProvider(provider) {
		return nil, exception.NewBadRequest("facility %s provider %q 无效", facilityID, ins.Provider)
	}
	labels := ins.Labels
	if labels == nil {
		labels = map[string]string{}
	}
	return &ServiceRegistryAccess{
		FacilityID: ins.Id,
		Provider:   provider,
		Endpoint:   endpoint,
		Labels:     labels,
		Credential: cred,
		Facility:   ins,
	}, nil
}

func isValidServiceRegistryProvider(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case ProviderNacos, ProviderConsul, ProviderEureka:
		return true
	default:
		return false
	}
}
