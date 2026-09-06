package pipeline

import (
	"github.com/infraboard/shipdeck/server/flow/task"
	"strings"
)

// builtinParamValue 解析内置变量（如 run_by）。
func (p *PipelineTask) builtinParamValue(name string, selfTask *task.Task) (string, bool) {
	key := strings.TrimSpace(name)
	switch strings.ToLower(key) {
	case "run_by":
		if p != nil && strings.TrimSpace(p.RunBy) != "" {
			return p.RunBy, true
		}
		if selfTask != nil && strings.TrimSpace(selfTask.RunBy) != "" {
			return selfTask.RunBy, true
		}
		return "", true
	case "pipeline_task_id":
		if p != nil {
			return p.Id, true
		}
		return "", true
	case "task_id":
		if selfTask != nil && strings.TrimSpace(selfTask.Id) != "" {
			return selfTask.Id, true
		}
		return "", true
	case "namespace":
		if p != nil && p.RunPipelineRequest != nil {
			return p.Namespace, true
		}
		return "", true
	default:
		return "", false
	}
}
