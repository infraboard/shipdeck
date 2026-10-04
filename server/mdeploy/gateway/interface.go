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
	GetMetrics(context.Context, string, string) (*GatewayMetrics, error)
	ResolveAdmitTarget(context.Context, string, string, string, string) (string, string, error)
	DescribeAdmit(context.Context, string, string) (*AdmitView, error)
	DescribeAdmitRule(context.Context, string, string, string) (*AdmitRuleView, error)
	SaveAdmitMode(context.Context, *SaveAdmitModeRequest) (*AdmitConfig, error)
	UpsertAdmitRule(context.Context, *UpsertAdmitRuleRequest) (*AdmitRuleSaveResult, error)
	SyncAdmit(context.Context, string, string) (*AdmitSyncResult, error)
	SyncAdmitRule(context.Context, string, string, string) (*AdmitSyncResult, error)
	RetryStaleAdmitSyncs(context.Context) (int, error)
	PullAdmitSnapshot(context.Context, string, string) (*AdmitSnapshot, error)
	AckAdmit(context.Context, *AdmitAckRequest) (*AdmitSyncResult, error)
	MarkDeleteAdmitRule(context.Context, *MarkDeleteAdmitRuleRequest) (*AdmitRuleSaveResult, error)
}
