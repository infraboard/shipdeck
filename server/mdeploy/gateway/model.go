package gateway

import (
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/facility"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
)

// Gateway 网关管理视图。身份仍是 Facility，{id}=facility_id。
type Gateway struct {
	FacilityId         string         `json:"facility_id" description:"设施 Id"`
	EnvironmentId      string         `json:"environment_id" description:"环境 Id"`
	Namespace          string         `json:"namespace,omitempty" description:"所属空间 code"`
	Name               string         `json:"name" description:"名称"`
	Engine             string         `json:"engine" description:"引擎"`
	ShareMode          string         `json:"share_mode" description:"共享模式"`
	Address            string         `json:"address" description:"地址"`
	Host               string         `json:"host,omitempty" description:"主机"`
	Port               int            `json:"port,omitempty" description:"端口"`
	Protocol           string         `json:"protocol,omitempty" description:"协议"`
	ConsoleURL         string         `json:"console_url,omitempty" description:"控制台 URL"`
	DataplaneURL       string         `json:"dataplane_url,omitempty" description:"数据面 URL"`
	MetricsURL         string         `json:"metrics_url,omitempty" description:"指标 URL"`
	AuthType           string         `json:"auth_type,omitempty" description:"认证类型"`
	CredentialSecretId string         `json:"credential_secret_id,omitempty" description:"凭证 Secret Id"`
	Status             string         `json:"status" description:"状态"`
	Enabled            bool           `json:"enabled" description:"是否启用"`
	Version            string         `json:"version,omitempty" description:"版本"`
	Note               string         `json:"note,omitempty" description:"备注"`
	HealthcheckURL     string         `json:"healthcheck_url,omitempty" description:"健康检查 URL"`
	LastProbeOK        *bool          `json:"last_probe_ok,omitempty" description:"最近一次探测是否连通（来自 Facility labels）"`
	LastProbeAt        string         `json:"last_probe_at,omitempty" description:"最近一次探测时间 RFC3339"`
	CreateAt           string         `json:"create_at,omitempty" description:"创建时间"`
	UpdateAt           string         `json:"update_at,omitempty" description:"更新时间"`
	Probe              *GatewayProbe  `json:"probe,omitempty" description:"连通性探测结果"`
	Summary            GatewaySummary `json:"summary" description:"摘要"`
}

type GatewaySummary struct {
	RouteCount     int `json:"route_count" description:"路由数"`
	UpstreamCount  int `json:"upstream_count" description:"上游数"`
	ManagedRoutes  int `json:"managed_routes" description:"纳管路由数"`
	BoundLaneCount int `json:"bound_lane_count" description:"绑定泳道数"`
	BoundAppCount  int `json:"bound_app_count" description:"绑定应用数"`
	BoundUnitCount int `json:"bound_unit_count" description:"绑定部署单元数"`
}

type GatewayProbe struct {
	Connected bool   `json:"connected" description:"是否连通"`
	Message   string `json:"message,omitempty" description:"说明信息"`
	Version   string `json:"version,omitempty" description:"版本"`
	ProbedAt  string `json:"probed_at,omitempty" description:"探测时间 RFC3339"`
	Written   bool   `json:"written,omitempty" description:"是否已回写 Facility.version/labels"`
}

type GatewayRoute struct {
	Id         string            `json:"id" description:"资源 Id"`
	Name       string            `json:"name,omitempty" description:"名称"`
	URI        string            `json:"uri" description:"URI"`
	Hosts      []string          `json:"hosts" description:"Host 列表"`
	UpstreamId string            `json:"upstream_id,omitempty" description:"上游 Id"`
	Priority   int               `json:"priority" description:"优先级"`
	Status     int               `json:"status,omitempty" description:"状态"`
	Labels     map[string]string `json:"labels,omitempty" description:"标签"`
	Managed    bool              `json:"managed" description:"是否纳管"`
	LaneId     string            `json:"lane_id,omitempty" description:"泳道 Id"`
	ServiceId  string            `json:"service_id,omitempty" description:"服务 Id"`
	Orphan     bool              `json:"orphan" description:"是否孤儿资源"`
	// DnsStatus 来自 cmdb/domain.CheckGatewayHosts；无 hosts 或对账失败时可空。
	DnsStatus *RouteDnsStatus `json:"dns_status,omitempty" description:"DNS 对账摘要（最差 Host）"`
}

// RouteDnsStatus 路由级 DNS 摘要（不嵌入整表 RR）。
type RouteDnsStatus struct {
	Status  string   `json:"status" description:"ok|missing|drift|no_zone|unknown|mixed"`
	Message string   `json:"message,omitempty" description:"说明"`
	Hosts   []string `json:"hosts,omitempty" description:"有问题的 Host"`
}

type GatewayUpstream struct {
	Id     string            `json:"id" description:"资源 Id"`
	Name   string            `json:"name,omitempty" description:"名称"`
	Type   string            `json:"type,omitempty" description:"类型"`
	Scheme string            `json:"scheme,omitempty" description:"协议方案"`
	Nodes  map[string]int    `json:"nodes,omitempty" description:"节点与权重"`
	Labels map[string]string `json:"labels,omitempty" description:"标签"`
}

type GatewayBinding struct {
	DeployUnitId       string `json:"deploy_unit_id" description:"部署单元 Id"`
	Name               string `json:"name" description:"名称"`
	AppId              string `json:"app_id,omitempty" description:"应用 Id"`
	ServiceId          string `json:"service_id,omitempty" description:"服务 Id"`
	LaneId             string `json:"lane_id,omitempty" description:"泳道 Id"`
	SlotRole           string `json:"slot_role,omitempty" description:"槽位角色"`
	Explicit           bool   `json:"explicit" description:"是否显式绑定"`
	GatewayFacilityRef string `json:"gateway_facility_ref,omitempty" description:"网关设施引用"`
	IsActive           bool   `json:"is_active" description:"是否激活"`
}

type GatewayMetrics struct {
	Available bool                   `json:"available" description:"是否可用"`
	Message   string                 `json:"message,omitempty" description:"不可用时的说明"`
	Source    string                 `json:"source,omitempty" description:"指标来源（prometheus / apisix_scrape）"` // prometheus | apisix_scrape
	Window    string                 `json:"window,omitempty" description:"统计时间窗口"`
	Summary   *GatewayMetricsSummary `json:"summary,omitempty" description:"网关级汇总指标"`
	Routes    []GatewayRouteMetrics  `json:"routes,omitempty" description:"按路由拆分的指标"`
}

type GatewayMetricsSummary struct {
	// IsRate=true 时 RequestRate / Error*Rate 为 req/s；否则 RequestTotal / Error*Total 为累计值。
	IsRate        bool    `json:"is_rate" description:"IsRate=true 时 RequestRate / Error*Rate 为 req/s；否则 RequestTotal / Error*Total 为累计值"`
	RequestRate   float64 `json:"request_rate,omitempty" description:"请求速率"`
	RequestTotal  float64 `json:"request_total,omitempty" description:"请求总数"`
	Error4xxRate  float64 `json:"error_4xx_rate,omitempty" description:"4xx 错误速率"`
	Error5xxRate  float64 `json:"error_5xx_rate,omitempty" description:"5xx 错误速率"`
	Error4xxTotal float64 `json:"error_4xx_total,omitempty" description:"4xx 错误总数"`
	Error5xxTotal float64 `json:"error_5xx_total,omitempty" description:"5xx 错误总数"`
	Error4xxRatio float64 `json:"error_4xx_ratio,omitempty" description:"4xx 错误占比"`
	Error5xxRatio float64 `json:"error_5xx_ratio,omitempty" description:"5xx 错误占比"`
}

type GatewayRouteMetrics struct {
	RouteId      string  `json:"route_id" description:"route Id"`
	LaneId       string  `json:"lane_id,omitempty" description:"泳道 Id"`
	Managed      bool    `json:"managed,omitempty" description:"是否纳管"`
	RequestRate  float64 `json:"request_rate,omitempty" description:"请求速率"`
	RequestTotal float64 `json:"request_total,omitempty" description:"请求总数"`
}

type CreateGatewayRequest struct {
	EnvironmentId      string `json:"environment_id" description:"环境 Id"`
	Namespace          string `json:"-" form:"-"`
	CreateBy           string `json:"-"`
	Name               string `json:"name" description:"名称"`
	Engine             string `json:"engine" description:"引擎"`
	ShareMode          string `json:"share_mode" description:"共享模式"`
	Protocol           string `json:"protocol" description:"protocol"`
	Host               string `json:"host" description:"host"`
	Port               int    `json:"port" description:"port"`
	Address            string `json:"address" description:"地址"`
	ConsoleURL         string `json:"console_url" description:"控制台 URL"`
	DataplaneURL       string `json:"dataplane_url" description:"数据面 URL"`
	MetricsURL         string `json:"metrics_url" description:"metrics URL"`
	AuthType           string `json:"auth_type" description:"认证类型"`
	CredentialSecretId string `json:"credential_secret_id" description:"凭证 Secret Id"`
	Status             string `json:"status" description:"状态"`
	Enabled            *bool  `json:"enabled" description:"是否启用"`
	Note               string `json:"note" description:"备注"`
	Version            string `json:"version" description:"版本"`
	HealthcheckURL     string `json:"healthcheck_url" description:"健康检查 URL"`
	// Labels 设施标签。系统组件安装用它记录「由哪个安装创建」（shipdeck.io/managed-by-install），
	// 从而在重新安装时区分「平台管理的设施」与「人工接管过的设施」。
	Labels map[string]string `json:"labels,omitempty" description:"标签"`
}

func (r *CreateGatewayRequest) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Name = strings.TrimSpace(r.Name)
	r.Engine = strings.ToLower(strings.TrimSpace(r.Engine))
	if r.Engine == "" {
		r.Engine = EngineAPISIX
	}
	r.ShareMode = strings.ToLower(strings.TrimSpace(r.ShareMode))
	if r.ShareMode == "" {
		r.ShareMode = ShareShared
	}
	if r.ShareMode == ShareDedicated {
		r.ShareMode = ShareNamespace
	}
	r.Protocol = strings.ToLower(strings.TrimSpace(r.Protocol))
	if r.Protocol == "" {
		r.Protocol = string(facility.PROTOCOL_HTTP)
	}
	r.Host = strings.TrimSpace(r.Host)
	r.Address = strings.TrimSpace(r.Address)
	r.ConsoleURL = strings.TrimSpace(r.ConsoleURL)
	r.DataplaneURL = strings.TrimSpace(r.DataplaneURL)
	r.MetricsURL = strings.TrimSpace(r.MetricsURL)
	r.AuthType = strings.ToLower(strings.TrimSpace(r.AuthType))
	if r.AuthType == "" {
		r.AuthType = string(facility.AUTH_TOKEN)
	}
	r.CredentialSecretId = strings.TrimSpace(r.CredentialSecretId)
	r.Status = strings.ToLower(strings.TrimSpace(r.Status))
	r.Note = strings.TrimSpace(r.Note)
	r.Version = strings.TrimSpace(r.Version)
	r.HealthcheckURL = strings.TrimSpace(r.HealthcheckURL)
}

func (r *CreateGatewayRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if r.Name == "" {
		return exception.NewBadRequest("name is required")
	}
	if r.Address == "" && r.Host == "" {
		return exception.NewBadRequest("address 或 host 必填（Admin API）")
	}
	if r.CredentialSecretId == "" {
		return exception.NewBadRequest("credential_secret_id is required")
	}
	if r.Engine != EngineAPISIX {
		return exception.NewBadRequest("第一期仅支持 engine=apisix")
	}
	if r.ShareMode != ShareShared && r.ShareMode != ShareNamespace {
		return exception.NewBadRequest("share_mode 无效，可选: shared/namespace")
	}
	if r.ShareMode == ShareNamespace && r.Namespace == "" {
		return exception.NewBadRequest("空间独占网关需要当前工作空间")
	}
	return nil
}

func (r *CreateGatewayRequest) ToFacility() *facility.CreateFacilityRequest {
	enabled := true
	if r.Enabled != nil {
		enabled = *r.Enabled
	}
	req := facility.NewCreateFacilityRequest()
	req.EnvironmentId = r.EnvironmentId
	req.Namespace = r.Namespace
	req.CreateBy = r.CreateBy
	req.Name = r.Name
	req.Kind = facility.KIND_GATEWAY
	req.Provider = r.Engine
	req.ShareMode = facility.SHARE_MODE(r.ShareMode)
	req.AllowedAppIds = nil
	req.Protocol = facility.PROTOCOL(r.Protocol)
	req.Host = r.Host
	req.Port = r.Port
	req.Address = r.Address
	req.ConsoleURL = r.ConsoleURL
	req.DataplaneURL = r.DataplaneURL
	req.MetricsURL = r.MetricsURL
	req.AuthType = facility.AUTH_TYPE(r.AuthType)
	req.CredentialSecretId = r.CredentialSecretId
	if r.Status != "" {
		req.Status = facility.STATUS(r.Status)
	}
	req.Enabled = enabled
	req.Note = r.Note
	req.Version = r.Version
	req.HealthcheckURL = r.HealthcheckURL
	if len(r.Labels) > 0 {
		req.Labels = r.Labels
	}
	req.Criticality = facility.CRITICALITY_HIGH
	return req
}

type UpdateGatewayRequest struct {
	FacilityId         string `json:"facility_id" description:"设施 Id"`
	Namespace          string `json:"-" form:"-"`
	UpdateBy           string `json:"-"`
	Name               string `json:"name" description:"名称"`
	Engine             string `json:"engine" description:"引擎"`
	ShareMode          string `json:"share_mode" description:"共享模式"`
	Protocol           string `json:"protocol" description:"protocol"`
	Host               string `json:"host" description:"host"`
	Port               int    `json:"port" description:"port"`
	Address            string `json:"address" description:"地址"`
	ConsoleURL         string `json:"console_url" description:"控制台 URL"`
	DataplaneURL       string `json:"dataplane_url" description:"数据面 URL"`
	MetricsURL         string `json:"metrics_url" description:"metrics URL"`
	AuthType           string `json:"auth_type" description:"认证类型"`
	CredentialSecretId string `json:"credential_secret_id" description:"凭证 Secret Id"`
	Status             string `json:"status" description:"状态"`
	Enabled            *bool  `json:"enabled" description:"是否启用"`
	Note               string `json:"note" description:"备注"`
	Version            string `json:"version" description:"版本"`
	HealthcheckURL     string `json:"healthcheck_url" description:"健康检查 URL"`
}

func (r *UpdateGatewayRequest) Normalize() {
	if r == nil {
		return
	}
	r.FacilityId = strings.TrimSpace(r.FacilityId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Name = strings.TrimSpace(r.Name)
	r.Engine = strings.ToLower(strings.TrimSpace(r.Engine))
	r.ShareMode = strings.ToLower(strings.TrimSpace(r.ShareMode))
	if r.ShareMode == ShareDedicated {
		r.ShareMode = ShareNamespace
	}
	r.Protocol = strings.ToLower(strings.TrimSpace(r.Protocol))
	r.Host = strings.TrimSpace(r.Host)
	r.Address = strings.TrimSpace(r.Address)
	r.ConsoleURL = strings.TrimSpace(r.ConsoleURL)
	r.DataplaneURL = strings.TrimSpace(r.DataplaneURL)
	r.MetricsURL = strings.TrimSpace(r.MetricsURL)
	r.AuthType = strings.ToLower(strings.TrimSpace(r.AuthType))
	r.CredentialSecretId = strings.TrimSpace(r.CredentialSecretId)
	r.Status = strings.ToLower(strings.TrimSpace(r.Status))
	r.Note = strings.TrimSpace(r.Note)
	r.Version = strings.TrimSpace(r.Version)
	r.HealthcheckURL = strings.TrimSpace(r.HealthcheckURL)
}

func (r *UpdateGatewayRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.FacilityId == "" {
		return exception.NewBadRequest("facility_id is required")
	}
	if r.Engine != "" && r.Engine != EngineAPISIX {
		return exception.NewBadRequest("第一期仅支持 engine=apisix")
	}
	if r.ShareMode != "" && r.ShareMode != ShareShared && r.ShareMode != ShareNamespace {
		return exception.NewBadRequest("share_mode 无效，可选: shared/namespace")
	}
	return nil
}

type QueryGatewayRequest struct {
	*request.PageRequest
	EnvironmentId string `json:"environment_id" form:"environment_id" description:"环境 Id"`
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords      string `json:"keywords" form:"keywords" description:"关键词"`
	ShareMode     string `json:"share_mode" form:"share_mode" description:"共享模式"`
	Status        string `json:"status" form:"status" description:"状态"`
	Enabled       *bool  `json:"enabled" form:"enabled" description:"是否启用"`
}

func NewQueryGatewayRequest() *QueryGatewayRequest {
	return &QueryGatewayRequest{PageRequest: request.NewDefaultPageRequest()}
}

func (r *QueryGatewayRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	return nil
}

type ProbeGatewayRequest struct {
	FacilityId         string `json:"facility_id" description:"设施 Id"`
	EnvironmentId      string `json:"environment_id" description:"环境 Id"`
	Address            string `json:"address" description:"地址"`
	CredentialSecretId string `json:"credential_secret_id" description:"凭证 Secret Id"`
	FacilityName       string `json:"facility_name" description:"facility name"`
	HealthcheckURL     string `json:"healthcheck_url" description:"健康检查 URL；缺省则 Ping Admin /routes"`
	Namespace          string `json:"namespace,omitempty" description:"工作空间（回写 Facility 时用）"`
	UpdateBy           string `json:"update_by,omitempty" description:"操作人（回写 Facility 时用）"`
}

func (r *ProbeGatewayRequest) Normalize() {
	if r == nil {
		return
	}
	r.FacilityId = strings.TrimSpace(r.FacilityId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Address = strings.TrimSpace(r.Address)
	r.CredentialSecretId = strings.TrimSpace(r.CredentialSecretId)
	r.FacilityName = strings.TrimSpace(r.FacilityName)
	r.HealthcheckURL = strings.TrimSpace(r.HealthcheckURL)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

func (r *ProbeGatewayRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.FacilityId == "" && (r.Address == "" || r.CredentialSecretId == "") {
		return exception.NewBadRequest("请提供 facility_id，或同时提供 address 与 credential_secret_id")
	}
	return nil
}

func FromFacility(f *facility.Facility) *Gateway {
	if f == nil {
		return nil
	}
	engine := strings.TrimSpace(f.Provider)
	if engine == "" {
		engine = EngineAPISIX
	}
	updateAt := ""
	if f.UpdateAt != nil {
		updateAt = f.UpdateAt.Format("2006-01-02T15:04:05Z07:00")
	}
	lastOK, lastAt := probeLabelsFrom(f.Labels)
	return &Gateway{
		FacilityId:         f.Id,
		EnvironmentId:      f.EnvironmentId,
		Namespace:          f.Namespace,
		Name:               f.Name,
		Engine:             engine,
		ShareMode:          string(f.EffectiveShareMode()),
		Address:            f.Address,
		Host:               f.Host,
		Port:               f.Port,
		Protocol:           string(f.Protocol),
		ConsoleURL:         f.ConsoleURL,
		DataplaneURL:       f.DataplaneURL,
		MetricsURL:         f.MetricsURL,
		AuthType:           string(f.AuthType),
		CredentialSecretId: f.CredentialSecretId,
		Status:             string(f.Status),
		Enabled:            f.Enabled,
		Version:            f.Version,
		Note:               f.Note,
		HealthcheckURL:     f.HealthcheckURL,
		LastProbeOK:        lastOK,
		LastProbeAt:        lastAt,
		CreateAt:           f.CreateAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdateAt:           updateAt,
	}
}

func probeLabelsFrom(labels map[string]string) (*bool, string) {
	if labels == nil {
		return nil, ""
	}
	at := strings.TrimSpace(labels[LabelLastProbeAt])
	raw := strings.TrimSpace(labels[LabelLastProbeOK])
	if raw == "" {
		return nil, at
	}
	ok := raw == "true" || raw == "1"
	return &ok, at
}
