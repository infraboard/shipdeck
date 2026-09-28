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

func TryService() Service {
	defer func() { _ = recover() }()
	v := ioc.Controller().Get(APP_NAME)
	if v == nil {
		return nil
	}
	s, _ := v.(Service)
	return s
}

// Service AI 控制面：Context Pack 组装与页内对话。
type Service interface {
	GetCatalog(ctx context.Context) *AICatalog
	GetAgentPolicy(ctx context.Context, namespace string) (*SpaceAgentPolicyView, error)
	PutAgentPolicy(ctx context.Context, in *PutSpaceAgentPolicyRequest) (*SpaceAgentPolicyView, error)
	DeleteAgentPolicy(ctx context.Context, namespace string) error
	BuildContextPack(ctx context.Context, ref *ContextRef) (*ContextPack, error)
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	CorrelateChanges(ctx context.Context, in *correlate.Request) (*ContextPack, error)
	GetReportExcerpt(ctx context.Context, in *ReportExcerptRequest) (*ReportExcerptResponse, error)
	ListUncoveredLines(ctx context.Context, in *ListUncoveredLinesRequest) (*ListUncoveredLinesResponse, error)
	ListImageFindings(ctx context.Context, in *ListImageFindingsRequest) (*ListImageFindingsResponse, error)
	ListSastFindings(ctx context.Context, in *ListSastFindingsRequest) (*ListSastFindingsResponse, error)
	ListScaFindings(ctx context.Context, in *ListScaFindingsRequest) (*ListScaFindingsResponse, error)
	SearchOpenAPI(ctx context.Context, in *OpenAPISearchRequest) (*OpenAPISearchResponse, error)
	ChatOps(ctx context.Context, in *ChatOpsRequest) (*ChatOpsResponse, error)
	ChatOpsIngress(ctx context.Context, in *ChatOpsIngressRequest) (*ChatOpsIngressResponse, error)
}
