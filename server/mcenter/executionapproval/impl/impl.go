package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/executionapproval"
	"github.com/infraboard/shipdeck/server/mcenter/executionapproval/channel"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/types"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ServiceImpl{})
}

var _ executionapproval.Service = (*ServiceImpl)(nil)

type ServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *ServiceImpl) Name() string { return executionapproval.AppName }

func (i *ServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&executionapproval.PendingExecution{}); err != nil {
			return err
		}
	}
	return nil
}

func (i *ServiceImpl) Create(ctx context.Context, in *executionapproval.CreateRequest) (*executionapproval.PendingExecution, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	method := strings.ToUpper(strings.TrimSpace(in.Method))
	path := strings.TrimSpace(in.Path)
	if method == "" || path == "" {
		return nil, exception.NewBadRequest("method and path are required")
	}
	ttl := in.TTLSec
	if ttl <= 0 {
		ttl = executionapproval.DefaultTTLSec
	}
	digest := in.BodyDigest
	if digest == "" {
		digest = executionapproval.HashBody(in.Body)
	}
	preview := string(in.Body)
	if len(preview) > 480 {
		preview = preview[:480] + "…"
	}
	// 粗粒度脱敏：避免把明显密钥写进 preview
	if strings.Contains(strings.ToLower(preview), "secret") || strings.Contains(preview, "password") {
		preview = "[redacted]"
	}

	ins := executionapproval.NewPendingExecution()
	ins.Namespace = strings.TrimSpace(in.Namespace)
	ins.Method = method
	ins.Path = path
	ins.Query = in.Query
	ins.Body = append([]byte(nil), in.Body...)
	ins.BodyDigest = digest
	ins.BodyPreview = preview
	ins.Perm = in.Perm
	ins.ActorKind = in.ActorKind
	ins.ActorID = in.ActorID
	ins.ActorName = in.ActorName
	ins.CredentialKind = in.CredentialKind
	ins.CredentialID = in.CredentialID
	ins.OriginPath = executionapproval.SanitizeOriginPath(in.OriginPath)
	ins.ExpireAt = time.Now().Add(time.Duration(ttl) * time.Second)

	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	ins.DeepLink = channel.DefaultWebPath(ins.Id)
	links := channel.NotifyAll(ctx, &channel.NotifyRequest{
		Pending: ins,
		WebPath: ins.DeepLink,
	})
	ins.DeepLinks = links
	for _, l := range links {
		if l == nil {
			continue
		}
		if l.Channel == channel.KindWeb && l.URL != "" {
			ins.DeepLink = l.URL
		}
		if l.Enabled && l.ExternalID != "" && ins.ExternalID == "" {
			ins.NotifyChannel = l.Channel
			ins.ExternalID = l.ExternalID
		}
	}
	if ins.NotifyChannel != "" || ins.ExternalID != "" {
		_ = datasource.DBFromCtx(ctx).Model(ins).Updates(map[string]any{
			"notify_channel": ins.NotifyChannel,
			"external_id":    ins.ExternalID,
		}).Error
	}
	return ins.PublicView(), nil
}

func (i *ServiceImpl) DecideByChannelCallback(ctx context.Context, in *executionapproval.ChannelCallbackRequest) (*executionapproval.PendingExecution, error) {
	if in == nil || strings.TrimSpace(in.ExternalID) == "" {
		return nil, exception.NewBadRequest("external_id is required")
	}
	ins := executionapproval.NewPendingExecution()
	q := datasource.DBFromCtx(ctx).Where("external_id = ?", strings.TrimSpace(in.ExternalID))
	if ch := strings.TrimSpace(in.Channel); ch != "" {
		q = q.Where("notify_channel = ?", ch)
	}
	if err := q.First(ins).Error; err != nil {
		return nil, err
	}
	op := strings.TrimSpace(in.Operator)
	if op == "" {
		op = "channel:" + firstNonEmpty(in.Channel, "unknown")
	}
	dec := &executionapproval.DecideRequest{
		Id:       ins.Id,
		Operator: op,
		Comment:  strings.TrimSpace(in.Comment),
	}
	if in.Approve {
		return i.Approve(ctx, dec)
	}
	return i.Reject(ctx, dec)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func (i *ServiceImpl) actorView(ctx context.Context, in *executionapproval.ActorRequest) (*executionapproval.PendingExecution, error) {
	if in == nil || in.Id == 0 {
		return nil, exception.NewBadRequest("id is required")
	}
	actorID := strings.TrimSpace(in.ActorID)
	if actorID == "" {
		return nil, exception.NewUnauthorized("请先登录")
	}
	ins, err := i.load(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	i.expireIfNeeded(ctx, ins)
	if strings.TrimSpace(ins.ActorID) != actorID {
		return nil, exception.NewPermissionDeny("只有发起人可以查看或领取这次审批")
	}
	return ins, nil
}

func (i *ServiceImpl) DescribeForActor(ctx context.Context, in *executionapproval.ActorRequest) (*executionapproval.PendingExecution, error) {
	ins, err := i.actorView(ctx, in)
	if err != nil {
		return nil, err
	}
	return ins.PublicView(), nil
}

func (i *ServiceImpl) ClaimTicketForActor(ctx context.Context, in *executionapproval.ActorRequest) (*executionapproval.PendingExecution, error) {
	ins, err := i.actorView(ctx, in)
	if err != nil {
		return nil, err
	}
	if ins.Status != executionapproval.StatusApproved {
		return nil, exception.NewBadRequest("审批尚未通过，还不能执行")
	}
	if strings.TrimSpace(ins.Ticket) == "" {
		return nil, exception.NewBadRequest("审批票已失效")
	}
	return ins.PublicViewWithTicket(), nil
}

func (i *ServiceImpl) AbandonForActor(ctx context.Context, in *executionapproval.ActorRequest) (*executionapproval.PendingExecution, error) {
	ins, err := i.actorView(ctx, in)
	if err != nil {
		return nil, err
	}
	if ins.Status != executionapproval.StatusApproved {
		return nil, exception.NewBadRequest("只有已批准且尚未执行的申请可以放弃")
	}
	now := time.Now()
	res := datasource.DBFromCtx(ctx).Model(&executionapproval.PendingExecution{}).
		Where("id = ? AND status = ?", ins.Id, executionapproval.StatusApproved).
		Updates(map[string]any{
			"status":     executionapproval.StatusAbandoned,
			"ticket":     "",
			"updated_at": now,
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, exception.NewBadRequest("审批票已执行或已放弃")
	}
	ins.Status = executionapproval.StatusAbandoned
	ins.Ticket = ""
	ins.UpdatedAt = &now
	return ins.PublicView(), nil
}

func (i *ServiceImpl) Describe(ctx context.Context, in *executionapproval.DescribeRequest) (*executionapproval.PendingExecution, error) {
	if in == nil || in.Id == 0 {
		return nil, exception.NewBadRequest("id is required")
	}
	ins := executionapproval.NewPendingExecution()
	if err := datasource.DBFromCtx(ctx).Where("id = ?", in.Id).First(ins).Error; err != nil {
		return nil, err
	}
	i.expireIfNeeded(ctx, ins)
	return ins.PublicView(), nil
}

func (i *ServiceImpl) Query(ctx context.Context, in *executionapproval.QueryRequest) (*types.Set[*executionapproval.PendingExecution], error) {
	if in == nil {
		in = executionapproval.NewQueryRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = executionapproval.NewQueryRequest().PageRequest
	}
	q := datasource.DBFromCtx(ctx).Model(&executionapproval.PendingExecution{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if st := strings.TrimSpace(in.Status); st != "" {
		q = q.Where("status = ?", st)
	}
	out := types.New[*executionapproval.PendingExecution]()
	if err := q.Count(&out.Total).Error; err != nil {
		return nil, err
	}
	var items []*executionapproval.PendingExecution
	if err := q.Order("id desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&items).Error; err != nil {
		return nil, err
	}
	for _, it := range items {
		i.expireIfNeeded(ctx, it)
		out.Add(it.PublicView())
	}
	return out, nil
}

func (i *ServiceImpl) Approve(ctx context.Context, in *executionapproval.DecideRequest) (*executionapproval.PendingExecution, error) {
	ins, err := i.load(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	i.expireIfNeeded(ctx, ins)
	if ins.Status != executionapproval.StatusPending {
		return nil, exception.NewBadRequest("审批单状态不是 pending")
	}
	// 禁止同一 API Key 自批
	if in.OperatorId != "" && ins.CredentialID != "" && in.OperatorId == ins.CredentialID &&
		ins.CredentialKind == "api_key" {
		return nil, exception.NewBadRequest("禁止使用同一 API Key 批准自己发起的执行申请")
	}
	if strings.HasPrefix(ins.ActorName, "sa.") && in.Operator == ins.ActorName && ins.CredentialKind == "api_key" {
		return nil, exception.NewBadRequest("禁止机器身份自批执行申请，请使用人类会话批准")
	}
	ticket, err := executionapproval.RandomTicket()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	ins.Status = executionapproval.StatusApproved
	ins.Ticket = ticket
	ins.DecidedBy = in.Operator
	ins.DecidedAt = &now
	ins.Comment = strings.TrimSpace(in.Comment)
	// 批准后缩短票有效期（防止 approved 无限期）
	ttl := time.Duration(executionapproval.DefaultApprovedTTLSec) * time.Second
	ins.ExpireAt = now.Add(ttl)
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins.PublicViewWithTicket(), nil
}

func (i *ServiceImpl) Reject(ctx context.Context, in *executionapproval.DecideRequest) (*executionapproval.PendingExecution, error) {
	ins, err := i.load(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	i.expireIfNeeded(ctx, ins)
	if ins.Status != executionapproval.StatusPending {
		return nil, exception.NewBadRequest("审批单状态不是 pending")
	}
	now := time.Now()
	ins.Status = executionapproval.StatusRejected
	ins.DecidedBy = in.Operator
	ins.DecidedAt = &now
	ins.Comment = strings.TrimSpace(in.Comment)
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins.PublicView(), nil
}

func (i *ServiceImpl) ConsumeTicket(ctx context.Context, in *executionapproval.ConsumeTicketRequest) (*executionapproval.PendingExecution, error) {
	if in == nil || in.Id == 0 || strings.TrimSpace(in.Ticket) == "" {
		return nil, exception.NewBadRequest("approval ticket is required")
	}
	ins, err := i.load(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	i.expireIfNeeded(ctx, ins)
	if ins.Status != executionapproval.StatusApproved {
		return nil, exception.NewBadRequest("审批单未批准或已失效")
	}
	if ins.Ticket != in.Ticket {
		return nil, exception.NewUnauthorized("invalid execution ticket")
	}
	if !strings.EqualFold(ins.Method, in.Method) || ins.Path != in.Path {
		return nil, exception.NewBadRequest("ticket 与请求方法/路径不匹配")
	}
	if ins.BodyDigest != "" && in.BodyDigest != "" && ins.BodyDigest != in.BodyDigest {
		return nil, exception.NewBadRequest("ticket 与请求体不匹配")
	}
	if q := strings.TrimSpace(in.Query); ins.Query != "" || q != "" {
		if strings.TrimSpace(ins.Query) != q {
			return nil, exception.NewBadRequest("ticket 与请求 Query 不匹配")
		}
	}
	now := time.Now()
	res := datasource.DBFromCtx(ctx).Model(&executionapproval.PendingExecution{}).
		Where("id = ? AND status = ? AND ticket = ?", ins.Id, executionapproval.StatusApproved, in.Ticket).
		Updates(map[string]any{
			"status":     executionapproval.StatusConsumed,
			"ticket":     "",
			"updated_at": now,
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, exception.NewBadRequest("审批票已消费或失效")
	}
	ins.Status = executionapproval.StatusConsumed
	ins.Ticket = ""
	ins.UpdatedAt = &now
	return ins.PublicView(), nil
}

func (i *ServiceImpl) load(ctx context.Context, id uint64) (*executionapproval.PendingExecution, error) {
	if id == 0 {
		return nil, exception.NewBadRequest("id is required")
	}
	ins := executionapproval.NewPendingExecution()
	if err := datasource.DBFromCtx(ctx).Where("id = ?", id).First(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *ServiceImpl) expireIfNeeded(ctx context.Context, ins *executionapproval.PendingExecution) {
	if ins == nil {
		return
	}
	if ins.Status != executionapproval.StatusPending && ins.Status != executionapproval.StatusApproved {
		return
	}
	if time.Now().Before(ins.ExpireAt) {
		return
	}
	prev := ins.Status
	ins.Status = executionapproval.StatusExpired
	_ = datasource.DBFromCtx(ctx).Model(ins).Updates(map[string]any{
		"status": executionapproval.StatusExpired,
		"ticket": "",
	}).Error
	if prev == executionapproval.StatusApproved {
		ins.Ticket = ""
	}
}
