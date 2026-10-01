package api

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/executionapproval"
	"github.com/infraboard/shipdeck/server/mcenter/executionapproval/channel"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Api().Registry(&Handler{})
}

type Handler struct {
	ioc.ObjectImpl
	log *zerolog.Logger
	svc executionapproval.Service
}

func (h *Handler) Name() string { return executionapproval.AppName }

func (h *Handler) Init() error {
	h.log = log.Sub(h.Name())
	h.svc = executionapproval.GetService()
	h.Registry()
	return nil
}

func (h *Handler) Registry() {
	tags := []string{"执行审批"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.Query).
		Doc("执行审批列表").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.QueryParameter("namespace", "空间 code").DataType("string")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Param(restful.QueryParameter("page_size", "分页").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Returns(200, "OK", nil))

	ws.Route(ws.POST("/callbacks/feishu").To(h.FeishuCallback).
		Doc("飞书审批回调（stub/LIVE 共用；映射到批准/拒绝，状态机不变）").
		Notes("校验 Header X-Feishu-Callback-Token 或 body.token 与 FEISHU_APPROVAL_CALLBACK_TOKEN；未配置 token 时拒绝。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(false)).
		Metadata(middleware.RequiredAudit(true)).
		Returns(200, "OK", executionapproval.PendingExecution{}))

	ws.Route(ws.GET("/{id}").To(h.Describe).
		Doc("执行审批详情").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Returns(200, "OK", executionapproval.PendingExecution{}))

	ws.Route(ws.GET("/{id}/for_actor").To(h.DescribeForActor).
		Doc("发起人查看自己的执行审批（不含 ticket）").
		Notes("仅审批单上的发起人可读，用于发起页轮询结果。审批人处理仍走列表/详情。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Returns(200, "OK", executionapproval.PendingExecution{}))

	ws.Route(ws.POST("/{id}/abandon").To(h.AbandonForActor).
		Doc("发起人放弃已批准、尚未执行的申请").
		Notes("仅发起人。作废票据，不调用原接口。审批人不能代为执行或放弃。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Returns(200, "OK", executionapproval.PendingExecution{}))

	ws.Route(ws.POST("/{id}/claim").To(h.ClaimForActor).
		Doc("发起人领取已批准的重放票据").
		Notes("仅发起人、且状态为 approved 未消费时可领。列表与详情永不回票。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Returns(200, "OK", nil))

	ws.Route(ws.POST("/{id}/approve").To(h.Approve).
		Doc("批准执行申请（返回 ticket，调用方须原请求重放并带 X-Execution-Approval）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Metadata(middleware.RequiredAudit(true)).
		Returns(200, "OK", executionapproval.PendingExecution{}))

	ws.Route(ws.POST("/{id}/reject").To(h.Reject).
		Doc("拒绝执行申请").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Metadata(middleware.RequiredAudit(true)).
		Returns(200, "OK", executionapproval.PendingExecution{}))
}

func (h *Handler) Query(r *restful.Request, w *restful.Response) {
	req := executionapproval.NewQueryRequest()
	req.Namespace = r.QueryParameter("namespace")
	req.Status = r.QueryParameter("status")
	if ps := r.QueryParameter("page_size"); ps != "" {
		if n, err := strconv.ParseUint(ps, 10, 64); err == nil {
			req.PageSize = n
		}
	}
	if pn := r.QueryParameter("page_number"); pn != "" {
		if n, err := strconv.ParseUint(pn, 10, 64); err == nil {
			req.PageNumber = n
		}
	}
	set, err := h.svc.Query(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *Handler) Describe(r *restful.Request, w *restful.Response) {
	id, _ := strconv.ParseUint(r.PathParameter("id"), 10, 64)
	ins, err := h.svc.Describe(r.Request.Context(), &executionapproval.DescribeRequest{Id: id})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func actorRequest(r *restful.Request) (*executionapproval.ActorRequest, error) {
	id, _ := strconv.ParseUint(r.PathParameter("id"), 10, 64)
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil || tk.UserId == 0 {
		return nil, exception.NewUnauthorized("请先登录")
	}
	return &executionapproval.ActorRequest{
		Id:      id,
		ActorID: strconv.FormatUint(tk.UserId, 10),
	}, nil
}

func (h *Handler) DescribeForActor(r *restful.Request, w *restful.Response) {
	req, err := actorRequest(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.svc.DescribeForActor(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *Handler) AbandonForActor(r *restful.Request, w *restful.Response) {
	req, err := actorRequest(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.svc.AbandonForActor(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *Handler) ClaimForActor(r *restful.Request, w *restful.Response) {
	req, err := actorRequest(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.svc.ClaimTicketForActor(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]any{
		"id":           ins.Id,
		"status":       ins.Status,
		"ticket":       ins.Ticket,
		"header_value": fmt.Sprintf("%d:%s", ins.Id, ins.Ticket),
	})
}

func (h *Handler) Approve(r *restful.Request, w *restful.Response) {
	h.decide(r, w, true)
}

func (h *Handler) Reject(r *restful.Request, w *restful.Response) {
	h.decide(r, w, false)
}

func (h *Handler) decide(r *restful.Request, w *restful.Response, approve bool) {
	id, _ := strconv.ParseUint(r.PathParameter("id"), 10, 64)
	req := &executionapproval.DecideRequest{Id: id}
	_ = r.ReadEntity(req)
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.OperatorId = strconv.FormatUint(tk.Id, 10)
	}
	var (
		ins *executionapproval.PendingExecution
		err error
	)
	if approve {
		ins, err = h.svc.Approve(r.Request.Context(), req)
	} else {
		ins, err = h.svc.Reject(r.Request.Context(), req)
	}
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

type feishuCallbackBody struct {
	Token      string `json:"token"`
	ExternalID string `json:"external_id"`
	InstanceID string `json:"instance_code"`
	Status     string `json:"status"`
	Approve    *bool  `json:"approve"`
	Operator   string `json:"operator"`
	Comment    string `json:"comment"`
	Event      *struct {
		Status       string `json:"status"`
		InstanceCode string `json:"instance_code"`
		UserID       string `json:"user_id"`
	} `json:"event"`
}

func (h *Handler) FeishuCallback(r *restful.Request, w *restful.Response) {
	expect := strings.TrimSpace(channel.CallbackToken())
	if expect == "" {
		response.Failed(w, exception.NewBadRequest("FEISHU_APPROVAL_CALLBACK_TOKEN 未配置，拒绝回调"))
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Request.Body, 1<<20))
	if err != nil {
		response.Failed(w, err)
		return
	}
	var body feishuCallbackBody
	_ = json.Unmarshal(raw, &body)
	got := strings.TrimSpace(r.Request.Header.Get("X-Feishu-Callback-Token"))
	if got == "" {
		got = strings.TrimSpace(body.Token)
	}
	if got == "" || got != expect {
		response.Failed(w, exception.NewUnauthorized("invalid feishu callback token"))
		return
	}

	extID := strings.TrimSpace(body.ExternalID)
	if extID == "" {
		extID = strings.TrimSpace(body.InstanceID)
	}
	if extID == "" && body.Event != nil {
		extID = strings.TrimSpace(body.Event.InstanceCode)
	}
	status := strings.TrimSpace(body.Status)
	if status == "" && body.Event != nil {
		status = strings.TrimSpace(body.Event.Status)
	}
	approve := false
	if body.Approve != nil {
		approve = *body.Approve
	} else {
		s := strings.ToUpper(status)
		switch {
		case strings.Contains(s, "APPROVE"):
			approve = true
		case strings.Contains(s, "REJECT"):
			approve = false
		default:
			response.Failed(w, exception.NewBadRequest("无法从 status 判定批准/拒绝，请传 approve 或 status=approved|rejected"))
			return
		}
	}
	op := strings.TrimSpace(body.Operator)
	if op == "" && body.Event != nil {
		op = strings.TrimSpace(body.Event.UserID)
	}
	ins, err := h.svc.DecideByChannelCallback(r.Request.Context(), &executionapproval.ChannelCallbackRequest{
		Channel:    channel.KindFeishu,
		ExternalID: extID,
		Approve:    approve,
		Operator:   op,
		Comment:    body.Comment,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
