package impl

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	spacereleasepolicy "github.com/infraboard/shipdeck/server/mdeploy/space_release_policy"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func init() {
	ioc.Controller().Registry(&SpaceReleasePolicyServiceImpl{})
}

var _ spacereleasepolicy.Service = (*SpaceReleasePolicyServiceImpl)(nil)

type SpaceReleasePolicyServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *SpaceReleasePolicyServiceImpl) Name() string { return spacereleasepolicy.APP_NAME }

func (i *SpaceReleasePolicyServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&spacereleasepolicy.SpaceReleasePolicy{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}

func (i *SpaceReleasePolicyServiceImpl) DescribeByNamespace(ctx context.Context, nsCode string) (*spacereleasepolicy.SpaceReleasePolicy, error) {
	nsCode = strings.TrimSpace(nsCode)
	if nsCode == "" {
		return spacereleasepolicy.NewEmptyPolicy(""), nil
	}
	db := datasource.DB()
	var row spacereleasepolicy.SpaceReleasePolicy
	err := db.WithContext(ctx).Where("namespace = ?", nsCode).First(&row).Error
	if err == nil {
		return &row, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	extras, nsErr := loadNamespaceExtras(ctx, nsCode)
	if nsErr != nil {
		return nil, nsErr
	}
	empty := spacereleasepolicy.NewEmptyPolicy(nsCode)
	if !spacereleasepolicy.ExtrasHasReleasePolicy(extras) {
		return empty, nil
	}
	spacereleasepolicy.ApplySpecFromExtras(empty, extras)
	empty.Id = spacereleasepolicy.NewPolicyID()
	empty.CreateAt = time.Now()
	if err := db.WithContext(ctx).Create(empty).Error; err != nil {
		var again spacereleasepolicy.SpaceReleasePolicy
		if e2 := db.WithContext(ctx).Where("namespace = ?", nsCode).First(&again).Error; e2 == nil {
			return &again, nil
		}
		i.log.Warn().Err(err).Str("namespace", nsCode).Msg("migrate extras to space_release_policy failed")
		return empty, nil
	}
	if err := stripNamespaceReleaseExtras(ctx, nsCode); err != nil {
		i.log.Warn().Err(err).Str("namespace", nsCode).Msg("strip apprelease extras after migrate")
	}
	return empty, nil
}

func (i *SpaceReleasePolicyServiceImpl) Upsert(ctx context.Context, in *spacereleasepolicy.UpsertSpaceReleasePolicyRequest) (*spacereleasepolicy.SpaceReleasePolicy, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if err := ensureNamespaceExists(ctx, in.Namespace); err != nil {
		return nil, err
	}

	db := datasource.DB()
	var row spacereleasepolicy.SpaceReleasePolicy
	err := db.WithContext(ctx).Where("namespace = ?", in.Namespace).First(&row).Error
	now := time.Now()
	creating := false
	if err == gorm.ErrRecordNotFound {
		creating = true
		row = *spacereleasepolicy.NewEmptyPolicy(in.Namespace)
		row.Id = spacereleasepolicy.NewPolicyID()
		row.CreateAt = now
		row.CreateBy = strings.TrimSpace(in.UpdateBy)
	} else if err != nil {
		return nil, err
	}

	row.DefaultPromoteTemplateID = in.DefaultPromoteTemplateID
	row.AllowedChangeRefPatterns = in.AllowedChangeRefPatterns
	if row.AllowedChangeRefPatterns == nil {
		row.AllowedChangeRefPatterns = []string{}
	}
	row.RequireCriticalSodDisjoint = in.RequireCriticalSodDisjoint
	row.AllowAutoBatchRemediation = in.AllowAutoBatchRemediation
	row.ApprovalProvider = in.ApprovalProvider
	row.ApprovalWebhookHintURL = in.ApprovalWebhookHintURL
	row.NotifyWebhookURL = in.NotifyWebhookURL
	row.DefaultPathProfile = in.DefaultPathProfile
	row.StandardPathTypes = in.StandardPathTypes
	if row.StandardPathTypes == nil {
		row.StandardPathTypes = []string{}
	}
	row.HotfixPathTypes = in.HotfixPathTypes
	if row.HotfixPathTypes == nil {
		row.HotfixPathTypes = []string{}
	}
	if in.VerifyAccounts != nil {
		row.VerifyAccounts = *in.VerifyAccounts
	}
	if in.ReleasePhasePlans != nil {
		row.ReleasePhasePlans = *in.ReleasePhasePlans
	}
	if row.ReleasePhasePlans == nil {
		row.ReleasePhasePlans = []spacereleasepolicy.ReleasePhasePlan{}
	}
	if row.VerifyAccounts == nil {
		row.VerifyAccounts = []spacereleasepolicy.VerifyAccountBinding{}
	}
	if in.ApprovalWebhookSecret != nil {
		row.ApprovalWebhookSecret = strings.TrimSpace(*in.ApprovalWebhookSecret)
	}
	if row.ApprovalProvider == "webhook" && strings.TrimSpace(row.ApprovalWebhookSecret) == "" {
		return nil, exception.NewBadRequest("approval provider=webhook requires approval_webhook_secret")
	}
	if row.ApprovalProvider != "webhook" {
		row.ApprovalWebhookSecret = ""
		row.ApprovalWebhookHintURL = ""
	}
	row.UpdateBy = strings.TrimSpace(in.UpdateBy)
	row.UpdateAt = &now

	if creating {
		if err := db.WithContext(ctx).Create(&row).Error; err != nil {
			return nil, err
		}
	} else if err := db.WithContext(ctx).Save(&row).Error; err != nil {
		return nil, err
	}
	if err := stripNamespaceReleaseExtras(ctx, in.Namespace); err != nil {
		i.log.Warn().Err(err).Str("namespace", in.Namespace).Msg("strip apprelease extras after upsert")
	}
	recordReleasePolicyEvent(ctx, in.Namespace, in.UpdateBy, &row)
	return &row, nil
}

func recordReleasePolicyEvent(ctx context.Context, nsCode, operator string, row *spacereleasepolicy.SpaceReleasePolicy) {
	if row == nil {
		return
	}
	spec := event.NewEventSpec().
		SetNamespace(nsCode).
		SetType(event.TypeSpaceReleasePolicyUpdated).
		SetResourceKind(event.ResourceKindSpaceReleasePolicy).
		SetResourceName(nsCode).
		SetMessage(fmt.Sprintf("更新空间发版策略 %s", nsCode)).
		SetOperator(strings.TrimSpace(operator))
	if ns, _ := describeNamespaceByCode(ctx, nsCode); ns != nil {
		spec.SetLabel(event.LabelNamespaceID, strconv.FormatUint(ns.Id, 10))
	}
	event.Record(ctx, spec)
}

func loadNamespaceExtras(ctx context.Context, nsCode string) (map[string]string, error) {
	ns, err := describeNamespaceByCode(ctx, nsCode)
	if err != nil || ns == nil {
		return nil, err
	}
	return ns.Extras, nil
}

func describeNamespaceByCode(ctx context.Context, nsCode string) (*namespace.Namespace, error) {
	svc := namespace.GetService()
	if svc == nil {
		return nil, nil
	}
	q := namespace.NewQueryNamespaceRequest()
	q.PageSize = 1
	q.PageNumber = 1
	q.AddCodes(nsCode)
	set, err := svc.QueryNamespace(ctx, q)
	if err != nil {
		return nil, err
	}
	if set == nil || len(set.Items) == 0 || set.Items[0] == nil {
		return nil, nil
	}
	return set.Items[0], nil
}

func ensureNamespaceExists(ctx context.Context, nsCode string) error {
	ns, err := describeNamespaceByCode(ctx, nsCode)
	if err != nil {
		return err
	}
	if ns == nil {
		return exception.NewNotFound("namespace %s not found", nsCode)
	}
	return nil
}

func stripNamespaceReleaseExtras(ctx context.Context, nsCode string) error {
	ns, err := describeNamespaceByCode(ctx, nsCode)
	if err != nil || ns == nil {
		return err
	}
	if !spacereleasepolicy.ExtrasHasReleasePolicy(ns.Extras) {
		return nil
	}
	svc := namespace.GetService()
	if svc == nil {
		return nil
	}
	cleaned := spacereleasepolicy.StripReleaseExtras(ns.Extras)
	req := namespace.NewUpdateNamespaceRequest()
	req.Id = ns.Id
	req.CreateNamespaceRequest = ns.CreateNamespaceRequest
	req.Extras = cleaned
	_, err = svc.UpdateNamespace(ctx, req)
	return err
}
