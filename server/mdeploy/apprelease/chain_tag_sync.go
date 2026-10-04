package apprelease

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

// RefreshPreSessionReleaseTag 预发会话部署/预览前把 chain_tag_pre 抄到 progress.release_tag。
func RefreshPreSessionReleaseTag(ctx context.Context, sess *releasesession.ReleaseSession) *releasesession.ReleaseSession {
	if sess == nil {
		return nil
	}
	if !strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), string(RELEASE_PHASE_PRE)) {
		return sess
	}
	arID := strings.TrimSpace(sess.ApplicationReleaseId)
	if arID == "" {
		return sess
	}
	var rel ApplicationRelease
	if err := datasource.DBFromCtx(ctx).Where("id = ?", arID).First(&rel).Error; err != nil {
		return sess
	}
	envID := strings.TrimSpace(sess.EnvironmentId)
	stageDirty := false
	for idx := range rel.Stages {
		st := &rel.Stages[idx]
		if strings.TrimSpace(st.EnvironmentId) != envID && strings.TrimSpace(st.StageKey) != envID {
			continue
		}
		tag, wrote, changed := ApplyChainTagPre(rel.Id, st, sess.ReleasePhase, sess.Progress.ReleaseTag)
		if wrote {
			stageDirty = true
		}
		if tag == "" || !changed {
			continue
		}
		sess.Progress.ReleaseTag = tag
		now := time.Now()
		sess.UpdateAt = &now
		_ = datasource.DBFromCtx(ctx).Where("id = ?", sess.Id).Save(sess).Error
	}
	if stageDirty {
		now := time.Now()
		rel.UpdateAt = &now
		_ = datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(&rel).Error
	}
	return sess
}

// LookupPreChainTag 进行中的预发会话上的共用标，给预发 Route 盖头。
func LookupPreChainTag(ctx context.Context, namespace, serviceID, environmentID string) string {
	namespace = strings.TrimSpace(namespace)
	serviceID = strings.TrimSpace(serviceID)
	environmentID = strings.TrimSpace(environmentID)
	if namespace == "" || serviceID == "" || environmentID == "" {
		return ""
	}
	var rows []releasesession.ReleaseSession
	if err := datasource.DBFromCtx(ctx).
		Where("namespace = ? AND service_id = ? AND environment_id = ?", namespace, serviceID, environmentID).
		Find(&rows).Error; err != nil {
		return ""
	}
	for i := range rows {
		sess := RefreshPreSessionReleaseTag(ctx, &rows[i])
		if sess == nil || !sess.Status.IsActive() {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), string(RELEASE_PHASE_PRE)) {
			continue
		}
		if tag := strings.TrimSpace(sess.Progress.ReleaseTag); tag != "" {
			return tag
		}
	}
	return ""
}
