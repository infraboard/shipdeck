package deployunit

// TrafficPolicy 灰度/放量规则（流量轴对接时消费）
type TrafficPolicy struct {
	Uids          []string          `json:"uids,omitempty" description:"uids"`
	Accounts      []string          `json:"accounts,omitempty" description:"accounts"`
	Headers       map[string]string `json:"headers,omitempty" description:"headers"`
	WeightPercent int               `json:"weight_percent,omitempty" description:"weight percent"`
}

// TrafficBinding 流量绑定：provider 决定执行面；apisix 走环境网关设施。
// 新建 serving 与预发默认 provider=apisix；预发 is_active 只表示预发 Route，不是正式主流量。
type TrafficBinding struct {
	Provider           TRAFFIC_PROVIDER `json:"provider,omitempty" description:"provider"`
	GatewayFacilityRef string           `json:"gateway_facility_ref,omitempty" description:"网关设施引用"`
	GatewayRef         string           `json:"gateway_ref,omitempty" description:"gateway ref"`
	BackendRef         string           `json:"backend_ref,omitempty" description:"backend ref"`
	IsActive           bool             `json:"is_active" description:"是否激活"`
	Policy             *TrafficPolicy   `json:"policy,omitempty" description:"policy"`
}

// RegistryBinding 服务注册中心绑定；应用自选 Nacos / Consul / Eureka 设施。
type RegistryBinding struct {
	FacilityRef       string `json:"registry_facility_ref,omitempty" description:"registry facility ref"`
	ServiceName       string `json:"registry_service_name,omitempty" description:"registry service name"`
	NamespaceOverride string `json:"registry_namespace_override,omitempty" description:"registry namespace override"`
}

func (r *RegistryBinding) Normalize() {
	if r == nil {
		return
	}
	r.FacilityRef = trim(r.FacilityRef)
	r.ServiceName = trim(r.ServiceName)
	r.NamespaceOverride = trim(r.NamespaceOverride)
}

func (t *TrafficBinding) Normalize() {
	if t == nil {
		return
	}
	t.Provider = TRAFFIC_PROVIDER(normalizeEnum(string(t.Provider)))
	t.GatewayFacilityRef = trim(t.GatewayFacilityRef)
	t.GatewayRef = trim(t.GatewayRef)
	t.BackendRef = trim(t.BackendRef)
	if t.Policy != nil && t.Policy.Headers == nil {
		t.Policy.Headers = map[string]string{}
	}
}

func DefaultTrafficBinding(cap CAPACITY_CLASS, shape RELEASE_SHAPE, role SLOT_ROLE) TrafficBinding {
	out := TrafficBinding{IsActive: false}
	switch cap {
	case CAPACITY_VALIDATION:
		out.Provider = TRAFFIC_PROVIDER_MANUAL
		if shape == SHAPE_GRAY {
			out.Provider = TRAFFIC_PROVIDER_APISIX
		}
		if shape == SHAPE_PRE_RELEASE {
			out.Provider = TRAFFIC_PROVIDER_APISIX
			out.IsActive = true
		}
	case CAPACITY_STANDARD:
		out.Provider = TRAFFIC_PROVIDER_APISIX
		switch shape {
		case SHAPE_BLUE_GREEN:
			out.IsActive = role == SLOT_BLUE // 默认 blue 为初始活跃槽，可创建后改
		case SHAPE_MULTI_SLOT:
			out.IsActive = false
		default:
			out.IsActive = role == SLOT_STABLE
		}
	default:
		out.Provider = TRAFFIC_PROVIDER_APISIX
		out.IsActive = role == SLOT_STABLE
	}
	return out
}
