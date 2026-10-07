package impl

import (
	"context"
	"fmt"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"
	"github.com/infraboard/shipdeck/server/pkg/kube"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ServiceInstanceServiceImpl) syncK8sPods(ctx context.Context, unit *deployunit.DeployUnit) (int, error) {
	endpoint, cred, err := resolveRuntimeCredential(ctx, unit)
	if err != nil {
		return 0, err
	}
	if len(cred) == 0 {
		return 0, fmt.Errorf("kubernetes 设施凭证为空；请在环境「公共设施」中为 kubernetes 配置 credential_secret_id")
	}
	cli, err := kube.NewClientFromCredential(endpoint, cred)
	if err != nil {
		return 0, err
	}
	defer cli.Close()

	ns, deployName, labelSelector := k8sWorkloadRef(unit)

	pods, err := cli.ListPodsByDeployment(ctx, ns, deployName, labelSelector)
	if err != nil {
		return 0, err
	}

	liveKeys := map[string]struct{}{}
	for _, pod := range pods {
		key := pod.Name
		liveKeys[key] = struct{}{}
		status := mapPodStatus(pod)
		_, err := i.UpsertServiceInstance(ctx, &serviceinstance.UpsertServiceInstanceRequest{
			CreateServiceInstanceSpec: serviceinstance.CreateServiceInstanceSpec{
				Namespace:    unit.Namespace,
				DeployUnitId: unit.Id,
				InstanceKey:  key,
				Kind:         serviceinstance.INSTANCE_KIND_POD,
				Location: serviceinstance.InstanceLocation{
					PodName:       pod.Name,
					PodUID:        pod.UID,
					PodNamespace:  pod.Namespace,
					NodeName:      pod.NodeName,
					Address:       pod.PodIP,
					ContainerName: pod.ContainerName,
				},
				Runtime: serviceinstance.InstanceRuntime{
					Image:        pod.Image,
					ArtifactRef:  unit.WorkloadSpec.ArtifactRef,
					ArtifactTag:  unit.WorkloadSpec.ArtifactTag,
					RestartCount: pod.RestartCount,
				},
			},
			ServiceInstanceStatus: serviceinstance.ServiceInstanceStatus{
				Status:  status,
				Ready:   pod.Ready,
				Phase:   pod.Phase,
				Message: podStatusMessage(pod),
				// 启动时间 / 就绪时间来自 k8s 真值 ✓：
				// `containerStatuses[].state.running.startedAt` 与 Pod Ready 条件的 `lastTransitionTime` ✓。
				// 取不到（Pending / CrashLoopBackOff）时为 nil ✓，
				// 由 `UpsertServiceInstance` 的合并规则保留既有值 ✓（别在这里清零 ✗）。
				StartedAt: pod.StartedAt,
				ReadyAt:   pod.ReadyAt,
				Extras: map[string]string{
					"source":            "k8s_sync",
					"container_waiting": pod.ContainerWaiting,
				},
			},
		})
		if err != nil {
			return 0, err
		}
	}

	existing, err := i.queryByUnit(ctx, unit.Id, unit.Namespace)
	if err != nil {
		return len(pods), err
	}
	db := datasource.DBFromCtx(ctx)
	for _, item := range existing.Items {
		if item == nil {
			continue
		}
		if _, ok := liveKeys[item.InstanceKey]; ok {
			continue
		}
		src := ""
		if item.Extras != nil {
			src = item.Extras["source"]
		}
		if src == "k8s_sync" || src == "mdeploy_sync" {
			_ = db.Where("id = ?", item.Id).Delete(&serviceinstance.ServiceInstance{}).Error
		}
	}
	return len(pods), nil
}

// reconcileK8sDesiredReplicas 把单元 Desired 推回集群 Deployment.spec.replicas。
// 平台曾只改 Desired 未落集群时，会出现 Ready 3 / Desired 0，蓝绿门禁永久卡住。
func (i *ServiceInstanceServiceImpl) reconcileK8sDesiredReplicas(ctx context.Context, unit *deployunit.DeployUnit, desired int) error {
	if unit == nil || desired < 0 {
		return nil
	}
	endpoint, cred, err := resolveRuntimeCredential(ctx, unit)
	if err != nil {
		return err
	}
	if len(cred) == 0 {
		return fmt.Errorf("kubernetes 设施凭证为空")
	}
	cli, err := kube.NewClientFromCredential(endpoint, cred)
	if err != nil {
		return err
	}
	defer cli.Close()

	ns, deployName, labelSelector := k8sWorkloadRef(unit)
	obs, err := cli.ObserveDeployment(ctx, ns, deployName, labelSelector)
	if err != nil {
		return err
	}
	if obs == nil || !obs.Found {
		return nil
	}
	if int(obs.DesiredReplicas) == desired {
		return nil
	}
	i.log.Info().
		Str("deploy_unit_id", unit.Id).
		Str("deployment", deployName).
		Int32("cluster_desired", obs.DesiredReplicas).
		Int("unit_desired", desired).
		Msg("reconcile k8s desired replicas to unit desired")
	return cli.ScaleDeployment(ctx, ns, deployName, int32(desired))
}

func k8sWorkloadRef(unit *deployunit.DeployUnit) (ns, deployName, labelSelector string) {
	ns = strings.TrimSpace(unit.Target.K8sNamespace)
	if ns == "" {
		ns = "default"
	}
	deployName = deployunit.WorkloadName(unit)
	if unit.WorkloadSpec.KindSpec != nil {
		if v, ok := unit.WorkloadSpec.KindSpec["label_selector"].(string); ok {
			labelSelector = strings.TrimSpace(v)
		}
	}
	return ns, deployName, labelSelector
}

func mapPodStatus(pod kube.Pod) serviceinstance.INSTANCE_STATUS {
	switch strings.ToLower(pod.Phase) {
	case "running":
		if pod.Ready {
			return serviceinstance.INSTANCE_STATUS_RUNNING
		}
		return serviceinstance.INSTANCE_STATUS_UNHEALTHY
	case "pending":
		return serviceinstance.INSTANCE_STATUS_PENDING
	case "succeeded":
		return serviceinstance.INSTANCE_STATUS_STOPPED
	case "failed":
		return serviceinstance.INSTANCE_STATUS_FAILED
	default:
		return serviceinstance.INSTANCE_STATUS_UNKNOWN
	}
}

func podStatusMessage(pod kube.Pod) string {
	msg := strings.TrimSpace(pod.StatusMessage)
	if msg != "" {
		return msg
	}
	if pod.ContainerWaiting != "" {
		return pod.ContainerWaiting
	}
	return "synced from kubernetes"
}
