package airesource

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

// APP_NAME IoC 名与 HTTP 路径段：/api/devops-server/v1/ai_resource
const APP_NAME = "ai_resource"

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

// Service 空间 AI 资源：代码内置 ∪ 平台覆盖 ∪ 空间覆盖。
type Service interface {
	Search(ctx context.Context, req *SearchRequest) (*types.Set[*Hit], error)
	Get(ctx context.Context, req *GetRequest) (*Hit, error)
	Directory(ctx context.Context, req *DirectoryRequest) (*types.Set[*Hit], error)
	ApplyPlan(ctx context.Context, req *ApplyPlanRequest) (*ApplyPlan, error)
	Export(ctx context.Context, req *ExportRequest) (*ExportBundle, error)
	UpsertOverlay(ctx context.Context, req *UpsertOverlayRequest) (*Resource, error)
	DeleteOverlay(ctx context.Context, req *DeleteOverlayRequest) error
	DirectoryBaselines(ctx context.Context, req *DirectoryBaselinesRequest) (*types.Set[*Hit], error)
	GetBaseline(ctx context.Context, req *GetRequest) (*Hit, error)
	UpsertBaseline(ctx context.Context, req *UpsertBaselineRequest) (*Resource, error)
	DeleteBaseline(ctx context.Context, req *DeleteBaselineRequest) error
}
