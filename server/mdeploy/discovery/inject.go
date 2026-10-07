package discovery

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/mcube/v2/exception"
)

// BuildInjectEnv 合并平台标准 env 与注册中心连接 env。
func BuildInjectEnv(ctx context.Context, unit *deployunit.DeployUnit, sess *releasesession.ReleaseSession) (map[string]string, error) {
	if unit == nil {
		return nil, nil
	}
	out := map[string]string{
		EnvReleaseTag:          ResolveReleaseTagForUnit(sess, unit),
		EnvSlotRole:            string(unit.SlotRole),
		EnvLaneID:              strings.TrimSpace(unit.LaneId),
		EnvServiceID:           strings.TrimSpace(unit.ServiceId),
		EnvRegistryMetadataTag: ResolveReleaseTagForUnit(sess, unit),
	}
	if rb := unit.RegistryBinding; rb != nil {
		rb.Normalize()
		if sn := strings.TrimSpace(rb.ServiceName); sn != "" {
			out[EnvRegistryServiceName] = sn
		}
		ref := strings.TrimSpace(rb.FacilityRef)
		if ref == "" {
			return out, nil
		}
		access, err := facility.ResolveServiceRegistryAccess(ctx, ref)
		if err != nil {
			return nil, err
		}
		if access.Facility != nil && access.Facility.EnvironmentId != unit.EnvironmentId {
			return nil, exception.NewBadRequest("registry_facility_ref 不属于当前环境")
		}
		out[EnvRegistryFacilityID] = ref
		out[EnvRegistryProvider] = access.Provider
		mergeProviderEnv(out, access, rb.NamespaceOverride)
	}
	return out, nil
}

func mergeProviderEnv(out map[string]string, access *facility.ServiceRegistryAccess, nsOverride string) {
	if out == nil || access == nil {
		return
	}
	labels := access.Labels
	if labels == nil {
		labels = map[string]string{}
	}
	ns := strings.TrimSpace(nsOverride)
	if ns == "" {
		ns = labelFirst(labels, "nacos_namespace", "namespace")
	}
	switch access.Provider {
	case facility.ProviderNacos:
		if addr := registryServerAddr(access.Endpoint); addr != "" {
			out["NACOS_SERVER_ADDR"] = addr
		}
		if ns != "" {
			out["NACOS_NAMESPACE"] = ns
		}
		if g := labelFirst(labels, "nacos_group"); g != "" {
			out["NACOS_GROUP"] = g
		}
		if c := labelFirst(labels, "nacos_cluster"); c != "" {
			out["NACOS_CLUSTER"] = c
		}
		applyNacosCredential(out, access.Credential)
	case facility.ProviderConsul:
		if addr := registryServerAddr(access.Endpoint); addr != "" {
			out["CONSUL_HTTP_ADDR"] = addr
		}
		if dc := labelFirst(labels, "consul_datacenter", "datacenter"); dc != "" {
			out["CONSUL_DATACENTER"] = dc
		}
		if tok := strings.TrimSpace(string(access.Credential)); tok != "" {
			out["CONSUL_HTTP_TOKEN"] = tok
		}
	case facility.ProviderEureka:
		if ep := strings.TrimSpace(access.Endpoint); ep != "" {
			out["EUREKA_CLIENT_SERVICEURL_DEFAULTZONE"] = ep
		}
		if z := labelFirst(labels, "eureka_zone", "zone"); z != "" {
			out["EUREKA_CLIENT_ZONE"] = z
		}
		if tag := out[EnvReleaseTag]; tag != "" {
			out["EUREKA_INSTANCE_METADATA_MAP_RELEASE_TAG"] = tag
		}
	}
}

func registryServerAddr(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return ""
	}
	if strings.Contains(endpoint, "://") {
		u, err := url.Parse(endpoint)
		if err != nil || u.Host == "" {
			return endpoint
		}
		return u.Host
	}
	return endpoint
}

func labelFirst(labels map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(labels[k]); v != "" {
			return v
		}
	}
	return ""
}

func applyNacosCredential(out map[string]string, cred []byte) {
	raw := strings.TrimSpace(string(cred))
	if raw == "" {
		return
	}
	var obj struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Token    string `json:"token"`
	}
	if json.Unmarshal([]byte(raw), &obj) == nil {
		if obj.Username != "" {
			out["NACOS_USERNAME"] = obj.Username
		}
		if obj.Password != "" {
			out["NACOS_PASSWORD"] = obj.Password
		}
		if obj.Token != "" {
			out["NACOS_ACCESS_KEY"] = obj.Token
		}
		return
	}
	parts := strings.SplitN(raw, ":", 2)
	if len(parts) == 2 {
		out["NACOS_USERNAME"] = strings.TrimSpace(parts[0])
		out["NACOS_PASSWORD"] = strings.TrimSpace(parts[1])
		return
	}
	out["NACOS_PASSWORD"] = raw
}
