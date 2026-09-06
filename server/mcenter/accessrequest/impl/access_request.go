package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/accessrequest"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *AccessRequestServiceImpl) Create(ctx context.Context, in *accessrequest.CreateAccessRequest) (*accessrequest.AccessRequest, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if in.ApplicantId == 0 || in.TargetRoleId == 0 {
		return nil, exception.NewBadRequest("applicant_id and target_role_id are required")
	}
	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	in.Namespace = ns

	rReq := role.NewDescribeRoleRequest()
	rReq.SetId(in.TargetRoleId)
	r, err := i.roleSvc.DescribeRole(ctx, rReq)
	if err != nil {
		return nil, err
	}
	if !r.IsEnabled() {
		return nil, exception.NewBadRequest("target role is disabled")
	}
	if r.IsGlobal() {
		in.Namespace = namespace.GLOBAL_NS_NAME
	} else if ns == namespace.GLOBAL_NS_NAME {
		return nil, exception.NewBadRequest("namespace role requires a concrete namespace")
	} else {
		var count int64
		if err := datasource.DBFromCtx(ctx).Model(&namespace.Namespace{}).
			Where("code = ?", ns).Count(&count).Error; err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, exception.NewBadRequest("namespace %s not found", ns)
		}
	}

	if in.GrantType == "" {
		in.GrantType = policy.GrantPermanent
	}
	if in.ExpiredAt != nil {
		in.GrantType = policy.GrantTemporary
		t := in.ExpiredAt.UTC()
		in.ExpiredAt = &t
	} else if in.GrantType == policy.GrantTemporary {
		return nil, exception.NewBadRequest("temporary grant requires expired_at")
	}

	// 已有有效授权则拒绝重复申请
	q := policy.NewQueryPolicyRequest().AddUserId(in.ApplicantId).AddRoleId(in.TargetRoleId)
	q.Namespace = in.Namespace
	q.SetEnabled(true)
	q.PageSize = 10
	set, err := i.policySvc.QueryPolicy(ctx, q)
	if err != nil {
		return nil, err
	}
	for _, p := range set.Items {
		if p.IsEffective() {
			return nil, exception.NewConflict("already has effective policy for this role in namespace")
		}
	}

	// 同用户同空间同角色已有 pending 则冲突
	var pending int64
	if err := datasource.DBFromCtx(ctx).Model(&accessrequest.AccessRequest{}).
		Where("applicant_id = ? AND namespace = ? AND target_role_id = ? AND status = ?",
			in.ApplicantId, in.Namespace, in.TargetRoleId, accessrequest.StatusPending).
		Count(&pending).Error; err != nil {
		return nil, err
	}
	if pending > 0 {
		return nil, exception.NewConflict("pending access request already exists")
	}

	ins := accessrequest.NewAccessRequest()
	ins.CreateAccessRequest = *in
	ins.Status = accessrequest.StatusPending
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *AccessRequestServiceImpl) Query(ctx context.Context, in *accessrequest.QueryAccessRequest) (*types.Set[*accessrequest.AccessRequest], error) {
	set := types.New[*accessrequest.AccessRequest]()
	query := datasource.DBFromCtx(ctx).Model(&accessrequest.AccessRequest{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if in.ApplicantId > 0 {
		query = query.Where("applicant_id = ?", in.ApplicantId)
	}
	if st := strings.TrimSpace(in.Status); st != "" {
		query = query.Where("status = ?", st)
	} else if len(in.Statuses) > 0 {
		query = query.Where("status IN ?", in.Statuses)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	err := query.Order("created_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).Error
	return set, err
}

func (i *AccessRequestServiceImpl) Describe(ctx context.Context, in *accessrequest.DescribeAccessRequest) (*accessrequest.AccessRequest, error) {
	ins := &accessrequest.AccessRequest{}
	err := datasource.DBFromCtx(ctx).Where("id = ?", in.Id).First(ins).Error
	if err == gorm.ErrRecordNotFound {
		return nil, exception.NewNotFound("access request %d not found", in.Id)
	}
	return ins, err
}

func (i *AccessRequestServiceImpl) Approve(ctx context.Context, in *accessrequest.ReviewAccessRequest, reviewerId uint64) (*accessrequest.AccessRequest, error) {
	ins, err := i.loadPending(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	pol, err := i.policySvc.CreatePolicy(ctx, &policy.CreatePolicyRequest{
		RoleId:    ins.TargetRoleId,
		RoleIds:   []uint64{ins.TargetRoleId},
		UserId:    ins.ApplicantId,
		Namespace: ins.Namespace,
		Enabled:   true,
		GrantType: ins.GrantType,
		ExpiredAt: ins.ExpiredAt,
		Source:    policy.SourceAccessRequest,
		RequestId: ins.Id,
	})
	if err != nil {
		return nil, err
	}
	now := time.Now()
	ins.Status = accessrequest.StatusApproved
	ins.ReviewerId = reviewerId
	ins.ReviewedAt = &now
	ins.ReviewComment = strings.TrimSpace(in.Comment)
	ins.ResultPolicyId = pol.Id
	ins.UpdatedAt = &now
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *AccessRequestServiceImpl) Reject(ctx context.Context, in *accessrequest.ReviewAccessRequest, reviewerId uint64) (*accessrequest.AccessRequest, error) {
	ins, err := i.loadPending(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	ins.Status = accessrequest.StatusRejected
	ins.ReviewerId = reviewerId
	ins.ReviewedAt = &now
	ins.ReviewComment = strings.TrimSpace(in.Comment)
	ins.UpdatedAt = &now
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *AccessRequestServiceImpl) Cancel(ctx context.Context, in *accessrequest.CancelAccessRequest, applicantId uint64) (*accessrequest.AccessRequest, error) {
	ins, err := i.loadPending(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if ins.ApplicantId != applicantId {
		return nil, exception.NewPermissionDeny("only applicant can cancel")
	}
	now := time.Now()
	ins.Status = accessrequest.StatusCancelled
	ins.UpdatedAt = &now
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *AccessRequestServiceImpl) loadPending(ctx context.Context, id uint64) (*accessrequest.AccessRequest, error) {
	desc := &accessrequest.DescribeAccessRequest{}
	desc.SetId(id)
	ins, err := i.Describe(ctx, desc)
	if err != nil {
		return nil, err
	}
	if ins.Status != accessrequest.StatusPending {
		return nil, exception.NewBadRequest("access request is not pending")
	}
	return ins, nil
}
