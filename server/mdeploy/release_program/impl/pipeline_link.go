package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"
	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

const labelReleaseProgramID = "release_program_id"

func (i *ReleaseProgramServiceImpl) linkProgramToPipelineTask(ctx context.Context, program *releaseprogram.ReleaseProgram) {
	if program == nil {
		return
	}
	taskID := strings.TrimSpace(program.TaskId)
	programID := strings.TrimSpace(program.Id)
	if taskID == "" || programID == "" {
		return
	}
	ins, err := task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(taskID))
	if err != nil {
		i.log.Warn().Err(err).Str("task_id", taskID).Str("program_id", programID).Msg("link release program to task: describe failed")
		return
	}
	ins.InitEmbeddedFields()
	out := ins.Output
	if out == nil {
		out = map[string]string{}
	}
	out[labelReleaseProgramID] = programID
	out["awaiting_program"] = "true"
	out["release_tag"] = strings.TrimSpace(program.ReleaseTag)

	label := ins.Label
	if label == nil {
		label = map[string]string{}
	}
	label[labelReleaseProgramID] = programID

	if err := datasource.DBFromCtx(ctx).Model(&task.Task{}).Where("id = ?", taskID).
		Updates(map[string]any{
			"output": out,
			"label":  label,
		}).Error; err != nil {
		i.log.Warn().Err(err).Str("task_id", taskID).Str("program_id", programID).Msg("link release program to task: update failed")
	}
}

func (i *ReleaseProgramServiceImpl) resumePipelineWait(ctx context.Context, program *releaseprogram.ReleaseProgram, success bool) {
	if program == nil {
		return
	}
	pipelineTaskID, taskID, ok := releasesession.ParsePipelineWaitToken(program.PipelineWaitToken)
	if !ok {
		pipelineTaskID = strings.TrimSpace(program.PipelineTaskId)
		taskID = strings.TrimSpace(program.TaskId)
		if pipelineTaskID == "" || taskID == "" {
			return
		}
	}
	if pipelineTaskID == "" || taskID == "" {
		return
	}

	if tk, err := task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(taskID)); err == nil && tk != nil {
		if tk.Status.IsComplete() {
			i.log.Debug().
				Str("program_id", program.Id).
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
			Str("program_id", program.Id).
			Str("pipeline_task_id", pipelineTaskID).
			Str("task_id", taskID).
			Msg("pipeline resume after release program failed")
	}
}
