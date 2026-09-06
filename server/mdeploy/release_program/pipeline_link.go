package releaseprogram

import releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

// ApplyPipelineLinkFields 从 wait token 或显式字段补齐 PipelineTaskId / TaskId。
func (r *CreateReleaseProgramSpec) ApplyPipelineLinkFields() {
	if r == nil {
		return
	}
	if pt, tid, ok := releasesession.ParsePipelineWaitToken(r.PipelineWaitToken); ok {
		if r.PipelineTaskId == "" {
			r.PipelineTaskId = pt
		}
		if r.TaskId == "" {
			r.TaskId = tid
		}
	}
}

func (r *CreateReleaseProgramRequest) ApplyPipelineLinkFields() {
	if r == nil {
		return
	}
	r.CreateReleaseProgramSpec.ApplyPipelineLinkFields()
}
