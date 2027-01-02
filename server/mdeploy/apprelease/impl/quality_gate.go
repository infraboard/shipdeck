package impl

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/flow/policy"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/infraboard/mcube/v2/exception"
)

// evaluateStageGates 对阶段绑定制品做质量评估；任一 blocked 则返回错误，并写出 gate_snapshot
func (i *ApplicationReleaseServiceImpl) evaluateStageGates(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	stage *apprelease.ReleaseStage,
	bindings []apprelease.ServiceBinding,
) (*apprelease.GateSnapshot, error) {
	if rel == nil || stage == nil || len(bindings) == 0 {
		return nil, nil
	}
	artSvc := artifact.GetService()
	snap := &apprelease.GateSnapshot{CapturedAt: time.Now()}
	var blockedMsgs []string

	for _, b := range bindings {
		aid := strings.TrimSpace(b.ArtifactId)
		if aid == "" {
			continue
		}
		eval, err := artSvc.EvaluateQuality(ctx, &artifact.EvaluateQualityRequest{
			ArtifactId:    aid,
			EnvironmentId: stage.EnvironmentId,
			Namespace:     rel.Namespace,
		})
		item := apprelease.GateSnapshotItem{
			ServiceId:  b.ServiceId,
			ArtifactId: aid,
		}
		item.QualityEval = eval
		if err == nil {
			item.PolicyMonitor = i.monitorStagePolicy(ctx, rel, stage, b, eval)
			item.PolicyEnforced = item.PolicyMonitor != nil && policyEnforceEnabled()
		}
		if err != nil {
			item.Summary = err.Error()
			snap.Items = append(snap.Items, item)
			blockedMsgs = append(blockedMsgs, fmt.Sprintf("service %s artifact %s: %s", b.ServiceId, aid, err.Error()))
			continue
		}
		item.Passed = eval != nil && eval.Result != artifact.QUALITY_EVAL_FAIL
		item.Blocked = eval != nil && eval.Blocked
		if policyEnforceEnabled() && item.PolicyMonitor != nil &&
			(item.PolicyMonitor.Result == policy.POLICY_EFFECT_DENY || item.PolicyMonitor.Result == policy.POLICY_EFFECT_NEEDS_APPROVAL) {
			item.Blocked = true
			item.Passed = false
			if item.Summary == "" || item.Summary == string(eval.Result) {
				item.Summary = item.PolicyMonitor.Message
			}
			blockedMsgs = append(blockedMsgs, fmt.Sprintf("service %s artifact %s blocked by policy: %s",
				b.ServiceId, aid, item.PolicyMonitor.Message))
		}
		if eval != nil {
			item.OnFail = string(eval.OnFail)
			if len(eval.Reasons) > 0 {
				item.Summary = eval.Reasons[0].Message
			} else {
				item.Summary = string(eval.Result)
			}
		}
		snap.Items = append(snap.Items, item)
		if item.Blocked {
			msg := fmt.Sprintf("service %s artifact %s blocked by quality gate", b.ServiceId, aid)
			if item.Summary != "" {
				msg += ": " + item.Summary
			}
			blockedMsgs = append(blockedMsgs, msg)
		}
	}

	if len(blockedMsgs) > 0 {
		return snap, exception.NewBadRequest("%s: %s", apprelease.BlockerGateBlock, strings.Join(blockedMsgs, "; "))
	}
	return snap, nil
}

// monitorStagePolicy 在阶段质量门禁旁运行当前 active PolicyBundle（monitor 模式）。
// 只把决策记录到 gate_snapshot，不影响 Passed / Blocked；没有 active bundle 时不写无意义日志。
func (i *ApplicationReleaseServiceImpl) monitorStagePolicy(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	stage *apprelease.ReleaseStage,
	b apprelease.ServiceBinding,
	eval *artifact.ArtifactQualityEval,
) *policy.PolicyDecision {
	input := map[string]any{
		"release_id":      rel.Id,
		"stage_key":       stage.StageKey,
		"environment_id":  stage.EnvironmentId,
		"service_id":      b.ServiceId,
		"artifact_id":     b.ArtifactId,
		"quality_result":  string(eval.Result),
		"quality_blocked": eval.Blocked,
	}
	if eval.Criticality != "" {
		input["criticality"] = string(eval.Criticality)
	}
	// OPA 是首选评估器；配置 SHIPDECK_OPA_URL 后优先调用外部 OPA 服务。未配置时保留下面的 expr monitor。
	if opa := policy.NewOPAClientFromEnv(); opa != nil {
		dec, err := opa.Evaluate(ctx, "apprelease.stage.gate", input)
		if err != nil {
			return &policy.PolicyDecision{
				Namespace: rel.Namespace, Action: "apprelease.stage.gate", Engine: "opa",
				Result: policy.POLICY_EFFECT_WARN, Message: "opa monitor error: " + err.Error(),
			}
		}
		dec.Namespace = rel.Namespace
		if err := policy.RecordPolicyDecision(ctx, dec); err != nil && i.log != nil {
			i.log.Warn().Err(err).Str("release_id", rel.Id).Msg("record opa policy decision failed")
		}
		return dec
	}
	svc := policy.GetService()
	if svc == nil {
		return nil
	}
	bundles, err := svc.QueryPolicyBundles(ctx, &policy.QueryPolicyBundlesRequest{Namespace: rel.Namespace, Limit: 50})
	if err != nil || bundles == nil {
		return nil
	}
	active := false
	for _, bundle := range bundles.Items {
		if bundle != nil && bundle.Status == policy.POLICY_BUNDLE_STATUS_ACTIVE {
			active = true
			break
		}
	}
	if !active {
		return nil
	}
	dec, err := svc.EvaluatePolicy(ctx, &policy.EvaluatePolicyRequest{
		Namespace: rel.Namespace, Action: "apprelease.stage.gate", Input: input,
	})
	if err != nil {
		return &policy.PolicyDecision{
			Namespace: rel.Namespace,
			Action:    "apprelease.stage.gate",
			Result:    policy.POLICY_EFFECT_WARN,
			Message:   "policy monitor error: " + err.Error(),
		}
	}
	return dec
}

// policyEnforceEnabled 默认 monitor；只有显式设置 SHIPDECK_OPA_MODE=enforce 才让
// OPA 的 deny / needs_approval 参与阻断。这样本地先观察，不会因为刚接入策略就误拦发布。
func policyEnforceEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("SHIPDECK_OPA_MODE")), "enforce")
}
