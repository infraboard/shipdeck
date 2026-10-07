package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/event"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	deploycontrol "github.com/infraboard/shipdeck/server/mdeploy/deploy_control"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/tools/diff"
)

func (i *DeployControlServiceImpl) Evaluate(ctx context.Context, in *deploycontrol.EvaluateRequest) (*deploycontrol.EvaluateResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	descReq := deployunit.NewDescribeDeployUnitRequest(in.DeployUnitId)
	descReq.Namespace = in.Namespace
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, descReq)
	if err != nil {
		return nil, err
	}
	if ns := strings.TrimSpace(in.Namespace); ns != "" && unit.Namespace != ns {
		return nil, exception.NewNotFound("deploy unit %s not found", in.DeployUnitId)
	}
	envID := unit.EnvironmentId
	if in.EnvironmentId != "" && in.EnvironmentId != envID {
		return deploycontrol.BlockedResult(
			deploycontrol.CODE_DIRECT_DEPLOY_DENIED,
			fmt.Sprintf("environment_id mismatch: request=%s unit=%s", in.EnvironmentId, envID),
			nil, "",
		), nil
	}

	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(envID))
	if err != nil {
		return nil, exception.NewBadRequest("environment: %s", err)
	}

	policy, err := i.resolveEffectivePolicy(ctx, envID, unit.Namespace)
	if err != nil {
		return nil, err
	}

	// 1) 窗口 / 封网
	windows, err := i.listScopedWindows(ctx, env.Id, string(env.Type), unit.Namespace)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var allowWindows []*deploycontrol.DeployWindow
	for _, w := range windows {
		if w.Kind == deploycontrol.WINDOW_KIND_DENY && windowContains(w, now) {
			reason := w.Reason
			if reason == "" {
				if in.Source.SkipDeployPolicyGates() {
					reason = "当前处于封网时段，禁止调整运行态"
				} else {
					reason = "当前处于封网时段，禁止部署"
				}
			}
			return deploycontrol.BlockedResult(deploycontrol.CODE_WINDOW_DENIED, reason, policy, w.Id), nil
		}
		if w.Kind == deploycontrol.WINDOW_KIND_ALLOW {
			allowWindows = append(allowWindows, w)
		}
	}
	if len(allowWindows) > 0 {
		inAllow := false
		var matchedAllow string
		for _, w := range allowWindows {
			if windowContains(w, now) {
				inAllow = true
				matchedAllow = w.Id
				break
			}
		}
		if !inAllow {
			reason := "当前不在变更窗口内"
			if allowWindows[0].Reason != "" {
				reason = allowWindows[0].Reason
			}
			return deploycontrol.BlockedResult(deploycontrol.CODE_OUTSIDE_CHANGE_WINDOW, reason, policy, ""), nil
		}
		_ = matchedAllow
	}

	if in.Source.SkipDeployPolicyGates() {
		return deploycontrol.AllowedResult(policy), nil
	}

	// 2) 策略白名单
	if len(policy.AllowedStrategies) > 0 && in.Strategy != "" {
		ok := false
		for _, s := range policy.AllowedStrategies {
			if s == in.Strategy {
				ok = true
				break
			}
		}
		if !ok {
			return deploycontrol.BlockedResult(
				deploycontrol.CODE_STRATEGY_NOT_ALLOWED,
				fmt.Sprintf("生产管控不允许策略 %s，允许: %s", in.Strategy, strings.Join(policy.AllowedStrategies, ", ")),
				policy, "",
			), nil
		}
	}

	// 3) 配置必须 published（无配置根时跳过）
	if policy.RequirePublishedConfig {
		cfg, err := deployconfig.GetService().DescribeByDeployUnit(ctx, &deployconfig.DescribeByDeployUnitRequest{
			DeployUnitId: unit.Id,
			Namespace:    unit.Namespace,
		})
		if err != nil {
			return nil, exception.NewBadRequest("deploy config: %s", err)
		}
		if cfg != nil && cfg.ReleaseStatus != deployconfig.RELEASE_STATUS_PUBLISHED {
			return deploycontrol.BlockedResult(
				deploycontrol.CODE_CONFIG_NOT_PUBLISHED,
				"配置尚未发布，请先 Publish DeployConfig 再部署",
				policy, "",
			), nil
		}
	}

	// 4) 直发 / 发版单 / 蓝图 / 破窗
	switch in.Source {
	case deploycontrol.DEPLOY_SOURCE_BLUEPRINT, deploycontrol.DEPLOY_SOURCE_APPLICATION_RELEASE,
		deploycontrol.DEPLOY_SOURCE_SYSTEM_COMPONENT:
		// 蓝图 / 应用发版单 / **系统组件安装**：放行 direct_deploy=deny ✓
		//（系统组件是平台自身基础设施 ✓，不是业务应用直发 ✗ —— 否则 deny 环境装不上任何组件 ✓）
	case deploycontrol.DEPLOY_SOURCE_BREAKGLASS:
		if policy.DirectDeploy == deploycontrol.DIRECT_DEPLOY_ALLOW {
			break
		}
		if !policy.BreakglassEnabled {
			return deploycontrol.BlockedResult(
				deploycontrol.CODE_BREAKGLASS_DISABLED,
				"当前策略未开启紧急破窗（breakglass）",
				policy, "",
			), nil
		}
		if policy.BreakglassReasonRequired && in.BreakglassReason == "" {
			return deploycontrol.BlockedResult(
				deploycontrol.CODE_BREAKGLASS_REASON_REQUIRED,
				"紧急破窗必须填写原因",
				policy, "",
			), nil
		}
		if in.RecordBreakglass {
			i.recordBreakglass(ctx, in, unit, env, policy)
		}
	default: // direct
		if policy.DirectDeploy == deploycontrol.DIRECT_DEPLOY_DENY {
			return deploycontrol.BlockedResult(
				deploycontrol.CODE_DIRECT_DEPLOY_DENIED,
				"当前环境禁止在部署单元页直发，请走应用发布（发版单）或全链路发布",
				policy, "",
			), nil
		}
	}

	return deploycontrol.AllowedResult(policy), nil
}

func (i *DeployControlServiceImpl) recordBreakglass(
	ctx context.Context,
	in *deploycontrol.EvaluateRequest,
	unit *deployunit.DeployUnit,
	env *environment.Environment,
	policy *deploycontrol.DeployPolicy,
) {
	msg := fmt.Sprintf("breakglass deploy unit=%s env=%s reason=%s", unit.Id, env.Name, in.BreakglassReason)
	spec := event.NewEventSpec().
		SetNamespace(unit.Namespace).
		SetOperator(in.Operator).
		SetType(deploycontrol.EventTypeBreakglass).
		SetLevel(diff.LevelWarn).
		SetReason("breakglass").
		SetMessage(msg).
		SetDetail(in.BreakglassReason).
		SetResourceKind(deploycontrol.ResourceKindControl).
		SetResourceName(unit.Name).
		SetLabel("deploy_unit_id", unit.Id).
		SetLabel("deploy_unit_name", unit.Name).
		SetLabel("environment_id", env.Id).
		SetLabel("environment_name", env.Name).
		SetLabel("strategy", in.Strategy).
		SetLabel("policy_id", policy.Id)
	if in.BlueprintRunId != "" {
		spec.SetLabel("blueprint_run_id", in.BlueprintRunId)
	}
	event.Record(ctx, spec)
}
