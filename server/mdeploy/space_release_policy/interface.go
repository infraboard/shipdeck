package spacereleasepolicy

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	// DescribeByNamespace 无记录返回空默认结构（不 404）；含 extras 回落并可选落库迁移。
	DescribeByNamespace(ctx context.Context, namespace string) (*SpaceReleasePolicy, error)
	// Upsert 按 namespace 创建或更新；写后清理对应 apprelease.* extras。
	Upsert(ctx context.Context, in *UpsertSpaceReleasePolicyRequest) (*SpaceReleasePolicy, error)
}
