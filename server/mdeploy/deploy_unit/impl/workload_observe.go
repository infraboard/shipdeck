package impl

import (
	"context"
	"strings"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/instance_ops/k8sops"

	"github.com/infraboard/mcube/v2/exception"
)

func (i *DeployUnitServiceImpl) ObserveWorkload(ctx context.Context, in *deployunit.ObserveWorkloadRequest) (*deployunit.WorkloadObserveResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(in.DeployUnitId) == "" {
		return nil, exception.NewBadRequest("deploy_unit_id is required")
	}
	unit, err := i.getById(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}

	if unit.Platform != deployunit.PLATFORM_K8S {
		out := deployunit.BuildWorkloadObserveFromUnit(unit, "")
		if out.Runtime.Summary == "" {
			out.Runtime.Summary = "当前平台工作负载观测适配中"
		}
		out.ObservedAt = time.Now()
		return out, nil
	}

	cli, err := k8sops.ResolveClient(ctx, unit)
	if err != nil {
		out := deployunit.BuildWorkloadObserveFromUnit(unit, err.Error())
		out.Issues = []deployunit.WorkloadObserveIssue{{
			Level:    "error",
			Category: deployunit.ISSUE_CATEGORY_UNKNOWN,
			Source:   "platform",
			Message:  err.Error(),
		}}
		out.Runtime.Health = deployunit.WORKLOAD_HEALTH_FAILED
		out.ObservedAt = time.Now()
		return out, nil
	}
	defer cli.Close()

	labelSelector := ""
	if unit.WorkloadSpec.KindSpec != nil {
		if v, ok := unit.WorkloadSpec.KindSpec["label_selector"].(string); ok {
			labelSelector = strings.TrimSpace(v)
		}
	}
	depName := k8sops.DeploymentName(unit)
	obs, err := cli.ObserveDeployment(ctx, k8sops.K8sNamespace(unit), depName, labelSelector)
	if err != nil {
		out := deployunit.BuildWorkloadObserveFromUnit(unit, err.Error())
		out.Issues = []deployunit.WorkloadObserveIssue{{
			Level:    "error",
			Category: deployunit.ISSUE_CATEGORY_UNKNOWN,
			Source:   "platform",
			Message:  err.Error(),
		}}
		out.Runtime.Health = deployunit.WORKLOAD_HEALTH_FAILED
		out.ObservedAt = time.Now()
		return out, nil
	}

	out := deployunit.MapK8sDeploymentObservation(unit, obs)
	out.ObservedAt = time.Now()
	return out, nil
}
