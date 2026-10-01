package releaseprogram

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
)

const APP_NAME = "release_program"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreateReleaseProgram(context.Context, *CreateReleaseProgramRequest) (*ReleaseProgramDetail, error)
	AdoptReleaseProgram(context.Context, *AdoptReleaseProgramRequest) (*ReleaseProgramDetail, error)
	QueryReleaseProgram(context.Context, *QueryReleaseProgramRequest) (*types.Set[*ReleaseProgramDetail], error)
	DescribeReleaseProgram(context.Context, *DescribeReleaseProgramRequest) (*ReleaseProgramDetail, error)
	CompleteReleaseProgram(context.Context, *CompleteReleaseProgramRequest) (*ReleaseProgramDetail, error)
	CancelReleaseProgram(context.Context, *CancelReleaseProgramRequest) (*ReleaseProgramDetail, error)
	SyncEntryGateway(context.Context, *SyncEntryGatewayRequest) (*ReleaseProgramDetail, error)
	UpdateDyePolicy(context.Context, *UpdateDyePolicyRequest) (*ReleaseProgramDetail, error)
	DescribeAdmit(context.Context, string, string) (*AdmitForm, error)
	SaveAdmit(context.Context, *SaveAdmitRequest) (*AdmitForm, error)
	MarkDeleteAdmit(context.Context, string, string) (*AdmitForm, error)
	SyncAdmit(context.Context, string, string) (*gateway.AdmitSyncResult, error)
	ReconcileProgramStatus(context.Context, string, string) error
	GetCatalog(context.Context, string) (*ReleaseProgramCatalog, error)
	CreateLinkTemplate(context.Context, *CreateLinkTemplateRequest) (*LinkTemplate, error)
	QueryLinkTemplate(context.Context, *QueryLinkTemplateRequest) (*types.Set[*LinkTemplate], error)
	DescribeLinkTemplate(context.Context, *DescribeLinkTemplateRequest) (*LinkTemplate, error)
	UpdateLinkTemplate(context.Context, string, *UpdateLinkTemplateRequest) (*LinkTemplate, error)
	DeleteLinkTemplate(context.Context, *DeleteLinkTemplateRequest) error
}
