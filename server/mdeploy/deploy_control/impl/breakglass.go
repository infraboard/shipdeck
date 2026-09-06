package impl

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/event"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	deploycontrol "github.com/infraboard/shipdeck/server/mdeploy/deploy_control"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
)

var breakglassMessageEnvRe = regexp.MustCompile(`\benv=([^\s]+)`)

func mapBreakglassEvent(e *event.Event) *deploycontrol.BreakglassEvent {
	if e == nil {
		return nil
	}
	item := &deploycontrol.BreakglassEvent{
		Id:             e.Id,
		Time:           e.Time.Format("2006-01-02T15:04:05Z07:00"),
		Namespace:      e.Namespace,
		Operator:       e.Source,
		Reason:         e.Reason,
		Message:        e.Message,
		Detail:         e.Detail,
		DeployUnitName: e.ResourceName,
	}
	if e.Label != nil {
		item.DeployUnitId = e.Label["deploy_unit_id"]
		item.EnvironmentId = e.Label["environment_id"]
		item.EnvironmentName = e.Label["environment_name"]
		item.Strategy = e.Label["strategy"]
		item.PolicyId = e.Label["policy_id"]
		if item.DeployUnitName == "" {
			item.DeployUnitName = e.Label["deploy_unit_name"]
		}
		if op := e.Label[event.LabelOperator]; op != "" {
			item.Operator = op
		}
	}
	if item.EnvironmentName == "" {
		item.EnvironmentName = parseBreakglassMessageEnv(item.Message)
	}
	if e.Meta != nil {
		item.ReviewedAt = e.Meta[deploycontrol.BreakglassMetaReviewedAt]
		item.ReviewedBy = e.Meta[deploycontrol.BreakglassMetaReviewedBy]
		item.ReviewNote = e.Meta[deploycontrol.BreakglassMetaReviewNote]
	}
	return item
}

func parseBreakglassMessageEnv(message string) string {
	m := breakglassMessageEnvRe.FindStringSubmatch(strings.TrimSpace(message))
	if len(m) < 2 {
		return ""
	}
	name := strings.TrimSpace(m[1])
	if name == "" || strings.Contains(name, "-") && len(name) > 30 {
		// 旧 message 里 env 可能是 UUID，不作为展示名
		return ""
	}
	return name
}

func (i *DeployControlServiceImpl) enrichBreakglassEvents(ctx context.Context, items ...*deploycontrol.BreakglassEvent) {
	unitNames := map[string]string{}
	envNames := map[string]string{}
	for _, item := range items {
		if item == nil {
			continue
		}
		if item.DeployUnitName == "" && strings.TrimSpace(item.DeployUnitId) != "" {
			id := strings.TrimSpace(item.DeployUnitId)
			if name, ok := unitNames[id]; ok {
				item.DeployUnitName = name
				continue
			}
			u, err := deployunit.GetService().DescribeDeployUnit(ctx, deployunit.NewDescribeDeployUnitRequest(id))
			if err == nil && u != nil {
				item.DeployUnitName = u.Name
				unitNames[id] = u.Name
			}
		}
		if item.EnvironmentName == "" && strings.TrimSpace(item.EnvironmentId) != "" {
			id := strings.TrimSpace(item.EnvironmentId)
			if name, ok := envNames[id]; ok {
				item.EnvironmentName = name
				continue
			}
			env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(id))
			if err == nil && env != nil {
				item.EnvironmentName = env.Name
				envNames[id] = env.Name
			}
		}
	}
}

func (i *DeployControlServiceImpl) QueryBreakglassEvents(ctx context.Context, in *deploycontrol.QueryBreakglassEventsRequest) (*types.Set[*deploycontrol.BreakglassEvent], error) {
	if in == nil {
		in = deploycontrol.NewQueryBreakglassEventsRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = deploycontrol.NewQueryBreakglassEventsRequest().PageRequest
	}

	req := event.NewQueryEventRequest()
	req.PageNumber = in.PageNumber
	req.PageSize = in.PageSize
	req.Type = deploycontrol.EventTypeBreakglass
	req.ResourceKind = deploycontrol.ResourceKindControl
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		req.Namespace = ns
	}
	if op := strings.TrimSpace(in.Operator); op != "" {
		req.Operator = op
	}
	if envID := strings.TrimSpace(in.EnvironmentId); envID != "" {
		req.EnvironmentID = envID
	}
	req.ApplyConvenienceFilters()

	set, err := event.GetService().QueryEvent(ctx, req)
	if err != nil {
		return nil, err
	}

	out := types.New[*deploycontrol.BreakglassEvent]()
	out.Total = set.Total
	for _, e := range set.Items {
		if item := mapBreakglassEvent(e); item != nil {
			out.Add(item)
		}
	}
	i.enrichBreakglassEvents(ctx, out.Items...)
	return out, nil
}

func (i *DeployControlServiceImpl) DescribeBreakglassEvent(ctx context.Context, in *deploycontrol.DescribeBreakglassEventRequest) (*deploycontrol.BreakglassEvent, error) {
	if in == nil || strings.TrimSpace(in.EventId) == "" {
		return nil, exception.NewBadRequest("event_id is required")
	}
	var ev event.Event
	if err := datasource.DBFromCtx(ctx).
		Where("id = ? AND type = ?", strings.TrimSpace(in.EventId), deploycontrol.EventTypeBreakglass).
		First(&ev).Error; err != nil {
		return nil, exception.NewNotFound("破窗审计记录不存在")
	}
	item := mapBreakglassEvent(&ev)
	i.enrichBreakglassEvents(ctx, item)
	return item, nil
}

func (i *DeployControlServiceImpl) ReviewBreakglassEvent(ctx context.Context, in *deploycontrol.ReviewBreakglassEventRequest) (*deploycontrol.BreakglassEvent, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}

	var ev event.Event
	if err := datasource.DBFromCtx(ctx).
		Where("id = ? AND type = ?", strings.TrimSpace(in.EventId), deploycontrol.EventTypeBreakglass).
		First(&ev).Error; err != nil {
		return nil, exception.NewNotFound("破窗审计记录不存在")
	}
	if ev.Meta == nil {
		ev.Meta = map[string]string{}
	}
	if strings.TrimSpace(ev.Meta[deploycontrol.BreakglassMetaReviewedAt]) != "" {
		return nil, exception.NewBadRequest("该记录已审阅")
	}

	ev.Meta[deploycontrol.BreakglassMetaReviewedAt] = time.Now().Format(time.RFC3339)
	ev.Meta[deploycontrol.BreakglassMetaReviewedBy] = in.Reviewer
	if in.Note != "" {
		ev.Meta[deploycontrol.BreakglassMetaReviewNote] = in.Note
	}

	if err := datasource.DBFromCtx(ctx).Save(&ev).Error; err != nil {
		return nil, err
	}
	item := mapBreakglassEvent(&ev)
	i.enrichBreakglassEvents(ctx, item)
	return item, nil
}
