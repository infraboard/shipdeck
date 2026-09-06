package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/blueprint"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func (i *BlueprintServiceImpl) CreateStageRollback(ctx context.Context, req *blueprint.CreateStageRollbackRequest) (*blueprint.CreateStageRollbackResponse, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	fromStage := strings.TrimSpace(req.FromStage)
	if fromStage == "" {
		return nil, exception.NewBadRequest("from_stage is required")
	}
	if strings.TrimSpace(req.ReasonMarkdown) == "" {
		return nil, exception.NewBadRequest("reason_markdown is required")
	}
	ins, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace)
	if err != nil {
		return nil, err
	}
	if ins.Status == blueprint.STATUS_CLOSED {
		return nil, exception.NewBadRequest("蓝图已关单")
	}
	contract := blueprint.ContractForScenario(ins.ScenarioName)
	actor := blueprint.ActorFromFields(req.ActorEmail, req.IsAdmin, nil)
	if err := blueprint.AuthorizeStageAction(ins, contract, fromStage, blueprint.StageActionRollbackFrom, actor); err != nil {
		return nil, err
	}

	stages := ins.EffectiveStages()
	toStage, err := blueprint.DeriveRollbackToStage(fromStage, stages)
	if err != nil {
		return nil, err
	}

	states, err := i.loadEntityStageStates(ctx, ins.ID)
	if err != nil {
		return nil, err
	}
	candidates := blueprint.AllBlueprintEntities(ins)
	scope := strings.TrimSpace(req.Scope)
	if scope == "" {
		scope = blueprint.RollbackScopeAll
	}
	var entities []string
	switch scope {
	case blueprint.RollbackScopePartial:
		entities = blueprint.EntitiesEligibleForRollback(states, fromStage, req.Entities)
		if len(entities) == 0 {
			return nil, exception.NewBadRequest("partial 打回未指定有效实体")
		}
	default:
		scope = blueprint.RollbackScopeAll
		entities = blueprint.EntitiesEligibleForRollback(states, fromStage, candidates)
		if len(entities) == 0 {
			return nil, exception.NewBadRequest("没有可打回的实体（from_stage 尚未推进）")
		}
	}

	resetMode := strings.TrimSpace(req.ResetModeDefault)
	if resetMode == "" {
		resetMode = blueprint.ResetModeKeep
	}
	resetDownstream := resetMode == blueprint.ResetModeResetDownstream

	seq, err := i.nextRollbackSequence(ctx, ins.ID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	rb := &blueprint.StageRollback{
		ID:               uuid.NewString(),
		BlueprintID:      ins.ID,
		FromStage:        fromStage,
		ToStage:          toStage,
		Scope:            scope,
		Entities:         entities,
		ResetModeDefault: resetMode,
		ReasonMarkdown:   strings.TrimSpace(req.ReasonMarkdown),
		ReasonSummary:    summarizeMarkdown(req.ReasonMarkdown, 200),
		CreatedBy:        strings.TrimSpace(req.ActorEmail),
		CreatedAt:        &now,
		SequenceNo:       seq,
		Namespace:        ins.Namespace,
	}
	if err := datasource.DBFromCtx(ctx).Create(rb).Error; err != nil {
		return nil, err
	}

	for _, entity := range entities {
		mode := resetMode
		if m, ok := req.ResetModesByEntity[entity]; ok && strings.TrimSpace(m) != "" {
			mode = strings.TrimSpace(m)
		}
		_ = mode
		item := &blueprint.StageRollbackItem{
			ID:               uuid.NewString(),
			RollbackID:       rb.ID,
			BlueprintID:      ins.ID,
			Entity:           entity,
			FromStage:        fromStage,
			ToStage:          toStage,
			EntitySequenceNo: seq,
		}
		if err := datasource.DBFromCtx(ctx).Create(item).Error; err != nil {
			return nil, err
		}
		entityReset := mode
		entityResetDownstream := resetDownstream
		if entityReset == blueprint.ResetModeResetDownstream {
			entityResetDownstream = true
		}
		states = blueprint.ApplyRollbackToEntityStatesFull(
			states, ins.ID, ins.Namespace, stages,
			fromStage, toStage, rb.ID, []string{entity},
			entityReset, entityResetDownstream,
		)
	}

	if err := i.saveEntityStageStates(ctx, states); err != nil {
		return nil, err
	}

	items, _ := i.loadRollbackItems(ctx, rb.ID)
	rollbacks, _ := i.loadStageRollbacks(ctx, ins.ID, "", 0)
	stats := blueprint.AggregateRollbackStats(rollbacks, items, states, 3)
	return &blueprint.CreateStageRollbackResponse{
		Rollback:      rb,
		EntityStates:  states,
		RollbackStats: stats,
	}, nil
}

func (i *BlueprintServiceImpl) QueryStageRollbacks(ctx context.Context, req *blueprint.QueryStageRollbacksRequest) ([]*blueprint.StageRollback, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	if _, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace); err != nil {
		return nil, err
	}
	return i.loadStageRollbacks(ctx, req.BlueprintId, req.FromStage, req.Limit)
}

func (i *BlueprintServiceImpl) PatchStageParams(ctx context.Context, req *blueprint.PatchStageParamsRequest) (*blueprint.Blueprint, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	stage := strings.TrimSpace(req.Stage)
	entity := strings.TrimSpace(req.Entity)
	if stage == "" || entity == "" {
		return nil, exception.NewBadRequest("stage and entity are required")
	}
	if len(req.Params) == 0 {
		return nil, exception.NewBadRequest("params is required")
	}
	ins, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace)
	if err != nil {
		return nil, err
	}
	if ins.Status == blueprint.STATUS_CLOSED {
		return nil, exception.NewBadRequest("蓝图已关单")
	}
	contract := blueprint.ContractForScenario(ins.ScenarioName)
	actor := blueprint.ActorFromFields(req.ActorEmail, req.IsAdmin, nil)
	if err := blueprint.AuthorizeStageAction(ins, contract, stage, blueprint.StageActionPatchParams, actor); err != nil {
		return nil, err
	}
	st, err := i.loadEntityStageState(ctx, ins.ID, entity, stage)
	if err != nil {
		return nil, err
	}
	if st.Status != blueprint.EntityStageNeedsReverify {
		return nil, exception.NewBadRequest("仅 needs_reverify 状态可 PATCH stage-params（当前 %s）", st.Status)
	}
	allowed := blueprint.AllowedStageParamKeys(contract, stage)
	if err := blueprint.PatchPlanParams(ins, entity, stage, req.Params, allowed); err != nil {
		return nil, err
	}
	now := time.Now()
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *BlueprintServiceImpl) PatchStageDynamicEnv(ctx context.Context, req *blueprint.PatchStageDynamicEnvRequest) (*blueprint.Blueprint, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	stage := strings.TrimSpace(req.Stage)
	if stage == "" {
		return nil, exception.NewBadRequest("stage is required")
	}
	ins, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace)
	if err != nil {
		return nil, err
	}
	if ins.Status == blueprint.STATUS_CLOSED {
		return nil, exception.NewBadRequest("蓝图已关单")
	}
	contract := blueprint.ContractForScenario(ins.ScenarioName)
	actor := blueprint.ActorFromFields(req.ActorEmail, req.IsAdmin, nil)
	if err := blueprint.AuthorizeStageAction(ins, contract, stage, blueprint.StageActionPatchEnv, actor); err != nil {
		return nil, err
	}
	if err := blueprint.PatchStageEnvName(ins, stage, req.EnvName); err != nil {
		return nil, err
	}
	now := time.Now()
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *BlueprintServiceImpl) UnwindStageRollback(ctx context.Context, req *blueprint.UnwindStageRollbackRequest) (*blueprint.UnwindStageRollbackResponse, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	if len(req.Entities) == 0 {
		return nil, exception.NewBadRequest("entities is required")
	}
	ins, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace)
	if err != nil {
		return nil, err
	}
	rb, err := i.resolveActiveRollback(ctx, ins.ID, req.RollbackId)
	if err != nil {
		return nil, err
	}
	contract := blueprint.ContractForScenario(ins.ScenarioName)
	actor := blueprint.ActorFromFields(req.ActorEmail, req.IsAdmin, nil)
	if err := blueprint.AuthorizeStageAction(ins, contract, rb.FromStage, blueprint.StageActionRollbackUnwind, actor); err != nil {
		return nil, err
	}

	states, err := i.loadEntityStageStates(ctx, ins.ID)
	if err != nil {
		return nil, err
	}
	stages := ins.EffectiveStages()
	now := time.Now()
	unwound := make([]string, 0, len(req.Entities))
	for _, entity := range req.Entities {
		entity = strings.TrimSpace(entity)
		if entity == "" {
			continue
		}
		item, err := i.loadRollbackItem(ctx, rb.ID, entity)
		if err != nil {
			return nil, err
		}
		if item.UnwoundAt != nil || item.Revoked {
			continue
		}
		item.UnwoundAt = &now
		if err := datasource.DBFromCtx(ctx).Save(item).Error; err != nil {
			return nil, err
		}
		states = unwindEntityStates(states, entity, stages, rb.FromStage, rb.ToStage, rb.ID)
		unwound = append(unwound, entity)
	}
	if err := i.saveEntityStageStates(ctx, states); err != nil {
		return nil, err
	}
	return &blueprint.UnwindStageRollbackResponse{Entities: unwound}, nil
}

func (i *BlueprintServiceImpl) RevokeStageRollback(ctx context.Context, req *blueprint.RevokeStageRollbackRequest) (*blueprint.RevokeStageRollbackResponse, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" || strings.TrimSpace(req.RollbackId) == "" {
		return nil, exception.NewBadRequest("blueprint_id and rollback_id are required")
	}
	ins, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace)
	if err != nil {
		return nil, err
	}
	actor := blueprint.ActorFromFields(req.ActorEmail, req.IsAdmin, nil)
	if err := blueprint.RequireAdmin(actor, "仅平台管理员可撤销打回"); err != nil {
		return nil, err
	}
	rb := &blueprint.StageRollback{}
	if err := datasource.DBFromCtx(ctx).
		Where("id = ? AND blueprint_id = ?", req.RollbackId, ins.ID).
		First(rb).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("rollback %s not found", req.RollbackId)
		}
		return nil, err
	}
	if rb.RevokedAt != nil {
		return &blueprint.RevokeStageRollbackResponse{RollbackId: rb.ID}, nil
	}
	if rb.CreatedAt != nil && time.Since(*rb.CreatedAt) > 24*time.Hour {
		return nil, exception.NewBadRequest("打回超过 24 小时，不能撤销")
	}

	items, err := i.loadRollbackItems(ctx, rb.ID)
	if err != nil {
		return nil, err
	}
	states, err := i.loadEntityStageStates(ctx, ins.ID)
	if err != nil {
		return nil, err
	}
	stages := ins.EffectiveStages()
	now := time.Now()
	for _, item := range items {
		if item == nil || item.Revoked || item.UnwoundAt != nil {
			continue
		}
		item.Revoked = true
		item.UnwoundAt = &now
		if err := datasource.DBFromCtx(ctx).Save(item).Error; err != nil {
			return nil, err
		}
		states = unwindEntityStates(states, item.Entity, stages, rb.FromStage, rb.ToStage, rb.ID)
	}
	rb.RevokedAt = &now
	if err := datasource.DBFromCtx(ctx).Save(rb).Error; err != nil {
		return nil, err
	}
	if err := i.saveEntityStageStates(ctx, states); err != nil {
		return nil, err
	}
	return &blueprint.RevokeStageRollbackResponse{RollbackId: rb.ID}, nil
}

func (i *BlueprintServiceImpl) QueryStageRollbackMetrics(ctx context.Context, req *blueprint.QueryStageRollbackMetricsRequest) (*blueprint.StageRollbackMetricsResponse, error) {
	if req == nil {
		req = &blueprint.QueryStageRollbackMetricsRequest{}
	}
	db := datasource.DBFromCtx(ctx).Model(&blueprint.StageRollback{})
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		db = db.Where("namespace = ?", ns)
	}
	if fs := strings.TrimSpace(req.FromStage); fs != "" {
		db = db.Where("from_stage = ?", fs)
	}
	if ts := strings.TrimSpace(req.ToStage); ts != "" {
		db = db.Where("to_stage = ?", ts)
	}
	var rollbacks []*blueprint.StageRollback
	if err := db.Order("created_at DESC").Limit(500).Find(&rollbacks).Error; err != nil {
		return nil, err
	}
	groupBy := strings.TrimSpace(req.GroupBy)
	if groupBy == "" {
		groupBy = "from_stage"
	}
	buckets := map[string]int{}
	revoked := 0
	for _, rb := range rollbacks {
		if rb == nil {
			continue
		}
		if rb.RevokedAt != nil {
			revoked++
		}
		key := rb.FromStage
		switch groupBy {
		case "to_stage":
			key = rb.ToStage
		case "created_by":
			key = rb.CreatedBy
		}
		if key == "" {
			key = "(empty)"
		}
		buckets[key]++
	}
	items := make([]map[string]any, 0, len(buckets))
	for k, v := range buckets {
		items = append(items, map[string]any{"key": k, "count": v})
	}
	return &blueprint.StageRollbackMetricsResponse{
		Items: items,
		Summary: map[string]any{
			"total":   len(rollbacks),
			"revoked": revoked,
			"group_by": groupBy,
		},
	}, nil
}

func (i *BlueprintServiceImpl) nextRollbackSequence(ctx context.Context, blueprintID string) (int, error) {
	var maxSeq int
	err := datasource.DBFromCtx(ctx).Model(&blueprint.StageRollback{}).
		Where("blueprint_id = ?", blueprintID).
		Select("COALESCE(MAX(sequence_no), 0)").
		Scan(&maxSeq).Error
	return maxSeq + 1, err
}

func (i *BlueprintServiceImpl) loadStageRollbacks(ctx context.Context, blueprintID, fromStage string, limit int) ([]*blueprint.StageRollback, error) {
	q := datasource.DBFromCtx(ctx).Where("blueprint_id = ?", blueprintID)
	if fs := strings.TrimSpace(fromStage); fs != "" {
		q = q.Where("from_stage = ?", fs)
	}
	q = q.Order("sequence_no DESC, created_at DESC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	var items []*blueprint.StageRollback
	err := q.Find(&items).Error
	return items, err
}

func (i *BlueprintServiceImpl) loadRollbackItems(ctx context.Context, rollbackID string) ([]*blueprint.StageRollbackItem, error) {
	var items []*blueprint.StageRollbackItem
	err := datasource.DBFromCtx(ctx).Where("rollback_id = ?", rollbackID).Find(&items).Error
	return items, err
}

func (i *BlueprintServiceImpl) loadRollbackItem(ctx context.Context, rollbackID, entity string) (*blueprint.StageRollbackItem, error) {
	item := &blueprint.StageRollbackItem{}
	err := datasource.DBFromCtx(ctx).
		Where("rollback_id = ? AND entity = ?", rollbackID, entity).
		First(item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, exception.NewNotFound("rollback item %s not found", entity)
	}
	return item, err
}

func (i *BlueprintServiceImpl) resolveActiveRollback(ctx context.Context, blueprintID, rollbackID string) (*blueprint.StageRollback, error) {
	rb := &blueprint.StageRollback{}
	q := datasource.DBFromCtx(ctx).Where("blueprint_id = ? AND revoked_at IS NULL", blueprintID)
	if id := strings.TrimSpace(rollbackID); id != "" {
		q = q.Where("id = ?", id)
	} else {
		q = q.Order("sequence_no DESC").Limit(1)
	}
	if err := q.First(rb).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("active rollback not found")
		}
		return nil, err
	}
	return rb, nil
}

func (i *BlueprintServiceImpl) hydrateRollbackSummary(ctx context.Context, ins *blueprint.Blueprint) error {
	if ins == nil {
		return nil
	}
	rollbacks, err := i.loadStageRollbacks(ctx, ins.ID, "", 0)
	if err != nil {
		return err
	}
	var allItems []*blueprint.StageRollbackItem
	for _, rb := range rollbacks {
		if rb == nil {
			continue
		}
		items, err := i.loadRollbackItems(ctx, rb.ID)
		if err != nil {
			return err
		}
		allItems = append(allItems, items...)
	}
	ins.RollbackStats = blueprint.AggregateRollbackStats(rollbacks, allItems, ins.EntityStageStates, 3)
	ins.ActiveRollbacksSummary = blueprint.BuildActiveRollbacksSummary(rollbacks)
	return nil
}

func unwindEntityStates(states []*blueprint.EntityStageState, entity string, stages []string, fromStage, toStage, rollbackID string) []*blueprint.EntityStageState {
	byKey := map[string]*blueprint.EntityStageState{}
	for _, st := range states {
		if st != nil {
			byKey[st.Entity+"@"+st.Stage] = st
		}
	}
	now := time.Now()
	fromAndDown := blueprint.StagesFromInclusive(fromStage, stages)
	for _, stage := range fromAndDown {
		st := byKey[entity+"@"+stage]
		if st == nil {
			continue
		}
		if st.LastRollbackID != rollbackID && stage != toStage {
			continue
		}
		st.UpdateAt = &now
		if stage == toStage {
			if st.LastSuccessRunID != "" {
				st.Status = blueprint.EntityStagePassed
			} else {
				st.Status = blueprint.EntityStageNotStarted
			}
			if st.LastRollbackID == rollbackID && st.RollbackCount > 0 {
				st.RollbackCount--
			}
			if st.LastRollbackID == rollbackID {
				st.LastRollbackID = ""
			}
			continue
		}
		if st.Status == blueprint.EntityStageRolledBack {
			st.Status = blueprint.EntityStageNotStarted
			if st.LastRollbackID == rollbackID {
				st.LastRollbackID = ""
			}
		}
	}
	return states
}

func summarizeMarkdown(md string, max int) string {
	s := strings.TrimSpace(md)
	s = strings.ReplaceAll(s, "\n", " ")
	if max > 0 && len(s) > max {
		return s[:max]
	}
	return s
}
