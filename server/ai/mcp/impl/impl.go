package impl

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/shipdeck/server/ai/mcp"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&MCPServiceImpl{})
}

var _ mcp.Service = (*MCPServiceImpl)(nil)

type MCPServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *MCPServiceImpl) Name() string { return mcp.APP_NAME }

func (i *MCPServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	return nil
}

func (i *MCPServiceImpl) ToolSpecs(ctx context.Context) ([]mcp.ToolSpec, error) {
	return []mcp.ToolSpec{
		{Name: "get_context_pack", Description: "组装脱敏 Context Pack（主入口）"},
		{Name: "get_pipeline_task", Description: "任务详情（失败诊断）"},
		{Name: "get_quality_eval", Description: "制品门禁 quality-eval"},
		{Name: "list_release_sessions", Description: "发布会话列表/详情"},
		{Name: "resolve_facility", Description: "按环境+kind 解析 facility（monitor/log）"},
		{Name: "search_events", Description: "审计事件查询"},
		{Name: "correlate_changes", Description: "告警→变更关联（alert_change Pack）"},
		{Name: "get_report_excerpt", Description: "证据报告摘录（截断+脱敏）"},
		{Name: "chatops_ask", Description: "ChatOps 值班问答 + 深链"},
		{Name: "search_openapi", Description: "检索 HTTP API 文档（OpenAPI 精简摘要）"},
		{Name: "call_openapi", Description: "代理调用 OpenAPI（via=mcp；同一 Key 鉴权）"},
	}, nil
}
