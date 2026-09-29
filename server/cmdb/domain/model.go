package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
	"github.com/infraboard/mcube/v2/types"
)

// DomainZone 平台级 DNS Zone（1A：跨环境共用）。
type DomainZone struct {
	Id               string      `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"Zone Id"`
	Apex             string      `json:"apex" gorm:"column:apex;type:varchar(256);uniqueIndex" description:"根域名，如 example.com"`
	FacilityRef      string      `json:"facility_ref" gorm:"column:facility_ref;type:varchar(64);index" description:"DNS Facility Id"`
	Provider         PROVIDER    `json:"provider" gorm:"column:provider;type:varchar(32);index" description:"DNS 提供商"`
	ExternalDomainId string      `json:"external_domain_id,omitempty" gorm:"column:external_domain_id;type:varchar(128)" description:"云侧域名 Id"`
	Note             string      `json:"note,omitempty" gorm:"column:note;type:varchar(512)" description:"备注"`
	SyncStatus       SYNC_STATUS `json:"sync_status" gorm:"column:sync_status;type:varchar(32);index" description:"同步状态"`
	LastSyncAt       *time.Time  `json:"last_sync_at,omitempty" gorm:"column:last_sync_at" description:"最近同步时间"`
	LastSyncMessage  string      `json:"last_sync_message,omitempty" gorm:"column:last_sync_message;type:varchar(1024)" description:"最近同步说明"`
	LastSyncTaskId   string      `json:"last_sync_task_id,omitempty" gorm:"column:last_sync_task_id;type:varchar(64);index" description:"最近提交的同步 Task Id"`
	RecordCount      int         `json:"record_count" gorm:"column:record_count;type:int;default:0" description:"本地活跃记录数"`
	CreateAt         time.Time   `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt         time.Time   `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	CreateBy         string      `json:"create_by,omitempty" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
}

func (z *DomainZone) TableName() string { return "cmdb_domain_zones" }
func (z *DomainZone) String() string    { return pretty.ToJSON(z) }

func NewDomainZone(apex, facilityRef string, provider PROVIDER) *DomainZone {
	now := time.Now()
	if provider == "" {
		provider = PROVIDER_TENCENT
	}
	return &DomainZone{
		Id:          uuid.NewString(),
		Apex:        NormalizeApex(apex),
		FacilityRef: strings.TrimSpace(facilityRef),
		Provider:    provider,
		SyncStatus:  SYNC_NEVER,
		CreateAt:    now,
		UpdateAt:    now,
	}
}

// DnsRecord 云 Pull 的 RR 镜像。
type DnsRecord struct {
	Id         string       `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"记录 Id"`
	ZoneId     string       `json:"zone_id" gorm:"column:zone_id;type:varchar(64);index;uniqueIndex:idx_zone_ext" description:"所属 Zone Id"`
	ExternalId string       `json:"external_id" gorm:"column:external_id;type:varchar(128);uniqueIndex:idx_zone_ext" description:"云侧记录 Id"`
	Name       string       `json:"name" gorm:"column:name;type:varchar(256);index" description:"主机记录（@ / www / api）"`
	Type       string       `json:"type" gorm:"column:type;type:varchar(32);index" description:"RR 类型"`
	Value      string       `json:"value" gorm:"column:value;type:varchar(1024)" description:"记录值"`
	TTL        int          `json:"ttl" gorm:"column:ttl;type:int" description:"TTL 秒"`
	Line       string       `json:"line,omitempty" gorm:"column:line;type:varchar(64)" description:"线路（默认 default）"`
	Enabled    bool         `json:"enabled" gorm:"column:enabled;type:bool;default:true" description:"是否启用"`
	Phase      RECORD_PHASE `json:"phase" gorm:"column:phase;type:varchar(32);index" description:"相位：active|missing"`
	Drift      bool         `json:"drift" gorm:"column:drift;type:bool;default:false;index" description:"与 HostBinding 期望是否漂移"`
	DriftMsg   string       `json:"drift_message,omitempty" gorm:"column:drift_message;type:varchar(512)" description:"漂移说明"`
	FQDN       string       `json:"fqdn,omitempty" gorm:"column:fqdn;type:varchar(512);index" description:"完整主机名"`
	CreateAt   time.Time    `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt   time.Time    `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	SyncAt     *time.Time   `json:"sync_at,omitempty" gorm:"column:sync_at" description:"最近从云同步时间"`
}

func (r *DnsRecord) TableName() string { return "cmdb_dns_records" }
func (r *DnsRecord) String() string    { return pretty.ToJSON(r) }

// HostBinding 消费侧绑定意图（弱引用 gateway；第一期不强制推云）。
type HostBinding struct {
	Id                 string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"绑定 Id"`
	Hostname           string    `json:"hostname" gorm:"column:hostname;type:varchar(512);uniqueIndex" description:"完整主机名"`
	ZoneId             string    `json:"zone_id,omitempty" gorm:"column:zone_id;type:varchar(64);index" description:"匹配到的 Zone Id"`
	RecordId           string    `json:"record_id,omitempty" gorm:"column:record_id;type:varchar(64);index" description:"关联记录 Id"`
	GatewayFacilityRef string    `json:"gateway_facility_ref,omitempty" gorm:"column:gateway_facility_ref;type:varchar(64);index" description:"期望指向的网关设施"`
	ExpectedValue      string    `json:"expected_value,omitempty" gorm:"column:expected_value;type:varchar(1024)" description:"期望解析值（IP 或 CNAME）"`
	Namespace          string    `json:"namespace,omitempty" gorm:"column:namespace;type:varchar(100);index" description:"空间 code"`
	ApplicationId      string    `json:"application_id,omitempty" gorm:"column:application_id;type:varchar(64);index" description:"应用 Id"`
	Note               string    `json:"note,omitempty" gorm:"column:note;type:varchar(512)" description:"备注"`
	CreateAt           time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt           time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	CreateBy           string    `json:"create_by,omitempty" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
}

func (b *HostBinding) TableName() string { return "cmdb_host_bindings" }
func (b *HostBinding) String() string    { return pretty.ToJSON(b) }

func NewZoneSet() *types.Set[*DomainZone]  { return types.New[*DomainZone]() }
func NewRecordSet() *types.Set[*DnsRecord] { return types.New[*DnsRecord]() }
func NewBindingSet() *types.Set[*HostBinding] {
	return types.New[*HostBinding]()
}

// --- requests ---

type CreateZoneRequest struct {
	Apex         string   `json:"apex" validate:"required" description:"根域名"`
	FacilityRef  string   `json:"facility_ref" validate:"required" description:"DNS Facility Id"`
	Provider     PROVIDER `json:"provider,omitempty" description:"提供商，默认 tencent"`
	Note         string   `json:"note,omitempty" description:"备注"`
	CreateBy     string   `json:"-" description:"创建人"`
	Namespace    string   `json:"-" description:"当前空间"`
	SyncAfter    bool     `json:"sync_after" description:"创建后提交同步 Job；为 true 时必须传 agent_env_name"`
	AgentEnvName string   `json:"agent_env_name,omitempty" description:"Agent 环境（sync_after 时必填）"`
}

func (r *CreateZoneRequest) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if NormalizeApex(r.Apex) == "" {
		return exception.NewBadRequest("apex is required")
	}
	if strings.TrimSpace(r.FacilityRef) == "" {
		return exception.NewBadRequest("facility_ref is required")
	}
	if r.SyncAfter && strings.TrimSpace(r.AgentEnvName) == "" {
		return exception.NewBadRequest("sync_after=true 时 agent_env_name is required")
	}
	return nil
}

func (r *CreateZoneRequest) Normalize() {
	r.Apex = NormalizeApex(r.Apex)
	r.FacilityRef = strings.TrimSpace(r.FacilityRef)
	r.Note = strings.TrimSpace(r.Note)
	if r.Provider == "" {
		r.Provider = PROVIDER_TENCENT
	}
}

type QueryZoneRequest struct {
	*request.PageRequest
	Keywords    string   `json:"keywords" form:"keywords" description:"关键词"`
	FacilityRef string   `json:"facility_ref" form:"facility_ref" description:"DNS Facility Id"`
	Provider    PROVIDER `json:"provider" form:"provider" description:"提供商"`
	SyncStatus  string   `json:"sync_status" form:"sync_status" description:"同步状态"`
}

func NewQueryZoneRequest() *QueryZoneRequest {
	return &QueryZoneRequest{PageRequest: request.NewDefaultPageRequest()}
}

type SyncZoneRequest struct {
	ZoneId       string `json:"zone_id" description:"Zone Id"`
	SyncBy       string `json:"-" description:"操作人"`
	Namespace    string `json:"-" description:"当前空间"`
	AgentEnvName string `json:"agent_env_name" description:"Agent 环境（提交 Job 必填）"`
	DryRun       bool   `json:"dry_run,omitempty" description:"仅提交预览"`
}

func (r *SyncZoneRequest) Validate() error {
	if strings.TrimSpace(r.ZoneId) == "" {
		return exception.NewBadRequest("zone_id is required")
	}
	return nil
}

type QueryRecordRequest struct {
	*request.PageRequest
	ZoneId   string `json:"zone_id" form:"zone_id" validate:"required" description:"Zone Id"`
	Keywords string `json:"keywords" form:"keywords" description:"关键词"`
	Type     string `json:"type" form:"type" description:"RR 类型"`
	Phase    string `json:"phase" form:"phase" description:"相位"`
	Name     string `json:"name" form:"name" description:"主机记录精确匹配"`
}

func NewQueryRecordRequest() *QueryRecordRequest {
	return &QueryRecordRequest{PageRequest: request.NewDefaultPageRequest()}
}

func (r *QueryRecordRequest) Validate() error {
	if strings.TrimSpace(r.ZoneId) == "" {
		return exception.NewBadRequest("zone_id is required")
	}
	return nil
}

// UpsertRecordRequest 有限变更：写云再 Pull。
type UpsertRecordRequest struct {
	ZoneId     string `json:"zone_id" validate:"required" description:"Zone Id"`
	RecordId   string `json:"record_id,omitempty" description:"本地记录 Id（改则填；新建可空）"`
	ExternalId string `json:"external_id,omitempty" description:"云侧 Id（改则优先）"`
	Name       string `json:"name" validate:"required" description:"主机记录"`
	Type       string `json:"type" validate:"required" description:"RR 类型"`
	Value      string `json:"value" validate:"required" description:"记录值"`
	TTL        int    `json:"ttl,omitempty" description:"TTL，默认 600"`
	Line       string `json:"line,omitempty" description:"线路，默认默认"`
	Enabled    *bool  `json:"enabled,omitempty" description:"是否启用"`
	UpdateBy   string `json:"-" description:"操作人"`
}

func (r *UpsertRecordRequest) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	r.Name = strings.TrimSpace(r.Name)
	r.Type = strings.ToUpper(strings.TrimSpace(r.Type))
	r.Value = strings.TrimSpace(r.Value)
	if r.Name == "" || r.Type == "" || r.Value == "" {
		return exception.NewBadRequest("name, type, value are required")
	}
	if r.TTL <= 0 {
		r.TTL = 600
	}
	if strings.TrimSpace(r.Line) == "" {
		r.Line = "默认"
	}
	return nil
}

type DeleteRecordRequest struct {
	RecordId string `json:"record_id" description:"记录 Id"`
	DeleteBy string `json:"-" description:"操作人"`
}

type ResolveHostnameRequest struct {
	Host string `json:"host" form:"host" description:"完整主机名"`
}

type ResolveHostnameResult struct {
	Host    string       `json:"host" description:"查询主机名"`
	Zone    *DomainZone  `json:"zone,omitempty" description:"匹配 Zone"`
	Records []*DnsRecord `json:"records,omitempty" description:"匹配记录"`
	Binding *HostBinding `json:"binding,omitempty" description:"绑定意图"`
}

type CheckGatewayHostsRequest struct {
	GatewayFacilityId string   `json:"gateway_facility_id" validate:"required" description:"网关 Facility Id"`
	Hosts             []string `json:"hosts" description:"待检查主机名列表"`
}

func (r *CheckGatewayHostsRequest) Validate() error {
	if strings.TrimSpace(r.GatewayFacilityId) == "" {
		return exception.NewBadRequest("gateway_facility_id is required")
	}
	return nil
}

type HostCheckItem struct {
	Host            string            `json:"host" description:"主机名"`
	Status          HOST_CHECK_STATUS `json:"status" description:"检查状态"`
	Message         string            `json:"message,omitempty" description:"说明"`
	ZoneId          string            `json:"zone_id,omitempty" description:"Zone Id"`
	ZoneApex        string            `json:"zone_apex,omitempty" description:"Zone apex"`
	RecordValues    []string          `json:"record_values,omitempty" description:"当前解析值"`
	ExpectedTargets []string          `json:"expected_targets,omitempty" description:"网关 dataplane 期望目标"`
	TTL             int               `json:"ttl,omitempty" description:"TTL"`
	Drift           bool              `json:"drift,omitempty" description:"是否漂移"`
}

type HostCheckReport struct {
	GatewayFacilityId string          `json:"gateway_facility_id" description:"网关 Facility Id"`
	DataplaneURL      string          `json:"dataplane_url,omitempty" description:"网关数据面 URL"`
	ExpectedTargets   []string        `json:"expected_targets,omitempty" description:"从 dataplane 解析出的期望目标"`
	Items             []HostCheckItem `json:"items" description:"逐 Host 结果"`
	OkCount           int             `json:"ok_count" description:"ok 数"`
	ProblemCount      int             `json:"problem_count" description:"非 ok 数"`
}

type BindHostnameRequest struct {
	Hostname           string `json:"hostname" validate:"required" description:"完整主机名"`
	GatewayFacilityRef string `json:"gateway_facility_ref,omitempty" description:"网关设施引用"`
	ExpectedValue      string `json:"expected_value,omitempty" description:"期望解析值"`
	Namespace          string `json:"namespace,omitempty" description:"空间 code"`
	ApplicationId      string `json:"application_id,omitempty" description:"应用 Id"`
	Note               string `json:"note,omitempty" description:"备注"`
	CreateBy           string `json:"-" description:"创建人"`
}

func (r *BindHostnameRequest) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	r.Hostname = NormalizeHostname(r.Hostname)
	if r.Hostname == "" {
		return exception.NewBadRequest("hostname is required")
	}
	return nil
}

type QueryBindingRequest struct {
	*request.PageRequest
	Hostname           string `json:"hostname" form:"hostname" description:"主机名"`
	ZoneId             string `json:"zone_id" form:"zone_id" description:"Zone Id"`
	GatewayFacilityRef string `json:"gateway_facility_ref" form:"gateway_facility_ref" description:"网关设施"`
	Namespace          string `json:"namespace" form:"namespace" description:"空间"`
}

func NewQueryBindingRequest() *QueryBindingRequest {
	return &QueryBindingRequest{PageRequest: request.NewDefaultPageRequest()}
}

type SyncZoneResult struct {
	Zone          *DomainZone `json:"zone,omitempty" description:"Zone"`
	Pulled        int         `json:"pulled" description:"云侧拉取条数（Apply 时）"`
	Upserted      int         `json:"upserted" description:"本地写入条数"`
	MarkedMissing int         `json:"marked_missing" description:"标记 missing 条数"`
	// 提交 Job 时（SyncZone）
	Action  string `json:"action,omitempty" description:"applied|submitted"`
	Message string `json:"message,omitempty" description:"说明"`
	JobName string `json:"job_name,omitempty" description:"提交的 Job 名"`
	TaskId  string `json:"task_id,omitempty" description:"Task Id"`
}

// ApplyZoneSyncRequest 插件入站：按 apex 找/建 Zone，并以云记录全量对齐本地镜像。
type ApplyZoneSyncRequest struct {
	Apex             string              `json:"apex" validate:"required" description:"根域名"`
	FacilityRef      string              `json:"facility_ref,omitempty" description:"DNS Facility；新建 Zone 时建议必填"`
	Provider         PROVIDER            `json:"provider,omitempty" description:"默认 tencent"`
	ExternalDomainId string              `json:"external_domain_id,omitempty" description:"云侧域名 Id"`
	Records          []ApplyRecordItem   `json:"records" description:"云侧 RR 全量快照"`
	SyncBy           string              `json:"sync_by,omitempty" description:"同步人/Job"`
}

type ApplyRecordItem struct {
	ExternalId string `json:"external_id" description:"云侧记录 Id"`
	Name       string `json:"name" description:"主机记录"`
	Type       string `json:"type" description:"RR 类型"`
	Value      string `json:"value" description:"记录值"`
	TTL        int    `json:"ttl,omitempty" description:"TTL"`
	Line       string `json:"line,omitempty" description:"线路"`
	Enabled    bool   `json:"enabled" description:"是否启用"`
}

func (r *ApplyZoneSyncRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Apex = NormalizeApex(r.Apex)
	if r.Apex == "" {
		return exception.NewBadRequest("apex is required")
	}
	if r.Provider == "" {
		r.Provider = PROVIDER_TENCENT
	}
	return nil
}
