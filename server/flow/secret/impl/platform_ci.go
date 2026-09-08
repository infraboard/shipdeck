package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *SecretServiceImpl) ProvisionPlatformCI(ctx context.Context, req *secret.ProvisionPlatformCIRequest) (*secret.ProvisionPlatformCIResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ns := req.Namespace
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	if ns == namespace.SYSTEM_NS_CODE {
		return nil, exception.NewBadRequest("系统空间请直接维护平台 CI 凭据并配置 Share，无需开通引用")
	}

	out := &secret.ProvisionPlatformCIResult{
		Created:  []string{},
		Skipped:  []string{},
		Missing:  []string{},
		Failed:   []secret.ProvisionPlatformCIFailure{},
		Upgraded: []string{},
	}

	shareReq := secret.NewQueryShareableSecretsRequest()
	shareReq.PageSize = 200
	shareReq.PageNumber = 1
	shareReq.ForNamespace = ns
	shareReq.Domain = req.Domain
	shareSet, err := i.QueryShareableSecrets(ctx, shareReq)
	if err != nil {
		return nil, err
	}
	shareable := []*secret.Secret{}
	if shareSet != nil {
		shareable = shareSet.Items
	}

	for _, name := range secret.PlatformCISecretNames() {
		target := pickPlatformCIShareableTarget(shareable, name)
		if target == nil || strings.TrimSpace(target.Id) == "" {
			out.Missing = append(out.Missing, name)
			continue
		}

		existing, err := i.getSecretByName(ctx, ns, name)
		if err == nil && existing != nil {
			if secret.IsReferenceKind(existing.SecretKind) &&
				strings.TrimSpace(existing.RefSecretId) == strings.TrimSpace(target.Id) {
				if secret.IsManagedPlatformCIRef(existing) {
					out.Skipped = append(out.Skipped, name+"（已托管引用）")
					continue
				}
				if err := i.stampManagedPlatformCILabels(ctx, existing, req.Operator); err != nil {
					out.Failed = append(out.Failed, secret.ProvisionPlatformCIFailure{
						Name: name, Message: err.Error(),
					})
					continue
				}
				out.Upgraded = append(out.Upgraded, name)
				continue
			}
			if secret.IsReferenceKind(existing.SecretKind) {
				out.Skipped = append(out.Skipped, name+"（已有其它引用，未改）")
				continue
			}
			out.Skipped = append(out.Skipped, name+"（本空间已有同名凭证，未覆盖）")
			continue
		}
		if err != nil && !exception.IsNotFoundError(err) {
			out.Failed = append(out.Failed, secret.ProvisionPlatformCIFailure{
				Name: name, Message: err.Error(),
			})
			continue
		}

		desc := strings.TrimSpace(target.SecretDesc)
		if desc == "" {
			desc = fmt.Sprintf("托管平台 CI 引用 %s/%s", target.Namespace, target.SecretName)
		}
		spec := secret.NewCreateSecretSpec()
		spec.Namespace = ns
		spec.Domain = req.Domain
		spec.SecretName = name
		spec.SecretDesc = desc
		spec.CreateBy = req.Operator
		spec.OwnerUser = req.Operator
		spec.SecurityLevel = secret.SECURITY_L1
		spec.RefSecretId = target.Id
		spec.AllowManagedPlatformCIProvision = true
		secret.MarkManagedPlatformCIRef(spec)

		if _, err := i.CreateSecret(ctx, spec); err != nil {
			out.Failed = append(out.Failed, secret.ProvisionPlatformCIFailure{
				Name: name, Message: err.Error(),
			})
			continue
		}
		out.Created = append(out.Created, name)
	}

	return out, nil
}

func (i *SecretServiceImpl) DescribePlatformCIStatus(ctx context.Context, req *secret.DescribePlatformCIStatusRequest) (*secret.PlatformCIStatus, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ns := req.Namespace
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	q := secret.NewQuerySecretRequest()
	q.PageSize = 200
	q.PageNumber = 1
	q.Namespace = ns
	q.Domain = req.Domain
	set, err := i.QuerySecret(ctx, q)
	if err != nil {
		return nil, err
	}
	items := []*secret.Secret{}
	if set != nil {
		items = set.Items
	}
	return secret.BuildPlatformCIStatus(ns, req.Domain, items), nil
}

func pickPlatformCIShareableTarget(items []*secret.Secret, name string) *secret.Secret {
	name = strings.TrimSpace(name)
	var first *secret.Secret
	for _, s := range items {
		if s == nil || strings.TrimSpace(s.SecretName) != name {
			continue
		}
		if strings.TrimSpace(s.Namespace) == namespace.SYSTEM_NS_CODE {
			return s
		}
		if first == nil {
			first = s
		}
	}
	return first
}

func (i *SecretServiceImpl) stampManagedPlatformCILabels(ctx context.Context, ins *secret.Secret, operator string) error {
	if ins == nil {
		return exception.NewBadRequest("secret is required")
	}
	ins.SecretLabel = secret.EnsureManagedPlatformCILabels(ins.SecretLabel)
	ins.SecretKind = secret.KindReference
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = operator
	return datasource.DBFromCtx(ctx).Model(ins).
		Where("id = ?", ins.Id).
		Select("secret_label", "secret_kind", "update_at", "update_by").
		Updates(ins).Error
}
