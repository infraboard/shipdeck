package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/instance_ops/k8sops"
	awsmanifest "github.com/infraboard/shipdeck/server/pkg/aws"
	"github.com/infraboard/shipdeck/server/pkg/kube"
	vmmanifest "github.com/infraboard/shipdeck/server/pkg/vm"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *DeployUnitServiceImpl) DescribeWorkloadConfig(ctx context.Context, in *deployunit.DescribeWorkloadConfigRequest) (*deployunit.WorkloadConfigResponse, error) {
	if in == nil || strings.TrimSpace(in.DeployUnitId) == "" {
		return nil, exception.NewBadRequest("deploy_unit_id is required")
	}
	unit, err := i.getById(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	return deployunit.BuildWorkloadConfigResponse(unit), nil
}

func (i *DeployUnitServiceImpl) ValidateWorkloadConfig(ctx context.Context, in *deployunit.ValidateWorkloadConfigRequest) (*deployunit.ValidateWorkloadConfigResponse, error) {
	if in == nil || strings.TrimSpace(in.DeployUnitId) == "" {
		return nil, exception.NewBadRequest("deploy_unit_id is required")
	}
	unit, err := i.getById(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	mode := strings.TrimSpace(in.Mode)
	if mode == "" {
		mode = deployunit.WORKLOAD_CONFIG_MODE_VISUAL
	}

	docs := deployunit.DocumentsFromRequest(unit, mode, in.Documents, in.WorkloadSpec, in.Exposure)
	if len(in.Documents) > 0 && strings.ToLower(mode) == deployunit.WORKLOAD_CONFIG_MODE_YAML {
		docs = in.Documents
	}
	hash := deployunit.HashWorkloadPayload(in.DeployUnitId, mode, docs)

	out := &deployunit.ValidateWorkloadConfigResponse{}

	switch {
	case unit.Platform == deployunit.PLATFORM_K8S:
		ns := k8sops.K8sNamespace(unit)
		kubeDocs := toKubeDocs(docs)
		cli, cliErr := k8sops.ResolveClient(ctx, unit)
		var kres *kube.ManifestValidateResult
		if cliErr != nil {
			kres, err = kube.StaticDryRunManifests(ns, kubeDocs)
			if err != nil {
				return nil, err
			}
			if kres != nil && len(kres.Warnings) == 0 {
				kres.Warnings = []string{"未连接目标集群，仅完成静态校验"}
			}
		} else {
			defer cli.Close()
			kres, err = cli.DryRunManifests(ctx, ns, kubeDocs)
			if err != nil {
				return nil, err
			}
		}
		if kres != nil {
			out.OK = kres.OK
			out.ClusterReachable = kres.ClusterReachable
			out.DryRunLevel = kres.DryRunLevel
			out.Errors = kres.Errors
			out.Warnings = kres.Warnings
		}
	case unit.Platform == deployunit.PLATFORM_VM && unit.Kind == deployunit.KIND_INSTANCE_GROUP:
		vres, err := vmmanifest.StaticValidateManifests(toVmDocs(docs))
		if err != nil {
			return nil, err
		}
		if vres != nil {
			out.OK = vres.OK
			out.DryRunLevel = vres.DryRunLevel
			out.Errors = toKubeErrors(vres.Errors)
			out.Warnings = vres.Warnings
		}
	case unit.Platform == deployunit.PLATFORM_AWS &&
		(unit.Kind == deployunit.KIND_LAMBDA || unit.Kind == deployunit.KIND_CFN_STACK):
		ares, err := awsmanifest.StaticValidateManifests(toAwsDocs(docs))
		if err != nil {
			return nil, err
		}
		if ares != nil {
			out.OK = ares.OK
			out.DryRunLevel = ares.DryRunLevel
			out.Errors = toAwsKubeErrors(ares.Errors)
			out.Warnings = ares.Warnings
		}
	default:
		out.OK = true
		out.DryRunLevel = "static"
		out.Warnings = []string{"当前平台暂不支持集群 dry-run，仅静态校验"}
	}

	if !out.OK {
		return out, nil
	}
	token, exp := deployunit.IssueValidationToken(unit.Id, hash)
	out.ValidationToken = token
	out.ExpiresAt = exp
	out.ContentHash = hash
	return out, nil
}

func (i *DeployUnitServiceImpl) SaveWorkloadConfig(ctx context.Context, in *deployunit.SaveWorkloadConfigRequest) (*deployunit.WorkloadConfigResponse, error) {
	if in == nil || strings.TrimSpace(in.DeployUnitId) == "" {
		return nil, exception.NewBadRequest("deploy_unit_id is required")
	}
	if strings.TrimSpace(in.ValidationToken) == "" {
		return nil, exception.NewBadRequest("validation_token is required")
	}
	unit, err := i.getById(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	mode := strings.TrimSpace(in.Mode)
	if mode == "" {
		mode = deployunit.WORKLOAD_CONFIG_MODE_VISUAL
	}
	docs := deployunit.DocumentsFromRequest(unit, mode, in.Documents, in.WorkloadSpec, in.Exposure)
	if len(in.Documents) > 0 && strings.ToLower(mode) == deployunit.WORKLOAD_CONFIG_MODE_YAML {
		docs = in.Documents
	}
	hash := deployunit.HashWorkloadPayload(in.DeployUnitId, mode, docs)
	if err := deployunit.ConsumeValidationToken(unit.Id, in.ValidationToken, hash); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}

	deployunit.ApplyWorkloadConfigToUnit(unit, mode, docs, in.WorkloadSpec, in.Exposure)
	now := time.Now()
	unit.UpdateAt = &now
	if in.UpdateBy != "" {
		unit.UpdateBy = in.UpdateBy
	}

	if err := datasource.DBFromCtx(ctx).Where("id = ?", unit.Id).Save(unit).Error; err != nil {
		return nil, err
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(unit.Namespace).
		SetType(event.TypeDeployUnitUpdated).
		SetResourceKind(event.ResourceKindDeployUnit).
		SetResourceName(unit.Name).
		SetMessage("更新部署配置").
		SetOperator(unit.UpdateBy).
		SetLabel(event.LabelDeployUnitID, unit.Id).
		SetLabel(event.LabelEnvironmentID, unit.EnvironmentId))
	return deployunit.BuildWorkloadConfigResponse(unit), nil
}

func toKubeDocs(docs []deployunit.WorkloadManifestDoc) []kube.WorkloadManifestDoc {
	out := make([]kube.WorkloadManifestDoc, 0, len(docs))
	for _, d := range docs {
		out = append(out, kube.WorkloadManifestDoc{Kind: d.Kind, YAML: d.YAML})
	}
	return out
}

func toVmDocs(docs []deployunit.WorkloadManifestDoc) []vmmanifest.ManifestDoc {
	out := make([]vmmanifest.ManifestDoc, 0, len(docs))
	for _, d := range docs {
		out = append(out, vmmanifest.ManifestDoc{Kind: d.Kind, YAML: d.YAML})
	}
	return out
}

func toKubeErrors(errs []vmmanifest.ManifestValidationError) []kube.ManifestValidationError {
	out := make([]kube.ManifestValidationError, 0, len(errs))
	for _, e := range errs {
		out = append(out, kube.ManifestValidationError{DocKind: e.DocKind, Message: e.Message})
	}
	return out
}

func toAwsDocs(docs []deployunit.WorkloadManifestDoc) []awsmanifest.ManifestDoc {
	out := make([]awsmanifest.ManifestDoc, 0, len(docs))
	for _, d := range docs {
		out = append(out, awsmanifest.ManifestDoc{Kind: d.Kind, YAML: d.YAML})
	}
	return out
}

func toAwsKubeErrors(errs []awsmanifest.ManifestValidationError) []kube.ManifestValidationError {
	out := make([]kube.ManifestValidationError, 0, len(errs))
	for _, e := range errs {
		out = append(out, kube.ManifestValidationError{DocKind: e.DocKind, Message: e.Message})
	}
	return out
}
