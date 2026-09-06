package connect

import (
	"errors"

	"github.com/infraboard/shipdeck/server/flow/agent"
)

var errTaskAlreadyExecuting = errors.New("task already executing")

func effectiveMaxRunning(hint *int) int {
	if hint == nil {
		return 1
	}
	return *hint
}

func shouldRejectOccupancy(executing, max int) bool {
	return max != 0 && executing > max
}

func rejectNewTaskRun(draining bool, executing, max int) error {
	if draining {
		return agent.NewError(agent.CodeAgentDraining, "agent draining")
	}
	if shouldRejectOccupancy(executing, max) {
		return agent.NewError(agent.CodeAgentOccupancyReject, "local executing at max_running")
	}
	return nil
}

func (c *Client) claimExecuting(taskID, name string) error {
	if _, loaded := c.executing.LoadOrStore(taskID, name); loaded {
		return errTaskAlreadyExecuting
	}
	return nil
}

func (c *Client) releaseExecuting(taskID string) {
	c.executing.Delete(taskID)
}

func (c *Client) executingCount() int {
	n := 0
	c.executing.Range(func(_, _ any) bool {
		n++
		return true
	})
	return n
}
