package impl

import (
	"sort"
	"strings"

	artifactexposure "github.com/infraboard/shipdeck/server/mdeploy/artifact_exposure"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

func sortedKeysInt(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func deploymentRank(d artifactexposure.DeploymentExposure) int {
	switch d.Match.Confidence {
	case "exact":
		return 0
	case "suspected":
		return 1
	default:
		return 2
	}
}

func sortDeployments(items []artifactexposure.DeploymentExposure) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if deploymentRank(a) != deploymentRank(b) {
			return deploymentRank(a) < deploymentRank(b)
		}
		if len(a.Entrypoints.Active) != len(b.Entrypoints.Active) {
			return len(a.Entrypoints.Active) > len(b.Entrypoints.Active)
		}
		if a.EnvironmentId != b.EnvironmentId {
			return a.EnvironmentId < b.EnvironmentId
		}
		if a.ServiceId != b.ServiceId {
			return a.ServiceId < b.ServiceId
		}
		return a.DeployUnitId < b.DeployUnitId
	})
}

func exposureScope(t deployunit.EXPOSURE_TYPE) string {
	switch t {
	case deployunit.EXPOSURE_NODE_PORT, deployunit.EXPOSURE_LOAD_BALANCER, deployunit.EXPOSURE_INGRESS, deployunit.EXPOSURE_HOST_PORT, deployunit.EXPOSURE_EXTERNAL_NAME:
		return "external"
	case deployunit.EXPOSURE_CLUSTER_IP:
		return "internal"
	default:
		return "unknown"
	}
}

func buildEntrypoints(unit *deployunit.DeployUnit) artifactexposure.Entrypoints {
	out := artifactexposure.Entrypoints{
		Declared: []artifactexposure.Entrypoint{},
		Active:   []artifactexposure.Entrypoint{},
	}
	if unit == nil || !unit.Exposure.Enabled {
		return out
	}
	exp := unit.Exposure
	scope := exposureScope(exp.Type)
	ports := make([]int, 0, len(exp.Ports))
	for _, p := range exp.Ports {
		if p.Port > 0 {
			ports = append(ports, p.Port)
		}
	}
	hosts := exp.Hosts
	if len(hosts) == 0 {
		hosts = []string{""}
	}
	for i, host := range hosts {
		ep := artifactexposure.Entrypoint{
			Type:         string(exp.Type),
			Scope:        scope,
			Host:         strings.TrimSpace(host),
			Path:         strings.TrimSpace(exp.PathPrefix),
			Protocol:     "",
			Ports:        ports,
			Evidence:     "exposure_spec",
			Reachability: "unverified",
		}
		if i == 0 {
			ep.URL = strings.TrimSpace(exp.ExternalURL)
		}
		out.Declared = append(out.Declared, ep)
		if unit.TrafficBinding != nil && unit.TrafficBinding.IsActive {
			active := ep
			active.GatewayFacilityId = strings.TrimSpace(unit.TrafficBinding.GatewayFacilityRef)
			active.Evidence = "traffic_binding"
			out.Active = append(out.Active, active)
		}
	}
	return out
}
