package impl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/flow/trigger"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func (i *TriggerServiceImpl) HandleWebhook(ctx context.Context, req *trigger.HandleWebhookRequest) (*trigger.HandleWebhookResponse, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request required")
	}
	if err := req.Provider.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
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

	idem := buildIdempotencyKey(req.Provider, ev, req.Body)
	if existed, err := i.findByIdempotency(ctx, idem); err != nil {
		return nil, err
	} else if existed != nil {
		return &trigger.HandleWebhookResponse{Record: existed, Matched: existed.MatchPolicyId != ""}, nil
	}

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
			AppId:     ev.AppId,
			AppName:   ev.AppName,
			RepoPath:  ev.RepoPath,
			GitBranch: firstNonEmpty(ev.Branch, ev.MRSourceBranch),
			GitTag:    ev.Tag,
			GitCommit: ev.Commit,
		},
	}
	rec.InitDefaults()
	if err := datasource.DBFromCtx(ctx).Create(rec).Error; err != nil {
		// 并发幂等冲突：返回已有记录
		if existed, e2 := i.findByIdempotency(ctx, idem); e2 == nil && existed != nil {
			return &trigger.HandleWebhookResponse{Record: existed, Matched: existed.MatchPolicyId != ""}, nil
		}
		return nil, err
	}

	policies, err := i.listEnabledPolicies(ctx, ns, req.Provider)
	if err != nil {
		rec.Status = trigger.TRIGGER_RECORD_STATUS_FAILED
		rec.Message = err.Error()
		_ = datasource.DBFromCtx(ctx).Save(rec).Error
		return &trigger.HandleWebhookResponse{Record: rec}, err
	}
	pol := trigger.SelectFirstMatchedPolicy(policies, ev)
	if pol == nil {
		rec.Status = trigger.TRIGGER_RECORD_STATUS_UNMATCHED
		rec.Message = "no matching policy"
		_ = datasource.DBFromCtx(ctx).Save(rec).Error
		return &trigger.HandleWebhookResponse{Record: rec, Matched: false}, nil
	}

	if err := i.dispatchPipeline(ctx, rec, pol, trigger.DefaultEventParams(ev), nil); err != nil {
		rec.Status = trigger.TRIGGER_RECORD_STATUS_FAILED
		rec.Message = err.Error()
		_ = datasource.DBFromCtx(ctx).Save(rec).Error
		return &trigger.HandleWebhookResponse{Record: rec, Matched: true}, err
	}
	return &trigger.HandleWebhookResponse{Record: rec, Matched: true}, nil
}

func (i *TriggerServiceImpl) ManualTrigger(ctx context.Context, req *trigger.ManualTriggerRequest) (*trigger.TriggerRecord, error) {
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
	params := map[string]any{}
	for k, v := range req.EventParams {
		params[k] = v
	}
	if strings.TrimSpace(req.AppId) != "" {
		params["app_id"] = req.AppId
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

	rec := &trigger.TriggerRecord{
		ID:            uuid.NewString(),
		Name:          "manual/" + pol.Name,
		Namespace:     ns,
		TriggerType:   trigger.TRIGGER_TYPE_MANUAL,
		TriggerUser:   req.TriggerUser,
		EventProvider: pol.EventProvider,
		EventType:     pol.EventType,
		Status:        trigger.TRIGGER_RECORD_STATUS_RECEIVED,
		IdempotencyKey: fmt.Sprintf("manual-%s-%s", pol.ID, uuid.NewString()),
		MatchSnapshot: trigger.MatchSnapshot{
			AppId:     req.AppId,
			GitBranch: req.Branch,
			GitTag:    req.Tag,
			GitCommit: req.Commit,
		},
	}
	rec.InitDefaults()
	if err := datasource.DBFromCtx(ctx).Create(rec).Error; err != nil {
		return nil, err
	}
	agentLabel := map[string]string{}
	if env := strings.TrimSpace(req.EnvName); env != "" {
		agentLabel["env_name"] = env
	}
	if err := i.dispatchPipeline(ctx, rec, pol, params, agentLabel); err != nil {
		rec.Status = trigger.TRIGGER_RECORD_STATUS_FAILED
		rec.Message = err.Error()
		_ = datasource.DBFromCtx(ctx).Save(rec).Error
		return rec, err
	}
	return rec, nil
}

func (i *TriggerServiceImpl) dispatchPipeline(ctx context.Context, rec *trigger.TriggerRecord, pol *trigger.Policy, eventParams map[string]any, agentLabel map[string]string) error {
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
	runReq.Labels["trigger_policy_id"] = pol.ID
	runReq.Labels["trigger_record_id"] = rec.ID
	runReq.TriggerSource = pipeline.TRIGGER_SOURCE_WEBHOOK
	runReq.TriggerRefId = rec.ID

	pt, err := pipeline.GetService().RunPipeline(ctx, runReq)
	if err != nil {
		return pipeline.AnnotateBusyConflict(err)
	}
	rec.PipelineTaskId = pt.Id
	rec.Status = trigger.TRIGGER_RECORD_STATUS_DISPATCHED
	rec.Message = ""
	return datasource.DBFromCtx(ctx).Save(rec).Error
}

func (i *TriggerServiceImpl) listEnabledPolicies(ctx context.Context, ns string, provider trigger.EVENT_PROVIDER) ([]*trigger.Policy, error) {
	var items []*trigger.Policy
	err := datasource.DBFromCtx(ctx).
		Where("namespace = ? AND event_provider = ? AND enabled = ?", ns, provider, true).
		Order("create_at ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	for _, p := range items {
		if p != nil {
			p.InitDefaults()
		}
	}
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
