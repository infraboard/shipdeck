package impl

import (
	"context"
	"fmt"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	instanceops "github.com/infraboard/shipdeck/server/mdeploy/instance_ops"
	"github.com/infraboard/shipdeck/server/mdeploy/instance_ops/k8sops"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
)

type InstanceOpsServiceImpl struct {
	ioc.ObjectImpl
	deployUnit      deployunit.Service
	serviceInstance serviceinstance.Service
}

func (i *InstanceOpsServiceImpl) GetCatalog() instanceops.Catalog {
	return instanceops.DefaultCatalog()
}

func (i *InstanceOpsServiceImpl) ListUnitActions(ctx context.Context, in *instanceops.ListUnitActionsRequest) (*instanceops.ActionSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	unit, err := i.deployUnit.DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: in.DeployUnitId,
		Namespace:    in.Namespace,
	})
	if err != nil {
		return nil, err
	}
	count, err := i.countInstances(ctx, unit.Id, unit.Namespace)
	if err != nil {
		return nil, err
	}
	switch unit.Platform {
	case deployunit.PLATFORM_K8S:
		state, err := k8sops.ObserveUnitRuntime(ctx, unit, count)
		var items []instanceops.ActionItem
		if err != nil {
			items = k8sops.ListUnitActions(nil, unit)
		} else {
			items = k8sops.ListUnitActions(state, unit)
		}
		active, _ := unitHasActiveReleaseSession(ctx, unit)
		items = disableScaleDuringActiveSession(items, active)
		blocked, reason := unitChangeBlockedByWindow(ctx, unit)
		return &instanceops.ActionSet{Items: applyChangeWindowGuard(items, blocked, reason)}, nil
	default:
		return &instanceops.ActionSet{Items: []instanceops.ActionItem{}}, nil
	}
}

func (i *InstanceOpsServiceImpl) ListInstanceActions(ctx context.Context, in *instanceops.ListInstanceActionsRequest) (*instanceops.ActionSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	inst, unit, err := i.loadInstanceWithUnit(ctx, in.ServiceInstanceId, in.Namespace)
	if err != nil {
		return nil, err
	}
	_ = unit
	switch unit.Platform {
	case deployunit.PLATFORM_K8S:
		return &instanceops.ActionSet{Items: k8sops.ListInstanceActions(inst)}, nil
	default:
		return &instanceops.ActionSet{Items: []instanceops.ActionItem{}}, nil
	}
}

func (i *InstanceOpsServiceImpl) ExecuteUnitAction(ctx context.Context, in *instanceops.ExecuteUnitActionRequest) (*instanceops.ExecuteResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	unit, err := i.deployUnit.DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: in.DeployUnitId,
		Namespace:    in.Namespace,
	})
	if err != nil {
		return nil, err
	}

	if isWindowGuardedAction(in.Action) {
		if blocked, reason := unitChangeBlockedByWindow(ctx, unit); blocked {
			return nil, exception.NewBadRequest("%s", reason)
		}
	}

	if in.Action == instanceops.ActionScale {
		count, err := i.countInstances(ctx, unit.Id, unit.Namespace)
		if err != nil {
			return nil, err
		}
		runtime := instanceops.RuntimeWorkload{InstanceCount: count}
		if unit.Platform == deployunit.PLATFORM_K8S {
			state, err := k8sops.ObserveUnitRuntime(ctx, unit, count)
			if err != nil {
				return nil, err
			}
			runtime.HasDeployment = state.HasDeployment
			runtime.InstanceCount = state.InstanceCount
		}
		if ok, reason := instanceops.EvaluateUnitScale(unit, runtime); !ok {
			return nil, exception.NewBadRequest("%s", reason)
		}
		active, err := unitHasActiveReleaseSession(ctx, unit)
		if err != nil {
			return nil, err
		}
		if active {
			return nil, exception.NewBadRequest("%s", scaleBlockedByActiveSession)
		}
	}

	if in.Action == instanceops.ActionDelete {
		count, err := i.countInstances(ctx, unit.Id, unit.Namespace)
		if err != nil {
			return nil, err
		}
		runtime := instanceops.RuntimeWorkload{InstanceCount: count}
		if unit.Platform == deployunit.PLATFORM_K8S {
			state, err := k8sops.ObserveUnitRuntime(ctx, unit, count)
			if err != nil {
				return nil, err
			}
			runtime.HasDeployment = state.HasDeployment
			runtime.InstanceCount = state.InstanceCount
		}
		if ok, reason := instanceops.EvaluateUnitDelete(unit, runtime); !ok {
			return nil, exception.NewBadRequest("%s", reason)
		}
		_, err = i.deployUnit.DeleteDeployUnit(ctx, &deployunit.DeleteDeployUnitRequest{
			DeployUnitId: unit.Id,
			Namespace:    unit.Namespace,
			Operator:     in.Operator,
		})
		if err != nil {
			return nil, err
		}
		return &instanceops.ExecuteResult{Action: in.Action, Message: "部署单元已删除"}, nil
	}

	var msg string
	switch unit.Platform {
	case deployunit.PLATFORM_K8S:
		msg, err = k8sops.ExecuteUnit(ctx, unit, in.Action, in.Replicas)
	default:
		return nil, exception.NewBadRequest("platform %s does not support unit ops yet", unit.Platform)
	}
	if err != nil {
		return nil, err
	}

	if in.Action == instanceops.ActionScale {
		_, persistErr := i.deployUnit.SetDesiredReplicas(ctx, &deployunit.SetDesiredReplicasRequest{
			DeployUnitId: unit.Id,
			Namespace:    unit.Namespace,
			Replicas:     in.Replicas,
			UpdateBy:     in.Operator,
		})
		if persistErr != nil {
			return nil, exception.NewInternalServerError("已调整集群副本，但写入期望态失败: %s", persistErr.Error())
		}
		_, _ = i.serviceInstance.SyncServiceInstances(ctx, &serviceinstance.SyncServiceInstancesRequest{
			DeployUnitId: unit.Id,
			Namespace:    unit.Namespace,
			Operator:     in.Operator,
		})
	} else if in.Action == instanceops.ActionRelease {
		_, _ = i.serviceInstance.SyncServiceInstances(ctx, &serviceinstance.SyncServiceInstancesRequest{
			DeployUnitId: unit.Id,
			Namespace:    unit.Namespace,
			Operator:     in.Operator,
		})
		_, err = i.deployUnit.MarkReleased(ctx, &deployunit.MarkReleasedRequest{
			DeployUnitId: unit.Id,
			Namespace:    unit.Namespace,
			Message:      msg,
			UpdateBy:     in.Operator,
		})
		if err != nil {
			return nil, err
		}
		msg = "已释放目标侧工作负载，部署单元记录保留"
	} else if in.Action == instanceops.ActionStop {
		// 「停止」必须**连期望态一起落库** ✓，否则紧随其后的「同步运行态」会按单元里的旧期望
		// （replicas>0）把集群 Deployment **立刻拉回** ✗（`reconcileK8sDesiredReplicas` ✓）。
		// 真实代价 ✓：dev 单元执行「停止」后 10s 内被重新拉起 ✗ ⇒ 「先缩容腾内存再部署」永远失败 ✗。
		// 与「调整副本」走**同一个**写期望入口 ✓（`SetDesiredReplicas` ✓），不新开第二个接口 ✗。
		if _, persistErr := i.deployUnit.SetDesiredReplicas(ctx, &deployunit.SetDesiredReplicasRequest{
			DeployUnitId: unit.Id,
			Namespace:    unit.Namespace,
			Replicas:     0,
			UpdateBy:     in.Operator,
		}); persistErr != nil {
			return nil, exception.NewInternalServerError("已缩容集群副本，但写入期望态失败: %s", persistErr.Error())
		}
		_, _ = i.serviceInstance.SyncServiceInstances(ctx, &serviceinstance.SyncServiceInstancesRequest{
			DeployUnitId: unit.Id,
			Namespace:    unit.Namespace,
			Operator:     in.Operator,
		})
	} else if in.Action == instanceops.ActionRestart {
		_, _ = i.serviceInstance.SyncServiceInstances(ctx, &serviceinstance.SyncServiceInstancesRequest{
			DeployUnitId: unit.Id,
			Namespace:    unit.Namespace,
			Operator:     in.Operator,
		})
	}

	return &instanceops.ExecuteResult{Action: in.Action, Message: msg}, nil
}

func (i *InstanceOpsServiceImpl) ExecuteInstanceAction(ctx context.Context, in *instanceops.ExecuteInstanceActionRequest) (*instanceops.ExecuteResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	inst, unit, err := i.loadInstanceWithUnit(ctx, in.ServiceInstanceId, in.Namespace)
	if err != nil {
		return nil, err
	}
	var msg string
	switch unit.Platform {
	case deployunit.PLATFORM_K8S:
		msg, err = k8sops.ExecuteInstance(ctx, unit, inst, in.Action)
	default:
		return nil, exception.NewBadRequest("platform %s does not support instance ops yet", unit.Platform)
	}
	if err != nil {
		return nil, err
	}
	go func() {
		bg := context.Background()
		_, _ = i.serviceInstance.SyncServiceInstances(bg, &serviceinstance.SyncServiceInstancesRequest{
			DeployUnitId: unit.Id,
			Namespace:    unit.Namespace,
			Operator:     in.Operator,
		})
	}()
	return &instanceops.ExecuteResult{Action: in.Action, Message: msg}, nil
}

func (i *InstanceOpsServiceImpl) OpenInstanceLogs(ctx context.Context, in *instanceops.OpenInstanceLogsRequest) (instanceops.LogStream, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	inst, unit, err := i.loadInstanceWithUnit(ctx, in.ServiceInstanceId, in.Namespace)
	if err != nil {
		return nil, err
	}
	tail := in.TailLines
	if tail <= 0 {
		tail = 200
	}
	switch unit.Platform {
	case deployunit.PLATFORM_K8S:
		return k8sops.OpenLogs(ctx, unit, inst, tail, in.Follow)
	default:
		return nil, exception.NewBadRequest("platform %s does not support logs yet", unit.Platform)
	}
}

func (i *InstanceOpsServiceImpl) ExecInstance(ctx context.Context, in *instanceops.ExecInstanceRequest) error {
	if in == nil {
		return exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return exception.NewBadRequest("参数校验错误: %s", err)
	}
	inst, unit, err := i.loadInstanceWithUnit(ctx, in.ServiceInstanceId, in.Namespace)
	if err != nil {
		return err
	}
	switch unit.Platform {
	case deployunit.PLATFORM_K8S:
		return k8sops.ExecInstance(ctx, unit, inst, in.Stdin, in.Stdout, in.Stderr, in.SizeQueue)
	default:
		return exception.NewBadRequest("platform %s does not support exec yet", unit.Platform)
	}
}

func (i *InstanceOpsServiceImpl) loadInstanceWithUnit(ctx context.Context, id, ns string) (*serviceinstance.ServiceInstance, *deployunit.DeployUnit, error) {
	inst, err := i.serviceInstance.DescribeServiceInstance(ctx, &serviceinstance.DescribeServiceInstanceRequest{
		ServiceInstanceId: id,
		Namespace:         ns,
	})
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(inst.DeployUnitId) == "" {
		return nil, nil, fmt.Errorf("instance deploy_unit_id is empty")
	}
	unit, err := i.deployUnit.DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: inst.DeployUnitId,
		Namespace:    inst.Namespace,
	})
	if err != nil {
		return nil, nil, err
	}
	return inst, unit, nil
}

func (i *InstanceOpsServiceImpl) countInstances(ctx context.Context, unitID, ns string) (int, error) {
	set, err := i.serviceInstance.QueryServiceInstance(ctx, &serviceinstance.QueryServiceInstanceRequest{
		DeployUnitId: unitID,
		Namespace:    ns,
	})
	if err != nil {
		return 0, err
	}
	return len(set.Items), nil
}
