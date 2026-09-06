package impl

import (
	"context"
	"strings"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

const labelReleaseSessionID = "release_session_id"

func (i *ReleaseSessionServiceImpl) linkSessionToPipelineTask(ctx context.Context, sess *releasesession.ReleaseSession) {
	if sess == nil {
		return
	}
	taskID := strings.TrimSpace(sess.TaskId)
	sessionID := strings.TrimSpace(sess.Id)
	if taskID == "" || sessionID == "" {
		return
	}
	ins, err := task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(taskID))
	if err != nil {
		i.log.Warn().Err(err).Str("task_id", taskID).Str("session_id", sessionID).Msg("link release session to task: describe failed")
		return
	}
	ins.InitEmbeddedFields()
	out := ins.Output
	if out == nil {
		out = map[string]string{}
	}
	out[labelReleaseSessionID] = sessionID
	out["awaiting_session"] = "true"

	label := ins.Label
	if label == nil {
		label = map[string]string{}
	}
	label[labelReleaseSessionID] = sessionID

	if err := datasource.DBFromCtx(ctx).Model(&task.Task{}).Where("id = ?", taskID).
		Updates(map[string]any{
			"output": out,
			"label":  label,
		}).Error; err != nil {
		i.log.Warn().Err(err).Str("task_id", taskID).Str("session_id", sessionID).Msg("link release session to task: update failed")
	}
}
