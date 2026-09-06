package releasesession

import "strings"

// ParsePipelineWaitToken 解析 pipeline_task_id|task_id。
func ParsePipelineWaitToken(token string) (pipelineTaskID, taskID string, ok bool) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", "", false
	}
	parts := strings.SplitN(token, "|", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	pipelineTaskID = strings.TrimSpace(parts[0])
	taskID = strings.TrimSpace(parts[1])
	if pipelineTaskID == "" || taskID == "" {
		return "", "", false
	}
	return pipelineTaskID, taskID, true
}

// ApplyPipelineLinkFields 从 wait token 或显式字段补齐 PipelineTaskId / TaskId。
func (r *CreateReleaseSessionSpec) ApplyPipelineLinkFields() {
	if r == nil {
		return
	}
	if pt, tid, ok := ParsePipelineWaitToken(r.PipelineWaitToken); ok {
		if strings.TrimSpace(r.PipelineTaskId) == "" {
			r.PipelineTaskId = pt
		}
		if strings.TrimSpace(r.TaskId) == "" {
			r.TaskId = tid
		}
	}
}
