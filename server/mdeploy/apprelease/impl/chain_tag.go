package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func persistChainTagPreOnSession(ctx context.Context, rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage, sess *releasesession.ReleaseSession) error {
	if rel == nil || stage == nil || sess == nil {
		return nil
	}
	tag, _, sessChanged := apprelease.ApplyChainTagPre(rel.Id, stage, sess.ReleasePhase, sess.Progress.ReleaseTag)
	if tag == "" || !sessChanged {
		return nil
	}
	sess.Progress.ReleaseTag = tag
	now := time.Now()
	sess.UpdateAt = &now
	return datasource.DBFromCtx(ctx).Where("id = ?", sess.Id).Save(sess).Error
}

func (i *ApplicationReleaseServiceImpl) backfillChainTagPre(ctx context.Context, rel *apprelease.ApplicationRelease) {
	if rel == nil || strings.TrimSpace(rel.Id) == "" {
		return
	}
	var rows []releasesession.ReleaseSession
	if err := datasource.DBFromCtx(ctx).
		Where("application_release_id = ?", rel.Id).
		Find(&rows).Error; err != nil {
		return
	}
	byEnv := map[string][]*releasesession.ReleaseSession{}
	for idx := range rows {
		sess := &rows[idx]
		if !strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), string(apprelease.RELEASE_PHASE_PRE)) {
			continue
		}
		if !sess.Status.IsActive() {
			continue
		}
		env := strings.TrimSpace(sess.EnvironmentId)
		byEnv[env] = append(byEnv[env], sess)
	}
	if len(byEnv) == 0 {
		return
	}
	stageDirty := false
	for idx := range rel.Stages {
		st := &rel.Stages[idx]
		list := byEnv[strings.TrimSpace(st.EnvironmentId)]
		if len(list) == 0 {
			continue
		}
		for _, sess := range list {
			tag, wrote, sessChanged := apprelease.ApplyChainTagPre(rel.Id, st, sess.ReleasePhase, sess.Progress.ReleaseTag)
			if wrote {
				stageDirty = true
			}
			if tag == "" || !sessChanged {
				continue
			}
			sess.Progress.ReleaseTag = tag
			now := time.Now()
			sess.UpdateAt = &now
			_ = datasource.DBFromCtx(ctx).Where("id = ?", sess.Id).Save(sess).Error
		}
	}
	if stageDirty {
		touch(rel)
		_ = datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error
	}
}
