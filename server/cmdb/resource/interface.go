package resource

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

// APP_NAME IOC / HTTP 路由对象名。
const APP_NAME = "resource"

// AppName 兼容旧常量名。
const AppName = APP_NAME

// GetService 从 IOC 获取资源池服务。
func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

// Service 资源池 CRUD + 查询 + 分配接口。
// 仅负责入库、检索与空间分配；云厂商 API 适配不在本接口内，由同步 Job 调用本服务写入。
type Service interface {
	// CreateResource 创建资源（手动录入或同步首次写入）；写入后自动 ResolveAllocation。
	CreateResource(context.Context, *CreateResourceRequest) (*Resource, error)
	// UpsertResource 按 environment_id+vendor+external_id 创建或更新（同步主流）。
	UpsertResource(context.Context, *UpsertResourceRequest) (*Resource, error)
	// UpdateResource 按平台 Id 更新（labels / addresses 整表替换）；labels 变更后重算自动分配。
	UpdateResource(context.Context, *UpdateResourceRequest) (*Resource, error)
	// DeleteResource 删除资源（默认软删；Soft=false 硬删并清理侧表）。
	DeleteResource(context.Context, *DeleteResourceRequest) (*Resource, error)
	// DescribeResource 资源详情（默认不附带 Attrs；IncludeAttrs=true 时 attach 侧表）。
	DescribeResource(context.Context, *DescribeResourceRequest) (*Resource, error)
	// DescribeResourceAttrs 仅返回资源动态属性（侧表）。
	DescribeResourceAttrs(context.Context, *DescribeResourceAttrsRequest) (*ResourceAttrs, error)
	// QueryResource 组合查询（列条件 + IP 侧表 + 标签侧表 + 分配字段）。
	QueryResource(context.Context, *QueryResourceRequest) (*types.Set[*Resource], error)

	// AssignResource 手动分配到指定空间（alloc_mode=manual）。
	AssignResource(context.Context, *AssignResourceRequest) (*Resource, error)
	// UnassignResource 取消分配，回到环境池（alloc_mode=none）。
	UnassignResource(context.Context, *UnassignResourceRequest) (*Resource, error)
	// SetResourceUsage 空间内二次分配：shared 或 exclusive+application。
	SetResourceUsage(context.Context, *SetResourceUsageRequest) (*Resource, error)
	// ReallocateResource 对单资源重跑自动分配（跳过 manual）。
	ReallocateResource(context.Context, *ReallocateResourceRequest) (*Resource, error)

	// SyncResource 单资源精准同步：对接系统空间 resource_sync Job（instance_ids）。
	// 提交 Task 异步执行；云侧不存在时 Job 将 phase 标为 deleted。
	SyncResource(context.Context, *SyncResourceRequest) (*SyncResourceResult, error)
	// ListResourceSyncTasks 按 Task.label.resource_id 列出该实例全部同步任务（系统空间）。
	ListResourceSyncTasks(context.Context, *ListResourceSyncTasksRequest) (*types.Set[*task.Task], error)

	// GetNamespaceSyncPolicy 读取空间自动同步策略。
	GetNamespaceSyncPolicy(context.Context, *GetNamespaceSyncPolicyRequest) (*NamespaceSyncPolicy, error)
	// PutNamespaceSyncPolicy 覆盖写入空间自动同步策略。
	PutNamespaceSyncPolicy(context.Context, *PutNamespaceSyncPolicyRequest) (*NamespaceSyncPolicy, error)
}

// Sync 动作常量。
const (
	SyncActionRefreshed     = "refreshed"      // 云侧存在，已刷新（进程内同步遗留）
	SyncActionMarkedDeleted = "marked_deleted" // 云侧明确不存在，已标 deleted
	SyncActionSubmitted     = "submitted"      // 已提交系统同步 Job/Task（异步）
)

// NewSyncResourceRequest 构造单资源同步请求。
func NewSyncResourceRequest(id string) *SyncResourceRequest {
	return &SyncResourceRequest{Id: id}
}

// SyncResourceRequest 单资源同步（对接系统空间 resource_sync Job，instance_ids 精准同步）。
type SyncResourceRequest struct {
	// 平台资源 Id
	Id string `json:"id" description:"平台资源 Id"`
	// 当前空间（可见性；由 API 注入）
	Namespace string `json:"-"`
	// 同步操作人（由 API 注入）
	SyncBy string `json:"-"`
	// AgentEnvName Agent 标签环境（agent_lable.env_name），必填
	AgentEnvName string `json:"agent_env_name" description:"AgentEnvName Agent 标签环境（agent_lable.env_name），必填"`
	// DryRun 仅演练
	DryRun bool `json:"dry_run" description:"DryRun 仅演练"`
}

func (r *SyncResourceRequest) Normalize() {
	if r == nil {
		return
	}
	r.Id = strings.TrimSpace(r.Id)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.SyncBy = strings.TrimSpace(r.SyncBy)
	r.AgentEnvName = strings.TrimSpace(r.AgentEnvName)
}

func (r *SyncResourceRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.Id == "" {
		return exception.NewBadRequest("id is required")
	}
	if r.AgentEnvName == "" {
		return exception.NewBadRequest("agent_env_name is required")
	}
	return nil
}

// SyncResourceResult 单资源同步结果。
type SyncResourceResult struct {
	// 同步后的资源（已回写 sync.job / sync.task_id）
	Resource *Resource `json:"resource" description:"同步后的资源（已回写 sync.job / sync.task_id）"`
	// submitted | refreshed | marked_deleted
	Action string `json:"action" description:"动作"`
	// 说明
	Message string `json:"message,omitempty" description:"说明"`
	// 对接的系统 Job 名
	JobName string `json:"job_name,omitempty" description:"对接的系统 Job 名"`
	// 已提交的 Task（异步执行）
	Task *task.Task `json:"task,omitempty" description:"已提交的 Task（异步执行）"`
}

// NewListResourceSyncTasksRequest 构造按资源查询同步 Task 列表请求。
func NewListResourceSyncTasksRequest(id string) *ListResourceSyncTasksRequest {
	return &ListResourceSyncTasksRequest{
		Id:          id,
		PageRequest: request.NewDefaultPageRequest(),
	}
}

// ListResourceSyncTasksRequest 列出资源关联的同步 Task（label.resource_id）。
type ListResourceSyncTasksRequest struct {
	*request.PageRequest
	Id        string `json:"id" description:"资源 Id"`
	Namespace string `json:"-"`
}

func (r *ListResourceSyncTasksRequest) Normalize() {
	if r == nil {
		return
	}
	if r.PageRequest == nil {
		r.PageRequest = request.NewDefaultPageRequest()
	}
	r.Id = strings.TrimSpace(r.Id)
	r.Namespace = strings.TrimSpace(r.Namespace)
}

func (r *ListResourceSyncTasksRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.Id == "" {
		return exception.NewBadRequest("id is required")
	}
	return nil
}

// NewCreateResourceRequest 构造创建请求（默认 source=manual）。
func NewCreateResourceRequest() *CreateResourceRequest {
	return &CreateResourceRequest{
		Source: SOURCE_MANUAL,
		Labels: map[string]string{},
		Attrs:  map[string]string{},
	}
}

// CreateResourceRequest 创建资源请求（同步 Job / 手动兜底共用字段）。
type CreateResourceRequest struct {
	// 资源 Id：云商有 UUID 时传入；空则服务端自动生成
	Id string `json:"id" description:"平台资源 Id；空则服务端生成"`
	// 云商侧实例 ID（环境内 + vendor 唯一）
	ExternalId string `json:"external_id" validate:"required" description:"云商侧实例 Id（环境内+vendor 唯一）"`
	// 所属环境 Id
	EnvironmentId string `json:"environment_id" validate:"required" description:"所属环境 Id"`
	// 调用方当前空间（可见性校验；不写入资源归属，归属由分配逻辑决定）
	Namespace string `json:"namespace" description:"调用方空间 code（可见性校验）"`
	// 录入来源：sync | manual；空则默认 manual
	Source SOURCE `json:"source" description:"录入来源 sync|manual；创建默认 manual"`
	// 同步所用云账号凭证 Secret Id
	CredentialId string `json:"credential_id" description:"同步所用云账号凭证 Secret Id"`
	// 创建人（由 API 层从 Token 注入，不入 JSON）
	CreateBy string `json:"-"`
	// 同步操作人 / Job 身份
	SyncBy string `json:"sync_by" description:"同步操作人 / Job 身份"`

	// 云厂商
	Vendor VENDOR `json:"vendor" validate:"required" description:"云厂商，如 tencent|aliyun|huawei"`
	// 跨云资源类（vm / rds …）
	Type TYPE `json:"type" validate:"required" description:"跨云资源类，如 vm|rds|redis"`
	// 产品细分（lighthouse / cvm …）
	Category string `json:"category" description:"产品细分，如 lighthouse|cvm"`
	// 地域
	Region string `json:"region" description:"地域"`
	// 可用区
	Zone string `json:"zone" description:"可用区"`
	// 展示名称
	Name string `json:"name" description:"展示名称"`
	// 描述
	Description string `json:"description" description:"描述"`
	// 云侧创建时间（跨云通用）；空表示未知
	CreatedAt *time.Time `json:"created_at,omitempty" description:"云侧创建时间"`
	// 过期时间（跨云通用）；空表示无到期
	ExpireAt *time.Time `json:"expire_at,omitempty" description:"过期时间"`
	// 计费类型（统一：prepaid|postpaid|unknown；写入前 Normalize）
	ChargeType string `json:"charge_type" description:"计费类型 prepaid|postpaid|unknown"`
	// 续费策略（统一：auto|manual|none|unknown）
	RenewFlag string `json:"renew_flag" description:"续费策略 auto|manual|none|unknown"`

	// 可筛选标签（最多 64 条；双写侧表）
	Labels map[string]string `json:"labels" description:"可筛选标签（最多 64 条）"`
	// 动态属性（最多 128 条；真源 ResourceAttr 侧表，不落主表）
	Attrs map[string]string `json:"attrs" description:"动态属性（最多 128 条）"`

	// 运行态（统一 PHASE，见 status.go）
	Phase string `json:"phase" description:"运行态（统一 PHASE）"`
	// 限制态（统一 RESTRICT；空→unknown）
	RestrictState string `json:"restrict_state" description:"限制态（统一 RESTRICT）"`
	// 状态说明（可含云商原文；不参与跨云分支）
	Message string `json:"message" description:"状态说明"`
	// 地址列表（双写 ResourceAddress 侧表）
	Addresses []IPAddress `json:"addresses" description:"地址列表"`
}

// Validate 校验必填与业务约束。
func (r *CreateResourceRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(string(r.Vendor)) == "" {
		return exception.NewBadRequest("vendor is required")
	}
	if strings.TrimSpace(string(r.Type)) == "" {
		return exception.NewBadRequest("type is required")
	}
	if len(r.Labels) > 64 {
		return exception.NewBadRequest("labels 最多 64 条")
	}
	if len(r.Attrs) > 128 {
		return exception.NewBadRequest("attrs 最多 128 条")
	}
	return nil
}

// Normalize 去空格、补默认、规范化 labels/attrs/addresses。
func (r *CreateResourceRequest) Normalize() {
	if r == nil {
		return
	}
	r.Id = strings.TrimSpace(r.Id)
	r.ExternalId = strings.TrimSpace(r.ExternalId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.CredentialId = strings.TrimSpace(r.CredentialId)
	r.Category = strings.TrimSpace(r.Category)
	r.Region = strings.TrimSpace(r.Region)
	r.Zone = strings.TrimSpace(r.Zone)
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	r.Message = strings.TrimSpace(r.Message)
	r.Vendor = VENDOR(strings.ToLower(strings.TrimSpace(string(r.Vendor))))
	r.Type = TYPE(strings.ToLower(strings.TrimSpace(string(r.Type))))
	if r.Source == "" {
		r.Source = SOURCE_MANUAL
	}
	// 跨云状态封闭集合：未识别一律 unknown，禁止厂商原串落库
	r.Phase = string(NormalizePhase(r.Phase))
	r.RestrictState = string(NormalizeRestrict(r.RestrictState))
	r.ChargeType = string(NormalizeChargeType(r.ChargeType))
	r.RenewFlag = string(NormalizeRenewFlag(r.RenewFlag))
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	if r.Attrs == nil {
		r.Attrs = map[string]string{}
	}
	r.Addresses = normalizeAddresses(r.Addresses)
	r.Labels = normalizeLabels(r.Labels)
	r.Attrs = normalizeAttrs(r.Attrs)
}

// NewUpsertResourceRequest 构造 Upsert 请求。
func NewUpsertResourceRequest() *UpsertResourceRequest {
	return &UpsertResourceRequest{CreateResourceRequest: *NewCreateResourceRequest()}
}

// UpsertResourceRequest 同步 Upsert 请求。
// 唯一键：environment_id + vendor + external_id；存在则更新，否则创建。
// 字段语义同 CreateResourceRequest；Source 空时服务端默认 sync。
type UpsertResourceRequest struct {
	CreateResourceRequest
}

// NewUpdateResourceRequest 构造按平台 Id 的更新请求。
func NewUpdateResourceRequest(id string) *UpdateResourceRequest {
	return &UpdateResourceRequest{
		Id:     id,
		Labels: map[string]string{},
		Attrs:  map[string]string{},
	}
}

// UpdateResourceRequest 按平台 Id 更新资源。
// Labels / Addresses / Attrs 提交后整表替换（非增量 patch）。
type UpdateResourceRequest struct {
	// 平台资源 Id
	Id string `json:"id" description:"平台资源 Id"`
	Namespace string `json:"-"`
	UpdateBy  string `json:"-"`

	Vendor   VENDOR `json:"vendor" description:"云厂商；空表示不改"`
	Type     TYPE   `json:"type" description:"跨云资源类；空表示不改"`
	Category string `json:"category" description:"产品细分"`
	Region   string `json:"region" description:"地域"`
	Zone     string `json:"zone" description:"可用区"`
	Name     string `json:"name" description:"展示名称；空表示保留原名"`
	Description string `json:"description" description:"描述"`
	CreatedAt *time.Time `json:"created_at,omitempty" description:"云侧创建时间"`
	ExpireAt  *time.Time `json:"expire_at,omitempty" description:"过期时间"`
	ChargeType string `json:"charge_type" description:"计费类型；空表示保留"`
	RenewFlag  string `json:"renew_flag" description:"续费策略；空表示保留"`

	Labels map[string]string `json:"labels" description:"可筛选标签（整表替换）"`
	Attrs  map[string]string `json:"attrs" description:"动态属性（整表替换）"`

	Phase         string      `json:"phase" description:"运行态；空表示保留"`
	RestrictState string      `json:"restrict_state" description:"限制态；空表示保留"`
	Message       string      `json:"message" description:"状态说明"`
	Addresses     []IPAddress `json:"addresses" description:"地址列表（整表替换）"`
}

// Validate 校验 Id 与 labels/attrs 数量。
func (r *UpdateResourceRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id is required")
	}
	if len(r.Labels) > 64 {
		return exception.NewBadRequest("labels 最多 64 条")
	}
	if len(r.Attrs) > 128 {
		return exception.NewBadRequest("attrs 最多 128 条")
	}
	return nil
}

// Normalize 去空格并规范化 labels/attrs/addresses。
func (r *UpdateResourceRequest) Normalize() {
	if r == nil {
		return
	}
	r.Id = strings.TrimSpace(r.Id)
	r.Category = strings.TrimSpace(r.Category)
	r.Region = strings.TrimSpace(r.Region)
	r.Zone = strings.TrimSpace(r.Zone)
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	r.Message = strings.TrimSpace(r.Message)
	if r.Vendor != "" {
		r.Vendor = VENDOR(strings.ToLower(strings.TrimSpace(string(r.Vendor))))
	}
	if r.Type != "" {
		r.Type = TYPE(strings.ToLower(strings.TrimSpace(string(r.Type))))
	}
	// 非空才规范化（空=不改）
	if strings.TrimSpace(r.Phase) != "" {
		r.Phase = string(NormalizePhase(r.Phase))
	}
	if strings.TrimSpace(r.RestrictState) != "" {
		r.RestrictState = string(NormalizeRestrict(r.RestrictState))
	}
	if strings.TrimSpace(r.ChargeType) != "" {
		r.ChargeType = string(NormalizeChargeType(r.ChargeType))
	}
	if strings.TrimSpace(r.RenewFlag) != "" {
		r.RenewFlag = string(NormalizeRenewFlag(r.RenewFlag))
	}
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	if r.Attrs == nil {
		r.Attrs = map[string]string{}
	}
	r.Addresses = normalizeAddresses(r.Addresses)
	r.Labels = normalizeLabels(r.Labels)
	r.Attrs = normalizeAttrs(r.Attrs)
}

// NewDescribeResourceRequest 构造详情请求（默认不加载 Attrs）。
func NewDescribeResourceRequest(id string) *DescribeResourceRequest {
	return &DescribeResourceRequest{Id: id}
}

// DescribeResourceRequest 资源详情请求。
type DescribeResourceRequest struct {
	// 平台资源 Id
	Id string `json:"id" validate:"required" description:"平台资源 Id"`
	// 当前空间（可见性校验；由 API 注入）
	Namespace string `json:"namespace" form:"namespace" description:"当前空间（可见性校验；由 API 注入）"`
	// 是否附带动态属性（侧表）；HTTP 详情默认 false，进程内同步等可显式 true
	IncludeAttrs bool `json:"include_attrs" form:"include_attrs" description:"是否附带动态属性（侧表）；HTTP 详情默认 false，进程内同步等可显式 true"`
}

// Validate 校验 Id。
func (r *DescribeResourceRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id is required")
	}
	r.Id = strings.TrimSpace(r.Id)
	return nil
}

// NewDescribeResourceAttrsRequest 构造动态属性请求。
func NewDescribeResourceAttrsRequest(id string) *DescribeResourceAttrsRequest {
	return &DescribeResourceAttrsRequest{Id: id}
}

// DescribeResourceAttrsRequest 资源动态属性请求。
type DescribeResourceAttrsRequest struct {
	// 平台资源 Id
	Id string `json:"id" validate:"required" description:"平台资源 Id"`
	// 当前空间（可见性校验；由 API 注入）
	Namespace string `json:"namespace" form:"namespace" description:"当前空间（可见性校验；由 API 注入）"`
}

// Validate 校验 Id。
func (r *DescribeResourceAttrsRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id is required")
	}
	r.Id = strings.TrimSpace(r.Id)
	return nil
}

// ResourceAttrs 资源动态属性响应。
type ResourceAttrs struct {
	// 平台资源 Id
	Id string `json:"id" description:"平台资源 Id"`
	// 动态属性 KV
	Attrs map[string]string `json:"attrs" description:"动态属性 KV"`
}

// NewDeleteResourceRequest 构造删除请求（默认软删）。
func NewDeleteResourceRequest(id string) *DeleteResourceRequest {
	return &DeleteResourceRequest{Id: id, Soft: true}
}

// DeleteResourceRequest 删除资源请求。
type DeleteResourceRequest struct {
	// 平台资源 Id
	Id string `json:"id" validate:"required" description:"平台资源 Id"`
	// 当前空间（可见性校验）
	Namespace string `json:"-"`
	// 删除人
	DeleteBy string `json:"delete_by" description:"删除人"`
	// 是否软删；默认 true。false 时硬删并清理 Label/Address/Attr 侧表
	Soft bool `json:"soft" description:"是否软删；默认 true。false 时硬删并清理 Label/Address/Attr 侧表"`
}

// Validate 校验 Id。
func (r *DeleteResourceRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id is required")
	}
	r.Id = strings.TrimSpace(r.Id)
	return nil
}

// NewQueryResourceRequest 构造分页查询请求。
func NewQueryResourceRequest() *QueryResourceRequest {
	return &QueryResourceRequest{PageRequest: request.NewDefaultPageRequest()}
}

// QueryResourceRequest 三主路径组合查询（均可选；无条件时按可见环境分页查全部）。
// 1) 列条件过滤主表；2) ip → Address 侧表；3) labels → Label 侧表；结果 id 求交后分页。
type QueryResourceRequest struct {
	// 分页参数
	*request.PageRequest
	// 所属环境 Id
	EnvironmentId string `json:"environment_id" form:"environment_id" description:"所属环境 Id"`
	// 已分配空间编码过滤（空间侧列表传当前空间）
	Namespace string `json:"namespace" form:"namespace" description:"已分配空间编码过滤（空间侧列表传当前空间）"`
	// 调用方当前空间（环境可见性；由 API 注入，不参与归属过滤）
	CallerNamespace string `json:"-"`
	// 云厂商
	Vendor VENDOR `json:"vendor" form:"vendor" description:"云厂商"`
	// 跨云资源类
	Type TYPE `json:"type" form:"type" description:"跨云资源类"`
	// 产品细分
	Category string `json:"category" form:"category" description:"产品细分"`
	// 运行态
	Phase string `json:"phase" form:"phase" description:"运行态"`
	// 名称模糊匹配
	Name string `json:"name" form:"name" description:"名称模糊匹配"`
	// 录入来源：sync | manual
	Source SOURCE `json:"source" form:"source" description:"录入来源：sync | manual"`
	// 分配模式：none | auto | manual | conflict
	AllocMode ALLOC_MODE `json:"alloc_mode" form:"alloc_mode" description:"分配模式：none | auto | manual | conflict"`
	// 空间内用法：shared | exclusive
	Usage USAGE_MODE `json:"usage" form:"usage" description:"空间内用法：shared | exclusive"`
	// 独占应用 Id
	ApplicationId string `json:"application_id" form:"application_id" description:"独占应用 Id"`
	// 关键词（匹配 name / external_id / description）
	Keywords string `json:"keywords" form:"keywords" description:"关键词（匹配 name / external_id / description）"`
	// IP 精确匹配（命中资源任一地址）
	IP string `json:"ip" form:"ip" description:"IP 精确匹配（命中资源任一地址）"`
	// IP 网络范围过滤：private | public（配合 ip）
	IPScope ADDRESS_SCOPE `json:"ip_scope" form:"ip_scope" description:"IP 网络范围过滤：private | public（配合 ip）"`
	// IP 地址族过滤：ipv4 | ipv6（配合 ip）
	IPFamily ADDRESS_FAMILY `json:"ip_family" form:"ip_family" description:"IP 地址族过滤：ipv4 | ipv6（配合 ip）"`
	// 标签 AND 过滤（多组键值同时命中）
	Labels map[string]string `json:"labels" form:"labels" description:"标签 AND 过滤（多组键值同时命中）"`
	// 标签快捷写法：app=foo,owner=ops（解析后合并进 Labels）
	LabelPairs string `json:"label_pairs" form:"label_pairs" description:"标签快捷写法：app=foo,owner=ops（解析后合并进 Labels）"`
	// 是否包含已软删资源；默认 false
	IncludeDeleted bool `json:"include_deleted" form:"include_deleted" description:"是否包含已软删资源；默认 false"`
}

// Normalize 去空格、解析 label_pairs、补分页默认值。
func (r *QueryResourceRequest) Normalize() {
	if r == nil {
		return
	}
	if r.PageRequest == nil {
		r.PageRequest = request.NewDefaultPageRequest()
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Category = strings.TrimSpace(r.Category)
	r.Phase = strings.TrimSpace(r.Phase)
	r.Name = strings.TrimSpace(r.Name)
	r.Keywords = strings.TrimSpace(r.Keywords)
	r.ApplicationId = strings.TrimSpace(r.ApplicationId)
	r.IP = strings.TrimSpace(r.IP)
	r.Vendor = VENDOR(strings.ToLower(strings.TrimSpace(string(r.Vendor))))
	r.Type = TYPE(strings.ToLower(strings.TrimSpace(string(r.Type))))
	r.Source = SOURCE(strings.ToLower(strings.TrimSpace(string(r.Source))))
	r.AllocMode = ALLOC_MODE(strings.ToLower(strings.TrimSpace(string(r.AllocMode))))
	r.Usage = USAGE_MODE(strings.ToLower(strings.TrimSpace(string(r.Usage))))
	r.IPScope = ADDRESS_SCOPE(strings.ToLower(strings.TrimSpace(string(r.IPScope))))
	r.IPFamily = ADDRESS_FAMILY(strings.ToLower(strings.TrimSpace(string(r.IPFamily))))
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	for k, v := range parseLabelPairs(r.LabelPairs) {
		r.Labels[k] = v
	}
	r.Labels = normalizeLabels(r.Labels)
}

// NewAssignResourceRequest 构造手动分配请求。
func NewAssignResourceRequest(id, namespace string) *AssignResourceRequest {
	return &AssignResourceRequest{
		Id:        id,
		Namespace: namespace,
		Usage:     USAGE_SHARED,
	}
}

// AssignResourceRequest 手动分配到指定空间。
type AssignResourceRequest struct {
	// 平台资源 Id
	Id string `json:"id" validate:"required" description:"平台资源 Id"`
	// 目标空间编码
	Namespace string `json:"namespace" validate:"required" description:"目标空间编码"`
	// 调用方当前空间（环境可见性）
	CallerNamespace string `json:"-"`
	// 操作人
	Operator string `json:"-"`
	// 二次分配用法；默认 shared
	Usage USAGE_MODE `json:"usage" description:"二次分配用法；默认 shared"`
	// exclusive 时的应用 Id
	ApplicationId string `json:"application_id" description:"exclusive 时的应用 Id"`
}

// Validate 校验手动分配请求。
func (r *AssignResourceRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id is required")
	}
	if strings.TrimSpace(r.Namespace) == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.Usage == USAGE_EXCLUSIVE && strings.TrimSpace(r.ApplicationId) == "" {
		return exception.NewBadRequest("application_id is required when usage=exclusive")
	}
	return nil
}

// Normalize 规范化手动分配请求。
func (r *AssignResourceRequest) Normalize() {
	if r == nil {
		return
	}
	r.Id = strings.TrimSpace(r.Id)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ApplicationId = strings.TrimSpace(r.ApplicationId)
	if r.Usage == "" {
		r.Usage = USAGE_SHARED
	} else {
		r.Usage = USAGE_MODE(strings.ToLower(strings.TrimSpace(string(r.Usage))))
	}
}

// NewUnassignResourceRequest 构造取消分配请求。
func NewUnassignResourceRequest(id string) *UnassignResourceRequest {
	return &UnassignResourceRequest{Id: id}
}

// UnassignResourceRequest 取消空间分配。
type UnassignResourceRequest struct {
	// 平台资源 Id
	Id string `json:"id" validate:"required" description:"平台资源 Id"`
	// 调用方当前空间（环境可见性）
	CallerNamespace string `json:"-"`
	// 操作人
	Operator string `json:"-"`
}

// Validate 校验取消分配。
func (r *UnassignResourceRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id is required")
	}
	r.Id = strings.TrimSpace(r.Id)
	return nil
}

// NewSetResourceUsageRequest 构造二次分配请求。
func NewSetResourceUsageRequest(id string) *SetResourceUsageRequest {
	return &SetResourceUsageRequest{Id: id, Usage: USAGE_SHARED}
}

// SetResourceUsageRequest 空间内二次分配（公用 / 应用独占）。
type SetResourceUsageRequest struct {
	// 平台资源 Id
	Id string `json:"id" validate:"required" description:"平台资源 Id"`
	// 调用方当前空间（须与资源已分配空间一致）
	Namespace string `json:"-"`
	// 操作人
	Operator string `json:"-"`
	// shared | exclusive
	Usage USAGE_MODE `json:"usage" validate:"required" description:"usage"`
	// exclusive 时必填
	ApplicationId string `json:"application_id" description:"exclusive 时必填"`
}

// Validate 校验二次分配。
func (r *SetResourceUsageRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id is required")
	}
	r.Id = strings.TrimSpace(r.Id)
	r.Usage = USAGE_MODE(strings.ToLower(strings.TrimSpace(string(r.Usage))))
	r.ApplicationId = strings.TrimSpace(r.ApplicationId)
	if r.Usage != USAGE_SHARED && r.Usage != USAGE_EXCLUSIVE {
		return exception.NewBadRequest("usage 须为 shared 或 exclusive")
	}
	if r.Usage == USAGE_EXCLUSIVE && r.ApplicationId == "" {
		return exception.NewBadRequest("application_id is required when usage=exclusive")
	}
	return nil
}

// NewReallocateResourceRequest 构造重算自动分配请求。
func NewReallocateResourceRequest(id string) *ReallocateResourceRequest {
	return &ReallocateResourceRequest{Id: id}
}

// ReallocateResourceRequest 重跑自动分配（跳过 manual）。
type ReallocateResourceRequest struct {
	// 平台资源 Id
	Id string `json:"id" validate:"required" description:"平台资源 Id"`
	// 调用方当前空间（环境可见性）
	CallerNamespace string `json:"-"`
	// 操作人
	Operator string `json:"-"`
}

// Validate 校验重算请求。
func (r *ReallocateResourceRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id is required")
	}
	r.Id = strings.TrimSpace(r.Id)
	return nil
}

// normalizeLabels 规范化标签：key 小写去空、丢弃空 key。
func normalizeLabels(in map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range in {
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if k == "" {
			continue
		}
		out[k] = v
	}
	return out
}

// normalizeAttrs 规范化动态属性：key 去空（保留大小写语义用小写）、丢弃空 key。
func normalizeAttrs(in map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range in {
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if k == "" {
			continue
		}
		out[k] = v
	}
	return out
}

// normalizeAddresses 规范化地址：去空、补 scope/family、按 scope|address 去重。
func normalizeAddresses(in []IPAddress) []IPAddress {
	if len(in) == 0 {
		return []IPAddress{}
	}
	seen := map[string]struct{}{}
	out := make([]IPAddress, 0, len(in))
	for _, a := range in {
		a.Address = strings.TrimSpace(a.Address)
		if a.Address == "" {
			continue
		}
		a.Scope = ADDRESS_SCOPE(strings.ToLower(strings.TrimSpace(string(a.Scope))))
		if a.Scope == "" {
			a.Scope = ADDRESS_PRIVATE
		}
		if a.Family == "" {
			a.Family = DetectAddressFamily(a.Address)
		} else {
			a.Family = ADDRESS_FAMILY(strings.ToLower(strings.TrimSpace(string(a.Family))))
		}
		key := string(a.Scope) + "|" + a.Address
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, a)
	}
	return out
}

// parseLabelPairs 解析 label_pairs=app=foo,owner=ops 形式。
func parseLabelPairs(raw string) map[string]string {
	out := map[string]string{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if k != "" {
			out[k] = v
		}
	}
	return out
}
