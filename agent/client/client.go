package client

import (
	"context"
	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/agent/tasks"
	"encoding/json"
	"fmt"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"resty.dev/v3"
)

// NewAgentClient 创建一个 AgentClient 对象
func NewAgentClient(url string) *AgentClient {
	return &AgentClient{
		client: resty.New().
			SetTimeout(10*time.Second).
			SetDebug(true).
			SetGenerateCurlCmd(true).
			// body 的 Content-Type 是 application/json
			SetHeader("Content-Type", "application/json").
			SetBaseURL(url).
			AddRequestMiddleware(func(c *resty.Client, r *resty.Request) error {
				fmt.Println("BeforeRequest")
				return nil
			}).
			AddResponseMiddleware(func(c *resty.Client, r *resty.Response) error {
				// 响应拦截器, 处理自定义异常
				if r.IsError() {
					e := &exception.ApiException{}
					if err := json.Unmarshal(r.Bytes(), e); err != nil {
						return err
					}
					return e
				}
				return nil
			}),
	}
}

type AgentClient struct {
	// 基础的 resty 客户端
	client *resty.Client
}

// RunTask 执行任务
func (c *AgentClient) RunTask(ctx context.Context, req *tasks.RunTaskRequest) (*script.ExecutionResult, error) {
	result := &script.ExecutionResult{}
	_, err := c.client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(result).
		Post("/api/devops_agent/v1/tasks")
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetTaskResult 获取任务执行结果
func (c *AgentClient) GetTaskResult(ctx context.Context, taskId string) (*script.ExecutionResult, error) {
	result := &script.ExecutionResult{}
	_, err := c.client.R().
		SetContext(ctx).
		SetResult(result).
		Get(fmt.Sprintf("/api/devops_agent/v1/tasks/%s/result", taskId))
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetTaskLog 获取任务执行日志
func (c *AgentClient) GetTaskLog(ctx context.Context, taskId string) (string, error) {
	res, err := c.client.R().
		SetContext(ctx).
		Get(fmt.Sprintf("/api/devops_agent/v1/tasks/%s/log", taskId))
	if err != nil {
		return "", err
	}
	return res.String(), nil
}
