package executor

import (
	"context"
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/pkg/kube"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

// K8sDeploymentExecutor K8s Deployment 直驱：滚动升级/重建/扩缩容，不经 Pipeline。
type K8sDeploymentExecutor struct{}

func (K8sDeploymentExecutor) Name() string { return "k8s/deployment" }

func (K8sDeploymentExecutor) Supports(unit *deployunit.DeployUnit, strategy servicedeploy.DEPLOY_STRATEGY) bool {
	if unit == nil {
		return false
	}
	if unit.Platform != deployunit.PLATFORM_K8S || unit.Kind != deployunit.KIND_DEPLOYMENT {
		return false
	}
	switch strategy {
	case servicedeploy.STRATEGY_ROLLING, servicedeploy.STRATEGY_RECREATE, servicedeploy.STRATEGY_CUSTOM:
		return true
	default:
		return false
	}
}

func (K8sDeploymentExecutor) Execute(ctx context.Context, ec *ExecContext) (*Result, error) {
	if ec == nil || ec.Unit == nil || ec.Deploy == nil {
		return nil, fmt.Errorf("context required")
	}

	endpoint, cred, err := resolveRuntimeCredential(ctx, ec.Unit)
	if err != nil {
		return nil, err
	}
	if len(cred) == 0 {
		return nil, fmt.Errorf("kubernetes 设施凭证为空；请在环境「公共设施」配置 kubernetes credential")
	}
	cli, err := kube.NewClientFromCredential(endpoint, cred)
	if err != nil {
		return nil, err
	}

	ns := k8sNamespace(ec.Unit)
	name := k8sDeploymentName(ec.Unit)

	// 蓝绿容量 +N/-N：只改副本，不碰镜像
	if ec.Deploy.IsScaleOnlyDeploy() {
		replicas := int32(0)
		if ec.Unit.WorkloadSpec.Replicas != nil {
			replicas = int32(*ec.Unit.WorkloadSpec.Replicas)
		} else {
			replicas = int32(ec.Unit.DesiredReplicas)
		}
		if err := cli.ScaleDeployment(ctx, ns, name, replicas); err != nil {
			return nil, fmt.Errorf("scale deployment %s/%s to %d: %w", ns, name, replicas, err)
		}
		return &Result{
			Status:  servicedeploy.DEPLOY_STATUS_SUCCESS,
			Message: fmt.Sprintf("k8s deployment %s/%s scaled to %d (capacity only)", ns, name, replicas),
			Done:    true,
		}, nil
	}

	digest := ""
	if ec.Deploy != nil {
		digest = ec.Deploy.SnapshotDigest()
	}
	image := PinnedImage(ec.Deploy.ArtifactRef, ec.Deploy.ArtifactTag, digest)
	if image == "" && ec.Unit != nil {
		image = PinnedImage(ec.Unit.WorkloadSpec.ArtifactRef, ec.Unit.WorkloadSpec.ArtifactTag, "")
	}
	if image == "" {
		return nil, fmt.Errorf("artifact image is required")
	}

	strategyType := appsv1.RollingUpdateDeploymentStrategyType
	if ec.Deploy.Strategy == servicedeploy.STRATEGY_RECREATE {
		strategyType = appsv1.RecreateDeploymentStrategyType
	}

	opts := kube.ApplyDeploymentOptions{
		Namespace:     ns,
		Name:          name,
		Image:         image,
		ContainerName: k8sContainerName(ec.Unit),
		StrategyType:  strategyType,
	}
	if ec.Unit.WorkloadSpec.Replicas != nil {
		r := int32(*ec.Unit.WorkloadSpec.Replicas)
		opts.Replicas = &r
	}
	if ec.Deploy.StrategySpec.Rolling != nil {
		if v := strings.TrimSpace(ec.Deploy.StrategySpec.Rolling.MaxUnavailable); v != "" {
			opts.MaxUnavailable = &v
		}
		if v := strings.TrimSpace(ec.Deploy.StrategySpec.Rolling.MaxSurge); v != "" {
			opts.MaxSurge = &v
		}
	}
	opts.ExtraEnv = ec.ExtraEnv

	created := false
	if err := cli.ApplyDeploymentRollout(ctx, opts); err != nil {
		if !kube.IsDeploymentNotFound(err) {
			return nil, err
		}
		manifest, renderErr := renderK8sDeploymentManifest(ctx, ec, image)
		if renderErr != nil {
			return nil, fmt.Errorf("deployment %s/%s not found and template render failed: %w", ns, name, renderErr)
		}
		createOpts := kube.CreateDeploymentFromManifestOptions{
			Namespace:      ns,
			Name:           name,
			Image:          image,
			ContainerName:  opts.ContainerName,
			Replicas:       opts.Replicas,
			StrategyType:   opts.StrategyType,
			MaxUnavailable: opts.MaxUnavailable,
			MaxSurge:       opts.MaxSurge,
			ExtraEnv:       opts.ExtraEnv,
		}
		if createErr := cli.CreateDeploymentFromManifest(ctx, manifest, createOpts); createErr != nil {
			return nil, fmt.Errorf("deployment %s/%s not found, create from template failed: %w", ns, name, createErr)
		}
		created = true
	}
	if yamlText := deployunit.WorkloadServiceYAML(ec.Unit); yamlText != "" {
		if _, serr := cli.ApplyServiceYAML(ctx, ns, yamlText); serr != nil {
			return nil, fmt.Errorf("apply service for %s/%s: %w", ns, name, serr)
		}
	}

	msg := fmt.Sprintf("k8s deployment %s/%s updated (native executor)", ns, name)
	if created {
		msg = fmt.Sprintf("k8s deployment %s/%s created from template (native executor)", ns, name)
	}
	return &Result{
		Status:  servicedeploy.DEPLOY_STATUS_RUNNING,
		Message: msg,
		Done:    false,
	}, nil
}

func (K8sDeploymentExecutor) Sync(ctx context.Context, ec *ExecContext) (*Result, error) {
	if ec == nil || ec.Unit == nil || ec.Deploy == nil {
		return nil, fmt.Errorf("context required")
	}
	endpoint, cred, err := resolveRuntimeCredential(ctx, ec.Unit)
	if err != nil {
		return nil, err
	}
	if len(cred) == 0 {
		return nil, fmt.Errorf("kubernetes credential is empty")
	}
	cli, err := kube.NewClientFromCredential(endpoint, cred)
	if err != nil {
		return nil, err
	}

	ns := k8sNamespace(ec.Unit)
	name := k8sDeploymentName(ec.Unit)
	st, err := cli.GetDeploymentRolloutStatus(ctx, ns, name)
	if err != nil {
		return nil, err
	}
	if st.Failed {
		return &Result{
			Status:  servicedeploy.DEPLOY_STATUS_FAILED,
			Message: st.Message,
			Done:    true,
		}, nil
	}
	if st.Complete {
		return &Result{
			Status:  servicedeploy.DEPLOY_STATUS_SUCCESS,
			Message: st.Message,
			Done:    true,
		}, nil
	}
	return &Result{
		Status:  servicedeploy.DEPLOY_STATUS_RUNNING,
		Message: st.Message,
		Done:    false,
	}, nil
}
