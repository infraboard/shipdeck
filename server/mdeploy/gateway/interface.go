package gateway

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	QueryGateway(context.Context, *QueryGatewayRequest) (*types.Set[*Gateway], error)
	DescribeGateway(context.Context, string, string) (*Gateway, error)
	CreateGateway(context.Context, *CreateGatewayRequest) (*Gateway, error)
	UpdateGateway(context.Context, *UpdateGatewayRequest) (*Gateway, error)
	DeleteGateway(context.Context, string, string, string) (*Gateway, error)
	ProbeGateway(context.Context, *ProbeGatewayRequest) (*GatewayProbe, error)
	ListRoutes(context.Context, string, string) ([]GatewayRoute, *GatewayProbe, error)
	ListUpstreams(context.Context, string, string) ([]GatewayUpstream, *GatewayProbe, error)
	ListBindings(context.Context, string, string) ([]GatewayBinding, error)
	// DescribeGatewayUsage 引用态势：退役 / 删除前先查引用（APISIX_K8S_MIGRATION.md §5.1）。
	DescribeGatewayUsage(context.Context, string, string) (*GatewayUsage, error)
	// ReconcileDataPlane 按账本重渲染本网关下的正式 / 预发数据面（幂等；解锁 A40）。
	ReconcileDataPlane(context.Context, *DataPlaneReconcileRequest) (*DataPlaneReconcileResult, error)
	// PruneOrphans 清理真孤儿路由 / 上游（只删左连不上且不在账本在用集合里的资源）。
	PruneOrphans(context.Context, *PruneOrphansRequest) (*PruneOrphansResult, error)
	GetMetrics(context.Context, string, string) (*GatewayMetrics, error)
	ResolveAdmitTarget(context.Context, string, string, string, string) (string, string, error)
	DescribeAdmit(context.Context, string, string) (*AdmitView, error)
	DescribeAdmitRule(context.Context, string, string, string) (*AdmitRuleView, error)
	SaveAdmitMode(context.Context, *SaveAdmitModeRequest) (*AdmitConfig, error)
	// CopyAdmitMode 把白名单识别方式（mode/keys/凭据 ✓）从来源网关搬到目标网关（A35 ✓）。
	// 规则本身**不搬** ✓（由会话路径按 release_tag 重建 ✓）。
	CopyAdmitMode(context.Context, *CopyAdmitModeRequest) (*CopyAdmitModeResult, error)
	UpsertAdmitRule(context.Context, *UpsertAdmitRuleRequest) (*AdmitRuleSaveResult, error)
	SyncAdmit(context.Context, string, string) (*AdmitSyncResult, error)
	SyncAdmitRule(context.Context, string, string, string) (*AdmitSyncResult, error)
	RetryStaleAdmitSyncs(context.Context) (int, error)
	PullAdmitSnapshot(context.Context, string, string) (*AdmitSnapshot, error)
	AckAdmit(context.Context, *AdmitAckRequest) (*AdmitSyncResult, error)
	MarkDeleteAdmitRule(context.Context, *MarkDeleteAdmitRuleRequest) (*AdmitRuleSaveResult, error)
}
