package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/flow/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func environmentType(ctx context.Context, environmentID string) (string, bool) {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return "", true
	}
	if environment.GetService() == nil {
		return "", false
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(environmentID))
	if err != nil || env == nil {
		return "", false
	}
	return strings.ToLower(strings.TrimSpace(string(env.Type))), true
}

type deployVerifyPick struct {
	matched    map[string]*artifact.EvidenceSummary
	unresolved map[string]string
}

func (i *ArtifactServiceImpl) acceptedDeployVerify(ctx context.Context, digest string) deployVerifyPick {
	pick := deployVerifyPick{
		matched:    map[string]*artifact.EvidenceSummary{},
		unresolved: map[string]string{},
	}
	digest = strings.TrimSpace(digest)
	if digest == "" {
		return pick
	}
	type sourceLookup struct {
		value string
		known bool
	}
	sources := map[string]sourceLookup{}
	db := datasource.DBFromCtx(ctx)
	for _, kind := range artifact.DeployVerifyKinds() {
		var rows []artifact.MiscEvidence
		err := db.Where("digest = ? AND misc_kind = ? AND status = ?", digest, kind, artifact.EVIDENCE_STATUS_SUCCEEDED).
			Order("recorded_at DESC").Limit(100).Find(&rows).Error
		if err != nil {
			pick.unresolved[kind] = "没读到发布验证记录，不能确认有没有通过"
			continue
		}
		for _, row := range rows {
			envID, phase, snapshot, targetMode := miscVerifyMeta(row.Payload)
			var source string
			resolved := true
			if envID != "" {
				look, seen := sources[envID]
				if !seen {
					look.value, look.known = environmentType(ctx, envID)
					sources[envID] = look
				}
				source, resolved = artifact.ResolveDeployVerifySource(snapshot, look.value, look.known)
			}
			if !resolved {
				if _, ok := pick.matched[kind]; !ok {
					pick.unresolved[kind] = "没读到来源环境，不能确认是不是测试或集成"
				}
				continue
			}
			if !artifact.AcceptDeployVerifyEvidence("prod", kind, string(row.Status), phase, source, targetMode) {
				continue
			}
			pick.matched[kind] = &artifact.EvidenceSummary{
				Kind:       artifact.EVIDENCE_KIND(kind),
				Id:         row.Id,
				Digest:     row.Digest,
				Status:     row.Status,
				Summary:    row.Summary,
				RecordedAt: row.RecordedAt,
			}
			delete(pick.unresolved, kind)
			break
		}
	}
	return pick
}

func miscVerifyMeta(payload map[string]any) (environmentID, phase, sourceType, targetMode string) {
	return payloadString(payload, "environment_id"),
		payloadString(payload, "phase"),
		payloadString(payload, "environment_type"),
		payloadString(payload, "target_mode")
}

func payloadString(payload map[string]any, key string) string {
	if payload == nil {
		return ""
	}
	v, ok := payload[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}

func (i *ArtifactServiceImpl) GetQualityEnvSettings(ctx context.Context, in *artifact.GetQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var row artifact.ArtifactQualityEnvSettings
	err := db.Where("environment_id = ?", in.EnvironmentId).First(&row).Error
	if err != nil {
		// 未配置则返回默认（不落库）
		return artifact.DefaultQualityEnvSettings(in.EnvironmentId, in.Namespace), nil
	}
	return &row, nil
}

func (i *ArtifactServiceImpl) UpdateQualityEnvSettings(ctx context.Context, in *artifact.UpdateQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var row artifact.ArtifactQualityEnvSettings
	err := db.Where("environment_id = ?", in.EnvironmentId).First(&row).Error
	now := time.Now()
	if err != nil {
		row = *artifact.DefaultQualityEnvSettings(in.EnvironmentId, in.Namespace)
	}
	if in.GateEnabled != nil {
		row.GateEnabled = *in.GateEnabled
	}
	if in.OnFail != "" {
		row.OnFail = in.OnFail
	}
	if in.Namespace != "" {
		row.Namespace = in.Namespace
	}
	row.UpdateBy = in.UpdateBy
	row.UpdateAt = &now
	if err != nil {
		row.CreateAt = now
		if err := db.Create(&row).Error; err != nil {
			return nil, err
		}
		return &row, nil
	}
	if err := db.Save(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (i *ArtifactServiceImpl) EvaluateQuality(ctx context.Context, in *artifact.EvaluateQualityRequest) (*artifact.ArtifactQualityEval, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}

	art, err := i.DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(in.ArtifactId))
	if err != nil {
		return nil, err
	}
	if in.Namespace != "" && art.Namespace != "" && art.Namespace != in.Namespace {
		return nil, exception.NewNotFound("artifact %s not found", in.ArtifactId)
	}

	envID := in.EnvironmentId
	if envID == "" {
		envID = art.EnvironmentId
	}

	envSettings, err := i.GetQualityEnvSettings(ctx, &artifact.GetQualityEnvSettingsRequest{
		EnvironmentId: envID,
		Namespace:     art.Namespace,
	})
	if err != nil {
		return nil, err
	}

	criticality := in.Criticality
	if criticality == "" {
		criticality = i.resolveServiceCriticality(ctx, art)
	}
	if criticality == "" {
		criticality = artifact.ProfileCriticalityMedium
	}

	profile, err := i.GetQualityProfile(ctx, criticality)
	if err != nil {
		return nil, err
	}
	profileSource := "system"
	nsForSpace := art.Namespace
	if nsForSpace == "" {
		nsForSpace = in.Namespace
	}
	if spacePol, serr := i.loadSpaceQualityPolicy(ctx, nsForSpace); serr != nil {
		return nil, serr
	} else if spacePol != nil {
		resolved := artifact.ResolveSpaceQualityProfile(profile, spacePol)
		if spacePol.Mode == artifact.SPACE_QUALITY_MODE_CUSTOM && resolved != profile {
			profileSource = "space"
		}
		profile = resolved
	}

	bundle, err := i.ListArtifactEvidence(ctx, &artifact.ListArtifactEvidenceRequest{
		ArtifactId: art.Id,
		History:    false,
		Namespace:  art.Namespace,
	})
	if err != nil {
		return nil, err
	}
	// Latest 已优先 succeeded；评估直接使用，避免 History 窗口漏掉成功证据
	latest := bundle.Latest
	if latest == nil {
		latest = map[string]*artifact.EvidenceSummary{}
	}
	targetType, known := environmentType(ctx, envID)
	switch {
	case !known:
		for _, rule := range profile.Rules {
			if !artifact.IsDeployVerifyKind(string(rule.Kind)) || !rule.Require {
				continue
			}
			latest[string(rule.Kind)] = &artifact.EvidenceSummary{
				Kind:    rule.Kind,
				Status:  artifact.EVIDENCE_STATUS_FAILED,
				Summary: "没读到目标环境类型，不能确认是不是生产",
			}
		}
	case !strings.EqualFold(targetType, "prod"):
		profile = artifact.ProfileWithoutDeployVerify(profile)
	default:
		pick := i.acceptedDeployVerify(ctx, art.Digest)
		for kind, ev := range pick.matched {
			latest[kind] = ev
		}
		if profile != nil {
			for _, rule := range profile.Rules {
				kind := string(rule.Kind)
				if !artifact.IsDeployVerifyKind(kind) || !rule.Require {
					continue
				}
				if _, ok := latest[kind]; ok {
					continue
				}
				if msg := pick.unresolved[kind]; msg != "" {
					latest[kind] = &artifact.EvidenceSummary{
						Kind:    rule.Kind,
						Status:  artifact.EVIDENCE_STATUS_FAILED,
						Summary: msg,
					}
				}
			}
		}
	}

	eval := &artifact.ArtifactQualityEval{
		ArtifactId:    art.Id,
		Digest:        art.Digest,
		ServiceId:     art.ServiceId,
		Criticality:   criticality,
		ProfileId:     profile.Id,
		ProfileName:   profile.Name,
		ProfileSource: profileSource,
		EnvironmentId: envID,
		GateEnabled:   envSettings.GateEnabled,
		OnFail:        envSettings.OnFail,
		EvaluatedAt:   time.Now(),
		Reasons:       []artifact.QualityEvalReason{},
		KindResults:   []artifact.QualityEvalReason{},
	}

	if !profile.Enabled || !envSettings.GateEnabled || envSettings.OnFail == artifact.QUALITY_ON_FAIL_OFF {
		eval.Result = artifact.QUALITY_EVAL_OFF
		eval.Blocked = false
		return eval, nil
	}

	profilePass, kindResults := artifact.EvaluateAgainstProfile(profile, latest)
	eval.KindResults = kindResults
	for _, kr := range kindResults {
		if !kr.Passed {
			eval.Reasons = append(eval.Reasons, kr)
		}
	}

	if profilePass {
		eval.Result = artifact.QUALITY_EVAL_PASS
		eval.Blocked = false
		return eval, nil
	}

	switch envSettings.OnFail {
	case artifact.QUALITY_ON_FAIL_BLOCK:
		eval.Result = artifact.QUALITY_EVAL_FAIL
		eval.Blocked = true
	case artifact.QUALITY_ON_FAIL_WARN:
		eval.Result = artifact.QUALITY_EVAL_WARN
		eval.Blocked = false
	default:
		eval.Result = artifact.QUALITY_EVAL_FAIL
		eval.Blocked = false
	}
	return eval, nil
}

func (i *ArtifactServiceImpl) BatchEvaluateQuality(ctx context.Context, in *artifact.BatchEvaluateQualityRequest) (*artifact.BatchEvaluateQualityResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	out := &artifact.BatchEvaluateQualityResponse{
		Items: make([]*artifact.QualityEvalSummary, 0, len(in.ArtifactIds)),
	}
	for _, id := range in.ArtifactIds {
		eval, err := i.EvaluateQuality(ctx, &artifact.EvaluateQualityRequest{
			ArtifactId:    id,
			EnvironmentId: in.EnvironmentId,
			Namespace:     in.Namespace,
		})
		if err != nil {
			// 单条失败不拖垮整批：记为 fail 摘要
			out.Items = append(out.Items, &artifact.QualityEvalSummary{
				ArtifactId: id,
				Result:     artifact.QUALITY_EVAL_FAIL,
				Blocked:    false,
			})
			continue
		}
		out.Items = append(out.Items, &artifact.QualityEvalSummary{
			ArtifactId:  eval.ArtifactId,
			Result:      eval.Result,
			Blocked:     eval.Blocked,
			Criticality: eval.Criticality,
			OnFail:      eval.OnFail,
			ReasonCount: len(eval.Reasons),
		})
	}
	return out, nil
}

func (i *ArtifactServiceImpl) resolveServiceCriticality(ctx context.Context, art *artifact.AppArtifact) string {
	if art == nil || strings.TrimSpace(art.ServiceId) == "" {
		return ""
	}
	// 直接按服务 Id 查，避免强制 application_id
	var svc application.AppService
	db := datasource.DBFromCtx(ctx).Where("id = ?", art.ServiceId)
	if art.Namespace != "" {
		db = db.Where("namespace = ?", art.Namespace)
	}
	if err := db.First(&svc).Error; err != nil {
		return ""
	}
	c := strings.ToLower(strings.TrimSpace(string(svc.Criticality)))
	if artifact.ValidProfileCriticality(c) {
		return c
	}
	return artifact.ProfileCriticalityMedium
}
