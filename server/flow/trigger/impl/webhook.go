package impl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/flow/trigger"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"gorm.io/gorm"
)

func (i *TriggerServiceImpl) HandleWebhook(ctx context.Context, req *trigger.HandleWebhookRequest) (*trigger.HandleWebhookResponse, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request required")
	}
	if err := req.Provider.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	if err := trigger.VerifyWebhookSecret(i.WebhookSecret, http.Header(req.Headers), req.Body, i.AllowInsecureWebhook); err != nil {
		return nil, err
	}
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	extractor, ok := i.extractors[req.Provider]
	if !ok {
		return nil, exception.NewBadRequest("unsupported provider %s", req.Provider)
	}
	ev, err := extractor.Extract(ctx, req.Headers, req.Body)
	if err != nil {
		return nil, exception.NewBadRequest("extract event: %s", err)
	}
	if strings.TrimSpace(ev.AppId) == "" {
		ev.AppId = strings.TrimSpace(req.AppId)
	}
	if err := i.resolveAppFromRepoPath(ctx, ns, ev); err != nil {
		return nil, err
	}

	baseIdem := buildIdempotencyKey(req.Provider, ev, req.Body)
	if existed, err := i.findByIdempotency(ctx, baseIdem); err != nil {
		return nil, err
	} else if existed != nil {
		return i.handleExistingWebhookDelivery(ctx, baseIdem, existed)
	}

	policies, err := i.listEnabledPolicies(ctx, ns, req.Provider)
	if err != nil {
		rec := i.newWebhookRecord(ns, ev, baseIdem)
		rec.Status = trigger.TRIGGER_RECORD_STATUS_FAILED
		rec.Message = err.Error()
		_ = datasource.DBFromCtx(ctx).Create(rec).Error
		return &trigger.HandleWebhookResponse{Record: rec, Records: []*trigger.TriggerRecord{rec}}, err
	}

	hitServices, err := i.resolveHitServices(ctx, ns, ev)
	if err != nil {
		rec := i.newWebhookRecord(ns, ev, baseIdem)
		rec.Status = trigger.TRIGGER_RECORD_STATUS_FAILED
		rec.Message = err.Error()
		_ = datasource.DBFromCtx(ctx).Create(rec).Error
		return &trigger.HandleWebhookResponse{Record: rec, Records: []*trigger.TriggerRecord{rec}}, err
	}
	if len(hitServices) == 0 {
		rec := i.newWebhookRecord(ns, ev, baseIdem)
		rec.Status = trigger.TRIGGER_RECORD_STATUS_UNMATCHED
		if len(ev.ChangedPaths) == 0 {
			rec.Message = "no changed_paths; cannot resolve services for policy match"
		} else if strings.TrimSpace(ev.AppId) == "" {
			rec.Message = "application not resolved; cannot match service policies"
		} else {
			rec.Message = "no AppService.Path matched changed_paths"
		}
		_ = datasource.DBFromCtx(ctx).Create(rec).Error
		recordTriggerRecordEvent(ctx, event.TypeTriggerRecordUnmatched, "触发未匹配策略", rec)
		return &trigger.HandleWebhookResponse{Record: rec, Records: []*trigger.TriggerRecord{rec}, Matched: false}, nil
	}

	records := make([]*trigger.TriggerRecord, 0, len(hitServices))
	matched := false
	for _, svc := range hitServices {
		evUnit := *ev
		trigger.ApplyServiceToEvent(&evUnit, svc)
		pol := trigger.SelectFirstMatchedPolicy(policies, &evUnit)
		if pol == nil {
			continue
		}
		idem := baseIdem + ":svc:" + strings.TrimSpace(svc.ID)
		rec := i.newWebhookRecord(ns, &evUnit, idem)
		if err := datasource.DBFromCtx(ctx).Create(rec).Error; err != nil {
			if existed, e2 := i.findByIdempotency(ctx, idem); e2 == nil && existed != nil {
				records = append(records, existed)
				if existed.MatchPolicyId != "" && existed.Status != trigger.TRIGGER_RECORD_STATUS_UNMATCHED {
					matched = true
				}
				continue
			}
			return &trigger.HandleWebhookResponse{Record: firstRecord(records), Records: records, Matched: matched}, err
		}
		if err := i.dispatchPipeline(ctx, rec, pol, trigger.DefaultEventParams(&evUnit), nil, nil); err != nil {
			rec.Status = trigger.TRIGGER_RECORD_STATUS_FAILED
			rec.Message = err.Error()
			_ = datasource.DBFromCtx(ctx).Save(rec).Error
			recordTriggerRecordEvent(ctx, event.TypeTriggerRecordFailed, "触发派发失败", rec)
			records = append(records, rec)
			matched = true
			continue
		}
		records = append(records, rec)
		matched = true
	}

	if len(records) == 0 {
		rec := i.newWebhookRecord(ns, ev, baseIdem)
		rec.Status = trigger.TRIGGER_RECORD_STATUS_UNMATCHED
		rec.Message = fmt.Sprintf("no matching policy (hit %d service(s) by path)", len(hitServices))
		_ = datasource.DBFromCtx(ctx).Create(rec).Error
		recordTriggerRecordEvent(ctx, event.TypeTriggerRecordUnmatched, "触发未匹配策略", rec)
		return &trigger.HandleWebhookResponse{Record: rec, Records: []*trigger.TriggerRecord{rec}, Matched: false}, nil
	}

	// base 键占位，便于同事件重投短路
	if records[0].IdempotencyKey != baseIdem {
		marker := i.newWebhookRecord(ns, ev, baseIdem)
		marker.Status = trigger.TRIGGER_RECORD_STATUS_DISPATCHED
		marker.Message = fmt.Sprintf("fan-out %d record(s)", len(records))
		marker.MatchPolicyId = records[0].MatchPolicyId
		marker.PipelineTaskId = records[0].PipelineTaskId
		marker.PipelineTemplateID = records[0].PipelineTemplateID
		_ = datasource.DBFromCtx(ctx).Create(marker).Error
	}

	return &trigger.HandleWebhookResponse{Record: records[0], Records: records, Matched: matched}, nil
}

func firstRecord(records []*trigger.TriggerRecord) *trigger.TriggerRecord {
	if len(records) == 0 {
		return nil
	}
	return records[0]
}

func (i *TriggerServiceImpl) handleExistingWebhookDelivery(ctx context.Context, baseIdem string, existed *trigger.TriggerRecord) (*trigger.HandleWebhookResponse, error) {
	siblings, _ := i.listByIdempotencyPrefix(ctx, baseIdem)
	if len(siblings) == 0 {
		siblings = []*trigger.TriggerRecord{existed}
	}
	retryable := make([]*trigger.TriggerRecord, 0)
	for _, r := range siblings {
		if r == nil || (r.IdempotencyKey == baseIdem && strings.HasPrefix(r.Message, "fan-out ")) {
			continue // marker
		}
		if trigger.RecordCanRetry(r.Status) {
			retryable = append(retryable, r)
		}
	}
	if len(retryable) == 0 {
		out := filterFanoutMarker(siblings, baseIdem)
		matched := false
		for _, r := range out {
			if r.MatchPolicyId != "" && r.Status != trigger.TRIGGER_RECORD_STATUS_UNMATCHED {
				matched = true
				break
			}
		}
		return &trigger.HandleWebhookResponse{Record: firstRecord(out), Records: out, Matched: matched}, nil
	}
	out := make([]*trigger.TriggerRecord, 0, len(retryable))
	matched := false
	var lastErr error
	for _, r := range retryable {
		rec, err := i.retryTriggerRecordLocked(ctx, r)
		if err != nil {
			lastErr = err
		}
		if rec != nil {
			out = append(out, rec)
			if rec.MatchPolicyId != "" && rec.Status != trigger.TRIGGER_RECORD_STATUS_UNMATCHED {
				matched = true
			}
		}
	}
	return &trigger.HandleWebhookResponse{Record: firstRecord(out), Records: out, Matched: matched}, lastErr
}

func filterFanoutMarker(recs []*trigger.TriggerRecord, baseIdem string) []*trigger.TriggerRecord {
	out := make([]*trigger.TriggerRecord, 0, len(recs))
	for _, r := range recs {
		if r == nil {
			continue
		}
		if r.IdempotencyKey == baseIdem && strings.HasPrefix(strings.TrimSpace(r.Message), "fan-out ") {
			continue
		}
		out = append(out, r)
	}
	if len(out) == 0 {
		return recs
	}
	return out
}

func (i *TriggerServiceImpl) newWebhookRecord(ns string, ev *trigger.ExtractedEvent, idem string) *trigger.TriggerRecord {
	rec := &trigger.TriggerRecord{
		ID:              uuid.NewString(),
		Name:            fmt.Sprintf("%s/%s", ev.Provider, ev.EventType),
		Description:     strings.TrimSpace(ev.PullRequestTitle),
		Namespace:       ns,
		TriggerType:     trigger.TRIGGER_TYPE_WEBHOOK,
		TriggerUser:     ev.TriggerUser,
		EventProvider:   ev.Provider,
		EventType:       ev.EventType,
		SubEvent:        ev.SubEvent,
		EventData:       ev.Raw,
		ProviderEventID: ev.ProviderEventID,
		IdempotencyKey:  idem,
		Status:          trigger.TRIGGER_RECORD_STATUS_RECEIVED,
		MatchSnapshot: trigger.MatchSnapshot{
			AppId:       ev.AppId,
			AppName:     ev.AppName,
			ServiceId:   ev.ServiceId,
			ServiceName: ev.ServiceName,
			ServicePath: ev.ServicePath,
			RepoPath:    ev.RepoPath,
			GitBranch:   firstNonEmpty(ev.Branch, ev.MRSourceBranch),
			GitTag:      ev.Tag,
			GitCommit:   ev.Commit,
		},
		ExtractedParams: trigger.DefaultEventParams(ev),
	}
	if strings.TrimSpace(ev.ServiceName) != "" {
		rec.Name = fmt.Sprintf("%s/%s/%s", ev.Provider, ev.EventType, ev.ServiceName)
	}
	rec.InitDefaults()
	return rec
}

func (i *TriggerServiceImpl) listByIdempotencyPrefix(ctx context.Context, base string) ([]*trigger.TriggerRecord, error) {
	if strings.TrimSpace(base) == "" {
		return nil, nil
	}
	var items []*trigger.TriggerRecord
	err := datasource.DBFromCtx(ctx).
		Where("idempotency_key = ? OR idempotency_key LIKE ?", base, base+":%").
		Order("trigger_at ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	for _, r := range items {
		if r != nil {
			r.InitDefaults()
		}
	}
	return items, nil
}

func (i *TriggerServiceImpl) resolveHitServices(ctx context.Context, ns string, ev *trigger.ExtractedEvent) ([]trigger.ServicePathInfo, error) {
	if ev == nil || strings.TrimSpace(ev.AppId) == "" || len(ev.ChangedPaths) == 0 {
		return nil, nil
	}
	req := application.NewQueryServiceRequest(ev.AppId)
	req.Namespace = ns
	req.Status = string(application.STATUS_ACTIVE)
	req.PageSize = 500
	set, err := application.GetService().QueryService(ctx, req)
	if err != nil {
		return nil, err
	}
	if set == nil || len(set.Items) == 0 {
		return nil, nil
	}
	infos := make([]trigger.ServicePathInfo, 0, len(set.Items))
	for _, svc := range set.Items {
		if svc == nil {
			continue
		}
		infos = append(infos, trigger.ServicePathInfo{
			ID:        svc.Id,
			Name:      svc.Name,
			Path:      svc.Path,
			Language:  svc.Language,
			TechStack: svc.TechStack,
		})
	}
	return trigger.MatchHitServices(infos, ev.ChangedPaths), nil
}


func (i *TriggerServiceImpl) RetryTriggerRecord(ctx context.Context, req *trigger.RetryTriggerRecordRequest) (*trigger.TriggerRecord, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	rec, err := i.DescribeTriggerRecord(ctx, &trigger.DescribeTriggerRecordRequest{
		Id:        req.Id,
		Namespace: req.Namespace,
	})
	if err != nil {
		return nil, err
	}
	if !trigger.RecordCanRetry(rec.Status) {
		return nil, exception.NewBadRequest("record status %s cannot retry (only failed/unmatched)", rec.Status)
	}
	recordTriggerRecordEvent(ctx, event.TypeTriggerRecordRetried, "触发记录重投", rec)
	return i.retryTriggerRecordLocked(ctx, rec)
}

func (i *TriggerServiceImpl) retryTriggerRecordLocked(ctx context.Context, rec *trigger.TriggerRecord) (*trigger.TriggerRecord, error) {
	if rec == nil {
		return nil, exception.NewBadRequest("record required")
	}
	ev := trigger.EventFromRecord(rec)
	// 重投时若记录未带 service 但有变更路径，再解析一次（兼容旧记录）
	if strings.TrimSpace(ev.ServiceId) == "" && len(ev.ChangedPaths) > 0 && strings.TrimSpace(ev.AppId) != "" {
		if hits, err := i.resolveHitServices(ctx, rec.Namespace, ev); err == nil && len(hits) == 1 {
			trigger.ApplyServiceToEvent(ev, hits[0])
			rec.ServiceId = ev.ServiceId
			rec.ServiceName = ev.ServiceName
			rec.ServicePath = ev.ServicePath
		}
	}
	policies, err := i.listEnabledPolicies(ctx, rec.Namespace, rec.EventProvider)
	if err != nil {
		rec.Status = trigger.TRIGGER_RECORD_STATUS_FAILED
		rec.Message = err.Error()
		_ = datasource.DBFromCtx(ctx).Save(rec).Error
		return rec, err
	}
	pol := trigger.SelectFirstMatchedPolicy(policies, ev)
	if pol == nil {
		rec.Status = trigger.TRIGGER_RECORD_STATUS_UNMATCHED
		rec.MatchPolicyId = ""
		rec.PipelineTaskId = ""
		rec.Message = "no matching policy"
		_ = datasource.DBFromCtx(ctx).Save(rec).Error
		recordTriggerRecordEvent(ctx, event.TypeTriggerRecordUnmatched, "触发未匹配策略", rec)
		return rec, nil
	}
	params := trigger.DefaultEventParams(ev)
	if err := i.dispatchPipeline(ctx, rec, pol, params, nil, nil); err != nil {
		rec.Status = trigger.TRIGGER_RECORD_STATUS_FAILED
		rec.Message = err.Error()
		_ = datasource.DBFromCtx(ctx).Save(rec).Error
		recordTriggerRecordEvent(ctx, event.TypeTriggerRecordFailed, "触发派发失败", rec)
		return rec, err
	}
	return rec, nil
}

func (i *TriggerServiceImpl) ManualTrigger(ctx context.Context, req *trigger.ManualTriggerRequest) (*trigger.TriggerRecord, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	return i.FirePolicy(ctx, &trigger.FirePolicyRequest{
		PolicyId:    req.PolicyId,
		Namespace:   req.Namespace,
		TriggerUser: req.TriggerUser,
		TriggerType: trigger.TRIGGER_TYPE_MANUAL,
		EventParams: req.EventParams,
		AppId:       req.AppId,
		ServiceId:   req.ServiceId,
		Branch:      req.Branch,
		Tag:         req.Tag,
		Commit:      req.Commit,
		EnvName:     req.EnvName,
	})
}

func (i *TriggerServiceImpl) FirePolicy(ctx context.Context, req *trigger.FirePolicyRequest) (*trigger.TriggerRecord, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	pol, err := i.DescribePolicy(ctx, &trigger.DescribePolicyRequest{
		Id:        req.PolicyId,
		Namespace: req.Namespace,
	})
	if err != nil {
		return nil, err
	}
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		ns = pol.Namespace
	}
	svc, err := i.resolveFireService(ctx, ns, pol, req)
	if err != nil {
		return nil, err
	}

	params := map[string]any{}
	for k, v := range req.EventParams {
		params[k] = v
	}
	if strings.TrimSpace(req.AppId) != "" {
		params["app_id"] = req.AppId
	}
	if svc != nil {
		params["service_id"] = svc.Id
		params["service_name"] = svc.Name
		params["service_path"] = svc.Path
		if strings.TrimSpace(svc.Language) != "" {
			params["service_language"] = svc.Language
		}
		if strings.TrimSpace(svc.TechStack) != "" {
			params["service_tech_stack"] = svc.TechStack
		}
		if strings.TrimSpace(req.AppId) == "" {
			params["app_id"] = svc.ApplicationId
			req.AppId = svc.ApplicationId
		}
	} else if sid := strings.TrimSpace(req.ServiceId); sid != "" {
		params["service_id"] = sid
	}
	if strings.TrimSpace(req.Branch) != "" {
		params["git_branch"] = req.Branch
	}
	if strings.TrimSpace(req.Tag) != "" {
		params["git_tag"] = req.Tag
	}
	if strings.TrimSpace(req.Commit) != "" {
		params["git_commit"] = req.Commit
	}

	prefix := string(req.TriggerType)
	if prefix == "" {
		prefix = "manual"
	}
	name := prefix + "/" + pol.Name
	if svc != nil && strings.TrimSpace(svc.Name) != "" {
		name = prefix + "/" + pol.Name + "/" + svc.Name
	}
	rec := &trigger.TriggerRecord{
		ID:             uuid.NewString(),
		Name:           name,
		Namespace:      ns,
		TriggerType:    req.TriggerType,
		TriggerUser:    req.TriggerUser,
		EventProvider:  pol.EventProvider,
		EventType:      pol.EventType,
		Status:         trigger.TRIGGER_RECORD_STATUS_RECEIVED,
		IdempotencyKey: fmt.Sprintf("%s-%s-%s", prefix, pol.ID, uuid.NewString()),
		MatchSnapshot: trigger.MatchSnapshot{
			AppId:     req.AppId,
			GitBranch: req.Branch,
			GitTag:    req.Tag,
			GitCommit: req.Commit,
		},
	}
	if svc != nil {
		rec.ServiceId = svc.Id
		rec.ServiceName = svc.Name
		rec.ServicePath = svc.Path
		if strings.TrimSpace(rec.AppId) == "" {
			rec.AppId = svc.ApplicationId
		}
	} else if sid := strings.TrimSpace(req.ServiceId); sid != "" {
		rec.ServiceId = sid
	}
	rec.InitDefaults()
	if err := datasource.DBFromCtx(ctx).Create(rec).Error; err != nil {
		return nil, err
	}
	agentLabel := map[string]string{}
	if env := strings.TrimSpace(req.EnvName); env != "" {
		agentLabel["env_name"] = env
	}
	if err := i.dispatchPipeline(ctx, rec, pol, params, agentLabel, req.ExtraLabels); err != nil {
		rec.Status = trigger.TRIGGER_RECORD_STATUS_FAILED
		rec.Message = err.Error()
		_ = datasource.DBFromCtx(ctx).Save(rec).Error
		recordTriggerRecordEvent(ctx, event.TypeTriggerRecordFailed, "触发派发失败", rec)
		return rec, err
	}
	return rec, nil
}

// resolveFireService：按 service_id 解析 AppService（策略必绑服务）。
func (i *TriggerServiceImpl) resolveFireService(ctx context.Context, ns string, pol *trigger.Policy, req *trigger.FirePolicyRequest) (*application.AppService, error) {
	if pol == nil || req == nil {
		return nil, nil
	}
	svcIDs := trigger.NormalizedPolicyServiceIDs(pol.ServiceIds)
	if len(svcIDs) == 0 {
		return nil, exception.NewBadRequest("policy.service_ids required")
	}
	sid := strings.TrimSpace(req.ServiceId)
	if sid == "" {
		if len(svcIDs) == 1 {
			sid = svcIDs[0]
			req.ServiceId = sid
		} else {
			return nil, exception.NewBadRequest("service_id required: policy binds %d services", len(svcIDs))
		}
	} else {
		ok := false
		for _, id := range svcIDs {
			if id == sid {
				ok = true
				break
			}
		}
		if !ok {
			return nil, exception.NewBadRequest("service_id %s not in policy.service_ids", sid)
		}
	}

	svc := &application.AppService{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", sid)
	if strings.TrimSpace(ns) != "" {
		query = query.Where("namespace = ?", ns)
	}
	if err := query.First(svc).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewBadRequest("service %s not found", sid)
		}
		return nil, err
	}
	if strings.TrimSpace(req.AppId) == "" {
		req.AppId = svc.ApplicationId
	}
	return svc, nil
}

func (i *TriggerServiceImpl) dispatchPipeline(ctx context.Context, rec *trigger.TriggerRecord, pol *trigger.Policy, eventParams map[string]any, agentLabel map[string]string, extraLabels map[string]string) error {
	rec.MatchPolicyId = pol.ID
	rec.PipelineTemplateID = pol.PipelineTemplateID
	trigger.ApplyTriggerRecordIsPublicFromPolicy(rec, pol)
	rec.Status = trigger.TRIGGER_RECORD_STATUS_MATCHED

	tpl, err := template.GetService().DescribeTemplate(ctx, &template.DescribeTemplateRequest{
		Id:        pol.PipelineTemplateID,
		Namespace: pol.Namespace,
	})
	if err != nil {
		return err
	}
	if err := trigger.RequireSupportedEvents(templateSupportedEventDecls(tpl.SupportedEvents), rec.EventProvider, rec.EventType, rec.SubEvent); err != nil {
		return err
	}

	policyOverlay := map[string]any{}
	for _, p := range pol.CustomParams {
		if p == nil || strings.TrimSpace(p.Name) == "" {
			continue
		}
		policyOverlay[p.Name] = p.Value
	}
	merged := template.MergePipelineRunParams(tpl.Params, eventParams, policyOverlay)
	if err := template.ValidateResolvedPipelineRunParams(tpl.Params, merged); err != nil {
		return err
	}
	rec.ExtractedParams = merged

	if agentLabel == nil {
		agentLabel = map[string]string{}
	}
	if env := strings.TrimSpace(pol.CustomLabels["env_name"]); env != "" {
		if _, ok := agentLabel["env_name"]; !ok {
			agentLabel["env_name"] = env
		}
	}
	runReq, err := template.ExpandToRunPipelineRequest(ctx, tpl, &template.ExpandOptions{
		ParamOverlay:      merged,
		LabelOverlay:      pol.CustomLabels,
		Namespace:         rec.Namespace,
		AgentLabel:        agentLabel,
		SkipParamValidate: true, // 已校验
	})
	if err != nil {
		return err
	}
	if runReq.Labels == nil {
		runReq.Labels = map[string]string{}
	}
	for k, v := range extraLabels {
		if strings.TrimSpace(k) == "" || strings.TrimSpace(v) == "" {
			continue
		}
		runReq.Labels[k] = v
	}
	runReq.Labels["trigger_policy_id"] = pol.ID
	runReq.Labels["trigger_record_id"] = rec.ID
	if sid := strings.TrimSpace(rec.ServiceId); sid != "" {
		runReq.Labels["service_id"] = sid
	}
	if aid := strings.TrimSpace(rec.AppId); aid != "" {
		runReq.Labels["application_id"] = aid
	}
	// TRIGGER_TYPE 与 pipeline.TRIGGER_SOURCE 同字面量（manual|cron|webhook）
	runReq.TriggerSource = pipeline.NormalizeTriggerSource(pipeline.TRIGGER_SOURCE(rec.TriggerType))
	runReq.TriggerRefId = rec.ID
	if rec.TriggerType == trigger.TRIGGER_TYPE_CRON {
		if sid := strings.TrimSpace(runReq.Labels["cron_schedule_id"]); sid != "" {
			runReq.TriggerRefId = sid
		}
	}

	pt, err := pipeline.GetService().RunPipeline(ctx, runReq)
	if err != nil {
		return pipeline.AnnotateBusyConflict(err)
	}
	rec.PipelineTaskId = pt.Id
	rec.Status = trigger.TRIGGER_RECORD_STATUS_DISPATCHED
	rec.Message = pipeline.AdmissionWaitingDispatchMessage(pt)
	if err := datasource.DBFromCtx(ctx).Save(rec).Error; err != nil {
		return err
	}
	evtMsg := "触发已派发流水线"
	if pipeline.IsAdmissionWaiting(pt) {
		evtMsg = "触发已派发：等待资源组"
	}
	recordTriggerRecordEvent(ctx, event.TypeTriggerRecordDispatched, evtMsg, rec)
	return nil
}

func (i *TriggerServiceImpl) listEnabledPolicies(ctx context.Context, ns string, provider trigger.EVENT_PROVIDER) ([]*trigger.Policy, error) {
	var items []*trigger.Policy
	err := datasource.DBFromCtx(ctx).
		Where("namespace = ? AND event_provider = ? AND enabled = ?", ns, provider, true).
		Order("priority DESC, create_at ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	for _, p := range items {
		if p != nil {
			p.InitDefaults()
		}
	}
	trigger.SortPoliciesForMatch(items)
	return items, nil
}

func (i *TriggerServiceImpl) findByIdempotency(ctx context.Context, key string) (*trigger.TriggerRecord, error) {
	if strings.TrimSpace(key) == "" {
		return nil, nil
	}
	rec := &trigger.TriggerRecord{}
	err := datasource.DBFromCtx(ctx).Where("idempotency_key = ?", key).First(rec).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rec.InitDefaults()
	return rec, nil
}

// resolveAppFromRepoPath：query/body 未带 app_id 时，用 GitLab path_with_namespace 反查 Application。
func (i *TriggerServiceImpl) resolveAppFromRepoPath(ctx context.Context, ns string, ev *trigger.ExtractedEvent) error {
	if ev == nil || strings.TrimSpace(ev.AppId) != "" {
		return nil
	}
	repoPath := strings.TrimSpace(ev.RepoPath)
	if repoPath == "" {
		return nil
	}
	app, err := application.GetService().ResolveActiveByRepoPath(ctx, &application.ResolveByRepoPathRequest{
		Namespace: ns,
		RepoPath:  repoPath,
	})
	if err != nil {
		return err
	}
	if app == nil {
		log.L().Debug().Str("namespace", ns).Str("repo_path", repoPath).Msg("no application matched repo path")
		return nil
	}
	ev.AppId = app.Id
	if strings.TrimSpace(ev.AppName) == "" {
		ev.AppName = app.Name
	}
	return nil
}

func buildIdempotencyKey(provider trigger.EVENT_PROVIDER, ev *trigger.ExtractedEvent, body []byte) string {
	if ev != nil && strings.TrimSpace(ev.ProviderEventID) != "" {
		return fmt.Sprintf("%s:%s", provider, ev.ProviderEventID)
	}
	sum := sha256.Sum256(body)
	return fmt.Sprintf("%s:sha256:%s", provider, hex.EncodeToString(sum[:]))
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func templateSupportedEventDecls(events []*template.OnEvent) []*trigger.SupportedEventDecl {
	if len(events) == 0 {
		return nil
	}
	out := make([]*trigger.SupportedEventDecl, 0, len(events))
	for _, ev := range events {
		if ev == nil {
			continue
		}
		out = append(out, &trigger.SupportedEventDecl{
			EventProvider: ev.EventProvider,
			EventType:     ev.EventType,
			SubEvent:      ev.SubEvent,
		})
	}
	return out
}
