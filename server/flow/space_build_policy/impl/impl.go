package impl

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	spacebuildpolicy "github.com/infraboard/shipdeck/server/flow/space_build_policy"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func init() {
	ioc.Controller().Registry(&SpaceBuildPolicyServiceImpl{})
}

var _ spacebuildpolicy.Service = (*SpaceBuildPolicyServiceImpl)(nil)

type SpaceBuildPolicyServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *SpaceBuildPolicyServiceImpl) Name() string { return spacebuildpolicy.APP_NAME }

func (i *SpaceBuildPolicyServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&spacebuildpolicy.SpaceBuildPolicy{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}

func (i *SpaceBuildPolicyServiceImpl) DescribeByNamespace(ctx context.Context, nsCode string) (*spacebuildpolicy.SpaceBuildPolicy, error) {
	nsCode = strings.TrimSpace(nsCode)
	if nsCode == "" {
		return spacebuildpolicy.NewEmptyPolicy(""), nil
	}
	db := datasource.DB()
	var row spacebuildpolicy.SpaceBuildPolicy
	err := db.WithContext(ctx).Where("namespace = ?", nsCode).First(&row).Error
	if err == nil {
		row.Normalize()
		return &row, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	empty := spacebuildpolicy.NewEmptyPolicy(nsCode)
	empty.Normalize()
	return empty, nil
}

func (i *SpaceBuildPolicyServiceImpl) Upsert(ctx context.Context, in *spacebuildpolicy.UpsertSpaceBuildPolicyRequest) (*spacebuildpolicy.SpaceBuildPolicy, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if err := ensureNamespaceExists(ctx, in.Namespace); err != nil {
		return nil, err
	}
	db := datasource.DB()
	var row spacebuildpolicy.SpaceBuildPolicy
	err := db.WithContext(ctx).Where("namespace = ?", in.Namespace).First(&row).Error
	now := time.Now()
	creating := false
	if err == gorm.ErrRecordNotFound {
		creating = true
		row = *spacebuildpolicy.NewEmptyPolicy(in.Namespace)
		row.Id = spacebuildpolicy.NewPolicyID()
		row.CreateAt = now
		row.CreateBy = strings.TrimSpace(in.UpdateBy)
	} else if err != nil {
		return nil, err
	}

	row.DefaultBuildTemplateID = in.DefaultBuildTemplateID
	row.DefaultAgentLabels = in.DefaultAgentLabels
	row.DefaultRunnerHint = in.DefaultRunnerHint
	row.DefaultArtifactRegistryHint = in.DefaultArtifactRegistryHint
	row.DefaultBuildTimeoutSec = in.DefaultBuildTimeoutSec
	row.UpdateBy = strings.TrimSpace(in.UpdateBy)
	row.UpdateAt = &now
	row.Normalize()

	if creating {
		if err := db.WithContext(ctx).Create(&row).Error; err != nil {
			return nil, err
		}
	} else if err := db.WithContext(ctx).Save(&row).Error; err != nil {
		return nil, err
	}
	recordBuildPolicyEvent(ctx, in.Namespace, in.UpdateBy, &row)
	return &row, nil
}

func recordBuildPolicyEvent(ctx context.Context, nsCode, operator string, row *spacebuildpolicy.SpaceBuildPolicy) {
	if row == nil {
		return
	}
	spec := event.NewEventSpec().
		SetNamespace(nsCode).
		SetType(event.TypeSpaceBuildPolicyUpdated).
		SetResourceKind(event.ResourceKindSpaceBuildPolicy).
		SetResourceName(nsCode).
		SetMessage(fmt.Sprintf("更新空间构建策略 %s", nsCode)).
		SetOperator(strings.TrimSpace(operator))
	if ns := describeNS(ctx, nsCode); ns != nil {
		spec.SetLabel(event.LabelNamespaceID, strconv.FormatUint(ns.Id, 10))
	}
	event.Record(ctx, spec)
}

func describeNS(ctx context.Context, nsCode string) *namespace.Namespace {
	svc := namespace.GetService()
	if svc == nil {
		return nil
	}
	q := namespace.NewQueryNamespaceRequest()
	q.PageSize = 1
	q.PageNumber = 1
	q.AddCodes(nsCode)
	set, err := svc.QueryNamespace(ctx, q)
	if err != nil || set == nil || len(set.Items) == 0 {
		return nil
	}
	return set.Items[0]
}

func ensureNamespaceExists(ctx context.Context, nsCode string) error {
	if describeNS(ctx, nsCode) == nil {
		return exception.NewNotFound("namespace %s not found", nsCode)
	}
	return nil
}
