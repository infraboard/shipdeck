package resource

import (
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/tools/pretty"
	"github.com/infraboard/mcube/v2/types"
)

// NewResourceSet 构造空的资源集合。
func NewResourceSet() *types.Set[*Resource] {
	return types.New[*Resource]()
}

// NewResource 构造带默认值的资源（新 Id、空 Labels/Attrs、统一状态默认 unknown、未分配）。
func NewResource() *Resource {
	return &Resource{
		Meta: Meta{
			Id: uuid.NewString(),
		},
		Spec: Spec{
			Labels:     map[string]string{},
			Attrs:      map[string]string{},
			ChargeType: CHARGE_UNKNOWN,
			RenewFlag:  RENEW_UNKNOWN,
		},
		Status: Status{
			Phase:         PHASE_UNKNOWN,
			RestrictState: RESTRICT_UNKNOWN,
			Addresses:     []IPAddress{},
		},
		Allocation: Allocation{
			AllocMode: ALLOC_NONE,
			Usage:     USAGE_SHARED,
		},
	}
}

// IPAddress 资源 IP 对象（搜索特化模型；可横向扩展字段）。
// 镜像写在 Status.Addresses；列表/按 IP 检索的真源为 ResourceAddress 侧表。
type IPAddress struct {
	// 具体地址，如 10.0.4.9 / 2402:4e00::1
	Address string `json:"address" description:"具体地址，如 10.0.4.9 / 2402:4e00::1"`
	// 地址族：ipv4 | ipv6（可空，入库前可自动探测）
	Family ADDRESS_FAMILY `json:"family" description:"地址族：ipv4 | ipv6（可空，入库前可自动探测）"`
	// 网络范围：private（内网）| public（公网）
	Scope ADDRESS_SCOPE `json:"scope" description:"网络范围：private（内网）| public（公网）"`
	// 是否主地址（同 scope 下列表摘要优先展示）
	Primary bool `json:"primary,omitempty" description:"是否主地址（同 scope 下列表摘要优先展示）"`
}

// DetectAddressFamily 根据字面量推断地址族；无法识别时返回空。
func DetectAddressFamily(address string) ADDRESS_FAMILY {
	ip := net.ParseIP(strings.TrimSpace(address))
	if ip == nil {
		return ""
	}
	if ip.To4() != nil {
		return ADDRESS_IPV4
	}
	return ADDRESS_IPV6
}

// NewIPAddress 构造 IP 对象；Family 为空时自动探测。
func NewIPAddress(address string, scope ADDRESS_SCOPE, family ADDRESS_FAMILY, primary bool) IPAddress {
	address = strings.TrimSpace(address)
	if family == "" {
		family = DetectAddressFamily(address)
	}
	return IPAddress{
		Address: address,
		Family:  family,
		Scope:   scope,
		Primary: primary,
	}
}

// Resource 多云统一资源（一张表；厂商差异进 Attrs / Labels）。
// 由 Meta（身份）+ Spec（规格）+ Status（运行态）+ Allocation（空间分配）组成。
type Resource struct {
	// 平台身份与同步元数据
	Meta `json:",inline" gorm:"embedded"`
	// 跨云共通规格与目录属性
	Spec `json:",inline" gorm:"embedded"`
	// 运行态与地址展示镜像
	Status `json:",inline" gorm:"embedded"`
	// 空间分配与二次分配（一资源最多归属一个空间）
	Allocation `json:",inline" gorm:"embedded"`
}

func (r *Resource) String() string { return pretty.ToJSON(r) }

// TableName 主表名。
func (r *Resource) TableName() string { return "cmdb_resources" }

// Meta 平台身份与同步元数据。
// Upsert 唯一键：EnvironmentId + Vendor + ExternalId。
// 空间归属见 Allocation（Namespace 列即已分配空间，空=未分配）。
type Meta struct {
	Id             string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" validate:"required" description:"平台资源 Id"`
	ExternalId     string     `json:"external_id" gorm:"column:external_id;type:varchar(128);index;uniqueIndex:idx_env_vendor_ext" validate:"required" description:"云商侧实例 Id"`
	EnvironmentId  string     `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index;uniqueIndex:idx_env_vendor_ext" validate:"required" description:"所属环境 Id"`
	Source         SOURCE     `json:"source" gorm:"column:source;type:varchar(32);index" description:"录入来源：sync|manual"`
	CredentialId   string     `json:"credential_id" gorm:"column:credential_id;type:varchar(64);index" description:"同步所用云账号凭证 Secret Id"`
	CreateAt       time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt       time.Time  `json:"update_at" gorm:"column:update_at" description:"最近更新时间"`
	SyncAt         *time.Time `json:"sync_at,omitempty" gorm:"column:sync_at" description:"最近同步时间"`
	SyncBy         string     `json:"sync_by" gorm:"column:sync_by;type:varchar(60)" description:"最近同步操作人/Job"`
	LastSyncJob    string     `json:"last_sync_job" gorm:"column:last_sync_job;type:varchar(128)" description:"最近同步 Job 名"`
	LastSyncTaskId string     `json:"last_sync_task_id" gorm:"column:last_sync_task_id;type:varchar(64);index" description:"最近同步 Task Id"`
	CreateBy       string     `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	DeleteAt       *time.Time `json:"delete_at,omitempty" gorm:"column:delete_at;index" description:"软删时间"`
	DeleteBy       string     `json:"delete_by" gorm:"column:delete_by;type:varchar(60)" description:"软删操作人"`
}

// Allocation 空间分配与二次分配。
// Namespace 空表示未分配（仍在环境池）；一资源最多归属一个空间。
type Allocation struct {
	Namespace       string     `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"已分配空间编码；空=未分配"`
	AllocMode       ALLOC_MODE `json:"alloc_mode" gorm:"column:alloc_mode;type:varchar(32);index;default:none" description:"分配模式：none|auto|manual|conflict"`
	AllocMessage    string     `json:"alloc_message" gorm:"column:alloc_message;type:varchar(512)" description:"分配说明"`
	AllocatedAt     *time.Time `json:"allocated_at,omitempty" gorm:"column:allocated_at" description:"分配时间"`
	AllocatedBy     string     `json:"allocated_by" gorm:"column:allocated_by;type:varchar(120)" description:"分配来源/操作人"`
	Usage           USAGE_MODE `json:"usage" gorm:"column:usage;type:varchar(32);index;default:shared" description:"空间内用法：shared|exclusive"`
	ApplicationId   string     `json:"application_id" gorm:"column:application_id;type:varchar(64);index" description:"独占应用 Id"`
	ApplicationName string     `json:"application_name" gorm:"column:application_name;type:varchar(200)" description:"独占应用名称"`
}

// Spec 跨云共通规格与目录属性。
// Labels 可参与列表筛选（侧表 ResourceLabel）；Attrs 真源在 ResourceAttr 侧表，不落主表。
type Spec struct {
	Vendor      VENDOR            `json:"vendor" gorm:"column:vendor;type:varchar(32);index;uniqueIndex:idx_env_vendor_ext" validate:"required" description:"云厂商"`
	Type        TYPE              `json:"type" gorm:"column:type;type:varchar(32);index" validate:"required" description:"跨云资源类：vm|rds|redis…"`
	Category    string            `json:"category" gorm:"column:category;type:varchar(64);index" description:"产品细分"`
	Region      string            `json:"region" gorm:"column:region;type:varchar(64);index" description:"地域"`
	Zone        string            `json:"zone" gorm:"column:zone;type:varchar(64)" description:"可用区"`
	Name        string            `json:"name" gorm:"column:name;type:varchar(256);index" description:"展示名称"`
	Description string            `json:"description" gorm:"column:description;type:text" description:"描述/备注"`
	CreatedAt   *time.Time        `json:"created_at,omitempty" gorm:"column:created_at;index" description:"云侧创建时间"`
	ExpireAt    *time.Time        `json:"expire_at,omitempty" gorm:"column:expire_at;index" description:"过期时间"`
	ChargeType  CHARGE_TYPE       `json:"charge_type" gorm:"column:charge_type;type:varchar(32);index" description:"计费类型：prepaid|postpaid|unknown"`
	RenewFlag   RENEW_FLAG        `json:"renew_flag" gorm:"column:renew_flag;type:varchar(32);index" description:"续费策略：auto|manual|none|unknown"`
	Labels      map[string]string `json:"labels" gorm:"column:labels;serializer:json;type:json" description:"可筛选标签"`
	Attrs       map[string]string `json:"attrs" gorm:"-" description:"动态属性（侧表镜像）"`
}

// Status 运行态与地址展示镜像。
// Phase / RestrictState 为跨云统一枚举（见 status.go）；Message 可保留云商原文说明供展示。
type Status struct {
	Phase         PHASE       `json:"phase" gorm:"column:phase;type:varchar(32);index" description:"运行态（统一 PHASE）"`
	RestrictState RESTRICT    `json:"restrict_state" gorm:"column:restrict_state;type:varchar(32);index;default:unknown" description:"限制态（统一 RESTRICT）"`
	Message       string      `json:"message" gorm:"column:message;type:varchar(512)" description:"状态说明"`
	Addresses     []IPAddress `json:"addresses" gorm:"column:addresses;serializer:json;type:json" description:"地址列表"`
}

func (s *Status) firstAddress(scope ADDRESS_SCOPE) string {
	if s == nil {
		return ""
	}
	var fallback string
	for _, a := range s.Addresses {
		if a.Scope != scope || a.Address == "" {
			continue
		}
		if a.Primary {
			return a.Address
		}
		if fallback == "" {
			fallback = a.Address
		}
	}
	return fallback
}

// FirstPrivateIP 返回优先的内网地址（Primary 优先，否则第一条）。
func (s *Status) FirstPrivateIP() string { return s.firstAddress(ADDRESS_PRIVATE) }

// FirstPublicIP 返回优先的公网地址（Primary 优先，否则第一条）。
func (s *Status) FirstPublicIP() string { return s.firstAddress(ADDRESS_PUBLIC) }

// PrivateIPs 返回全部内网地址字面量（便于同步适配与旧逻辑）。
func (s *Status) PrivateIPs() []string { return s.addressesByScope(ADDRESS_PRIVATE) }

// PublicIPs 返回全部公网地址字面量。
func (s *Status) PublicIPs() []string { return s.addressesByScope(ADDRESS_PUBLIC) }

func (s *Status) addressesByScope(scope ADDRESS_SCOPE) []string {
	if s == nil {
		return nil
	}
	out := make([]string, 0, len(s.Addresses))
	for _, a := range s.Addresses {
		if a.Scope == scope && a.Address != "" {
			out = append(out, a.Address)
		}
	}
	return out
}

// ResourceLabel 标签索引行（标签筛选主路径）。
// 与 Spec.Labels 双写：主表 JSON 镜像 + 本表可索引 KV。
type ResourceLabel struct {
	// 行 Id
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"行 Id"`
	// 所属资源 Id
	ResourceId string `json:"resource_id" gorm:"column:resource_id;type:varchar(64);uniqueIndex:idx_res_label;index" description:"所属资源 Id"`
	// 标签键（小写规范化）
	Key string `json:"key" gorm:"column:key;type:varchar(128);uniqueIndex:idx_res_label;index:idx_label_kv" description:"标签键（小写规范化）"`
	// 标签值
	Value string `json:"value" gorm:"column:value;type:varchar(512);index:idx_label_kv" description:"标签值"`
}

// TableName 标签侧表名。
func (ResourceLabel) TableName() string { return "cmdb_resource_labels" }

// NewResourceLabel 构造标签索引行。
func NewResourceLabel(resourceId, key, value string) *ResourceLabel {
	return &ResourceLabel{
		Id:         uuid.NewString(),
		ResourceId: resourceId,
		Key:        key,
		Value:      value,
	}
}

// ResourceAttr 动态属性行（厂商差异字段真源；不参与列表主筛）。
// Spec.Attrs 仅为 API 镜像，不落主表，避免主表 JSON 膨胀与行更新碰撞。
type ResourceAttr struct {
	// 行 Id
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"行 Id"`
	// 所属资源 Id
	ResourceId string `json:"resource_id" gorm:"column:resource_id;type:varchar(64);uniqueIndex:idx_res_attr;index" description:"所属资源 Id"`
	// 属性键
	Key string `json:"key" gorm:"column:key;type:varchar(128);uniqueIndex:idx_res_attr;index" description:"属性键"`
	// 属性值（文本；大字段也放侧表，不进主行）
	Value string `json:"value" gorm:"column:value;type:text" description:"属性值（文本；大字段也放侧表，不进主行）"`
}

// TableName 属性侧表名。
func (ResourceAttr) TableName() string { return "cmdb_resource_attrs" }

// NewResourceAttr 构造属性索引行。
func NewResourceAttr(resourceId, key, value string) *ResourceAttr {
	return &ResourceAttr{
		Id:         uuid.NewString(),
		ResourceId: resourceId,
		Key:        key,
		Value:      value,
	}
}

// ResourceAddress 地址索引行（多 IP 检索主路径）。
// 字段与 IPAddress 对齐，便于后续扩展（如端口、网卡名等）。
type ResourceAddress struct {
	// 行 Id
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"行 Id"`
	// 所属资源 Id
	ResourceId string `json:"resource_id" gorm:"column:resource_id;type:varchar(64);uniqueIndex:idx_res_addr;index" description:"所属资源 Id"`
	// IP 字面量
	Address string `json:"address" gorm:"column:address;type:varchar(128);uniqueIndex:idx_res_addr;index" description:"IP 字面量"`
	// 地址族：ipv4 | ipv6
	Family ADDRESS_FAMILY `json:"family" gorm:"column:family;type:varchar(16);index" description:"地址族：ipv4 | ipv6"`
	// 网络范围：private | public（与 Address 一并参与唯一键）
	Scope ADDRESS_SCOPE `json:"scope" gorm:"column:scope;type:varchar(32);uniqueIndex:idx_res_addr;index" description:"网络范围：private | public（与 Address 一并参与唯一键）"`
	// 是否主地址
	Primary bool `json:"primary" gorm:"column:is_primary;type:bool;default:false" description:"是否主地址"`
}

// TableName 地址侧表名。
func (ResourceAddress) TableName() string { return "cmdb_resource_addresses" }

// NewResourceAddress 由 IPAddress 构造地址索引行；Family 为空时自动探测。
func NewResourceAddress(resourceId string, ip IPAddress) *ResourceAddress {
	if ip.Family == "" {
		ip.Family = DetectAddressFamily(ip.Address)
	}
	return &ResourceAddress{
		Id:         uuid.NewString(),
		ResourceId: resourceId,
		Address:    strings.TrimSpace(ip.Address),
		Family:     ip.Family,
		Scope:      ip.Scope,
		Primary:    ip.Primary,
	}
}

// ToIPAddress 转为展示/请求用的 IPAddress 对象。
func (a *ResourceAddress) ToIPAddress() IPAddress {
	if a == nil {
		return IPAddress{}
	}
	return IPAddress{
		Address: a.Address,
		Family:  a.Family,
		Scope:   a.Scope,
		Primary: a.Primary,
	}
}
