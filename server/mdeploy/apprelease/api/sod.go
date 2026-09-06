package api

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/infraboard/mcube/v2/exception"
)

func loadStageEnvironment(ctx context.Context, rel *apprelease.ApplicationRelease, stageKey string) (*environment.Environment, error) {
	if rel == nil {
		return nil, exception.NewBadRequest("application release is required")
	}
	stageKey = strings.TrimSpace(stageKey)
	var envID string
	for i := range rel.Stages {
		if rel.Stages[i].StageKey == stageKey {
			envID = strings.TrimSpace(rel.Stages[i].EnvironmentId)
			break
		}
	}
	if envID == "" {
		return nil, exception.NewBadRequest("stage %s not found or missing environment", stageKey)
	}
	return environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(envID))
}

func assertApproverRole(ctx context.Context, env *environment.Environment) error {
	roles := environment.ResolveApproverRoles(env)
	ok, err := authz.UserHasRoleFromCtx(ctx, roles...)
	if err != nil {
		return err
	}
	if !ok {
		return exception.NewPermissionDeny(
			"SoD: current user is not in approver_roles %v for environment",
			roles,
		)
	}
	return nil
}

func assertExecutorRole(ctx context.Context, env *environment.Environment) error {
	roles := environment.ResolveExecutorRoles(env)
	ok, err := authz.UserHasRoleFromCtx(ctx, roles...)
	if err != nil {
		return err
	}
	if !ok {
		return exception.NewPermissionDeny(
			"SoD: current user is not in executor_roles %v for environment",
			roles,
		)
	}
	return nil
}

func (h *ApplicationReleaseRestfulApiHandler) assertApproverForStage(ctx context.Context, releaseID, ns, stageKey string) error {
	rel, err := h.svc.DescribeApplicationRelease(ctx, &apprelease.DescribeApplicationReleaseRequest{
		ApplicationReleaseId: releaseID,
		Namespace:            ns,
	})
	if err != nil {
		return err
	}
	if rel == nil || rel.ApplicationRelease == nil {
		return exception.NewNotFound("application release not found")
	}
	for _, st := range rel.Stages {
		if st.StageKey == stageKey && st.Admission == apprelease.ADMISSION_NONE {
			return nil
		}
	}
	env, err := loadStageEnvironment(ctx, rel.ApplicationRelease, stageKey)
	if err != nil {
		return err
	}
	if env == nil || !env.RequireApproval {
		return nil
	}
	return assertApproverRole(ctx, env)
}

func (h *ApplicationReleaseRestfulApiHandler) assertExecutorForStage(ctx context.Context, releaseID, ns, stageKey string) error {
	rel, err := h.svc.DescribeApplicationRelease(ctx, &apprelease.DescribeApplicationReleaseRequest{
		ApplicationReleaseId: releaseID,
		Namespace:            ns,
	})
	if err != nil {
		return err
	}
	if rel == nil || rel.ApplicationRelease == nil {
		return exception.NewNotFound("application release not found")
	}
	env, err := loadStageEnvironment(ctx, rel.ApplicationRelease, stageKey)
	if err != nil {
		return err
	}
	if env == nil {
		return nil
	}
	return assertExecutorRole(ctx, env)
}

func (h *ApplicationReleaseRestfulApiHandler) assertApproverForTicket(ctx context.Context, ticketID, ns string) error {
	ticket, err := h.svc.DescribeApprovalTicket(ctx, &apprelease.DescribeApprovalTicketRequest{
		TicketId:  ticketID,
		Namespace: ns,
	})
	if err != nil {
		return err
	}
	rel, err := h.svc.DescribeApplicationRelease(ctx, &apprelease.DescribeApplicationReleaseRequest{
		ApplicationReleaseId: ticket.ApplicationReleaseId,
		Namespace:            ns,
	})
	if err != nil {
		return err
	}
	if rel == nil || rel.ApplicationRelease == nil {
		return exception.NewNotFound("application release not found")
	}
	env, err := loadStageEnvironment(ctx, rel.ApplicationRelease, ticket.StageKey)
	if err != nil {
		return err
	}
	if env == nil || !env.RequireApproval {
		return nil
	}
	return assertApproverRole(ctx, env)
}
