package facility

import (
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewFacility(spec CreateFacilitySpec) *Facility {
	return &Facility{
		Id:                 uuid.NewString(),
		CreateAt:           time.Now(),
		CreateFacilitySpec: spec,
	}
}

func NewCreateFacilitySpec() *CreateFacilitySpec {
	return &CreateFacilitySpec{
		UpdateFacilitySpec: UpdateFacilitySpec{
			Kind:            KIND_OTHER,
			Status:          STATUS_ACTIVE,
			Criticality:     CRITICALITY_MEDIUM,
			Protocol:        PROTOCOL_HTTPS,
			AuthType:        AUTH_NONE,
			AccessLevel:     ACCESS_AUTHENTICATED,
			InjectValueFrom: INJECT_FROM_ADDRESS,
			Enabled:         true,
			Owners:          []string{},
			Labels:          map[string]string{},
		},
	}
}

// CreateFacilitySpec 创建时核心字段。
type CreateFacilitySpec struct {
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index;uniqueIndex:idx_env_facility_name" validate:"required" diff:"-" description:"环境 Id"`
	Namespace     string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" diff:"-" description:"所属空间 code"`
	CreateBy      string `json:"create_by" gorm:"column:create_by;type:varchar(60)" diff:"-" description:"创建人"`
	// 设施名称，环境内唯一
	Name               string `json:"name" gorm:"column:name;type:varchar(128);uniqueIndex:idx_env_facility_name" validate:"required" diff:"名称" description:"设施名称，环境内唯一"`
	UpdateFacilitySpec `diff:"公共设施"`
}

func (r *CreateFacilitySpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return exception.NewBadRequest("name is required")
	}
	return r.UpdateFacilitySpec.Validate()
}

func (r *CreateFacilitySpec) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Name = strings.TrimSpace(r.Name)
	r.UpdateFacilitySpec.Normalize()
}

// UpdateFacilitySpec 可变更属性。
type UpdateFacilitySpec struct {
	Kind        KIND              `json:"kind" gorm:"column:kind;type:varchar(32);index" diff:"类型" description:"类型/形态"`
	Provider    string            `json:"provider" gorm:"column:provider;type:varchar(128)" diff:"产品/供应商"`
	Status      STATUS            `json:"status" gorm:"column:status;type:varchar(32);index" diff:"状态" description:"状态"`
	Criticality CRITICALITY       `json:"criticality" gorm:"column:criticality;type:varchar(32)" diff:"关键程度" description:"业务关键级"`
	SortOrder   int               `json:"sort_order" gorm:"column:sort_order;type:int;default:0;index" diff:"排序"`
	Enabled     bool              `json:"enabled" gorm:"column:enabled;type:bool;default:true;index" diff:"启用" description:"是否启用"`
	Labels      map[string]string `json:"labels" gorm:"column:labels;serializer:json;type:json" diff:"标签" description:"标签"`

	Protocol   PROTOCOL `json:"protocol" gorm:"column:protocol;type:varchar(32)" diff:"协议"`
	Host       string   `json:"host" gorm:"column:host;type:varchar(256)" diff:"主机"`
	Port       int      `json:"port" gorm:"column:port;type:int" diff:"端口"`
	Address    string   `json:"address" gorm:"column:address;type:varchar(512)" diff:"接入地址" description:"地址"`
	ConsoleURL string   `json:"console_url" gorm:"column:console_url;type:varchar(512)" diff:"控制台" description:"控制台 URL"`
	DocsURL    string   `json:"docs_url" gorm:"column:docs_url;type:varchar(512)" diff:"文档链接" description:"docs URL"`
	UsageGuide string   `json:"usage_guide" gorm:"column:usage_guide;type:text" diff:"使用说明"`
	Note       string   `json:"note" gorm:"column:note;type:varchar(512)" diff:"备注"`

	Region      string       `json:"region" gorm:"column:region;type:varchar(64)" diff:"地域"`
	Zone        string       `json:"zone" gorm:"column:zone;type:varchar(64)" diff:"可用区"`
	NetworkZone NETWORK_ZONE `json:"network_zone" gorm:"column:network_zone;type:varchar(32)" diff:"网络分区"`
	VpcId       string       `json:"vpc_id" gorm:"column:vpc_id;type:varchar(128)" diff:"VPC" description:"vpc Id"`

	AuthType           AUTH_TYPE    `json:"auth_type" gorm:"column:auth_type;type:varchar(32)" diff:"认证方式" description:"认证类型"`
	CredentialSecretId string       `json:"credential_secret_id" gorm:"column:credential_secret_id;type:varchar(64)" diff:"凭证Secret" description:"凭证 Secret Id"`
	AccessLevel        ACCESS_LEVEL `json:"access_level" gorm:"column:access_level;type:varchar(32)" diff:"访问级别"`

	// Pool 同构调度池（主要用于 kubernetes：同环境同 pool 可互换调度）
	Pool string `json:"pool" gorm:"column:pool;type:varchar(64);index" diff:"调度池" description:"Pool 同构调度池（主要用于 kubernetes：同环境同 pool 可互换调度）"`

	Owners         []string `json:"owners" gorm:"column:owners;serializer:json;type:json" diff:"负责人"`
	OwnerTeam      string   `json:"owner_team" gorm:"column:owner_team;type:varchar(128)" diff:"负责团队"`
	SupportChannel string   `json:"support_channel" gorm:"column:support_channel;type:varchar(256)" diff:"支持渠道"`

	InjectOnDeploy    bool              `json:"inject_on_deploy" gorm:"column:inject_on_deploy;type:bool;default:false;index" diff:"-"`
	InjectAsEnvKey    string            `json:"inject_as_env_key" gorm:"column:inject_as_env_key;type:varchar(128)" diff:"-"`
	InjectValueFrom   INJECT_VALUE_FROM `json:"inject_value_from" gorm:"column:inject_value_from;type:varchar(32)" diff:"-"`
	InjectCustomValue string            `json:"inject_custom_value" gorm:"column:inject_custom_value;type:varchar(512)" diff:"-"`

	HealthcheckURL    string `json:"healthcheck_url" gorm:"column:healthcheck_url;type:varchar(512)" diff:"健康检查" description:"健康检查 URL"`
	MaintenanceWindow string `json:"maintenance_window" gorm:"column:maintenance_window;type:varchar(256)" diff:"维护窗口"`
	Version           string `json:"version" gorm:"column:version;type:varchar(64)" diff:"版本" description:"版本"`

	// 网关专用（其它 kind 可空）
	ShareMode     SHARE_MODE `json:"share_mode" gorm:"column:share_mode;type:varchar(32);index" diff:"共享模式" description:"网关专用（其它 kind 可空）"`
	AllowedAppIds []string   `json:"allowed_app_ids" gorm:"column:allowed_app_ids;serializer:json;type:json" diff:"-"` // 历史字段，空间独占不再使用
	DataplaneURL  string     `json:"dataplane_url" gorm:"column:dataplane_url;type:varchar(512)" diff:"数据面" description:"数据面 URL"`
	MetricsURL    string     `json:"metrics_url" gorm:"column:metrics_url;type:varchar(512)" diff:"指标地址" description:"metrics URL"`
}

func (r *UpdateFacilitySpec) Validate() error {
	if r == nil {
		return nil
	}
	if r.Kind != "" && !isValidKind(r.Kind) {
		return exception.NewBadRequest("kind 无效")
	}
	if r.Status != "" && !isValidStatus(r.Status) {
		return exception.NewBadRequest("status 无效，可选: active/maintenance/deprecated")
	}
	if r.Criticality != "" && !isValidCriticality(r.Criticality) {
		return exception.NewBadRequest("criticality 无效")
	}
	if r.Protocol != "" && !isValidProtocol(r.Protocol) {
		return exception.NewBadRequest("protocol 无效")
	}
	if r.NetworkZone != "" && !isValidNetworkZone(r.NetworkZone) {
		return exception.NewBadRequest("network_zone 无效")
	}
	if r.AuthType != "" && !isValidAuthType(r.AuthType) {
		return exception.NewBadRequest("auth_type 无效")
	}
	if r.AccessLevel != "" && !isValidAccessLevel(r.AccessLevel) {
		return exception.NewBadRequest("access_level 无效")
	}
	if r.InjectValueFrom != "" && !isValidInjectValueFrom(r.InjectValueFrom) {
		return exception.NewBadRequest("inject_value_from 无效")
	}
	if len(r.Owners) > 3 {
		return exception.NewBadRequest("负责人最多选择 3 人")
	}
	if r.Port < 0 || r.Port > 65535 {
		return exception.NewBadRequest("port 无效")
	}
	if r.ShareMode != "" && !isValidShareMode(r.ShareMode) {
		return exception.NewBadRequest("share_mode 无效，可选: shared/namespace")
	}
	if r.Kind == KIND_SERVICE_REGISTRY && strings.TrimSpace(r.Provider) != "" && !isValidServiceRegistryProvider(r.Provider) {
		return exception.NewBadRequest("provider 无效，可选: nacos/consul/eureka")
	}
	return validator.Validate(r)
}

func (r *UpdateFacilitySpec) Normalize() {
	if r == nil {
		return
	}
	r.Kind = KIND(strings.ToLower(strings.TrimSpace(string(r.Kind))))
	if r.Kind == "" {
		r.Kind = KIND_OTHER
	}
	r.Provider = strings.TrimSpace(r.Provider)
	r.Status = STATUS(strings.ToLower(strings.TrimSpace(string(r.Status))))
	if r.Status == "" {
		r.Status = STATUS_ACTIVE
	}
	r.Criticality = CRITICALITY(strings.ToLower(strings.TrimSpace(string(r.Criticality))))
	if r.Criticality == "" {
		r.Criticality = CRITICALITY_MEDIUM
	}
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	r.Protocol = PROTOCOL(strings.ToLower(strings.TrimSpace(string(r.Protocol))))
	if r.Protocol == "" {
		r.Protocol = PROTOCOL_HTTPS
	}
	r.Host = strings.TrimSpace(r.Host)
	r.Address = strings.TrimSpace(r.Address)
	r.ConsoleURL = strings.TrimSpace(r.ConsoleURL)
	r.DocsURL = strings.TrimSpace(r.DocsURL)
	r.UsageGuide = strings.TrimSpace(r.UsageGuide)
	r.Note = strings.TrimSpace(r.Note)
	r.Region = strings.TrimSpace(r.Region)
	r.Zone = strings.TrimSpace(r.Zone)
	r.NetworkZone = NETWORK_ZONE(strings.ToLower(strings.TrimSpace(string(r.NetworkZone))))
	r.VpcId = strings.TrimSpace(r.VpcId)
	r.AuthType = AUTH_TYPE(strings.ToLower(strings.TrimSpace(string(r.AuthType))))
	if r.AuthType == "" {
		r.AuthType = AUTH_NONE
	}
	r.CredentialSecretId = strings.TrimSpace(r.CredentialSecretId)
	r.Pool = strings.TrimSpace(r.Pool)
	if r.Kind == KIND_KUBERNETES && r.Pool == "" {
		r.Pool = "default"
	}
	r.ShareMode = SHARE_MODE(strings.ToLower(strings.TrimSpace(string(r.ShareMode))))
	if r.ShareMode == SHARE_DEDICATED {
		r.ShareMode = SHARE_NAMESPACE // 历史 dedicated → 空间独占
	}
	r.AllowedAppIds = normalizeStringList(r.AllowedAppIds)
	r.DataplaneURL = strings.TrimSpace(r.DataplaneURL)
	r.MetricsURL = strings.TrimSpace(r.MetricsURL)
	if r.Kind == KIND_GATEWAY {
		if r.ShareMode == "" {
			r.ShareMode = SHARE_SHARED
		}
		if r.ShareMode == SHARE_NAMESPACE {
			r.AllowedAppIds = nil // 空间独占不再按应用白名单
		}
		if r.Provider == "" {
			r.Provider = ProviderAPISIX
		}
		if r.AuthType == "" || r.AuthType == AUTH_NONE {
			r.AuthType = AUTH_TOKEN
		}
		if r.Port <= 0 {
			r.Port = 9180
		}
		if r.Protocol == "" || r.Protocol == PROTOCOL_HTTPS {
			if r.Address == "" || strings.HasPrefix(strings.ToLower(r.Address), "http://") {
				r.Protocol = PROTOCOL_HTTP
			}
		}
	} else if r.Kind == KIND_SERVICE_REGISTRY {
		if r.Provider == "" {
			r.Provider = ProviderNacos
		}
	} else if r.ShareMode != "" && r.Kind != KIND_GATEWAY {
		r.ShareMode = ""
	}
	r.AccessLevel = ACCESS_LEVEL(strings.ToLower(strings.TrimSpace(string(r.AccessLevel))))
	if r.AccessLevel == "" {
		r.AccessLevel = ACCESS_AUTHENTICATED
	}
	r.Owners = normalizeOwnerList(r.Owners)
	r.OwnerTeam = strings.TrimSpace(r.OwnerTeam)
	r.SupportChannel = strings.TrimSpace(r.SupportChannel)
	r.InjectAsEnvKey = strings.TrimSpace(r.InjectAsEnvKey)
	r.InjectValueFrom = INJECT_VALUE_FROM(strings.ToLower(strings.TrimSpace(string(r.InjectValueFrom))))
	if r.InjectValueFrom == "" {
		r.InjectValueFrom = INJECT_FROM_ADDRESS
	}
	r.InjectCustomValue = strings.TrimSpace(r.InjectCustomValue)
	r.HealthcheckURL = strings.TrimSpace(r.HealthcheckURL)
	r.MaintenanceWindow = strings.TrimSpace(r.MaintenanceWindow)
	r.Version = strings.TrimSpace(r.Version)
	if r.Address == "" {
		r.Address = buildAddress(r.Protocol, r.Host, r.Port)
	}
}

func buildAddress(protocol PROTOCOL, host string, port int) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	p := string(protocol)
	if p == "" || p == string(PROTOCOL_OTHER) {
		if port > 0 {
			return host + ":" + strconv.Itoa(port)
		}
		return host
	}
	if port > 0 && port != defaultPort(protocol) {
		return p + "://" + host + ":" + strconv.Itoa(port)
	}
	return p + "://" + host
}

func defaultPort(p PROTOCOL) int {
	switch p {
	case PROTOCOL_HTTPS:
		return 443
	case PROTOCOL_HTTP:
		return 80
	case PROTOCOL_SSH:
		return 22
	default:
		return 0
	}
}

type Facility struct {
	Id                 string     `json:"id" gorm:"column:id;primaryKey" diff:"-" description:"资源 Id"`
	CreateAt           time.Time  `json:"create_at" gorm:"column:create_at;index" diff:"-" description:"创建时间"`
	UpdateAt           *time.Time `json:"update_at" gorm:"column:update_at" diff:"-" description:"更新时间"`
	UpdateBy           string     `json:"update_by" gorm:"column:update_by;type:varchar(60)" diff:"-" description:"更新人"`
	CreateFacilitySpec `diff:"公共设施"`
}

func (f *Facility) TableName() string { return "cmdb_facilities" }

func (f *Facility) String() string { return pretty.ToJSON(f) }

// EffectiveShareMode 网关共享模式；空视为 shared；历史 dedicated 视为 namespace。
func (f *Facility) EffectiveShareMode() SHARE_MODE {
	if f == nil {
		return SHARE_SHARED
	}
	switch f.ShareMode {
	case SHARE_NAMESPACE, SHARE_DEDICATED:
		return SHARE_NAMESPACE
	default:
		return SHARE_SHARED
	}
}

func isValidKind(k KIND) bool {
	switch k {
	case KIND_DNS, KIND_JUMP_SERVER, KIND_MONITOR, KIND_REGISTRY, KIND_LOG,
		KIND_ARTIFACT, KIND_CI, KIND_SECRET_STORE, KIND_KUBERNETES, KIND_GATEWAY,
		KIND_SERVICE_REGISTRY, KIND_OBJECT_STORAGE,
		KIND_DATABASE, KIND_CACHE, KIND_MQ, KIND_AGENT, KIND_OTHER:
		return true
	default:
		return false
	}
}

func isValidShareMode(s SHARE_MODE) bool {
	switch s {
	case SHARE_SHARED, SHARE_NAMESPACE, SHARE_DEDICATED:
		return true
	default:
		return false
	}
}

func isValidStatus(s STATUS) bool {
	switch s {
	case STATUS_ACTIVE, STATUS_MAINTENANCE, STATUS_DEPRECATED:
		return true
	default:
		return false
	}
}

func isValidCriticality(c CRITICALITY) bool {
	switch c {
	case CRITICALITY_LOW, CRITICALITY_MEDIUM, CRITICALITY_HIGH, CRITICALITY_CRITICAL:
		return true
	default:
		return false
	}
}

func isValidProtocol(p PROTOCOL) bool {
	switch p {
	case PROTOCOL_HTTPS, PROTOCOL_HTTP, PROTOCOL_SSH, PROTOCOL_TCP, PROTOCOL_UDP, PROTOCOL_GRPC, PROTOCOL_OTHER:
		return true
	default:
		return false
	}
}

func isValidNetworkZone(z NETWORK_ZONE) bool {
	switch z {
	case ZONE_DMZ, ZONE_INTRANET, ZONE_MANAGEMENT, ZONE_OTHER:
		return true
	default:
		return false
	}
}

func isValidAuthType(a AUTH_TYPE) bool {
	switch a {
	case AUTH_NONE, AUTH_PASSWORD, AUTH_TOKEN, AUTH_CERT, AUTH_SSO, AUTH_OTHER:
		return true
	default:
		return false
	}
}

func isValidAccessLevel(a ACCESS_LEVEL) bool {
	switch a {
	case ACCESS_PUBLIC_READ, ACCESS_AUTHENTICATED, ACCESS_ADMIN_ONLY:
		return true
	default:
		return false
	}
}

func isValidInjectValueFrom(v INJECT_VALUE_FROM) bool {
	switch v {
	case INJECT_FROM_ADDRESS, INJECT_FROM_HOST, INJECT_FROM_CONSOLE_URL, INJECT_FROM_CUSTOM:
		return true
	default:
		return false
	}
}

func normalizeOwnerList(items []string) []string {
	out := normalizeStringList(items)
	if len(out) > 3 {
		return out[:3]
	}
	return out
}

func normalizeStringList(items []string) []string {
	if len(items) == 0 {
		return []string{}
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}
