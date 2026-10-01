package executionapproval

import (
	"context"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const AppName = "execution_approval"

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

type Service interface {
	Create(context.Context, *CreateRequest) (*PendingExecution, error)
	Describe(context.Context, *DescribeRequest) (*PendingExecution, error)
	// DescribeForActor 发起人读自己的审批单（无票）。审批人仍走 Describe。
	DescribeForActor(context.Context, *ActorRequest) (*PendingExecution, error)
	// ClaimTicketForActor 发起人在 approved 未消费前领取自己的票，以便回放。列表/详情仍不带票。
	ClaimTicketForActor(context.Context, *ActorRequest) (*PendingExecution, error)
	// AbandonForActor 发起人在批准后放弃执行：作废票据，不调用原接口。
	AbandonForActor(context.Context, *ActorRequest) (*PendingExecution, error)
	Query(context.Context, *QueryRequest) (*types.Set[*PendingExecution], error)
	Approve(context.Context, *DecideRequest) (*PendingExecution, error)
	Reject(context.Context, *DecideRequest) (*PendingExecution, error)
	// ConsumeTicket 校验并消费已批准票据（中间件放行原请求时调用一次）。
	ConsumeTicket(context.Context, *ConsumeTicketRequest) (*PendingExecution, error)
	// DecideByChannelCallback 飞书等通道回调：按 external_id 批准/拒绝（状态机同 Approve/Reject）。
	DecideByChannelCallback(context.Context, *ChannelCallbackRequest) (*PendingExecution, error)
}

type CreateRequest struct {
	Namespace      string
	Method         string
	Path           string
	Query          string
	Body           []byte
	BodyDigest     string
	Perm           string
	ActorKind      string
	ActorID        string
	ActorName      string
	CredentialKind string
	CredentialID   string
	TTLSec         int64
	OriginPath     string
}

type DescribeRequest struct {
	Id uint64 `json:"id"`
}

// ActorRequest 发起人读取或领票。ActorID 为用户 Id 字符串。
type ActorRequest struct {
	Id      uint64
	ActorID string
}

type QueryRequest struct {
	*request.PageRequest
	Namespace string `json:"namespace" form:"namespace"`
	Status    string `json:"status" form:"status"`
}

func NewQueryRequest() *QueryRequest {
	return &QueryRequest{PageRequest: request.NewDefaultPageRequest()}
}

type DecideRequest struct {
	Id         uint64 `json:"id"`
	OperatorId string `json:"-"`
	Operator   string `json:"-"`
	Comment    string `json:"comment"`
}

type ConsumeTicketRequest struct {
	Id           uint64
	Ticket       string
	Method       string
	Path         string
	Query        string
	BodyDigest   string
	CredentialID string // 禁止同一 Key 自批后自用：允许任何持票会话；自批已在 Approve 拦截
}

// ChannelCallbackRequest 通道回调入参（飞书 / stub）。
type ChannelCallbackRequest struct {
	Channel    string `json:"channel"`     // feishu
	ExternalID string `json:"external_id"` // 通道侧实例 ID
	Approve    bool   `json:"approve"`
	Operator   string `json:"operator"`
	Comment    string `json:"comment"`
}
