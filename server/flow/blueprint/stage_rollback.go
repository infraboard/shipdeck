package blueprint

import (
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

// StageRollback 阶段打回单。
type StageRollback struct {
	ID                 string            `gorm:"column:id;type:varchar(100);primaryKey" json:"id" description:"资源 Id"`
	BlueprintID        string            `gorm:"column:blueprint_id;type:varchar(100);index" json:"blueprint_id" description:"blueprint Id"`
	FromStage          string            `gorm:"column:from_stage;type:varchar(64)" json:"from_stage" description:"from stage"`
	ToStage            string            `gorm:"column:to_stage;type:varchar(64)" json:"to_stage" description:"to stage"`
	Scope              string            `gorm:"column:scope;type:varchar(32)" json:"scope" description:"scope"` // all | partial
	Entities           []string          `gorm:"column:entities;type:json;serializer:json" json:"entities,omitempty" description:"entities"`
	ResetModeDefault   string            `gorm:"column:reset_mode_default;type:varchar(64)" json:"reset_mode_default,omitempty" description:"reset mode default"`
	ReasonMarkdown     string            `gorm:"column:reason_markdown;type:text" json:"reason_markdown,omitempty" description:"reason markdown"`
	ReasonSummary      string            `gorm:"column:reason_summary;type:varchar(500)" json:"reason_summary,omitempty" description:"reason summary"`
	CreatedBy          string            `gorm:"column:created_by;type:varchar(100)" json:"created_by,omitempty" description:"created by"`
	CreatedAt          *time.Time        `gorm:"column:created_at;autoCreateTime" json:"created_at,omitempty" description:"created at"`
	RevokedAt          *time.Time        `gorm:"column:revoked_at" json:"revoked_at,omitempty" description:"revoked at"`
	SequenceNo         int               `gorm:"column:sequence_no;type:int;not null;default:0" json:"sequence_no,omitempty" description:"sequence no"`
	Namespace          string            `gorm:"column:namespace;type:varchar(100);index" json:"namespace,omitempty" description:"所属空间 code"`
	Labels             map[string]string `gorm:"column:labels;type:json;serializer:json" json:"labels,omitempty" description:"标签"`
}

func (StageRollback) TableName() string {
	return "devops_blueprint_stage_rollbacks"
}

// StageRollbackItem 打回明细。
type StageRollbackItem struct {
	ID               string     `gorm:"column:id;type:varchar(100);primaryKey" json:"id" description:"资源 Id"`
	RollbackID       string     `gorm:"column:rollback_id;type:varchar(100);index" json:"rollback_id" description:"rollback Id"`
	BlueprintID      string     `gorm:"column:blueprint_id;type:varchar(100);index" json:"blueprint_id" description:"blueprint Id"`
	Entity           string     `gorm:"column:entity;type:varchar(200)" json:"entity"`
	AppID            string     `gorm:"column:app_id;type:varchar(100)" json:"app_id,omitempty"`
	AppName          string     `gorm:"column:app_name;type:varchar(200)" json:"app_name,omitempty"`
	FromStage        string     `gorm:"column:from_stage;type:varchar(64)" json:"from_stage"`
	ToStage          string     `gorm:"column:to_stage;type:varchar(64)" json:"to_stage"`
	EntitySequenceNo int        `gorm:"column:entity_sequence_no;type:int;not null;default:0" json:"entity_sequence_no,omitempty"`
	Revoked          bool       `gorm:"column:revoked;type:boolean;not null;default:false" json:"revoked,omitempty"`
	UnwoundAt        *time.Time `gorm:"column:unwound_at" json:"unwound_at,omitempty"`
}

func (StageRollbackItem) TableName() string {
	return "devops_blueprint_stage_rollback_items"
}

// RollbackStats Describe 时聚合打回统计。
type RollbackStats struct {
	TotalEvents            int            `json:"total_events" description:"total events"`
	TotalEntityHits        int            `json:"total_entity_hits" description:"total entity hits"`
	RevokedEvents          int            `json:"revoked_events,omitempty" description:"revoked events"`
	ByFromStage            map[string]int `json:"by_from_stage,omitempty" description:"by from stage"`
	MaxEntityRollbackCount int            `json:"max_entity_rollback_count,omitempty" description:"max entity rollback count"`
	EntitiesOverThreshold  []string       `json:"entities_over_threshold,omitempty" description:"entities over threshold"`
}

// ActiveRollbacksSummary 当前有效打回摘要。
type ActiveRollbacksSummary struct {
	ToStage          string `json:"to_stage,omitempty" description:"to stage"`
	Count            int    `json:"count" description:"数量"`
	LatestRollbackID string `json:"latest_rollback_id,omitempty" description:"latest rollback id"`
}

// ResetMode 打回重置策略。
const (
	ResetModeKeep            = "keep"
	ResetModeResetTarget     = "reset_target"
	ResetModeResetDownstream = "reset_downstream"
	RollbackScopeAll         = "all"
	RollbackScopePartial     = "partial"
)

// CreateStageRollbackRequest Phase 3。
type CreateStageRollbackRequest struct {
	BlueprintId        string            `json:"blueprint_id" form:"-" description:"蓝图 Id"`
	Namespace          string            `json:"namespace,omitempty" description:"所属空间 code"`
	FromStage          string            `json:"from_stage" description:"打回起点阶段"`
	Scope              string            `json:"scope" description:"范围：all|entities"`
	Entities           []string          `json:"entities,omitempty" description:"scope=entities 时的实体列表"`
	ResetModeDefault   string            `json:"reset_mode_default,omitempty" description:"默认重置模式"`
	ResetModesByEntity map[string]string `json:"reset_modes_by_entity,omitempty" description:"按实体覆盖重置模式"`
	ReasonMarkdown     string            `json:"reason_markdown" description:"打回原因（Markdown）"`
	NotifyDevOwners    bool              `json:"notify_dev_owners,omitempty" description:"是否通知开发负责人"`
	ActorEmail         string            `json:"-"`
	IsAdmin            bool              `json:"-"`
}

// CreateStageRollbackResponse Phase 3。
type CreateStageRollbackResponse struct {
	Rollback      *StageRollback      `json:"rollback,omitempty" description:"创建的阶段打回单"`
	EntityStates  []*EntityStageState `json:"entity_stage_states,omitempty" description:"受影响的实体阶段状态"`
	RollbackStats *RollbackStats      `json:"rollback_stats,omitempty" description:"打回影响统计"`
}

type QueryStageRollbacksRequest struct {
	BlueprintId string `json:"blueprint_id" form:"-" description:"blueprint Id"`
	Namespace   string `json:"namespace,omitempty"`
	FromStage   string `json:"from_stage,omitempty"`
	Limit       int    `json:"limit,omitempty"`
}

type PatchStageParamsRequest struct {
	BlueprintId string         `json:"blueprint_id" form:"-" description:"蓝图 Id"`
	Namespace   string         `json:"namespace,omitempty" description:"所属空间 code"`
	Stage       string         `json:"stage" description:"阶段"`
	Entity      string         `json:"entity" description:"实体标识"`
	Params      map[string]any `json:"params" description:"要补丁的阶段参数"`
	ActorEmail  string         `json:"-"`
	IsAdmin     bool           `json:"-"`
}

type PatchStageDynamicEnvRequest struct {
	BlueprintId string `json:"blueprint_id" form:"-" description:"蓝图 Id"`
	Namespace   string `json:"namespace,omitempty" description:"所属空间 code"`
	Stage       string `json:"stage" description:"阶段"`
	EnvName     string `json:"env_name" description:"动态环境名（Agent env）"`
	ActorEmail  string `json:"-"`
	IsAdmin     bool   `json:"-"`
}

type UnwindStageRollbackRequest struct {
	BlueprintId string   `json:"blueprint_id" form:"-" description:"蓝图 Id"`
	Namespace   string   `json:"namespace,omitempty" description:"所属空间 code"`
	RollbackId  string   `json:"rollback_id,omitempty" description:"打回单 Id；空则取活跃单"`
	Entities    []string `json:"entities" description:"要部分解除打回的实体列表"`
	Reason      string   `json:"reason,omitempty" description:"解除原因"`
	ActorEmail  string   `json:"-"`
	IsAdmin     bool     `json:"-"`
}

type UnwindStageRollbackResponse struct {
	Entities []string `json:"entities,omitempty" description:"已部分解除打回的实体"`
}

type RevokeStageRollbackRequest struct {
	BlueprintId string `json:"blueprint_id" form:"-" description:"blueprint Id"`
	Namespace   string `json:"namespace,omitempty" description:"所属空间 code"`
	RollbackId  string `json:"rollback_id" form:"-" description:"rollback Id"`
	Reason      string `json:"reason,omitempty" description:"原因"`
	ActorEmail  string `json:"-"`
	IsAdmin     bool   `json:"-"`
}

type RevokeStageRollbackResponse struct {
	RollbackId string `json:"rollback_id,omitempty" description:"打回单 Id"`
}

type QueryStageRollbackMetricsRequest struct {
	Namespace string `json:"namespace,omitempty"`
	AppId     string `json:"app_id,omitempty"`
	FromStage string `json:"from_stage,omitempty"`
	ToStage   string `json:"to_stage,omitempty"`
	GroupBy   string `json:"group_by,omitempty"`
}

type StageRollbackMetricsResponse struct {
	Items   []map[string]any `json:"items,omitempty" description:"分维度指标项"`
	Summary map[string]any   `json:"summary,omitempty" description:"指标汇总"`
}

// DeriveRollbackToStage 打回目标阶段 = FromStage 的上一阶段。
func DeriveRollbackToStage(fromStage string, stages []string) (string, error) {
	fromStage = strings.TrimSpace(fromStage)
	to := PreviousStageAmong(fromStage, stages)
	if to == "" {
		return "", exception.NewBadRequest("阶段「%s」没有可打回的上一阶段", StageTitle(fromStage))
	}
	return to, nil
}

// StagesFromInclusive 从 from 起（含）到路径末尾的阶段列表。
func StagesFromInclusive(from string, stages []string) []string {
	from = strings.TrimSpace(from)
	var out []string
	seen := false
	for _, s := range stages {
		s = strings.TrimSpace(s)
		if s == from {
			seen = true
		}
		if seen {
			out = append(out, s)
		}
	}
	return out
}

func clearAdmissionAndHandoff(st *EntityStageState) {
	if st == nil {
		return
	}
	st.AdmissionStatus = AdmissionNone
	st.AdmissionPlanKey = ""
	st.AdmissionRunID = ""
	st.AdmissionApplyURL = ""
	st.AdmissionPassedAt = nil
	st.ConfirmedBy = ""
	st.ConfirmedAt = nil
	st.CompletionDoc = ""
	st.CompletionLinks = nil
}

// ApplyRollbackToEntityStatesFull 按完整阶段路径打回（to + from 及 from 下游）。
func ApplyRollbackToEntityStatesFull(states []*EntityStageState, blueprintID, ns string, stages []string, fromStage, toStage, rollbackID string, entities []string, resetMode string, resetDownstream bool) []*EntityStageState {
	entitySet := map[string]struct{}{}
	for _, e := range entities {
		if e = strings.TrimSpace(e); e != "" {
			entitySet[e] = struct{}{}
		}
	}
	fromAndDown := StagesFromInclusive(fromStage, stages)
	toAndDown := StagesFromInclusive(toStage, stages)

	byKey := indexEntityStageStates(states)
	ensure := func(entity, stage string) *EntityStageState {
		key := entity + "@" + stage
		if st := byKey[key]; st != nil {
			return st
		}
		var next []*EntityStageState
		st, next := upsertState(states, blueprintID, entity, stage, ns)
		states = next
		byKey = indexEntityStageStates(states)
		return st
	}

	for entity := range entitySet {
		now := time.Now()
		toSt := ensure(entity, toStage)
		toSt.UpdateAt = &now
		toSt.LastRollbackID = rollbackID
		toSt.RollbackCount++
		if toSt.Status != EntityStageNeedsReverify {
			toSt.Generation++
		}
		if strings.TrimSpace(resetMode) == ResetModeResetTarget {
			toSt.Status = EntityStageNotStarted
		} else {
			toSt.Status = EntityStageNeedsReverify
		}
		clearAdmissionAndHandoff(toSt)

		for _, stage := range fromAndDown {
			if stage == toStage {
				continue
			}
			st := ensure(entity, stage)
			st.Status = EntityStageRolledBack
			st.LastRollbackID = rollbackID
			st.UpdateAt = &now
			clearAdmissionAndHandoff(st)
			if resetDownstream {
				st.ActiveRunID = ""
				st.ActivePlanKey = ""
			}
		}
		// to 下游（不含 to）generation 提升并清准入
		for _, stage := range toAndDown {
			if stage == toStage {
				continue
			}
			st := ensure(entity, stage)
			if st.Status != EntityStageNeedsReverify {
				st.Generation++
			}
			clearAdmissionAndHandoff(st)
			st.UpdateAt = &now
		}
	}
	return states
}
