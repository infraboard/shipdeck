package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// CheckIACApply 是 apply 前置预检：要求同一制品存在最新成功的 iac_plan plugin evidence，
// plan_digest 与本次 plan 一致，并且当前质量门禁没有 blocked。它只返回决策，不执行 apply。
func (i *ArtifactServiceImpl) CheckIACApply(ctx context.Context, in *artifact.CheckIACApplyRequest) (*artifact.CheckIACApplyResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	art, err := i.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{ArtifactId: in.ArtifactId, Namespace: in.Namespace})
	if err != nil {
		return nil, err
	}
	resp := &artifact.CheckIACApplyResponse{ArtifactId: art.Id, PlanDigest: in.PlanDigest}
	db := datasource.DBFromCtx(ctx)
	var ev artifact.PluginEvidence
	perr := db.Where("artifact_id = ? AND schema = ? AND status = ?", art.Id, "devsecops/iac_plan@v1", artifact.EVIDENCE_STATUS_SUCCEEDED).
		Order("recorded_at DESC").First(&ev).Error
	if perr == gorm.ErrRecordNotFound {
		resp.Reason = "未找到成功的 devsecops/iac_plan@v1 插件证据；先运行 iac_plan_normalizer Job"
		return resp, nil
	}
	if perr != nil {
		return nil, perr
	}
	resp.EvidenceId = ev.Id
	gotDigest := strings.TrimSpace(metricText(ev.Metrics["plan_digest"]))
	if gotDigest != in.PlanDigest {
		resp.Reason = "plan_digest 与最新 iac_plan 证据不一致；请重新生成 plan 并运行 normalizer"
		return resp, nil
	}
	eval, err := i.EvaluateQuality(ctx, &artifact.EvaluateQualityRequest{ArtifactId: art.Id, EnvironmentId: art.EnvironmentId, Namespace: art.Namespace})
	if err != nil {
		resp.Reason = "质量门禁评估失败: " + err.Error()
		return resp, nil
	}
	resp.QualityEval = eval
	if eval != nil && eval.Blocked {
		resp.Reason = "质量门禁 blocked"
		if len(eval.Reasons) > 0 {
			resp.Reason += ": " + eval.Reasons[0].Message
		}
		return resp, nil
	}
	resp.Allowed = true
	return resp, nil
}

func metricText(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return strings.TrimSpace(fmt.Sprint(v))
}
