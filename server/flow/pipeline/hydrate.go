package pipeline

import (
	"strings"

	"github.com/infraboard/shipdeck/server/flow/task"
)

// NeedsJobHydrate 判断内联任务是否仍需按 RefJobName 物化 Job。
// 已具备 runner_spec 且 Name 为已知 runner_type 时跳过。
func NeedsJobHydrate(t *task.Task) bool {
	if t == nil {
		return false
	}
	if len(t.RunnerSpec) == 0 {
		return true
	}
	name := strings.TrimSpace(t.Name)
	switch task.RUNNER_TYPE(name) {
	case task.RUNNER_TYPE_DOCKER_RUNNER, task.RUNNER_TYPE_K8S_RUNNER:
		return false
	default:
		return strings.TrimSpace(t.RefJobName) != ""
	}
}
