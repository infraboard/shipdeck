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

func (i *BlueprintServiceImpl) ListEntityStageStates(ctx context.Context, req *blueprint.ListEntityStageStatesRequest) ([]*blueprint.EntityStageState, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	if _, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace); err != nil {
		return nil, err
	}
	return i.loadEntityStageStates(ctx, req.BlueprintId)
}

func (i *BlueprintServiceImpl) CompleteEntityStage(ctx context.Context, req *blueprint.CompleteEntityStageRequest) (*blueprint.CompleteEntityStageResponse, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	entity := strings.TrimSpace(req.Entity)
	stage := strings.TrimSpace(req.Stage)
	if entity == "" || stage == "" {
		return nil, exception.NewBadRequest("entity and stage are required")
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
	if err := blueprint.AuthorizeStageAction(ins, contract, stage, blueprint.StageActionConfirmComplete, actor); err != nil {
		return nil, err
	}

	st, err := i.loadEntityStageState(ctx, ins.ID, entity, stage)
	if err != nil {
		return nil, err
	}
	if st.Status != blueprint.EntityStageAwaitingConfirm {
		return nil, exception.NewBadRequest("阶段「%s」当前状态为 %s，不能确认完成", blueprint.StageTitle(stage), st.Status)
	}
	now := time.Now()
	st.Status = blueprint.EntityStagePassed
	st.ConfirmedBy = strings.TrimSpace(req.ActorEmail)
	st.ConfirmedAt = &now
	st.UpdateAt = &now
	doc := strings.TrimSpace(req.CompletionDoc)
	if doc == "" {
		doc = strings.TrimSpace(req.HandoffNote)
	}
	st.CompletionDoc = doc
	links := req.CompletionLinks
	if len(links) == 0 && strings.TrimSpace(req.HandoffURL) != "" {
		links = []blueprint.CompletionLink{{URL: strings.TrimSpace(req.HandoffURL)}}
	}
	st.CompletionLinks = links

	if err := i.saveEntityStageState(ctx, st); err != nil {
		return nil, err
	}
	return &blueprint.CompleteEntityStageResponse{State: st}, nil
}

func (i *BlueprintServiceImpl) loadEntityStageStates(ctx context.Context, blueprintID string) ([]*blueprint.EntityStageState, error) {
	var items []*blueprint.EntityStageState
	err := datasource.DBFromCtx(ctx).
		Where("blueprint_id = ?", strings.TrimSpace(blueprintID)).
		Order("entity ASC, stage ASC").
		Find(&items).Error
	return items, err
}

func (i *BlueprintServiceImpl) loadEntityStageState(ctx context.Context, blueprintID, entity, stage string) (*blueprint.EntityStageState, error) {
	st := &blueprint.EntityStageState{}
	err := datasource.DBFromCtx(ctx).
		Where("blueprint_id = ? AND entity = ? AND stage = ?", blueprintID, entity, stage).
		First(st).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("entity stage %s@%s not found", entity, stage)
		}
		return nil, err
	}
	return st, nil
}

func (i *BlueprintServiceImpl) saveEntityStageState(ctx context.Context, st *blueprint.EntityStageState) error {
	if st == nil {
		return nil
	}
	db := datasource.DBFromCtx(ctx)
	existing := &blueprint.EntityStageState{}
	err := db.Where("blueprint_id = ? AND entity = ? AND stage = ?", st.BlueprintID, st.Entity, st.Stage).
		First(existing).Error
	if err == gorm.ErrRecordNotFound {
		if strings.TrimSpace(st.ID) == "" {
			st.ID = uuid.NewString()
		}
		return db.Create(st).Error
	}
	if err != nil {
		return err
	}
	st.ID = existing.ID
	return db.Save(st).Error
}

func (i *BlueprintServiceImpl) saveEntityStageStates(ctx context.Context, states []*blueprint.EntityStageState) error {
	for _, st := range states {
		if st == nil {
			continue
		}
		if err := i.saveEntityStageState(ctx, st); err != nil {
			return err
		}
	}
	return nil
}

func (i *BlueprintServiceImpl) hydrateEntityStageStates(ctx context.Context, ins *blueprint.Blueprint) error {
	if ins == nil {
		return nil
	}
	states, err := i.loadEntityStageStates(ctx, ins.ID)
	if err != nil {
		return err
	}
	ins.EntityStageStates = states
	return nil
}
