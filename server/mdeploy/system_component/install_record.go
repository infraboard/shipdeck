package systemcomponent

import (
	"encoding/json"
	"strings"
	"time"
)

// INSTALL_STATUS 组件安装状态。
type INSTALL_STATUS string

const (
	INSTALL_STATUS_RUNNING INSTALL_STATUS = "running"
	INSTALL_STATUS_SUCCESS INSTALL_STATUS = "success"
	INSTALL_STATUS_FAILED  INSTALL_STATUS = "failed"
)

// InstallRecord 一次「系统组件安装」的持久化记录。
//
// 为什么必须有它：安装态原先只存在于部署单元里 ——
// 「装了什么组件、用什么参数装的、谁装的、登记出哪个设施」都只能靠单元反推。
// 而 P2 的设施登记、以及将来的「已安装的系统组件」展示与升级/回滚，都需要一个稳定锚点。
type InstallRecord struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"安装记录 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at;index" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	CreateBy string     `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"操作人"`

	ComponentId string `json:"component_id" gorm:"column:component_id;type:varchar(64);index" description:"组件 Id"`
	// PlacementJSON 安装落点（k8s / 主机池）。
	//
	// 为什么要落库：安装**之后**要做的事（初始化步骤、返回地址、设施登记、回滚、周期对账）
	// 都必须知道"当初装到哪了"。只靠命名空间推断落点是 k8s 时代的假设，
	// 一旦支持主机落点就会把两种落点混在一起。
	//
	// 存 JSON 字符串而不是结构化字段：落点字段将来会增加（主机池属性、agent 信息…），
	// 不必每次动表结构；也避免依赖 gorm 对 map 的序列化细节。
	PlacementJSON string `json:"placement_json,omitempty" gorm:"column:placement_json;type:varchar(512)" description:"安装落点(JSON)"`
	ComponentName string `json:"component_name" gorm:"column:component_name;type:varchar(128)" description:"组件名（留存快照，目录改名不影响历史）"`
	// Namespace 平台空间（记录归属）；TargetNamespace 集群里装到哪个命名空间。
	Namespace       string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"平台空间 code"`
	EnvironmentId   string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index" description:"目标环境 Id"`
	TargetNamespace string `json:"target_namespace" gorm:"column:target_namespace;type:varchar(100)" description:"集群内安装的命名空间"`

	// Params 解析后的参数快照（含默认值）：可审计、可复现，也用于地址推导。
	Params map[string]string `json:"params" gorm:"column:params;serializer:json;type:json" description:"安装参数快照"`
	// UnitIds 本次安装展开出的部署单元（按安装顺序）。
	UnitIds []string `json:"unit_ids" gorm:"column:unit_ids;serializer:json;type:json" description:"部署单元 Id 列表"`

	// FacilityId 装完自动登记出来的网关设施 Id（空表示还没登记）。
	FacilityId string `json:"facility_id" gorm:"column:facility_id;type:varchar(64);index" description:"登记出的设施 Id"`

	// ContentDigest 安装时的组件内容摘要（覆盖清单 + 配置文件，含平台内嵌的插件源码）。
	// 靠它检测"平台已升级、网关上还是旧插件"这类静默不一致。
	ContentDigest string `json:"content_digest,omitempty" gorm:"column:content_digest;type:varchar(64);index" description:"安装内容摘要"`

	// Snapshot 本次安装**渲染出来的完整内容快照**（清单 + 配置文件正文）。
	//
	// 为什么必须存内容而不只存摘要：回滚要能把网关恢复到当时的版本，
	// 而摘要不可逆 —— 只有快照才能重新物化出当时的网关。
	Snapshot []UnitSpec `json:"-" gorm:"column:snapshot;serializer:json;type:longtext" description:"内容快照"`

	// TotalMs 本次安装总耗时（毫秒）。
	//
	// 为什么落库：只在响应里返回的话，**事后完全查不到** ——
	// "上次装这个组件花了多久、慢在哪一步"是最常被问的问题之一。
	TotalMs int64 `json:"total_ms,omitempty" gorm:"column:total_ms" description:"总耗时(ms)"`
	// PhaseMs 各阶段耗时（毫秒），键形如 deploy:minio / ready:minio / port_forward。
	PhaseMs map[string]int64 `json:"phase_ms,omitempty" gorm:"column:phase_ms;serializer:json;type:json" description:"阶段耗时(ms)"`

	// RollbackFromInstallId 若本条记录是回滚产生的，记录回滚到的那条安装记录 Id。
	RollbackFromInstallId string `json:"rollback_from_install_id,omitempty" gorm:"column:rollback_from_install_id;type:varchar(64);index" description:"回滚来源安装记录"`

	Status  INSTALL_STATUS `json:"status" gorm:"column:status;type:varchar(32);index" description:"安装状态"`
	Message string         `json:"message" gorm:"column:message;type:text" description:"结果/失败原因"`

	// Drift 与平台当前版本的差异（查询时计算，不落库）
	Drift *DriftStatus `json:"drift,omitempty" gorm:"-" description:"版本漂移"`
	// CurrentDigest 平台当前会渲染出的摘要（查询时计算，不落库）
	CurrentDigest string `json:"current_digest,omitempty" gorm:"-"`
}

func (r *InstallRecord) TableName() string { return "system_component_installs" }

// InstallTimings 一次安装的耗时（落库 + 回显）。
type InstallTimings struct {
	TotalMs int64            `json:"total_ms,omitempty"`
	PhaseMs map[string]int64 `json:"phase_ms,omitempty"`
}

// SetPlacement 记录本次安装的落点。
func (r *InstallRecord) SetPlacement(p Placement) error {
	raw, err := json.Marshal(p.Normalize())
	if err != nil {
		return err
	}
	r.PlacementJSON = string(raw)
	return nil
}

// Placement 解析本次安装的落点。
//
// 解析失败或为空时**按 k8s 处理**：历史记录（本字段引入之前）全都是 k8s 落点，
// 这是唯一与历史事实一致的默认值。
func (r *InstallRecord) Placement() Placement {
	if r == nil || strings.TrimSpace(r.PlacementJSON) == "" {
		return Placement{Kind: PLACEMENT_K8S}.Normalize()
	}
	var p Placement
	if err := json.Unmarshal([]byte(r.PlacementJSON), &p); err != nil {
		return Placement{Kind: PLACEMENT_K8S}.Normalize()
	}
	if strings.TrimSpace(string(p.Kind)) == "" {
		p.Kind = PLACEMENT_K8S
	}
	return p.Normalize()
}
