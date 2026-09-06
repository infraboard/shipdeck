package client

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/task"
	tasklog "github.com/infraboard/shipdeck/server/flow/task_log"
	"fmt"

	"github.com/infraboard/mcube/v2/types"
)

func (c *ServerClient) RunTask(ctx context.Context, req *task.TaskSpec) (*task.Task, error) {
	result := &task.Task{}
	_, err := c.client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(result).
		Post("/api/devops_server/v1/tasks")
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ServerClient) DescribeTask(ctx context.Context, id string) (*task.Task, error) {
	result := &task.Task{}
	_, err := c.client.R().
		SetContext(ctx).
		SetResult(result).
		Get(fmt.Sprintf("/api/devops_server/v1/tasks/%s", id))
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ServerClient) QueryTaskLog(ctx context.Context, taskId string) (*types.Set[*tasklog.TaskLog], error) {
	result := types.NewSet[*tasklog.TaskLog]()
	_, err := c.client.R().
		SetContext(ctx).
		SetResult(result).
		Get(fmt.Sprintf("/api/devops_server/v1/task_log/tasks/%s", taskId))
	if err != nil {
		return nil, err
	}
	return result, nil
}
