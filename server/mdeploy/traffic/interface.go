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
	// SyncBlueGreenFromReady 按泳道两侧 Ready 副本占比写 Upstream 权重（蓝绿副本驱动）。
	SyncBlueGreenFromReady(context.Context, *SyncBlueGreenFromReadyRequest) (*TrafficOp, error)
	ApplyWhitelist(context.Context, *ApplyWhitelistRequest) (*TrafficOp, error)
	// SelectReleaseTagSlot 按本场 x-release-tag 把请求送进临时槽。标签为空则撤掉这条路由。
	SelectReleaseTagSlot(context.Context, *SelectReleaseTagSlotRequest) error
	// InstallAdmitPlugin 在入口路由挂上 shipdeck-admit，让数据面拉取这份网关的快照。
	InstallAdmitPlugin(context.Context, *InstallAdmitPluginRequest) error
	SyncGatewayReleaseTag(context.Context, *SyncGatewayReleaseTagRequest) (*TrafficOp, error)
	ObserveTraffic(context.Context, *ObserveTrafficRequest) (*ObserveResult, error)
	ReleaseGray(context.Context, *ReleaseGrayRequest) error
	QueryTrafficOp(context.Context, *QueryTrafficOpRequest) (*types.Set[*TrafficOp], error)
	DescribeTrafficOp(context.Context, *DescribeTrafficOpRequest) (*TrafficOp, error)
	RestoreBaselineServing(context.Context, *RestoreServingRequest) (*TrafficOp, error)
}
