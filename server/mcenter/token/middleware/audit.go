package middleware

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/endpoint"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
)

const headerShipDeckVia = "X-ShipDeck-Via"

// RecordRequiredAudit 在 RequiredAudit 路由成功响应后写入操作审计（含 actor/credential/via）。
func RecordRequiredAudit(r *restful.Request, w *restful.Response, route *endpoint.RouteEntry) {
	if route == nil || !route.RequiredAudit {
		return
	}
	if w == nil {
		return
	}
	status := w.StatusCode()
	if status >= 400 {
		return
	}
	// 202 pending 也记一笔（执行审批闸）
	ns := ""
	actorKind := "user"
	credKind := "session"
	credID := ""
	operator := ""
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		operator = tk.UserName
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
		if strings.HasPrefix(operator, "sa.") {
			actorKind = "service_account"
		}
	}
	via := strings.TrimSpace(r.Request.Header.Get(headerShipDeckVia))
	msg := fmt.Sprintf("%s %s", route.Method, route.Path)
	if status == 202 {
		msg += " (pending approval)"
	}
	spec := event.NewEventSpec().
		SetNamespace(ns).
		SetType("api.audit").
		SetResourceKind("http_api").
		SetResourceName(route.Path).
		SetMessage(msg).
		SetOperator(operator).
		SetActorLabels(actorKind, credKind, credID).
		SetLabel("method", route.Method).
		SetLabel("path", route.Path).
		SetLabel("http_status", strconv.Itoa(status))
	if route.Perm != "" {
		spec.SetLabel("perm", route.Perm)
	}
	if via != "" {
		spec.SetLabel("via", via)
	}
	event.Record(r.Request.Context(), spec)
}

// RecordOptInReadAudit W2：API Key 开启「读也记」时，对未标 RequiredAudit 的 OpenAPI 成功响应记一笔。
func RecordOptInReadAudit(r *restful.Request, w *restful.Response, route *endpoint.RouteEntry) {
	if route == nil || w == nil {
		return
	}
	status := w.StatusCode()
	if status >= 400 {
		return
	}
	ns := ""
	actorKind := "service_account"
	credKind := "api_key"
	credID := ""
	operator := ""
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		operator = tk.UserName
		credID = strconv.FormatUint(tk.Id, 10)
		ns = strings.TrimSpace(tk.CurrentNamespace())
		if ns == "" {
			ns = strings.TrimSpace(tk.NamespaceName)
		}
		if tk.IsPAT() {
			credKind = "pat"
			actorKind = "user"
		}
	}
	via := strings.TrimSpace(r.Request.Header.Get(headerShipDeckVia))
	msg := fmt.Sprintf("%s %s (read audit)", route.Method, route.Path)
	spec := event.NewEventSpec().
		SetNamespace(ns).
		SetType("api.audit").
		SetResourceKind("http_api").
		SetResourceName(route.Path).
		SetMessage(msg).
		SetOperator(operator).
		SetActorLabels(actorKind, credKind, credID).
		SetLabel("method", route.Method).
		SetLabel("path", route.Path).
		SetLabel("http_status", strconv.Itoa(status)).
		SetLabel("audit_mode", "read_opt_in")
	if route.Perm != "" {
		spec.SetLabel("perm", route.Perm)
	}
	if via != "" {
		spec.SetLabel("via", via)
	}
	event.Record(r.Request.Context(), spec)
}
