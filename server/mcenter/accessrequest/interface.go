package accessrequest

import (
	"context"
	"github.com/infraboard/shipdeck/server/common"
	"slices"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const AppName = "access_request"

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

type Service interface {
	Create(context.Context, *CreateAccessRequest) (*AccessRequest, error)
	Query(context.Context, *QueryAccessRequest) (*types.Set[*AccessRequest], error)
	Describe(context.Context, *DescribeAccessRequest) (*AccessRequest, error)
	Approve(context.Context, *ReviewAccessRequest, uint64) (*AccessRequest, error)
	Reject(context.Context, *ReviewAccessRequest, uint64) (*AccessRequest, error)
	Cancel(context.Context, *CancelAccessRequest, uint64) (*AccessRequest, error)
}

func NewQueryAccessRequest() *QueryAccessRequest {
	return &QueryAccessRequest{
		PageRequest: request.NewDefaultPageRequest(),
	}
}

type QueryAccessRequest struct {
	*request.PageRequest
	Namespace   string   `json:"namespace" form:"namespace" description:"所属空间 code"`
	Status      string   `json:"status" form:"status" description:"状态"`
	ApplicantId uint64   `json:"applicant_id" form:"applicant_id" description:"applicant Id"`
	Statuses    []string `json:"-" form:"-"`
}

func (q *QueryAccessRequest) AddStatus(ss ...string) *QueryAccessRequest {
	for _, s := range ss {
		if s != "" && !slices.Contains(q.Statuses, s) {
			q.Statuses = append(q.Statuses, s)
		}
	}
	return q
}

type DescribeAccessRequest struct {
	common.GetRequest
}
