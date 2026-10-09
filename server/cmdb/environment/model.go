package environment

import (
	"regexp"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

var envNameRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

func NewEnvironment(spec CreateEnvironmentSpec) *Environment {
	return &Environment{
		Id:                    uuid.NewString(),
		CreateAt:              time.Now(),
		CreateEnvironmentSpec: spec,
		Status:                STATUS_SETUP,
	}
}

func NewCreateEnvironmentSpec() *CreateEnvironmentSpec {
	return &CreateEnvironmentSpec{
		Namespace: namespace.DEFAULT_NS_NAME,
		Type:      TYPE_DEV,
		UpdateEnvironmentSpec: UpdateEnvironmentSpec{
			Purpose:               PURPOSE_GENERAL,
			Provider:              PROVIDER_IDC,
			Visibility:            VISIBILITY_PRIVATE,
			VisibleNamespaces:     []string{},
			Region:                "ap-shanghai",
			ResourceRegions:       []string{"ap-shanghai"},
			AllowDebug:            true,
			ForbidSelfApprove:     true,
			ApproverRoles:         []string{},
			ExecutorRoles:         []string{},
			Labels:                map[string]string{},
			Extension:             map[string]string{},
			ClusterRefs:           []string{},
			Owners:                []string{},
			ResourceReleaseStatus: RELEASE_NONE,
		},
	}
}

// CreateEnvironmentSpec 创建环境时的不可变 / 核心标识字段。
type CreateEnvironmentSpec struct {
	// 所属空间
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(100);uniqueIndex:idx_ns_env_name" validate:"required" diff:"-" description:"所属空间"`
	// 创建人
	CreateBy string `json:"create_by" gorm:"column:create_by;type:varchar(60)" diff:"-" description:"创建人"`
	// 环境编码，空间内唯一（如 dev / staging / prod）
	Name string `json:"name" gorm:"column:name;type:varchar(64);uniqueIndex:idx_ns_env_name" validate:"required" diff:"-" description:"环境编码，空间内唯一（如 dev / staging / prod）"`
	// 环境类型
	Type TYPE `json:"type" gorm:"column:type;type:varchar(32);index" validate:"required" diff:"-" description:"环境类型"`
	// 更新时的环境配置
	UpdateEnvironmentSpec `diff:"环境"`
}

func (r *CreateEnvironmentSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if !envNameRegex.MatchString(r.Name) {
		return exception.NewBadRequest("name 只能包含小写字母、数字、下划线、连字符，且以字母或数字开头")
	}
	if !isValidType(r.Type) {
		return exception.NewBadRequest("type 无效，可选: dev/test/staging/pre/prod/dr")
	}
	if err := ValidatePurposeForType(r.Type, r.Purpose); err != nil {
		return err
	}
	if err := r.UpdateEnvironmentSpec.Validate(); err != nil {
		return err
	}
	if r.Visibility == VISIBILITY_PRIVATE && len(r.VisibleNamespaces) == 0 {
		return exception.NewBadRequest("私有环境至少指定一个可用空间")
	}
	return nil
}

func (r *CreateEnvironmentSpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	if r.Namespace == "" {
		r.Namespace = namespace.DEFAULT_NS_NAME
	}
	r.Name = strings.TrimSpace(r.Name)
	r.Type = TYPE(strings.ToLower(strings.TrimSpace(string(r.Type))))
	if r.Type == "" {
		r.Type = TYPE_DEV
	}
	r.UpdateEnvironmentSpec.Normalize()
	// 私有环境：创建空间默认纳入可用列表
	if r.Visibility == VISIBILITY_PRIVATE {
		r.VisibleNamespaces = ensureNamespaceInList(r.VisibleNamespaces, r.Namespace)
	}
	// 生产 / 灾备：强制生产级治理（与 catalog.governance_by_type 同源）
	p := GovernancePresetForType(r.Type)
	if p.LockProduction {
		r.IsProduction = true
		r.RequireApproval = true
		r.AllowDebug = false
	} else if !p.IsProduction {
		// 非生产类型创建时不允许标生产级（避免克隆脏数据）
		r.IsProduction = false
	}
}

// UpdateEnvironmentSpec 可变更的环境属性（便于后续扩展，不破坏创建契约）。
type UpdateEnvironmentSpec struct {
	// 展示名称
	DisplayName string `json:"display_name" gorm:"column:display_name;type:varchar(128)" diff:"展示名称" description:"展示名称"`
	// 用途：类型下的细分（如测试 → 业务测试 / 压测）；空则视为 general
	Purpose PURPOSE `json:"purpose" gorm:"column:purpose;type:varchar(32);default:'general';index" diff:"用途" description:"用途：类型下的细分（如测试 → 业务测试 / 压测）；空则视为 general"`
	// 环境公告（Markdown）：公示用途、用法、准入条件等
	Description string `json:"description" gorm:"column:description;type:text" diff:"环境公告" description:"环境公告（Markdown）：公示用途、用法、准入条件等"`
	// 可见性：public 全空间可用；private 仅 VisibleNamespaces 可用
	Visibility VISIBILITY `json:"visibility" gorm:"column:visibility;type:varchar(16);index;default:private" diff:"可见性" description:"可见性：public 全空间可用；private 仅 VisibleNamespaces 可用"`
	// 私有环境可用的空间编码列表（可多个）；公共环境忽略
	VisibleNamespaces []string `json:"visible_namespaces" gorm:"column:visible_namespaces;serializer:json;type:json" diff:"可用空间" description:"私有环境可用的空间编码列表（可多个）；公共环境忽略"`
	// 云厂商 / 运行平台
	Provider PROVIDER `json:"provider" gorm:"column:provider;type:varchar(32);index" diff:"运行平台" description:"云厂商 / 运行平台"`
	// 默认/主地域（兼容存量；同步优先用 ResourceRegions 中用户所选）
	Region string `json:"region" gorm:"column:region;type:varchar(64)" diff:"主地域" description:"默认/主地域（兼容存量；同步优先用 ResourceRegions 中用户所选）"`
	// ResourceRegions 本环境云资源所在地域列表（资产同步时从此列表选择，如 ap-shanghai / ap-beijing）
	ResourceRegions []string `json:"resource_regions" gorm:"column:resource_regions;serializer:json;type:json" diff:"资源地域列表" description:"ResourceRegions 本环境云资源所在地域列表（资产同步时从此列表选择，如 ap-shanghai / ap-beijing）"`
	// 可用区，如 cn-hangzhou-a
	Zone string `json:"zone" gorm:"column:zone;type:varchar(64)" diff:"可用区" description:"可用区，如 cn-hangzhou-a"`
	// 云账号 / 项目 / Tenant Id（明文标识）
	AccountId string `json:"account_id" gorm:"column:account_id;type:varchar(128)" diff:"云账号" description:"云账号 / 项目 / Tenant Id（明文标识）"`
	// CloudAccountSecretId 云商账号凭证，引用 Secret（secret_kind=cloud_account）；与 AccountId 成对
	CloudAccountSecretId string `json:"cloud_account_secret_id" gorm:"column:cloud_account_secret_id;type:varchar(64)" diff:"云账号凭证Secret" description:"CloudAccountSecretId 云商账号凭证，引用 Secret（secret_kind=cloud_account）；与 AccountId 成对"`
	// VPC / 网络 Id（预留对接网络资产）
	VpcId string `json:"vpc_id" gorm:"column:vpc_id;type:varchar(128)" diff:"VPC" description:"VPC / 网络 Id（预留对接网络资产）"`
	// 控制台地址
	ConsoleURL string `json:"console_url" gorm:"column:console_url;type:varchar(512)" diff:"控制台" description:"控制台地址"`
	// APIEndpoint 已废弃：单集群入口请登记到公共设施 kind=kubernetes；仅兼容存量读路径
	APIEndpoint string `json:"api_endpoint" gorm:"column:api_endpoint;type:varchar(512)" diff:"API入口(废弃)" description:"APIEndpoint 已废弃：单集群入口请登记到公共设施 kind=kubernetes；仅兼容存量读路径"`
	// CredentialSecretId 已废弃（旧 K8s 入口凭证）；勿与 CloudAccountSecretId 混淆
	CredentialSecretId string `json:"credential_secret_id" gorm:"column:credential_secret_id;type:varchar(64)" diff:"凭证Secret(废弃)" description:"CredentialSecretId 已废弃（旧 K8s 入口凭证）；勿与 CloudAccountSecretId 混淆"`
	// ClusterRefs 关联 kubernetes 公共设施 Id（索引回写，真源为 cmdb_facilities；生产建议 ≥2）
	ClusterRefs []string `json:"cluster_refs" gorm:"column:cluster_refs;serializer:json;type:json" diff:"关联集群" description:"ClusterRefs 关联 kubernetes 公共设施 Id（索引回写，真源为 cmdb_facilities；生产建议 ≥2）"`
	// 负责人用户名列表，最多 3 人；第 1 个为主负责人
	Owners []string `json:"owners" gorm:"column:owners;serializer:json;type:json" diff:"负责人" description:"负责人用户名列表，最多 3 人；第 1 个为主负责人"`
	// 负责团队
	OwnerTeam string `json:"owner_team" gorm:"column:owner_team;type:varchar(128)" diff:"负责团队" description:"负责团队"`
	// 是否生产级（影响发布策略；prod/dr 默认 true）
	IsProduction bool `json:"is_production" gorm:"column:is_production;type:bool;default:false;index" diff:"生产级" description:"是否生产级（影响发布策略；prod/dr 默认 true）"`
	// IsPlatformEnv 本环境是否 **Shipdeck 自身环境**（= 承载平台自己服务的那个集群所在的环境）。
	//
	// 这是「该环境的网关相对平台是**内部**还是**外部**」的**唯一来源** ✓
	// （见 `docs/CLUSTER_AGENT_ARCHITECTURE.md` **§10.0** ✓）：`true` ⇒ 网关与平台同集群 ⇒ 内部 ✓；
	// **其余一律外部** ✓（被接入的环境，**常态** ✓）。默认 false = 按外部处理 ✓（宁可严格，不放过错地址 ✗）。
	// ⚠️ 不要把"地址长得像不像集群内"当成判据 ✗（那只是**结果**，不是归属 ✗）。
	IsPlatformEnv bool `json:"is_platform_env" gorm:"column:is_platform_env;type:bool;default:false;index" diff:"平台自身环境" description:"是否 Shipdeck 自身环境（决定它的网关相对平台是内部还是外部；默认 false = 外部）"`
	// 部署是否需要审批
	RequireApproval bool `json:"require_approval" gorm:"column:require_approval;type:bool;default:false" diff:"需审批" description:"部署是否需要审批"`
	// ApproverRoles 可准入/审批的空间角色名；空则运行时用默认 ns_admin/biz_ops
	ApproverRoles []string `json:"approver_roles" gorm:"column:approver_roles;serializer:json;type:json" diff:"审批角色" description:"可准入审批的空间角色；空则默认 ns_admin/biz_ops"`
	// ExecutorRoles 可 open-execution 的空间角色名；空则运行时用默认 biz_dev/biz_ops/ns_admin
	ExecutorRoles []string `json:"executor_roles" gorm:"column:executor_roles;serializer:json;type:json" diff:"执行角色" description:"可打开执行面的空间角色；空则默认 biz_dev/biz_ops/ns_admin"`
	// ForbidSelfApprove 禁止发版单创建人自批；默认 true
	ForbidSelfApprove bool `json:"forbid_self_approve" gorm:"column:forbid_self_approve;type:bool;default:true" diff:"禁自批" description:"禁止发版单创建人自批；默认 true"`
	// 是否允许调试任务
	AllowDebug bool `json:"allow_debug" gorm:"column:allow_debug;type:bool;default:true" diff:"允许调试" description:"是否允许调试任务"`
	// 列表排序，越小越靠前
	SortOrder int `json:"sort_order" gorm:"column:sort_order;type:int;default:0;index" diff:"排序" description:"列表排序，越小越靠前"`
	// 标签
	Labels map[string]string `json:"labels" gorm:"column:labels;serializer:json;type:json" diff:"标签" description:"标签"`
	// 扩展属性（未建模字段统一塞这里，避免频繁改表）
	Extension map[string]string `json:"extension" gorm:"column:extension;serializer:json;type:json" diff:"扩展属性" description:"扩展属性（未建模字段统一塞这里，避免频繁改表）"`
	// —— 即将关闭（sunsetting）公告字段；其它状态可保留作历史 ——
	// 公告文案（Markdown）：关闭原因、影响范围等
	DeprecationNotice string `json:"deprecation_notice" gorm:"column:deprecation_notice;type:text" diff:"关闭公告" description:"—— 即将关闭（sunsetting）公告字段；其它状态可保留作历史 —— 公告文案（Markdown）：关闭原因、影响范围等"`
	// 建议迁移目标环境 Id（或 name）
	MigrateTo string `json:"migrate_to" gorm:"column:migrate_to;type:varchar(64)" diff:"建议迁移环境" description:"建议迁移目标环境 Id（或 name）"`
	// 计划关闭时间
	SunsetAt *time.Time `json:"sunset_at" gorm:"column:sunset_at" diff:"计划关闭时间" description:"计划关闭时间"`
	// 部署策略：warn / block_new / block_all；空则视为 warn（仅 sunsetting 生效）
	DeprecationPolicy DEPRECATION_POLICY `json:"deprecation_policy" gorm:"column:deprecation_policy;type:varchar(32)" diff:"关闭策略" description:"部署策略：warn / block_new / block_all；空则视为 warn（仅 sunsetting 生效）"`
	// 资源释放状态：none / pending / released / external
	ResourceReleaseStatus RESOURCE_RELEASE `json:"resource_release_status" gorm:"column:resource_release_status;type:varchar(32);default:none" diff:"资源释放状态" description:"资源释放状态：none / pending / released / external"`
	// 资源释放完成时间
	ResourceReleasedAt *time.Time `json:"resource_released_at" gorm:"column:resource_released_at" diff:"资源释放时间" description:"资源释放完成时间"`
	// 资源释放备注 / 工单
	ResourceReleaseNote string `json:"resource_release_note" gorm:"column:resource_release_note;type:varchar(512)" diff:"资源释放备注" description:"资源释放备注 / 工单"`
}

func (r *UpdateEnvironmentSpec) Validate() error {
	if r == nil {
		return nil
	}
	if r.Visibility != "" && !isValidVisibility(r.Visibility) {
		return exception.NewBadRequest("visibility 无效，可选: public/private")
	}
	if r.Visibility == VISIBILITY_PRIVATE && len(r.VisibleNamespaces) == 0 {
		return exception.NewBadRequest("私有环境至少指定一个可用空间")
	}
	if r.Provider != "" && !isValidProvider(r.Provider) {
		return exception.NewBadRequest("provider 无效")
	}
	if len(r.Owners) > 3 {
		return exception.NewBadRequest("负责人最多选择 3 人")
	}
	if r.DeprecationPolicy != "" && !isValidDeprecationPolicy(r.DeprecationPolicy) {
		return exception.NewBadRequest("deprecation_policy 无效，可选: warn/block_new/block_all")
	}
	if r.ResourceReleaseStatus != "" && !isValidResourceRelease(r.ResourceReleaseStatus) {
		return exception.NewBadRequest("resource_release_status 无效，可选: none/pending/released/external")
	}
	if r.Purpose != "" && !isValidPurpose(r.Purpose) {
		return exception.NewBadRequest("purpose 无效")
	}
	return validator.Validate(r)
}

func (r *UpdateEnvironmentSpec) Normalize() {
	if r == nil {
		return
	}
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.Purpose = NormalizePurpose(r.Purpose)
	r.Description = strings.TrimSpace(r.Description)
	r.Visibility = VISIBILITY(strings.ToLower(strings.TrimSpace(string(r.Visibility))))
	if r.Visibility == "" {
		r.Visibility = VISIBILITY_PRIVATE
	}
	r.VisibleNamespaces = normalizeNamespaceList(r.VisibleNamespaces)
	if r.Visibility == VISIBILITY_PUBLIC {
		r.VisibleNamespaces = []string{}
	}
	r.Provider = PROVIDER(strings.ToLower(strings.TrimSpace(string(r.Provider))))
	if r.Provider == "" {
		r.Provider = PROVIDER_IDC
	}
	r.Region = strings.TrimSpace(r.Region)
	r.ResourceRegions = normalizeRegionList(r.ResourceRegions)
	// 未填主地域时，用资源地域列表首项兜底
	if r.Region == "" && len(r.ResourceRegions) > 0 {
		r.Region = r.ResourceRegions[0]
	}
	// 有主地域但不在列表中时，并入列表（兼容只填了 region 的存量）
	if r.Region != "" {
		r.ResourceRegions = ensureStringInList(r.ResourceRegions, r.Region)
	}
	r.Zone = strings.TrimSpace(r.Zone)
	r.AccountId = strings.TrimSpace(r.AccountId)
	r.CloudAccountSecretId = strings.TrimSpace(r.CloudAccountSecretId)
	r.VpcId = strings.TrimSpace(r.VpcId)
	r.ConsoleURL = strings.TrimSpace(r.ConsoleURL)
	// 旧 K8s 入口不写环境；K8s 凭证真源为公共设施 → Secret
	r.APIEndpoint = ""
	r.CredentialSecretId = ""
	r.Owners = normalizeOwnerList(r.Owners)
	r.OwnerTeam = strings.TrimSpace(r.OwnerTeam)
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	if r.Extension == nil {
		r.Extension = map[string]string{}
	}
	if r.ClusterRefs == nil {
		r.ClusterRefs = []string{}
	}
	r.ApproverRoles = normalizeRoleNameList(r.ApproverRoles)
	r.ExecutorRoles = normalizeRoleNameList(r.ExecutorRoles)
	r.DeprecationNotice = strings.TrimSpace(r.DeprecationNotice)
	r.MigrateTo = strings.TrimSpace(r.MigrateTo)
	r.DeprecationPolicy = DEPRECATION_POLICY(strings.ToLower(strings.TrimSpace(string(r.DeprecationPolicy))))
	r.ResourceReleaseStatus = NormalizeResourceRelease(r.ResourceReleaseStatus)
	if r.ResourceReleaseStatus == "" {
		r.ResourceReleaseStatus = RELEASE_NONE
	}
	r.ResourceReleaseNote = strings.TrimSpace(r.ResourceReleaseNote)
}

// VisibleTo 当前空间是否可以使用该环境（公共 / 归属空间 / 私有白名单）。
func (e *Environment) VisibleTo(ns string) bool {
	if e == nil {
		return false
	}
	ns = strings.TrimSpace(ns)
	if e.Visibility == VISIBILITY_PUBLIC {
		return true
	}
	if ns != "" && e.Namespace == ns {
		return true
	}
	for _, item := range e.VisibleNamespaces {
		if item == ns {
			return true
		}
	}
	return false
}

type Environment struct {
	Id string `json:"id" gorm:"column:id;primaryKey" diff:"-" description:"资源 Id"`
	// 创建时间
	CreateAt time.Time `json:"create_at" gorm:"column:create_at;index" diff:"-" description:"创建时间"`
	// 更新时间
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" diff:"-" description:"更新时间"`
	// 更新人
	UpdateBy string `json:"update_by" gorm:"column:update_by;type:varchar(60)" diff:"-" description:"更新人"`
	// 创建时的环境配置
	CreateEnvironmentSpec `diff:"环境"`
	// 生命周期状态：setup / active / sunsetting / retired / archived（详见 LIFECYCLE.md）
	Status STATUS `json:"status" gorm:"column:status;type:varchar(32);index" diff:"状态" description:"生命周期状态：setup / active / sunsetting / retired / archived（详见 LIFECYCLE.md）"`
}

// Normalize 读出后归一状态别名，保证 API 始终返回规范编码。
func (e *Environment) Normalize() {
	if e == nil {
		return
	}
	e.Status = NormalizeStatus(e.Status)
	if e.Status == "" {
		e.Status = STATUS_ACTIVE // 存量空值按已服役兼容
	}
	e.Purpose = NormalizePurpose(e.Purpose)
	e.ResourceReleaseStatus = NormalizeResourceRelease(e.ResourceReleaseStatus)
	if e.ResourceReleaseStatus == "" {
		e.ResourceReleaseStatus = RELEASE_NONE
	}
}

// IsSetup 是否处于筹备中。
func (e *Environment) IsSetup() bool {
	return e != nil && NormalizeStatus(e.Status) == STATUS_SETUP
}

// IsPlatform 本环境是否 **Shipdeck 自身环境**（见 §10.0）。
//
// 这是「网关相对平台是内部还是外部」的**唯一来源** ✓ —— 网关归属由它推导
// （`gateway.SiteOf` ✓），**不要**按地址形态、环境类型或名字去猜 ✗。
func (e *Environment) IsPlatform() bool {
	return e != nil && e.IsPlatformEnv
}// IsSunsetting 是否处于即将关闭状态。
func (e *Environment) IsSunsetting() bool {
	return e != nil && NormalizeStatus(e.Status) == STATUS_SUNSETTING
}

// IsDeprecating 兼容旧名，等同 IsSunsetting。
func (e *Environment) IsDeprecating() bool {
	return e.IsSunsetting()
}

// EffectiveDeprecationPolicy 即将关闭时的有效策略；非 sunsetting 返回空。
func (e *Environment) EffectiveDeprecationPolicy() DEPRECATION_POLICY {
	if e == nil || !e.IsSunsetting() {
		return ""
	}
	if e.DeprecationPolicy == "" {
		return DEPRECATION_WARN
	}
	return e.DeprecationPolicy
}

// BlocksDeploy 按生命周期与关闭策略判断是否应拦截部署。
func (e *Environment) BlocksDeploy() bool {
	if e == nil {
		return true
	}
	switch NormalizeStatus(e.Status) {
	case STATUS_SETUP, STATUS_RETIRED, STATUS_ARCHIVED:
		return true
	case STATUS_SUNSETTING:
		p := e.EffectiveDeprecationPolicy()
		return p == DEPRECATION_BLOCK_NEW || p == DEPRECATION_BLOCK_ALL
	default:
		return false
	}
}

// ResourcesReleased 资源是否已释放或不由平台托管。
func (e *Environment) ResourcesReleased() bool {
	if e == nil {
		return false
	}
	st := NormalizeResourceRelease(e.ResourceReleaseStatus)
	return st == RELEASE_RELEASED || st == RELEASE_EXTERNAL
}

func (e *Environment) TableName() string {
	return "cmdb_environments"
}

func (e *Environment) String() string {
	return pretty.ToJSON(e)
}

func isValidType(t TYPE) bool {
	switch t {
	case TYPE_DEV, TYPE_TEST, TYPE_STAGING, TYPE_PRE, TYPE_PROD, TYPE_DR:
		return true
	default:
		return false
	}
}

func isValidPurpose(p PURPOSE) bool {
	switch NormalizePurpose(p) {
	case PURPOSE_GENERAL, PURPOSE_FEATURE, PURPOSE_SANDBOX,
		PURPOSE_BUSINESS, PURPOSE_LOADTEST, PURPOSE_INTEGRATION,
		PURPOSE_UAT, PURPOSE_CANARY, PURPOSE_ONLINE, PURPOSE_STANDBY:
		return true
	default:
		return false
	}
}

// purposeGroup 返回用途所属环境类型；空字符串表示各类型通用。
func purposeGroup(p PURPOSE) string {
	switch NormalizePurpose(p) {
	case PURPOSE_GENERAL:
		return ""
	case PURPOSE_FEATURE, PURPOSE_SANDBOX:
		return string(TYPE_DEV)
	case PURPOSE_BUSINESS, PURPOSE_LOADTEST:
		return string(TYPE_TEST)
	case PURPOSE_INTEGRATION:
		return string(TYPE_STAGING)
	case PURPOSE_UAT:
		return string(TYPE_PRE)
	case PURPOSE_CANARY, PURPOSE_ONLINE:
		return string(TYPE_PROD)
	case PURPOSE_STANDBY:
		return string(TYPE_DR)
	default:
		return ""
	}
}

// ValidatePurposeForType 校验用途是否适用于给定环境类型。
func ValidatePurposeForType(t TYPE, p PURPOSE) error {
	p = NormalizePurpose(p)
	if !isValidPurpose(p) {
		return exception.NewBadRequest("purpose 无效")
	}
	g := purposeGroup(p)
	if g == "" {
		return nil
	}
	if string(t) != g {
		return exception.NewBadRequest("purpose=%s 仅适用于 type=%s", p, g)
	}
	return nil
}

func isValidProvider(p PROVIDER) bool {
	switch p {
	case PROVIDER_IDC, PROVIDER_ALIYUN, PROVIDER_TENCENT, PROVIDER_HUAWEI,
		PROVIDER_AWS, PROVIDER_AZURE, PROVIDER_GCP, PROVIDER_KUBERNETES, PROVIDER_OTHER:
		return true
	default:
		return false
	}
}

func isValidStatus(s STATUS) bool {
	switch NormalizeStatus(s) {
	case STATUS_SETUP, STATUS_ACTIVE, STATUS_SUNSETTING, STATUS_RETIRED, STATUS_ARCHIVED:
		return true
	default:
		return false
	}
}

func isValidDeprecationPolicy(p DEPRECATION_POLICY) bool {
	switch p {
	case DEPRECATION_WARN, DEPRECATION_BLOCK_NEW, DEPRECATION_BLOCK_ALL:
		return true
	default:
		return false
	}
}

func isValidResourceRelease(r RESOURCE_RELEASE) bool {
	switch NormalizeResourceRelease(r) {
	case RELEASE_NONE, RELEASE_PENDING, RELEASE_RELEASED, RELEASE_EXTERNAL:
		return true
	default:
		return false
	}
}

// NormalizeResourceRelease 归一资源释放状态。
func NormalizeResourceRelease(r RESOURCE_RELEASE) RESOURCE_RELEASE {
	return RESOURCE_RELEASE(strings.ToLower(strings.TrimSpace(string(r))))
}

func isValidVisibility(v VISIBILITY) bool {
	switch v {
	case VISIBILITY_PUBLIC, VISIBILITY_PRIVATE:
		return true
	default:
		return false
	}
}

func normalizeNamespaceList(items []string) []string {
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

func ensureNamespaceInList(items []string, ns string) []string {
	ns = strings.TrimSpace(ns)
	items = normalizeNamespaceList(items)
	if ns == "" {
		return items
	}
	for _, item := range items {
		if item == ns {
			return items
		}
	}
	return append(items, ns)
}

// normalizeRegionList 去空、去重，保留原始大小写（云厂商 Region 大小写敏感）。
func normalizeRegionList(items []string) []string {
	return normalizeNamespaceList(items)
}

func ensureStringInList(items []string, v string) []string {
	return ensureNamespaceInList(items, v)
}

// EffectiveResourceRegions 返回可用于资产同步的地域列表。
// 优先 ResourceRegions；为空时回退到主地域 Region（兼容存量）。
func (e *Environment) EffectiveResourceRegions() []string {
	if e == nil {
		return nil
	}
	if regs := normalizeRegionList(e.ResourceRegions); len(regs) > 0 {
		return regs
	}
	if r := strings.TrimSpace(e.Region); r != "" {
		return []string{r}
	}
	return nil
}

// normalizeOwnerList 去空、去重，最多保留 3 人；顺序不变（首个为主负责人）。
func normalizeOwnerList(items []string) []string {
	if len(items) == 0 {
		return []string{}
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, 3)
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
		if len(out) >= 3 {
			break
		}
	}
	return out
}

// PrimaryOwner 主负责人（列表首位）。
func (e *Environment) PrimaryOwner() string {
	if e == nil || len(e.Owners) == 0 {
		return ""
	}
	return e.Owners[0]
}
