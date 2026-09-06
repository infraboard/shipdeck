package agent_metric

import (
	"context"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const AppName = "agent_metric"

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

// Service Agent 运行实例指标。不包含 Agent Gateway。
type Service interface {
	Save(ctx context.Context, in *Metric) error
	Query(ctx context.Context, in *QueryRequest) (*types.Set[*Metric], error)
	DescribeLatest(ctx context.Context, agentId string) (*Metric, error)
	Clean(ctx context.Context, in *CleanRequest) (*CleanResponse, error)
}

func NewCleanRequest(beforeHours int64) *CleanRequest {
	return &CleanRequest{BeforeHours: beforeHours}
}

type CleanRequest struct {
	BeforeHours int64 `json:"before_hours"`
}

type CleanResponse struct {
	Deleted int64 `json:"deleted"`
}

func NewQueryRequest(agentId string) *QueryRequest {
	return &QueryRequest{
		PageRequest: *request.NewDefaultPageRequest(),
		AgentId:     agentId,
	}
}

type QueryRequest struct {
	request.PageRequest
	AgentId string `json:"agent_id" form:"agent_id" query:"agent_id"`
	// Hours 回溯小时数（相对 now）；>0 时按 report_time >= now-Hours 过滤。
	// 库默认保留约 24h（CleanBeforeHours），更长窗口可能无数据。
	Hours int64 `json:"hours" form:"hours" query:"hours"`
}
