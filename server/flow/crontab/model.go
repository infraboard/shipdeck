package crontab

import (
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

// Schedule 定时调度定义：按 cron 表达式触发 Job / 流水线模板。
type Schedule struct {
	// ID 调度唯一标识（UUID）。
	ID string `gorm:"column:id;type:varchar(100);primaryKey" json:"id" yaml:"id" description:"ID 调度唯一标识（UUID）"`
	// Namespace 所属空间编码，用于多租户隔离。
	Namespace string `gorm:"column:namespace;type:varchar(100);index" json:"namespace,omitempty" yaml:"namespace,omitempty" description:"Namespace 所属空间编码，用于多租户隔离"`
	// Creator 创建人邮箱。
	Creator string `gorm:"column:creator;type:varchar(100)" json:"creator,omitempty" yaml:"creator,omitempty" description:"Creator 创建人邮箱"`
	// CreatorUserId 创建人用户 ID；仅审计，不参与自动化触发鉴权。
	CreatorUserId int `gorm:"column:creator_user_id;type:int;not null;default:0" json:"creator_user_id,omitempty" yaml:"creator_user_id,omitempty" description:"CreatorUserId 创建人用户 ID；仅审计，不参与自动化触发鉴权"`
	// CreateAt 创建时间。
	CreateAt *time.Time `gorm:"column:create_at;autoCreateTime" json:"create_at,omitempty" yaml:"create_at,omitempty" description:"CreateAt 创建时间"`
	// UpdateAt 最后更新时间。
	UpdateAt *time.Time `gorm:"column:update_at;autoUpdateTime" json:"update_at,omitempty" yaml:"update_at,omitempty" description:"UpdateAt 最后更新时间"`
	ScheduleSpec
}

// TableName 映射表 devops_pipeline_cron_schedules。
func (s *Schedule) TableName() string {
	return "devops_pipeline_cron_schedules"
}

func (s *Schedule) String() string {
	return pretty.ToJSON(s)
}

// NewSchedule 基于创建请求构造调度实体。
func NewSchedule(req *CreateScheduleRequest) *Schedule {
	now := time.Now()
	ins := &Schedule{
		ID:            uuid.NewString(),
		CreateAt:      &now,
		UpdateAt:      &now,
		ScheduleSpec:  req.ScheduleSpec,
		Namespace:     req.Namespace,
		Creator:       req.Creator,
		CreatorUserId: req.CreatorUserId,
	}
	if ins.Target == nil {
		ins.Target = map[string]any{}
	}
	return ins
}

// ScheduleSpec 定时调度业务字段；嵌入 Schedule 及各类 Request。
type ScheduleSpec struct {
	// Name 调度名称，Namespace 内展示用。
	Name string `gorm:"column:name;type:varchar(255);not null;default:''" json:"name" yaml:"name" diff:"名称" description:"Name 调度名称，Namespace 内展示用"`
	// Description 调度说明。
	Description string `gorm:"column:description;type:text" json:"description,omitempty" yaml:"description,omitempty" diff:"描述" description:"Description 调度说明"`
	// Enabled 是否启用；nil 在创建时视为 true。禁用时 next_triggered_at 置 NULL，不参与到期扫描。
	Enabled *bool `gorm:"column:enabled;type:boolean;default:true;index:idx_cron_sched_enabled_next,priority:1" json:"enabled,omitempty" yaml:"enabled,omitempty" diff:"启用" description:"Enabled 是否启用；nil 在创建时视为 true。禁用时 next_triggered_at 置 NULL，不参与到期扫描"`
	// CronExpr 标准 5/6 段 cron 或 @every 表达式（robfig/cron 语法）。
	CronExpr string `gorm:"column:cron_expr;type:varchar(100);not null;default:''" json:"cron_expr" yaml:"cron_expr" diff:"Cron 表达式" description:"CronExpr 标准 5/6 段 cron 或 @every 表达式（robfig/cron 语法）"`
	// Timezone IANA 时区，空表示 UTC；与 CronExpr 配合计算 next_triggered_at。
	Timezone string `gorm:"column:timezone;type:varchar(64);not null;default:'UTC'" json:"timezone,omitempty" yaml:"timezone,omitempty" diff:"时区" description:"Timezone IANA 时区，空表示 UTC；与 CronExpr 配合计算 next_triggered_at"`
	// TargetType 触发目标类型：job / pipeline_template。
	TargetType TARGET_TYPE `gorm:"column:target_type;type:varchar(50);not null;default:''" json:"target_type" yaml:"target_type" diff:"目标类型" description:"TargetType 触发目标类型：job / pipeline_template"`
	// Target 按 target_type 解析的目标配置（JSON），结构见 JobTarget 等。
	Target map[string]any `gorm:"column:target;type:json;serializer:json" json:"target" yaml:"target" diff:"目标配置" description:"Target 按 target_type 解析的目标配置（JSON），结构见 JobTarget 等"`
	// Labels 调度标签；Secret 自动轮转会写入 secret_id / secret_name / purpose。
	Labels map[string]string `gorm:"column:labels;type:json;serializer:json" json:"labels,omitempty" yaml:"labels,omitempty" diff:"标签" description:"Labels 调度标签；Secret 自动轮转会写入 secret_id / secret_name / purpose"`
	// IsPublic nil 在创建时视为 false；公开后跨 Namespace 也可查看。
	IsPublic *bool `gorm:"column:is_public;type:boolean;not null;default:false" json:"is_public,omitempty" yaml:"is_public,omitempty" diff:"公开" description:"IsPublic nil 在创建时视为 false；公开后跨 Namespace 也可查看"`
	// LastTriggeredAt 最近一次成功或失败触发的时刻（手动触发也更新）。
	LastTriggeredAt *time.Time `gorm:"column:last_triggered_at;type:datetime(3)" json:"last_triggered_at,omitempty" yaml:"last_triggered_at,omitempty" diff:"-" description:"LastTriggeredAt 最近一次成功或失败触发的时刻（手动触发也更新）"`
	// NextTriggeredAt 下次计划触发时刻（UTC）；仅启用时维护，供到期扫描索引查询。
	NextTriggeredAt *time.Time `gorm:"column:next_triggered_at;type:datetime(3);index:idx_cron_sched_enabled_next,priority:2" json:"next_triggered_at,omitempty" yaml:"next_triggered_at,omitempty" diff:"-" description:"NextTriggeredAt 下次计划触发时刻（UTC）；仅启用时维护，供到期扫描索引查询"`

	// OverlapPolicy 重叠策略：allow | forbid。
	OverlapPolicy OVERLAP_POLICY `gorm:"column:overlap_policy;type:varchar(32);not null;default:'forbid'" json:"overlap_policy,omitempty" yaml:"overlap_policy,omitempty" diff:"重叠策略" description:"OverlapPolicy 重叠策略：allow | forbid"`
	// MisfirePolicy 漏跑策略：skip | fire_once | fire_all。
	MisfirePolicy MISFIRE_POLICY `gorm:"column:misfire_policy;type:varchar(32);not null;default:'skip'" json:"misfire_policy,omitempty" yaml:"misfire_policy,omitempty" diff:"漏跑策略" description:"MisfirePolicy 漏跑策略：skip | fire_once | fire_all"`
	// MaxCatchUp fire_all 时最多补跑次数。
	MaxCatchUp int `gorm:"column:max_catch_up;type:int;not null;default:5" json:"max_catch_up,omitempty" yaml:"max_catch_up,omitempty" diff:"补跑上限" description:"MaxCatchUp fire_all 时最多补跑次数"`
	// HistoryRetentionDays 触发记录保留天数；0=全局；-1=不按时间删。
	HistoryRetentionDays int `gorm:"column:history_retention_days;type:int;not null;default:0" json:"history_retention_days" yaml:"history_retention_days" diff:"历史保留天数" description:"HistoryRetentionDays 触发记录保留天数；0=全局；-1=不按时间删"`
	// HistoryRetentionMax 最多保留条数；0=全局；-1=不按条数删。
	HistoryRetentionMax int `gorm:"column:history_retention_max;type:int;not null;default:0" json:"history_retention_max" yaml:"history_retention_max" diff:"历史最多条数" description:"HistoryRetentionMax 最多保留条数；0=全局；-1=不按条数删"`
	// HistoryFailedPriority prefer_purge | protect。
	HistoryFailedPriority HISTORY_FAILED_PRIORITY `gorm:"column:history_failed_priority;type:varchar(32);not null;default:'prefer_purge'" json:"history_failed_priority,omitempty" yaml:"history_failed_priority,omitempty" diff:"失败清理优先级" description:"失败历史清理优先级"`
	// HistoryKeepFailedMax 至少保留失败条数；0=全局；-1=不保护。
	HistoryKeepFailedMax int `gorm:"column:history_keep_failed_max;type:int;not null;default:0" json:"history_keep_failed_max" yaml:"history_keep_failed_max" diff:"至少保留失败条数" description:"HistoryKeepFailedMax 至少保留失败条数；0=全局；-1=不保护"`
	// RecordStoragePriority 触发记录默认存储等级（写入 CronRecord）。
	RecordStoragePriority int16 `gorm:"column:record_storage_priority;type:int2;not null;default:1" json:"record_storage_priority,omitempty" yaml:"record_storage_priority,omitempty" diff:"触发记录存储等级" description:"RecordStoragePriority 触发记录默认存储等级（写入 CronRecord）"`
}

// EnabledValue 返回是否启用；nil 视为 true。
func (s *Schedule) EnabledValue() bool {
	if s == nil {
		return true
	}
	return s.ScheduleSpec.EnabledValue()
}

// EnabledValue 返回是否启用；nil 视为 true。
func (s *ScheduleSpec) EnabledValue() bool {
	if s == nil || s.Enabled == nil {
		return true
	}
	return *s.Enabled
}

// IsPublicValue 返回是否公开；nil 视为 false。
func (s *Schedule) IsPublicValue() bool {
	if s == nil || s.IsPublic == nil {
		return false
	}
	return *s.IsPublic
}

// ApplyScheduleSpecBoolDefaultsForCreate 创建前补全 Enabled / IsPublic / Timezone 默认值。
func ApplyScheduleSpecBoolDefaultsForCreate(spec *ScheduleSpec) {
	if spec == nil {
		return
	}
	if spec.Enabled == nil {
		t := true
		spec.Enabled = &t
	}
	if spec.IsPublic == nil {
		f := false
		spec.IsPublic = &f
	}
	if spec.Timezone == "" {
		spec.Timezone = "UTC"
	}
	if spec.Target == nil {
		spec.Target = map[string]any{}
	}
	if spec.Labels == nil {
		spec.Labels = map[string]string{}
	}
	NormalizeSchedulePolicies(spec)
}

// CronRecord 单次定时触发执行审计；每次 cron tick 或手动 trigger 写入一条，用于追溯与排障。
type CronRecord struct {
	// ID 记录唯一标识（UUID）。
	ID string `gorm:"column:id;type:varchar(100);primaryKey" json:"id" yaml:"id" description:"ID 记录唯一标识（UUID）"`
	// Namespace 所属空间（取自调度定义）。
	Namespace string `gorm:"column:namespace;type:varchar(100);index" json:"namespace,omitempty" yaml:"namespace,omitempty" description:"Namespace 所属空间（取自调度定义）"`
	// ScheduleId 关联的定时调度 ID（devops_pipeline_cron_schedules.id）。
	ScheduleId string `gorm:"column:schedule_id;type:varchar(100);index:idx_cron_rec_sched_status,priority:1;index:idx_cron_rec_sched_trig,priority:1;index:idx_cron_rec_sched_status_trig,priority:1" json:"schedule_id" yaml:"schedule_id" description:"ScheduleId 关联的定时调度 ID（devops_pipeline_cron_schedules.id）"`
	// ScheduleName 触发时调度名称快照；调度改名或删除后记录仍可读。
	ScheduleName string `gorm:"column:schedule_name;type:varchar(255);not null;default:''" json:"schedule_name,omitempty" yaml:"schedule_name,omitempty" description:"ScheduleName 触发时调度名称快照；调度改名或删除后记录仍可读"`
	// TriggerSource 触发来源：cron（定时扫描）或 manual（API 手动触发）。
	TriggerSource TRIGGER_SOURCE `gorm:"column:trigger_source;type:varchar(32);not null;default:'cron'" json:"trigger_source" yaml:"trigger_source" description:"TriggerSource 触发来源：cron（定时扫描）或 manual（API 手动触发）"`
	// TriggeredAt 记录创建时间，即本次触发发起时刻。
	TriggeredAt time.Time `gorm:"column:triggered_at;autoCreateTime;index:idx_cron_rec_sched_trig,priority:2;index:idx_cron_rec_sched_status_trig,priority:3;index:idx_cron_rec_storage_trig,priority:2" json:"triggered_at" yaml:"triggered_at,omitempty" description:"TriggeredAt 记录创建时间，即本次触发发起时刻"`
	// TriggerUser 操作人；手动触发为邮箱，定时触发为 "cron"。
	TriggerUser string `gorm:"column:trigger_user;type:varchar(100)" json:"trigger_user,omitempty" yaml:"trigger_user,omitempty" description:"TriggerUser 操作人；手动触发为邮箱，定时触发为 \"cron\""`
	// TargetType 触发目标类型快照，与调度定义一致。
	TargetType TARGET_TYPE `gorm:"column:target_type;type:varchar(50)" json:"target_type" yaml:"target_type" description:"TargetType 触发目标类型快照，与调度定义一致"`
	// Status 执行状态：received → success / failed；跳过时为 skipped。
	Status RECORD_STATUS `gorm:"column:status;type:varchar(50);not null;default:'received';index:idx_cron_rec_sched_status,priority:2;index:idx_cron_rec_sched_status_trig,priority:2" json:"status" yaml:"status" description:"Status 执行状态：received → success / failed；跳过时为 skipped"`
	// Message 失败原因或跳过说明；成功时通常为空。
	Message string `gorm:"column:message;type:text" json:"message,omitempty" yaml:"message,omitempty" description:"Message 失败原因或跳过说明；成功时通常为空"`
	// TaskId target_type=job 时填充，对应独立任务实例 ID。
	TaskId string `gorm:"column:task_id;type:varchar(100)" json:"task_id,omitempty" yaml:"task_id,omitempty" description:"TaskId target_type=job 时填充，对应独立任务实例 ID"`
	// PipelineTaskId target_type=pipeline_template 时填充，对应流水线运行记录 ID。
	PipelineTaskId string `gorm:"column:pipeline_task_id;type:varchar(100)" json:"pipeline_task_id,omitempty" yaml:"pipeline_task_id,omitempty" description:"PipelineTaskId target_type=pipeline_template 时填充，对应流水线运行记录 ID"`
	// StoragePriority 存储等级，受全局数据保留策略约束。
	StoragePriority int16 `gorm:"column:storage_priority;type:int2;not null;default:1;index:idx_cron_rec_storage_trig,priority:1" json:"storage_priority,omitempty" yaml:"storage_priority,omitempty" description:"StoragePriority 存储等级，受全局数据保留策略约束"`
}

// TableName 映射表 devops_pipeline_cron_records。
func (r *CronRecord) TableName() string {
	return "devops_pipeline_cron_records"
}

// NewCronRecord 从调度定义创建一条 received 状态的执行记录。
func NewCronRecord(s *Schedule, source TRIGGER_SOURCE, triggerUser string) *CronRecord {
	now := time.Now()
	rec := &CronRecord{
		ID:              uuid.NewString(),
		Namespace:       s.Namespace,
		ScheduleId:      s.ID,
		ScheduleName:    s.Name,
		TriggerSource:   source,
		TriggeredAt:     now,
		TriggerUser:     triggerUser,
		TargetType:      s.TargetType,
		Status:          RECORD_STATUS_RECEIVED,
		StoragePriority: s.RecordStoragePriority,
	}
	if rec.StoragePriority == 0 {
		rec.StoragePriority = 1 // medium
	}
	if source == TRIGGER_SOURCE_CRON && rec.TriggerUser == "" {
		rec.TriggerUser = "cron"
	}
	return rec
}
