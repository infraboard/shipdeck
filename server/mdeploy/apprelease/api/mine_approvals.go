package api

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/types"
)

// mineApprovalScanLimit 个人待办扫描上限（pending 队列通常远小于此）。
const mineApprovalScanLimit uint = 500

func (h *ApplicationReleaseRestfulApiHandler) queryApprovalsMaybeMine(
	ctx context.Context,
	req *apprelease.QueryApprovalTicketRequest,
) (*types.Set[*apprelease.ApprovalTicket], error) {
	if req == nil {
		req = apprelease.NewQueryApprovalTicketRequest()
	}
	if !req.Mine {
		return h.svc.QueryApprovalTicket(ctx, req)
	}

	pageNumber := uint(1)
	pageSize := uint(20)
	if req.PageRequest != nil {
		if req.PageNumber > 0 {
			pageNumber = uint(req.PageNumber)
		}
		if req.PageSize > 0 {
			pageSize = uint(req.PageSize)
		}
	}

	scan := *req
	scan.Mine = false
	scan.PageRequest = request.NewPageRequest(mineApprovalScanLimit, 1)
	set, err := h.svc.QueryApprovalTicket(ctx, &scan)
	if err != nil {
		return nil, err
	}

	filtered, err := h.filterMineApprovalTickets(ctx, set.Items)
	if err != nil {
		return nil, err
	}
	total, page := apprelease.PaginateItems(filtered, pageNumber, pageSize)
	out := types.New[*apprelease.ApprovalTicket]()
	out.Total = total
	out.Items = page
	return out, nil
}

func (h *ApplicationReleaseRestfulApiHandler) filterMineApprovalTickets(
	ctx context.Context,
	tickets []*apprelease.ApprovalTicket,
) ([]*apprelease.ApprovalTicket, error) {
	if len(tickets) == 0 {
		return tickets, nil
	}
	tk := token.GetTokenFromCtx(ctx)
	operator := ""
	if tk != nil {
		operator = strings.TrimSpace(tk.UserName)
	}
	adminBypass := authz.IsEffectiveAdmin(ctx, tk)

	relCache := map[string]*apprelease.ApplicationRelease{}
	envCache := map[string]*environment.Environment{}
	roleOKCache := map[string]bool{} // envID → hasApproverRole

	out := make([]*apprelease.ApprovalTicket, 0, len(tickets))
	for _, ticket := range tickets {
		if ticket == nil {
			continue
		}
		rel, err := h.cachedRelease(ctx, relCache, ticket.ApplicationReleaseId, ticket.Namespace)
		if err != nil || rel == nil {
			continue
		}
		var stageEnvID string
		for i := range rel.Stages {
			if rel.Stages[i].StageKey == ticket.StageKey {
				stageEnvID = strings.TrimSpace(rel.Stages[i].EnvironmentId)
				break
			}
		}
		if stageEnvID == "" {
			continue
		}
		env, err := h.cachedEnvironment(ctx, envCache, stageEnvID)
		if err != nil {
			continue
		}
		hasRole, ok := roleOKCache[stageEnvID]
		if !ok {
			roles := environment.ResolveApproverRoles(env)
			hasRole, err = authz.UserHasRoleFromCtx(ctx, roles...)
			if err != nil {
				return nil, err
			}
			roleOKCache[stageEnvID] = hasRole
		}
		if !apprelease.VisibleInMineInbox(apprelease.MineVisibilityInput{
			TicketStatus:    ticket.Status,
			HasApproverRole: hasRole,
			ReleaseCreator:  rel.CreateBy,
			Operator:        operator,
			ForbidSelf:      environment.ResolveForbidSelfApprove(env),
			AdminBypass:     adminBypass,
		}) {
			continue
		}
		out = append(out, ticket)
	}
	return out, nil
}

func (h *ApplicationReleaseRestfulApiHandler) cachedRelease(
	ctx context.Context,
	cache map[string]*apprelease.ApplicationRelease,
	id, ns string,
) (*apprelease.ApplicationRelease, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	if rel, ok := cache[id]; ok {
		return rel, nil
	}
	view, err := h.svc.DescribeApplicationRelease(ctx, &apprelease.DescribeApplicationReleaseRequest{
		ApplicationReleaseId: id,
		Namespace:            ns,
	})
	if err != nil {
		cache[id] = nil
		return nil, err
	}
	if view == nil || view.ApplicationRelease == nil {
		cache[id] = nil
		return nil, nil
	}
	cache[id] = view.ApplicationRelease
	return view.ApplicationRelease, nil
}

func (h *ApplicationReleaseRestfulApiHandler) cachedEnvironment(
	ctx context.Context,
	cache map[string]*environment.Environment,
	envID string,
) (*environment.Environment, error) {
	envID = strings.TrimSpace(envID)
	if envID == "" {
		return nil, nil
	}
	if env, ok := cache[envID]; ok {
		return env, nil
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(envID))
	if err != nil {
		cache[envID] = nil
		return nil, err
	}
	cache[envID] = env
	return env, nil
}
