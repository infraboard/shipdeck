package tasks

import (
	"context"
	"github.com/infraboard/shipdeck/agent/script"
	"fmt"
)

// RunTask resolves the runner by spec.Name and runs the task.
func RunTask(ctx context.Context, spec *RunTaskRequest) (*script.ExecutionResult, error) {
	runner := GetTaskRunner(spec.Name)
	if runner == nil {
		return nil, fmt.Errorf("task runner %q not found", spec.Name)
	}
	return runner.Run(ctx, spec)
}
