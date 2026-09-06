package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *ApplicationReleaseServiceImpl) RequestAdmission(ctx context.Context, in *apprelease.RequestAdmissionRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if rel.Status != apprelease.RELEASE_STATUS_IN_PROGRESS {
		return nil, exception.NewBadRequest("application release %s must be in_progress", rel.Id)
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}
	if err := i.applyStageAdmissionPolicy(ctx, rel.Namespace, stage); err != nil {
		return nil, err
	}
	if stage.Admission == apprelease.ADMISSION_NONE {
		return nil, exception.NewBadRequest("stage %s does not require admission", stage.StageKey)
	}
	if stage.Admission == apprelease.ADMISSION_PASSED {
		rel.Stages[idx] = *stage
		return rel, nil
	}
	if err := i.ensurePendingAdmissionTicket(ctx, rel, stage, in.Operator); err != nil {
		return nil, err
	}
	rel.Stages[idx] = *stage
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	return rel, nil
}

func (i *ApplicationReleaseServiceImpl) AdmitApprovalTicket(ctx context.Context, in *apprelease.DecideApprovalTicketRequest) (*apprelease.ApplicationRelease, error) {
	return i.decideApprovalTicket(ctx, in, true)
}

func (i *ApplicationReleaseServiceImpl) RejectApprovalTicket(ctx context.Context, in *apprelease.DecideApprovalTicketRequest) (*apprelease.ApplicationRelease, error) {
	return i.decideApprovalTicket(ctx, in, false)
}

func (i *ApplicationReleaseServiceImpl) decideApprovalTicket(ctx context.Context, in *apprelease.DecideApprovalTicketRequest, approve bool) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	ticket, err := i.getTicketById(ctx, in.TicketId, in.Namespace)
	if err != nil {
		return nil, err
	}
	return i.decideTicketAndSyncStage(ctx, ticket, in.Operator, strings.TrimSpace(in.Remark), approve, false)
}

func (i *ApplicationReleaseServiceImpl) WebhookDecideApprovalTicket(
	ctx context.Context,
	in *apprelease.WebhookDecideApprovalRequest,
) (*apprelease.ApplicationRelease, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	ticket, err := i.getTicketById(ctx, in.TicketId, "")
	if err != nil {
		return nil, err
	}
	if ticket.Provider != apprelease.APPROVAL_PROVIDER_WEBHOOK {
		return nil, exception.NewBadRequest("ticket %s provider=%s is not webhook", ticket.Id, ticket.Provider)
	}
	_, secret, _, err := apprelease.ResolveApprovalProviderSettings(ctx, ticket.Namespace)
	if err != nil {
		return nil, err
	}
	if !apprelease.MatchWebhookSecret(secret, in.Secret) {
		return nil, exception.NewUnauthorized("invalid approval webhook secret")
	}
	approve := in.Status == apprelease.APPROVAL_TICKET_APPROVED
	op := strings.TrimSpace(in.DecidedBy)
	if op == "" {
		op = "webhook"
	}
	return i.decideTicketAndSyncStage(ctx, ticket, op, strings.TrimSpace(in.Remark), approve, true)
}

// ensurePendingAdmissionTicket creates or reuses a pending ticket for the stage.
// Provider 取自空间配置（builtin|webhook）。Mutates stage; caller persists release.
func (i *ApplicationReleaseServiceImpl) ensurePendingAdmissionTicket(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	stage *apprelease.ReleaseStage,
	operator string,
) error {
	if rel == nil || stage == nil {
		return nil
	}
	if stage.Admission == apprelease.ADMISSION_NONE || stage.Admission == apprelease.ADMISSION_PASSED {
		return nil
	}

	db := datasource.DBFromCtx(ctx)
	if tid := strings.TrimSpace(stage.AdmissionTicketId); tid != "" {
		var existing apprelease.ApprovalTicket
		err := db.Where("id = ?", tid).First(&existing).Error
		if err == nil && existing.Status == apprelease.APPROVAL_TICKET_PENDING {
			stage.Admission = apprelease.ADMISSION_PENDING
			return nil
		}
	}

	var pending apprelease.ApprovalTicket
	err := db.Where(
		"application_release_id = ? AND stage_key = ? AND status = ?",
		rel.Id, stage.StageKey, apprelease.APPROVAL_TICKET_PENDING,
	).Order("create_at desc").First(&pending).Error
	if err == nil {
		stage.AdmissionTicketId = pending.Id
		stage.Admission = apprelease.ADMISSION_PENDING
		return nil
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}

	now := time.Now()
	provider, secret, _, err := apprelease.ResolveApprovalProviderSettings(ctx, rel.Namespace)
	if err != nil {
		return err
	}
	if err := apprelease.AssertWebhookProviderReady(provider, secret); err != nil {
		return err
	}
	ticket := &apprelease.ApprovalTicket{
		Id:                   uuid.NewString(),
		CreateAt:             now,
		Namespace:            rel.Namespace,
		CreateBy:             strings.TrimSpace(operator),
		ApplicationReleaseId: rel.Id,
		StageKey:             stage.StageKey,
		Provider:             provider,
		Status:               apprelease.APPROVAL_TICKET_PENDING,
	}
	if ticket.CreateBy == "" {
		ticket.CreateBy = strings.TrimSpace(rel.CreateBy)
	}
	if err := db.Create(ticket).Error; err != nil {
		return err
	}
	stage.AdmissionTicketId = ticket.Id
	stage.Admission = apprelease.ADMISSION_PENDING
	return nil
}

func (i *ApplicationReleaseServiceImpl) decideTicketAndSyncStage(
	ctx context.Context,
	ticket *apprelease.ApprovalTicket,
	operator, remark string,
	approve bool,
	fromWebhook bool,
) (*apprelease.ApplicationRelease, error) {
	if ticket == nil {
		return nil, exception.NewBadRequest("ticket is required")
	}
	if fromWebhook {
		if ticket.Provider != apprelease.APPROVAL_PROVIDER_WEBHOOK {
			return nil, exception.NewBadRequest("webhook decide requires provider=webhook")
		}
	} else if ticket.Provider != apprelease.APPROVAL_PROVIDER_BUILTIN {
		return nil, exception.NewBadRequest(
			"only builtin approval tickets can be decided via API (provider=%s); use webhook callback",
			ticket.Provider,
		)
	}
	if ticket.Status != apprelease.APPROVAL_TICKET_PENDING {
		return nil, exception.NewBadRequest("approval ticket %s is not pending (status=%s)", ticket.Id, ticket.Status)
	}

	rel, err := i.getById(ctx, ticket.ApplicationReleaseId, ticket.Namespace)
	if err != nil {
		return nil, err
	}
	idx, stage, err := findStage(rel, ticket.StageKey)
	if err != nil {
		return nil, err
	}
	if approve {
		if err := i.assertCriticalSodForStage(ctx, rel, stage); err != nil {
			return nil, err
		}
	}

	op := strings.TrimSpace(operator)
	creator := strings.TrimSpace(rel.CreateBy)
	if approve && op != "" && creator != "" && op == creator && !adminBypassForbidSelf(ctx) {
		forbidSelf := true
		if env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(stage.EnvironmentId)); err == nil && env != nil {
			forbidSelf = environment.ResolveForbidSelfApprove(env)
		}
		if forbidSelf {
			return nil, exception.NewBadRequest(
				"职责分离：发版单创建人 %s 不能自己点「准入通过」，请换其他审批人账号操作",
				creator,
			)
		}
	}

	now := time.Now()
	ticket.UpdateAt = &now
	ticket.DecidedBy = op
	ticket.Remark = remark
	if approve {
		ticket.Status = apprelease.APPROVAL_TICKET_APPROVED
		stage.Admission = apprelease.ADMISSION_PASSED
	} else {
		ticket.Status = apprelease.APPROVAL_TICKET_REJECTED
		stage.Admission = apprelease.ADMISSION_FAILED
	}
	stage.AdmissionTicketId = ticket.Id
	rel.Stages[idx] = *stage
	touch(rel)

	db := datasource.DBFromCtx(ctx)
	if err := db.Where("id = ?", ticket.Id).Save(ticket).Error; err != nil {
		return nil, err
	}
	if err := db.Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}

	if approve {
		apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeAdmissionPassed,
			"stage admission passed", op,
			map[string]string{"stage_key": stage.StageKey, "ticket_id": ticket.Id},
		)
	} else {
		apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeAdmissionFailed,
			"stage admission rejected", op,
			map[string]string{"stage_key": stage.StageKey, "ticket_id": ticket.Id, "remark": remark},
		)
	}
	return rel, nil
}

func (i *ApplicationReleaseServiceImpl) getTicketById(ctx context.Context, id, ns string) (*apprelease.ApprovalTicket, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("ticket_id is required")
	}
	var ticket apprelease.ApprovalTicket
	db := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if ns = strings.TrimSpace(ns); ns != "" {
		db = db.Where("namespace = ?", ns)
	}
	if err := db.First(&ticket).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("approval ticket %s not found", id)
		}
		return nil, err
	}
	return &ticket, nil
}

func (i *ApplicationReleaseServiceImpl) DescribeApprovalTicket(ctx context.Context, in *apprelease.DescribeApprovalTicketRequest) (*apprelease.ApprovalTicket, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	return i.getTicketById(ctx, in.TicketId, in.Namespace)
}

func (i *ApplicationReleaseServiceImpl) QueryApprovalTicket(ctx context.Context, in *apprelease.QueryApprovalTicketRequest) (*types.Set[*apprelease.ApprovalTicket], error) {
	if in == nil {
		in = apprelease.NewQueryApprovalTicketRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = request.NewDefaultPageRequest()
	}

	set := types.New[*apprelease.ApprovalTicket]()
	query := datasource.DBFromCtx(ctx).Model(&apprelease.ApprovalTicket{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if v := strings.TrimSpace(in.ApplicationReleaseId); v != "" {
		query = query.Where("application_release_id = ?", v)
	}
	if v := strings.TrimSpace(in.StageKey); v != "" {
		query = query.Where("stage_key = ?", v)
	}
	if len(in.Status) > 0 {
		statuses := make([]string, 0, len(in.Status))
		for _, s := range in.Status {
			if v := strings.TrimSpace(string(s)); v != "" {
				statuses = append(statuses, v)
			}
		}
		if len(statuses) > 0 {
			query = query.Where("status IN ?", statuses)
		}
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

func (i *ApplicationReleaseServiceImpl) hydrateAdmissions(ctx context.Context, rel *apprelease.ApplicationRelease) []apprelease.StageAdmissionView {
	out := make([]apprelease.StageAdmissionView, 0, len(rel.Stages))
	if rel == nil {
		return out
	}
	db := datasource.DBFromCtx(ctx)
	for _, st := range rel.Stages {
		view := apprelease.StageAdmissionView{StageKey: st.StageKey}
		tid := strings.TrimSpace(st.AdmissionTicketId)
		if tid == "" {
			out = append(out, view)
			continue
		}
		var ticket apprelease.ApprovalTicket
		if err := db.Where("id = ?", tid).First(&ticket).Error; err == nil {
			view.TicketId = ticket.Id
			view.Status = ticket.Status
			view.Provider = ticket.Provider
			view.CreateBy = ticket.CreateBy
			view.DecidedBy = ticket.DecidedBy
			view.Remark = ticket.Remark
		} else {
			view.TicketId = tid
		}
		out = append(out, view)
	}
	return out
}
