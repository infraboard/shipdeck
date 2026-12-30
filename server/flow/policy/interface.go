package policy

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreatePolicyBundle(context.Context, *CreatePolicyBundleRequest) (*PolicyBundle, error)
	QueryPolicyBundles(context.Context, *QueryPolicyBundlesRequest) (*PolicyBundleSet, error)
	ActivatePolicyBundle(context.Context, *ActivatePolicyBundleRequest) (*PolicyBundle, error)
	EvaluatePolicy(context.Context, *EvaluatePolicyRequest) (*PolicyDecision, error)
	QueryPolicyDecisions(context.Context, *QueryPolicyDecisionsRequest) (*PolicyDecisionSet, error)
}
