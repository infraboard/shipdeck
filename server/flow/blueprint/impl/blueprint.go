package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/blueprint"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *BlueprintServiceImpl) CreateBlueprint(ctx context.Context, req *blueprint.CreateBlueprintRequest) (*blueprint.Blueprint, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	blueprint.ApplyBlueprintSpecDefaultsForCreate(&req.BlueprintSpec)
	if strings.TrimSpace(req.Name) == "" {
		return nil, exception.NewBadRequest("name is required")
	}
	if strings.TrimSpace(req.ScenarioName) == "" {
		req.ScenarioName = blueprint.ScenarioMultiApp
	}

	plans, err := blueprint.ExpandScenarioPlans(req.Namespace, req.ScenarioName, req.InputParams)
	if err != nil {
		return nil, err
	}
	if len(plans) == 0 {
		return nil, exception.NewBadRequest("未能展开任何流水线计划，请检查 input_params.apps / stages")
	}
	if err := i.validatePlanTemplates(ctx, req.Namespace, req.ScenarioName, plans); err != nil {
		return nil, err
	}
	contract := blueprint.ContractForScenario(req.ScenarioName)
	if err := blueprint.ValidateStageOwnerAssignments(ctx, req.Namespace, contract, req.InputParams, nil); err != nil {
		return nil, err
	}
	req.PipelinePlans = plans

	now := time.Now()
	ins := &blueprint.Blueprint{
		ID:            uuid.NewString(),
		Creator:       strings.TrimSpace(req.Creator),
		CreateAt:      &now,
		UpdateAt:      &now,
		BlueprintSpec: req.BlueprintSpec,
	}
	ins.Status = blueprint.STATUS_DRAFT
	ins.DeriveOutcomeTitle()

	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeBlueprintCreated).
		SetResourceKind(event.ResourceKindBlueprint).
		SetResourceName(ins.Name).
		SetMessage("创建蓝图").
		SetLabel(event.LabelBlueprintID, ins.ID))

	return ins, nil
}

func (i *BlueprintServiceImpl) QueryBlueprint(ctx context.Context, req *blueprint.QueryBlueprintRequest) (*types.Set[*blueprint.Blueprint], error) {
	if req == nil {
		req = blueprint.NewQueryBlueprintRequest()
	}
	if req.PageRequest == nil {
		req.PageRequest = blueprint.NewQueryBlueprintRequest().PageRequest
	}
	if ns := strings.TrimSpace(req.Namespace); ns == "" {
		req.Namespace = namespace.DEFAULT_NS_NAME
	}

	set := types.New[*blueprint.Blueprint]()
	query := datasource.DBFromCtx(ctx).Model(&blueprint.Blueprint{})
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if len(req.Status) > 0 {
		query = query.Where("status IN ?", req.Status)
	}
	if len(req.ScenarioName) > 0 {
		query = query.Where("scenario_name IN ?", req.ScenarioName)
	}
	if cat := strings.TrimSpace(req.Catalog); cat != "" {
		query = query.Where("catalog = ?", cat)
	}
	if len(req.Outcome) > 0 {
		query = query.Where("outcome IN ?", req.Outcome)
	}
	if kw := strings.TrimSpace(req.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR description LIKE ?", like, like)
	}
	dialect := datasource.DBFromCtx(ctx).Dialector.Name()
	if pub := strings.TrimSpace(req.PublishType); pub != "" {
		switch dialect {
		case "postgres":
			query = query.Where("input_params->>'publish_type' = ?", pub)
		default:
			query = query.Where("CAST(input_params AS CHAR) LIKE ?", "%\"publish_type\":\""+pub+"\"%")
		}
	}
	if tpl := strings.TrimSpace(req.PipelineTemplateID); tpl != "" {
		switch dialect {
		case "postgres":
			query = query.Where("pipeline_plans::text LIKE ?", "%"+tpl+"%")
		default:
			query = query.Where("CAST(pipeline_plans AS CHAR) LIKE ?", "%"+tpl+"%")
		}
	}
	if appID := strings.TrimSpace(req.AppId); appID != "" {
		switch dialect {
		case "postgres":
			query = query.Where("input_params::text LIKE ?", "%"+appID+"%")
		default:
			query = query.Where("CAST(input_params AS CHAR) LIKE ?", "%"+appID+"%")
		}
	}
	if appType := strings.TrimSpace(req.AppType); appType != "" {
		switch dialect {
		case "postgres":
			query = query.Where("input_params::text LIKE ?", "%\"app_type\":\""+appType+"\"%")
		default:
			query = query.Where("CAST(input_params AS CHAR) LIKE ?", "%\"app_type\":\""+appType+"\"%")
		}
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	q := query.Order("create_at DESC")
	if !req.SkipPage {
		q = q.Offset(int(req.ComputeOffset())).Limit(int(req.PageSize))
	}
	if err := q.Find(&set.Items).Error; err != nil {
		return nil, err
	}
	for _, item := range set.Items {
		if item == nil {
			continue
		}
		item.DeriveOutcomeTitle()
		if req.WithRefPipelineTasks {
			_ = i.hydrateRefPipelineTasks(ctx, item)
		}
	}
	return set, nil
}

func (i *BlueprintServiceImpl) DescribeBlueprint(ctx context.Context, req *blueprint.DescribeBlueprintRequest) (*blueprint.Blueprint, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	ins, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace)
	if err != nil {
		return nil, err
	}
	ins.DeriveOutcomeTitle()
	if req.WithRefPipelineTasks {
		if err := i.hydrateRefPipelineTasks(ctx, ins); err != nil {
			return nil, err
		}
	}
	if req.WithEntityStageStates {
		if err := i.hydrateEntityStageStates(ctx, ins); err != nil {
			return nil, err
		}
		if err := i.hydrateRollbackSummary(ctx, ins); err != nil {
			return nil, err
		}
	}
	return ins, nil
}

func (i *BlueprintServiceImpl) UpdateBlueprint(ctx context.Context, req *blueprint.UpdateBlueprintRequest) (*blueprint.Blueprint, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	old, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace)
	if err != nil {
		return nil, err
	}
	if old.Status == blueprint.STATUS_CLOSED {
		return nil, exception.NewBadRequest("蓝图已关单，不能更新")
	}

	if err := i.hydrateRefPipelineTasks(ctx, old); err != nil {
		return nil, err
	}
	started := blueprint.StartedPlanKeysFromRefs(old.RefPipelineTasks)
	contract := blueprint.ContractForScenario(old.ScenarioName)
	actor := blueprint.ActorFromFields(req.ActorEmail, req.IsAdmin, nil)

	if name := strings.TrimSpace(req.Name); name != "" {
		old.Name = name
	}
	if req.Description != "" {
		old.Description = req.Description
	}
	if req.Labels != nil {
		old.Labels = req.Labels
	}

	var nextPlans []*pipeline.RunPipelineRequest
	oldInput := old.InputParams
	switch {
	case req.InputParams != nil:
		if err := blueprint.ValidateStageOwnerAssignments(ctx, old.Namespace, contract, req.InputParams, nil); err != nil {
			return nil, err
		}
		for _, st := range blueprint.DiffTouchedStages(contract, oldInput, req.InputParams) {
			if err := blueprint.AuthorizeStageAction(old, contract, st, blueprint.StageActionEditBlueprint, actor); err != nil {
				return nil, err
			}
		}
		old.InputParams = req.InputParams
		blueprint.ApplyBlueprintSpecDefaultsForCreate(&old.BlueprintSpec)
		plans, err := blueprint.ExpandScenarioPlans(old.Namespace, old.ScenarioName, old.InputParams)
		if err != nil {
			return nil, err
		}
		if err := i.validatePlanTemplates(ctx, old.Namespace, old.ScenarioName, plans); err != nil {
			return nil, err
		}
		nextPlans = plans
	case req.PipelinePlans != nil:
		for _, st := range blueprint.DiffTouchedStages(contract, oldInput, oldInput) {
			if err := blueprint.AuthorizeStageAction(old, contract, st, blueprint.StageActionEditBlueprint, actor); err != nil {
				return nil, err
			}
		}
		if err := i.validatePlanTemplates(ctx, old.Namespace, old.ScenarioName, req.PipelinePlans); err != nil {
			return nil, err
		}
		nextPlans = req.PipelinePlans
	default:
		nextPlans = old.PipelinePlans
	}

	merged, err := blueprint.ApplyBlueprintImmutability(old.PipelinePlans, nextPlans, started, contract)
	if err != nil {
		return nil, err
	}
	old.PipelinePlans = merged
	now := time.Now()
	old.UpdateAt = &now
	old.DeriveOutcomeTitle()

	if err := datasource.DBFromCtx(ctx).Save(old).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(old.Namespace).
		SetType(event.TypeBlueprintUpdated).
		SetResourceKind(event.ResourceKindBlueprint).
		SetResourceName(old.Name).
		SetMessage("更新蓝图").
		SetLabel(event.LabelBlueprintID, old.ID))

	return old, nil
}

func (i *BlueprintServiceImpl) CloseBlueprint(ctx context.Context, req *blueprint.CloseBlueprintRequest) (*blueprint.Blueprint, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	ins, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace)
	if err != nil {
		return nil, err
	}
	if ins.Status == blueprint.STATUS_CLOSED {
		ins.DeriveOutcomeTitle()
		return ins, nil
	}
	if err := i.hydrateRefPipelineTasks(ctx, ins); err != nil {
		return nil, err
	}
	states, err := i.loadEntityStageStates(ctx, ins.ID)
	if err != nil {
		return nil, err
	}
	i.cancelInflightPipelines(ctx, ins.RefPipelineTasks, "blueprint closed")

	// 关单前再取一次，纳入刚取消的状态
	if err := i.hydrateRefPipelineTasks(ctx, ins); err != nil {
		return nil, err
	}
	outcome := blueprint.ResolveOutcomeOnClose(ins, states)
	now := time.Now()
	ins.Status = blueprint.STATUS_CLOSED
	ins.Outcome = outcome
	ins.CloseNote = strings.TrimSpace(req.CloseNote)
	ins.CloseReason = strings.TrimSpace(req.Reason)
	ins.CloseAt = &now
	ins.UpdateAt = &now
	ins.Stats = blueprint.AggregateRunStats(ins.RefPipelineTasks)
	ins.DeriveOutcomeTitle()

	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeBlueprintClosed).
		SetResourceKind(event.ResourceKindBlueprint).
		SetResourceName(ins.Name).
		SetMessage(fmt.Sprintf("关单 outcome=%s", outcome)).
		SetLabel(event.LabelBlueprintID, ins.ID))

	return ins, nil
}

func (i *BlueprintServiceImpl) RunBlueprintPipeline(ctx context.Context, req *blueprint.RunBlueprintPipelineRequest) (*pipeline.PipelineTask, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	planKey := strings.TrimSpace(req.PlanKey)
	if planKey == "" {
		return nil, exception.NewBadRequest("plan_key is required")
	}
	ins, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace)
	if err != nil {
		return nil, err
	}
	if ins.Status == blueprint.STATUS_CLOSED {
		return nil, exception.NewBadRequest("蓝图已关单，不能执行计划")
	}
	if err := i.hydrateRefPipelineTasks(ctx, ins); err != nil {
		return nil, err
	}
	if err := i.hydrateEntityStageStates(ctx, ins); err != nil {
		return nil, err
	}
	if gate := blueprint.ValidateStageGate(ins, planKey); gate.Blocked {
		return nil, exception.NewBadRequest("%s", gate.Reason)
	}
	runReq, err := blueprint.BuildPlanRunRequest(ins, planKey, req.ParamOverrides)
	if err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	runReq.TriggerSource = pipeline.TRIGGER_SOURCE_BLUEPRINT
	runReq.TriggerRefId = ins.ID
	pt, err := pipeline.GetService().RunPipeline(ctx, runReq)
	if err != nil {
		return nil, pipeline.AnnotateBusyConflict(err)
	}

	entity, stage := "", ""
	admission := false
	if runReq.Labels != nil {
		entity = strings.TrimSpace(runReq.Labels[blueprint.LabelBlueprintEntity])
		stage = strings.TrimSpace(runReq.Labels[blueprint.LabelBlueprintStage])
		admission = strings.TrimSpace(runReq.Labels[blueprint.LabelBlueprintPlanRole]) == blueprint.PlanRoleAdmission ||
			blueprint.IsAdmissionPlanKey(planKey)
	}
	if entity != "" && stage != "" {
		states := ins.EntityStageStates
		states, _ = blueprint.MarkEntityStageRunning(states, ins.ID, entity, stage, planKey, ins.Namespace, admission)
		if pt != nil {
			for _, st := range states {
				if st != nil && st.Entity == entity && st.Stage == stage {
					if admission {
						st.AdmissionRunID = pt.Id
					} else {
						st.ActiveRunID = pt.Id
					}
				}
			}
		}
		_ = i.saveEntityStageStates(ctx, states)
	}

	// 首次 Run → running
	if ins.Status == blueprint.STATUS_DRAFT || ins.Status == "" {
		ins.Status = blueprint.STATUS_RUNNING
		now := time.Now()
		ins.UpdateAt = &now
		_ = datasource.DBFromCtx(ctx).Model(ins).Update("status", ins.Status).Error
	}

	evtMsg := fmt.Sprintf("执行计划 %s", planKey)
	if pipeline.IsAdmissionWaiting(pt) {
		evtMsg = fmt.Sprintf("执行计划 %s：等待资源组", planKey)
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeBlueprintPipelineRun).
		SetResourceKind(event.ResourceKindBlueprint).
		SetResourceName(ins.Name).
		SetMessage(evtMsg).
		SetLabel(event.LabelBlueprintID, ins.ID).
		SetLabel(event.LabelPipelineTaskID, pt.Id))

	return pt, nil
}

func (i *BlueprintServiceImpl) PreviewBlueprintPlanRun(ctx context.Context, req *blueprint.PreviewBlueprintPlanRunRequest) (*blueprint.PlanRunPreview, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	if strings.TrimSpace(req.PlanKey) == "" {
		return nil, exception.NewBadRequest("plan_key is required")
	}
	ins, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace)
	if err != nil {
		return nil, err
	}
	if err := i.hydrateRefPipelineTasks(ctx, ins); err != nil {
		return nil, err
	}
	if err := i.hydrateEntityStageStates(ctx, ins); err != nil {
		return nil, err
	}
	return blueprint.BuildPlanRunPreview(ins, req.PlanKey)
}

func (i *BlueprintServiceImpl) ComputeBlueprintStatus(ctx context.Context, req *blueprint.ComputeBlueprintStatusRequest) (*blueprint.Blueprint, error) {
	if req == nil || strings.TrimSpace(req.BlueprintId) == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	ins, err := i.loadBlueprint(ctx, req.BlueprintId, req.Namespace)
	if err != nil {
		return nil, err
	}
	if err := i.hydrateRefPipelineTasks(ctx, ins); err != nil {
		return nil, err
	}
	blueprint.ApplyTerminalEventToBlueprint(ins, ins.RefPipelineTasks)
	now := time.Now()
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Model(ins).Updates(map[string]any{
		"status":    ins.Status,
		"stats":     ins.Stats,
		"update_at": now,
	}).Error; err != nil {
		return nil, err
	}
	ins.DeriveOutcomeTitle()
	return ins, nil
}

func (i *BlueprintServiceImpl) ListScenarios(ctx context.Context) ([]*blueprint.ScenarioInfo, error) {
	_ = ctx
	return blueprint.BuiltinScenarios(), nil
}

func (i *BlueprintServiceImpl) PreviewPlans(ctx context.Context, req *blueprint.PreviewBlueprintPlansRequest) (*blueprint.PreviewBlueprintPlansResponse, error) {
	_ = ctx
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	scenario := strings.TrimSpace(req.ScenarioName)
	if scenario == "" {
		scenario = blueprint.ScenarioMultiApp
	}
	return blueprint.PreviewBlueprintPlans(scenario, req.InputParams)
}

func (i *BlueprintServiceImpl) ValidateBlueprintTemplate(ctx context.Context, req *blueprint.ValidateBlueprintTemplateRequest) error {
	if req == nil {
		return exception.NewBadRequest("request is required")
	}
	scenario := strings.TrimSpace(req.ScenarioName)
	if scenario == "" {
		scenario = blueprint.ScenarioMultiApp
	}
	tplID := strings.TrimSpace(req.TemplateId)
	if tplID == "" {
		return exception.NewBadRequest("template_id is required")
	}
	tpl, err := template.GetService().DescribeTemplate(ctx, &template.DescribeTemplateRequest{
		Id:        tplID,
		Namespace: strings.TrimSpace(req.Namespace),
	})
	if err != nil {
		return err
	}
	if err := blueprint.ValidateBlueprintTemplateDryRun(scenario, tpl.BlueprintScenarios); err != nil {
		return exception.NewBadRequest("%s", err.Error())
	}
	return nil
}

func (i *BlueprintServiceImpl) loadBlueprint(ctx context.Context, id, ns string) (*blueprint.Blueprint, error) {
	id = strings.TrimSpace(id)
	ns = strings.TrimSpace(ns)
	if id == "" {
		return nil, exception.NewBadRequest("blueprint_id is required")
	}
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	ins := &blueprint.Blueprint{}
	query := datasource.DBFromCtx(ctx).Where("id = ? AND namespace = ?", id, ns)
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("blueprint %s not found", id)
		}
		return nil, err
	}
	return ins, nil
}

func (i *BlueprintServiceImpl) hydrateRefPipelineTasks(ctx context.Context, ins *blueprint.Blueprint) error {
	if ins == nil {
		return nil
	}
	q := pipeline.NewQueryPipelineTaskRequest()
	q.SkipPage = true
	q.RefBlueprintId = ins.ID
	q.Namespace = ins.Namespace
	set, err := pipeline.GetService().QueryPipelineTask(ctx, q)
	if err != nil {
		return err
	}
	ins.RefPipelineTasks = set.Items
	return nil
}

func (i *BlueprintServiceImpl) validatePlanTemplates(ctx context.Context, ns, scenario string, plans []*pipeline.RunPipelineRequest) error {
	seen := map[string]struct{}{}
	for _, p := range plans {
		if p == nil {
			continue
		}
		tid := strings.TrimSpace(p.TemplateId)
		if tid == "" {
			return exception.NewBadRequest("计划 %s 缺少 template_id", blueprint.PlanKeyFromRunRequest(p))
		}
		if _, ok := seen[tid]; ok {
			continue
		}
		seen[tid] = struct{}{}
		tpl, err := template.GetService().DescribeTemplate(ctx, &template.DescribeTemplateRequest{
			Id:        tid,
			Namespace: ns,
		})
		if err != nil {
			return exception.NewBadRequest("模板 %s 不可用: %s", tid, err.Error())
		}
		if err := blueprint.ValidateBlueprintTemplateDryRun(scenario, tpl.BlueprintScenarios); err != nil {
			return exception.NewBadRequest("模板 %s: %s", tid, err.Error())
		}
	}
	return nil
}

// cancelInflightPipelines 关单时取消未终态流水线。
func (i *BlueprintServiceImpl) cancelInflightPipelines(ctx context.Context, refs []*pipeline.PipelineTask, reason string) {
	for _, p := range refs {
		if p == nil || p.IsComplete() {
			continue
		}
		if _, err := pipeline.GetService().CancelPipeline(ctx, &pipeline.CancelPipelineRequest{
			PipelineTaskId: p.Id,
			Namespace:      p.Namespace,
			Reason:         reason,
		}); err != nil {
			i.log.Warn().Err(err).Str("pipeline_task_id", p.Id).Msg("cancel inflight pipeline failed")
		}
	}
}

func (i *BlueprintServiceImpl) onPipelineTerminal(ctx context.Context, ev blueprint.PipelineTerminalEvent) error {
	if strings.TrimSpace(ev.BlueprintID) == "" {
		return nil
	}
	ns := strings.TrimSpace(ev.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	ins, err := i.loadBlueprint(ctx, ev.BlueprintID, ns)
	if err != nil {
		return err
	}
	if err := i.hydrateRefPipelineTasks(ctx, ins); err != nil {
		return err
	}
	states, err := i.loadEntityStageStates(ctx, ins.ID)
	if err != nil {
		return err
	}
	manual := blueprint.CompletionManual(blueprint.ContractForScenario(ins.ScenarioName))
	var pt *pipeline.PipelineTask
	for _, r := range ins.RefPipelineTasks {
		if r != nil && r.Id == ev.PipelineTaskID {
			pt = r
			break
		}
	}
	if pt == nil {
		pt, _ = pipeline.GetService().DescribePipelineTask(ctx, &pipeline.DescribePipelineTask{
			PipelineTaskId: ev.PipelineTaskID,
			Namespace:      ns,
		})
	}
	if pt != nil {
		var changed bool
		states, changed = blueprint.SyncEntityStageStateFromRun(states, pt, ins.ID, manual)
		if changed {
			if err := i.saveEntityStageStates(ctx, states); err != nil {
				return err
			}
		}
	}
	blueprint.ApplyTerminalEventToBlueprint(ins, ins.RefPipelineTasks)
	now := time.Now()
	return datasource.DBFromCtx(ctx).Model(ins).Updates(map[string]any{
		"status":    ins.Status,
		"stats":     ins.Stats,
		"update_at": now,
	}).Error
}
