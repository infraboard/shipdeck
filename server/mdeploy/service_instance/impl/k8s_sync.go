package impl

import (
	"context"
	"fmt"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/pkg/kube"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"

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

	ns := strings.TrimSpace(unit.Target.K8sNamespace)
	if ns == "" {
		ns = "default"
	}
	labelSelector := ""
	if unit.WorkloadSpec.KindSpec != nil {
		if v, ok := unit.WorkloadSpec.KindSpec["label_selector"].(string); ok {
			labelSelector = strings.TrimSpace(v)
		}
	}
	deployName := unit.Name
	if unit.WorkloadSpec.KindSpec != nil {
		if v, ok := unit.WorkloadSpec.KindSpec["deployment_name"].(string); ok && strings.TrimSpace(v) != "" {
			deployName = strings.TrimSpace(v)
		}
	}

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
				Extras: map[string]string{
					"source":           "k8s_sync",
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
