package spacebuildpolicy

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	DescribeByNamespace(ctx context.Context, namespace string) (*SpaceBuildPolicy, error)
	Upsert(ctx context.Context, in *UpsertSpaceBuildPolicyRequest) (*SpaceBuildPolicy, error)
}
