package impl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/shipdeck/server/flow/policy"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func init() {
	ioc.Controller().Registry(&PolicyServiceImpl{})
}

var _ policy.Service = (*PolicyServiceImpl)(nil)

type PolicyServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *PolicyServiceImpl) Name() string { return policy.APP_NAME }

func (i *PolicyServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&policy.PolicyBundle{}, &policy.PolicyDecision{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}

func (i *PolicyServiceImpl) CreatePolicyBundle(ctx context.Context, in *policy.CreatePolicyBundleRequest) (*policy.PolicyBundle, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	b := &policy.PolicyBundle{
		Id:           uuid.NewString(),
		Namespace:    in.Namespace,
		Name:         in.Name,
		Version:      in.Version,
		Source:       in.Source,
		SourceCommit: in.SourceCommit,
		Digest:       policy.PolicyBundleDigest(in.Rules),
		Rules:        in.Rules,
		Status:       policy.POLICY_BUNDLE_STATUS_DRAFT,
		CreatedBy:    in.CreatedBy,
		CreatedAt:    now,
	}
	if err := datasource.DBFromCtx(ctx).Create(b).Error; err != nil {
		return nil, err
	}
	return b, nil
}

func (i *PolicyServiceImpl) QueryPolicyBundles(ctx context.Context, in *policy.QueryPolicyBundlesRequest) (*policy.PolicyBundleSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	q := datasource.DBFromCtx(ctx).Model(&policy.PolicyBundle{}).Where("namespace = ?", in.Namespace)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	items := make([]*policy.PolicyBundle, 0)
	if err := q.Order("created_at DESC").Limit(in.Limit).Find(&items).Error; err != nil {
		return nil, err
	}
	return &policy.PolicyBundleSet{Total: int(total), Items: items}, nil
}

func (i *PolicyServiceImpl) ActivatePolicyBundle(ctx context.Context, in *policy.ActivatePolicyBundleRequest) (*policy.PolicyBundle, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.Id == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	if in.Namespace == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	db := datasource.DBFromCtx(ctx)
	var b policy.PolicyBundle
	if err := db.Where("id = ? AND namespace = ?", in.Id, in.Namespace).First(&b).Error; err != nil {
		return nil, exception.NewNotFound("policy bundle %s not found", in.Id)
	}
	now := time.Now()
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&policy.PolicyBundle{}).
			Where("namespace = ? AND status = ? AND id <> ?", in.Namespace, policy.POLICY_BUNDLE_STATUS_ACTIVE, b.Id).
			Updates(map[string]any{"status": policy.POLICY_BUNDLE_STATUS_RETIRED, "retired_at": now}).Error; err != nil {
			return err
		}
		b.Status = policy.POLICY_BUNDLE_STATUS_ACTIVE
		b.ActivatedAt = &now
		b.RetiredAt = nil
		return tx.Save(&b).Error
	})
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (i *PolicyServiceImpl) EvaluatePolicy(ctx context.Context, in *policy.EvaluatePolicyRequest) (*policy.PolicyDecision, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var bundle policy.PolicyBundle
	result := policy.POLICY_EFFECT_ALLOW
	ruleID, message := "", "no active policy bundle"
	err := db.Where("namespace = ? AND status = ?", in.Namespace, policy.POLICY_BUNDLE_STATUS_ACTIVE).
		Order("activated_at DESC, created_at DESC").First(&bundle).Error
	if err == nil {
		result, ruleID, message, err = policy.EvaluatePolicyRules(bundle.Rules, in.Action, in.Input)
		if err != nil {
			return nil, exception.NewBadRequest("policy evaluation failed: %s", err.Error())
		}
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	digest := policyDecisionInputDigest(in.Action, in.Input)
	dec := &policy.PolicyDecision{
		Id:            uuid.NewString(),
		Namespace:     in.Namespace,
		BundleId:      bundle.Id,
		BundleVersion: bundle.Version,
		BundleDigest:  bundle.Digest,
		Action:        in.Action,
		Engine:        "expr",
		InputDigest:   digest,
		Result:        result,
		RuleId:        ruleID,
		Message:       message,
		EvaluatedAt:   time.Now(),
	}
	if err := db.Create(dec).Error; err != nil {
		return nil, err
	}
	return dec, nil
}

func (i *PolicyServiceImpl) QueryPolicyDecisions(ctx context.Context, in *policy.QueryPolicyDecisionsRequest) (*policy.PolicyDecisionSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	q := datasource.DBFromCtx(ctx).Model(&policy.PolicyDecision{}).Where("namespace = ?", in.Namespace)
	if in.Action != "" {
		q = q.Where("action = ?", in.Action)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	items := make([]*policy.PolicyDecision, 0)
	if err := q.Order("evaluated_at DESC").Limit(in.Limit).Find(&items).Error; err != nil {
		return nil, err
	}
	for _, item := range items {
		if item == nil || item.Engine != "" {
			continue
		}
		if item.BundleId == "opa" {
			item.Engine = "opa"
		} else {
			item.Engine = "expr"
		}
	}
	return &policy.PolicyDecisionSet{Total: int(total), Items: items}, nil
}

func policyDecisionInputDigest(action string, input map[string]any) string {
	b, _ := json.Marshal(map[string]any{"action": strings.TrimSpace(action), "input": input})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
