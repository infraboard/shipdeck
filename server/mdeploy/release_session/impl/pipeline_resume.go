package impl

import (
	"context"

	"strings"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func (i *ReleaseSessionServiceImpl) resumePipelineWait(ctx context.Context, sess *releasesession.ReleaseSession, success bool) {
	if sess == nil {
		return
	}
	pipelineTaskID, taskID, ok := releasesession.ParsePipelineWaitToken(sess.PipelineWaitToken)
	if !ok {
		pipelineTaskID = strings.TrimSpace(sess.PipelineTaskId)
		taskID = strings.TrimSpace(sess.TaskId)
		if pipelineTaskID == "" || taskID == "" {
			return
		}
	}
	if pipelineTaskID == "" || taskID == "" {
		return
	}

	// 插件轮询已推进任务终态时，办结回调不再重复 ReportTaskResult。
	if tk, err := task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(taskID)); err == nil && tk != nil {
		if tk.Status.IsComplete() {
			i.log.Debug().
				Str("session_id", sess.Id).
				Str("task_id", taskID).
				Str("status", string(tk.Status)).
				Msg("skip pipeline resume: task already terminal")
			return
		}
	}

	st := task.TaskStatus{Status: task.STATUS_SUCCESS}
	if !success {
		st.Status = task.STATUS_FAILED
	}
	if _, err := pipeline.GetService().ReportTaskResult(ctx, &pipeline.UpdateTaskRequest{
		PipelineTaskId: pipelineTaskID,
		TaskId:         taskID,
		TaskStatus:     &st,
	}); err != nil {
		i.log.Warn().Err(err).
			Str("session_id", sess.Id).
			Str("pipeline_task_id", pipelineTaskID).
			Str("task_id", taskID).
			Msg("pipeline resume after release session failed")
	}
}
