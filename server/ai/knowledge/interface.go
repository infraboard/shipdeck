package knowledge

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

// APP_NAME IoC 名与 HTTP 路径段：/api/devops-server/v1/ai_knowledge
const APP_NAME = "ai_knowledge"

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

// Service 空间知识 / Runbook。
type Service interface {
	ListForSurface(ctx context.Context, namespace, surface string) ([]*Entry, error)
	Query(ctx context.Context, req *QueryEntryRequest) (*types.Set[*Entry], error)
	Upsert(ctx context.Context, req *UpsertEntryRequest) (*Entry, error)
	Delete(ctx context.Context, req *DeleteEntryRequest) error
}
