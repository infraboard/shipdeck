package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/endpoint"
	"github.com/infraboard/shipdeck/server/mcenter/executionapproval"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

const (
	headerExecutionApproval = "X-Execution-Approval" // format: {id}:{ticket}
	headerExecutionOrigin   = "X-Execution-Origin"   // 发起页站内路径，审批列表链回现场
)

// InterceptRequiredApproval 对标了 required_approval 的路由：无有效票则建 pending 并 202；有票则消费后放行。
// 返回 true 表示已写响应、勿再 next。
func (c *Checker) InterceptRequiredApproval(r *restful.Request, w *restful.Response, route *endpoint.RouteEntry) bool {
	if route == nil || !route.RequiredApproval {
		return false
	}
	// 审批 API 自身不套娃
	path := r.Request.URL.Path
	if strings.Contains(path, "/execution_approval") {
		return false
	}

	body, err := io.ReadAll(r.Request.Body)
	if err != nil {
		response.Failed(w, err)
		return true
	}
	_ = r.Request.Body.Close()
	r.Request.Body = io.NopCloser(bytes.NewReader(body))

	if !approvalAppliesToBody(route, body) {
		return false
	}

	digest := executionapproval.HashBody(body)

	hdr := strings.TrimSpace(r.Request.Header.Get(headerExecutionApproval))
	if hdr != "" {
		idStr, ticket, ok := strings.Cut(hdr, ":")
		if !ok {
			response.Failed(w, fmt.Errorf("invalid %s header", headerExecutionApproval))
			return true
		}
		id, _ := strconv.ParseUint(idStr, 10, 64)
		svc := executionapproval.GetService()
		if svc == nil {
			response.Failed(w, fmt.Errorf("execution approval service unavailable"))
			return true
		}
		_, err := svc.ConsumeTicket(r.Request.Context(), &executionapproval.ConsumeTicketRequest{
			Id:         id,
			Ticket:     ticket,
			Method:     r.Request.Method,
			Path:       route.Path,
			Query:      r.Request.URL.RawQuery,
			BodyDigest: digest,
		})
		if err != nil {
			response.Failed(w, err)
			return true
		}
		// 票已消费，放行业务 Handler
		r.Request.Body = io.NopCloser(bytes.NewReader(body))
		return false
	}

	svc := executionapproval.GetService()
	if svc == nil {
		response.Failed(w, fmt.Errorf("execution approval service unavailable"))
		return true
	}

	actorKind := "user"
	credKind := "session"
	credID := ""
	actorID := ""
	actorName := ""
	ns := ""
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		actorName = tk.UserName
		actorID = strconv.FormatUint(tk.UserId, 10)
		credID = strconv.FormatUint(tk.Id, 10)
		ns = strings.TrimSpace(tk.CurrentNamespace())
		if ns == "" {
			ns = strings.TrimSpace(tk.NamespaceName)
		}
		if tk.IsPAT() {
			credKind = "pat"
		} else if tk.IsAPICredential() {
			credKind = "api_key"
			actorKind = "service_account"
		}
		if strings.HasPrefix(actorName, "sa.") {
			actorKind = "service_account"
		}
	}

	pending, err := svc.Create(r.Request.Context(), &executionapproval.CreateRequest{
		Namespace:      ns,
		Method:         r.Request.Method,
		Path:           route.Path,
		Query:          r.Request.URL.RawQuery,
		Body:           body,
		BodyDigest:     digest,
		Perm:           route.Perm,
		ActorKind:      actorKind,
		ActorID:        actorID,
		ActorName:      actorName,
		CredentialKind: credKind,
		CredentialID:   credID,
		OriginPath:     executionapproval.SanitizeOriginPath(r.Request.Header.Get(headerExecutionOrigin)),
	})
	if err != nil {
		response.Failed(w, err)
		return true
	}

	w.WriteHeader(http.StatusAccepted)
	response.Success(w, map[string]any{
		"approval_id":   pending.Id,
		"status":        pending.Status,
		"expire_at":     pending.ExpireAt,
		"deep_link":     pending.DeepLink,
		"deep_links":    pending.DeepLinks,
		"message":       "该接口须执行审批：请人工批准后，使用响应中的重放说明再次调用",
		"replay_header": headerExecutionApproval,
		"replay_hint":   "批准后 Header: X-Execution-Approval: {approval_id}:{ticket}，并重放相同方法/路径/请求体",
	})
	return true
}

func approvalAppliesToBody(route *endpoint.RouteEntry, body []byte) bool {
	if route == nil {
		return true
	}
	acts := ""
	if route.Extras != nil {
		acts = strings.TrimSpace(route.Extras[endpoint.META_APPROVAL_ACTIONS_KEY])
	}
	if acts == "" {
		return true
	}
	action := jsonBodyAction(body)
	if action == "" {
		return true
	}
	for _, a := range strings.Split(acts, ",") {
		if strings.EqualFold(strings.TrimSpace(a), action) {
			return true
		}
	}
	return false
}

func jsonBodyAction(body []byte) string {
	var payload struct {
		Action string `json:"action"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return ""
	}
	return strings.TrimSpace(payload.Action)
}
