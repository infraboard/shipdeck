package blueprint

import "time"

// EntityStageStatus 阶段推进态。
type EntityStageStatus string

const (
	EntityStageNotStarted      EntityStageStatus = "not_started"
	EntityStageRunning         EntityStageStatus = "running"
	EntityStageAwaitingConfirm EntityStageStatus = "awaiting_confirm"
	EntityStagePassed          EntityStageStatus = "passed"
	EntityStageFailed          EntityStageStatus = "failed"
	EntityStageNeedsReverify   EntityStageStatus = "needs_reverify"
	EntityStageRolledBack      EntityStageStatus = "rolled_back"
)

// AdmissionStatus 准入进度（字段，非主状态）。
type AdmissionStatus string

const (
	AdmissionNone    AdmissionStatus = "none"
	AdmissionPending AdmissionStatus = "pending"
	AdmissionPassed  AdmissionStatus = "passed"
	AdmissionFailed  AdmissionStatus = "failed"
)

// CompletionLink handoff 链接。
type CompletionLink struct {
	Title string `json:"title,omitempty" description:"标题"`
	URL   string `json:"url" description:"URL"`
}

// EntityStageState 实体×阶段推进态（与 PipelineTask 执行态分离）。
type EntityStageState struct {
	ID          string `gorm:"column:id;type:varchar(100);primaryKey" json:"id,omitempty" description:"资源 Id"`
	BlueprintID string `gorm:"column:blueprint_id;type:varchar(100);index;uniqueIndex:uk_bp_entity_stage" json:"blueprint_id,omitempty" description:"blueprint id"`
	Entity      string `gorm:"column:entity;type:varchar(200);uniqueIndex:uk_bp_entity_stage" json:"entity,omitempty" description:"实体"`
	Stage       string `gorm:"column:stage;type:varchar(64);uniqueIndex:uk_bp_entity_stage" json:"stage,omitempty" description:"阶段"`
	Namespace   string `gorm:"column:namespace;type:varchar(100);index" json:"namespace,omitempty" description:"所属空间 code"`

	Generation int               `gorm:"column:generation;type:int;not null;default:1" json:"generation,omitempty" description:"generation"`
	Status     EntityStageStatus `gorm:"column:status;type:varchar(50);index" json:"status,omitempty" description:"状态"`

	ActivePlanKey    string `gorm:"column:active_plan_key;type:varchar(200)" json:"active_plan_key,omitempty" description:"active plan key"`
	ActiveRunID      string `gorm:"column:active_run_id;type:varchar(100)" json:"active_run_id,omitempty" description:"active run id"`
	LastSuccessRunID string `gorm:"column:last_success_run_id;type:varchar(100)" json:"last_success_run_id,omitempty" description:"last success run id"`
	LastSuccessAt    *time.Time `gorm:"column:last_success_at" json:"last_success_at,omitempty" description:"last success at"`
	LastRollbackID   string     `gorm:"column:last_rollback_id;type:varchar(100)" json:"last_rollback_id,omitempty" description:"last rollback id"`
	RollbackCount    int        `gorm:"column:rollback_count;type:int;not null;default:0" json:"rollback_count,omitempty" description:"rollback count"`

	AdmissionStatus   AdmissionStatus `gorm:"column:admission_status;type:varchar(50);not null;default:'none'" json:"admission_status,omitempty" description:"admission status"`
	AdmissionPlanKey  string          `gorm:"column:admission_plan_key;type:varchar(200)" json:"admission_plan_key,omitempty" description:"admission plan key"`
	AdmissionRunID    string          `gorm:"column:admission_run_id;type:varchar(100)" json:"admission_run_id,omitempty" description:"admission run id"`
	AdmissionApplyURL string          `gorm:"column:admission_apply_url;type:text" json:"admission_apply_url,omitempty" description:"admission apply url"`
	AdmissionPassedAt *time.Time      `gorm:"column:admission_passed_at" json:"admission_passed_at,omitempty" description:"admission passed at"`

	ConfirmedBy     string           `gorm:"column:confirmed_by;type:varchar(100)" json:"confirmed_by,omitempty" description:"confirmed by"`
	ConfirmedAt     *time.Time       `gorm:"column:confirmed_at" json:"confirmed_at,omitempty" description:"confirmed at"`
	CompletionDoc   string           `gorm:"column:completion_doc;type:text" json:"completion_doc,omitempty" description:"completion doc"`
	CompletionLinks []CompletionLink `gorm:"column:completion_links;type:json;serializer:json" json:"completion_links,omitempty" description:"completion links"`

	UpdateAt *time.Time `gorm:"column:update_at;autoUpdateTime" json:"update_at,omitempty" description:"更新时间"`
}

func (EntityStageState) TableName() string {
	return "devops_blueprint_entity_stage_states"
}

// StateKey entity@stage。
func (s *EntityStageState) StateKey() string {
	if s == nil {
		return ""
	}
	return s.Entity + "@" + s.Stage
}
