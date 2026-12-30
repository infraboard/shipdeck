package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/artifact"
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
		if err != nil {
			item.Summary = err.Error()
			snap.Items = append(snap.Items, item)
			blockedMsgs = append(blockedMsgs, fmt.Sprintf("service %s artifact %s: %s", b.ServiceId, aid, err.Error()))
			continue
		}
		item.Passed = eval != nil && eval.Result != artifact.QUALITY_EVAL_FAIL
		item.Blocked = eval != nil && eval.Blocked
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
