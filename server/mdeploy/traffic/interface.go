package traffic

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "traffic"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	SwitchTraffic(context.Context, *SwitchTrafficRequest) (*TrafficOp, error)
	PromoteWeight(context.Context, *PromoteWeightRequest) (*TrafficOp, error)
	ApplyWhitelist(context.Context, *ApplyWhitelistRequest) (*TrafficOp, error)
	SyncGatewayReleaseTag(context.Context, *SyncGatewayReleaseTagRequest) (*TrafficOp, error)
	ObserveTraffic(context.Context, *ObserveTrafficRequest) (*ObserveResult, error)
	ReleaseGray(context.Context, *ReleaseGrayRequest) error
	QueryTrafficOp(context.Context, *QueryTrafficOpRequest) (*types.Set[*TrafficOp], error)
	DescribeTrafficOp(context.Context, *DescribeTrafficOpRequest) (*TrafficOp, error)
	RestoreBaselineServing(context.Context, *RestoreServingRequest) (*TrafficOp, error)
}
