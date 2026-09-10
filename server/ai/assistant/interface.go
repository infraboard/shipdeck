package assistant

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/ai/correlate"
)

// APP_NAME IoC 注册名与 HTTP 路径段：/api/devops-server/v1/assistant
const APP_NAME = "assistant"

// GetService 获取 AI 助手服务单例。
func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

// Service AI 控制面：Context Pack 组装与页内对话。
type Service interface {
	GetCatalog(ctx context.Context) *AICatalog
	BuildContextPack(ctx context.Context, ref *ContextRef) (*ContextPack, error)
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	CorrelateChanges(ctx context.Context, in *correlate.Request) (*ContextPack, error)
	GetReportExcerpt(ctx context.Context, in *ReportExcerptRequest) (*ReportExcerptResponse, error)
	SearchOpenAPI(ctx context.Context, in *OpenAPISearchRequest) (*OpenAPISearchResponse, error)
	ChatOps(ctx context.Context, in *ChatOpsRequest) (*ChatOpsResponse, error)
	ChatOpsIngress(ctx context.Context, in *ChatOpsIngressRequest) (*ChatOpsIngressResponse, error)
}
