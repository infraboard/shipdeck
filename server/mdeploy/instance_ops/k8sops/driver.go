package k8sops

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/pkg/kube"
	instanceops "github.com/infraboard/shipdeck/server/mdeploy/instance_ops"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"

	"k8s.io/client-go/tools/remotecommand"
)

// ResolveClient 根据部署单元解析 K8s 客户端。
func ResolveClient(ctx context.Context, unit *deployunit.DeployUnit) (*kube.Client, error) {
	if unit == nil {
		return nil, fmt.Errorf("deploy unit is nil")
	}
	unit.Target.Normalize()
	endpoint, cred, _, err := facility.ResolveFacilityAccess(
		ctx,
		unit.EnvironmentId,
		facility.KIND_KUBERNETES,
		unit.Target.EffectiveFacilityRef(),
		unit.Target.EffectiveFacilityPool(),
	)
	if err != nil {
		return nil, err
	}
	if len(cred) == 0 {
		return nil, fmt.Errorf("kubernetes 设施凭证为空")
	}
	return kube.NewClientFromCredential(endpoint, cred)
}

func K8sNamespace(unit *deployunit.DeployUnit) string {
	if unit == nil {
		return "default"
	}
	ns := strings.TrimSpace(unit.Target.K8sNamespace)
	if ns == "" {
		return "default"
	}
	return ns
}

func DeploymentName(unit *deployunit.DeployUnit) string {
	if unit == nil {
		return ""
	}
	if unit.WorkloadSpec.KindSpec != nil {
		if v, ok := unit.WorkloadSpec.KindSpec["deployment_name"].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return strings.TrimSpace(unit.Name)
}

func PodRef(inst *serviceinstance.ServiceInstance, unit *deployunit.DeployUnit) (ns, pod, container string, err error) {
	if inst == nil {
		return "", "", "", fmt.Errorf("instance is nil")
	}
	ns = strings.TrimSpace(inst.Location.PodNamespace)
	if ns == "" {
		ns = K8sNamespace(unit)
	}
	pod = strings.TrimSpace(inst.Location.PodName)
	if pod == "" {
		pod = strings.TrimSpace(inst.InstanceKey)
	}
	if pod == "" {
		return "", "", "", fmt.Errorf("pod name is empty")
	}
	container = strings.TrimSpace(inst.Location.ContainerName)
	return ns, pod, container, nil
}

// UnitRuntimeState 观测单元在 K8s 侧是否存在 Deployment 与 Pod。
type UnitRuntimeState struct {
	HasDeployment bool
	InstanceCount int
}

func ObserveUnitRuntime(ctx context.Context, unit *deployunit.DeployUnit, instanceCount int) (*UnitRuntimeState, error) {
	cli, err := ResolveClient(ctx, unit)
	if err != nil {
		return nil, err
	}
	defer cli.Close()
	has, err := cli.DeploymentExists(ctx, K8sNamespace(unit), DeploymentName(unit))
	if err != nil {
		return nil, err
	}
	return &UnitRuntimeState{HasDeployment: has, InstanceCount: instanceCount}, nil
}

func ListUnitActions(state *UnitRuntimeState, unit *deployunit.DeployUnit) []instanceops.ActionItem {
	if unit == nil {
		return nil
	}
	runtime := instanceops.RuntimeWorkload{}
	if state != nil {
		runtime.HasDeployment = state.HasDeployment
		runtime.InstanceCount = state.InstanceCount
	}
	items := []instanceops.ActionItem{
		{Action: instanceops.ActionRestart, Label: "重启"},
		{Action: instanceops.ActionStop, Label: "停止"},
		{Action: instanceops.ActionScale, Label: "调整副本"},
		{Action: instanceops.ActionRelease, Label: "释放"},
		{Action: instanceops.ActionDelete, Label: "删除单元"},
	}
	for i := range items {
		var ok bool
		var reason string
		switch items[i].Action {
		case instanceops.ActionRestart, instanceops.ActionStop:
			ok, reason = instanceops.EvaluateUnitRestartStop(unit, runtime)
		case instanceops.ActionScale:
			ok, reason = instanceops.EvaluateUnitScale(unit, runtime)
		case instanceops.ActionRelease:
			ok, reason = instanceops.EvaluateUnitRelease(unit, runtime)
		case instanceops.ActionDelete:
			ok, reason = instanceops.EvaluateUnitDelete(unit, runtime)
		}
		if !ok {
			items[i].Disabled = true
			items[i].Reason = reason
		}
	}
	return items
}

func ListInstanceActions(inst *serviceinstance.ServiceInstance) []instanceops.ActionItem {
	if inst == nil {
		return nil
	}
	items := []instanceops.ActionItem{
		{Action: instanceops.ActionExec, Label: "终端"},
		{Action: instanceops.ActionLogs, Label: "日志"},
		{Action: instanceops.ActionRestart, Label: "重启"},
		{Action: instanceops.ActionStop, Label: "停止"},
	}
	if inst.Kind != serviceinstance.INSTANCE_KIND_POD && inst.Kind != serviceinstance.INSTANCE_KIND_CONTAINER {
		for i := range items {
			items[i].Disabled = true
			items[i].Reason = "当前实例类型暂不支持"
		}
	}
	return items
}

func ExecuteUnit(ctx context.Context, unit *deployunit.DeployUnit, action instanceops.Action, replicas int) (string, error) {
	cli, err := ResolveClient(ctx, unit)
	if err != nil {
		return "", err
	}
	defer cli.Close()
	ns := K8sNamespace(unit)
	name := DeploymentName(unit)

	switch action {
	case instanceops.ActionRestart:
		if err := cli.RestartDeployment(ctx, ns, name); err != nil {
			if kube.IsDeploymentNotFound(err) {
				return "", fmt.Errorf("deployment %s/%s 不存在", ns, name)
			}
			return "", err
		}
		return "已触发 Deployment 滚动重启", nil
	case instanceops.ActionStop:
		if err := cli.ScaleDeployment(ctx, ns, name, 0); err != nil {
			if kube.IsDeploymentNotFound(err) {
				return "", fmt.Errorf("deployment %s/%s 不存在", ns, name)
			}
			return "", err
		}
		return "已将 Deployment 副本缩容至 0", nil
	case instanceops.ActionScale:
		if replicas < 1 {
			return "", fmt.Errorf("缩到 0 请用「停止」")
		}
		if err := cli.ScaleDeployment(ctx, ns, name, int32(replicas)); err != nil {
			if kube.IsDeploymentNotFound(err) {
				return "", fmt.Errorf("deployment %s/%s 不存在", ns, name)
			}
			return "", err
		}
		return fmt.Sprintf("已将 Deployment 副本调整为 %d", replicas), nil
	case instanceops.ActionRelease:
		if err := cli.DeleteDeployment(ctx, ns, name); err != nil && !kube.IsDeploymentNotFound(err) {
			return "", err
		}
		return "已删除目标侧 Deployment", nil
	default:
		return "", fmt.Errorf("unsupported k8s unit action: %s", action)
	}
}

func ExecuteInstance(ctx context.Context, unit *deployunit.DeployUnit, inst *serviceinstance.ServiceInstance, action instanceops.Action) (string, error) {
	cli, err := ResolveClient(ctx, unit)
	if err != nil {
		return "", err
	}
	defer cli.Close()
	ns, pod, _, err := PodRef(inst, unit)
	if err != nil {
		return "", err
	}
	switch action {
	case instanceops.ActionRestart, instanceops.ActionStop:
		if err := cli.DeletePod(ctx, ns, pod); err != nil {
			return "", err
		}
		if action == instanceops.ActionRestart {
			return "已删除 Pod，等待控制器重建", nil
		}
		return "已删除 Pod", nil
	default:
		return "", fmt.Errorf("unsupported k8s instance action: %s", action)
	}
}

type logStream struct {
	io.ReadCloser
}

func (l *logStream) Close() error {
	if l.ReadCloser == nil {
		return nil
	}
	return l.ReadCloser.Close()
}

func OpenLogs(ctx context.Context, unit *deployunit.DeployUnit, inst *serviceinstance.ServiceInstance, tail int64, follow bool) (instanceops.LogStream, error) {
	cli, err := ResolveClient(ctx, unit)
	if err != nil {
		return nil, err
	}
	ns, pod, container, err := PodRef(inst, unit)
	if err != nil {
		cli.Close()
		return nil, err
	}
	var tailPtr *int64
	if tail > 0 {
		tailPtr = &tail
	}
	rc, err := cli.StreamPodLogs(ctx, kube.PodLogOptions{
		Namespace: ns,
		PodName:   pod,
		Container: container,
		TailLines: tailPtr,
		Follow:    follow,
	})
	if err != nil {
		cli.Close()
		return nil, err
	}
	return &logStream{ReadCloser: rc}, nil
}

func ExecInstance(
	ctx context.Context,
	unit *deployunit.DeployUnit,
	inst *serviceinstance.ServiceInstance,
	stdin io.Reader,
	stdout, stderr io.Writer,
	sizeQueue remotecommand.TerminalSizeQueue,
) error {
	cli, err := ResolveClient(ctx, unit)
	if err != nil {
		return err
	}
	defer cli.Close()
	ns, pod, container, err := PodRef(inst, unit)
	if err != nil {
		return err
	}
	return cli.ExecPod(ctx, kube.ExecOptions{
		Namespace: ns,
		PodName:   pod,
		Container: container,
		Command:   []string{"/bin/sh"},
		Stdin:     stdin,
		Stdout:    stdout,
		Stderr:    stderr,
		TTY:       true,
		SizeQueue: sizeQueue,
	})
}
