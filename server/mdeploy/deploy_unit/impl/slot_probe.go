package impl

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/instance_ops/k8sops"

	"github.com/infraboard/mcube/v2/exception"
)

func (i *DeployUnitServiceImpl) SlotProbe(ctx context.Context, in *deployunit.SlotProbeRequest) (*deployunit.GatewayCheckResult, error) {
	if in == nil || strings.TrimSpace(in.DeployUnitId) == "" {
		return nil, exception.NewBadRequest("deploy_unit_id is required")
	}
	unit, err := i.getById(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if !deployunit.IsPreReleaseUnit(unit) {
		return &deployunit.GatewayCheckResult{Message: "打 Pod 只用于预发单元"}, nil
	}
	if unit.Platform != deployunit.PLATFORM_K8S {
		return &deployunit.GatewayCheckResult{Message: "当前平台还不能探预发槽"}, nil
	}
	acc := accessForUnit(ctx, unit, nil)
	path := deployunit.SlotProbePath(acc)
	cli, err := k8sops.ResolveClient(ctx, unit)
	if err != nil {
		return &deployunit.GatewayCheckResult{Message: err.Error(), ViaProbe: true}, nil
	}
	defer cli.Close()

	ns := k8sops.K8sNamespace(unit)
	dep := k8sops.DeploymentName(unit)
	pods, err := cli.ListPodsByDeployment(ctx, ns, dep, "")
	if err != nil {
		return &deployunit.GatewayCheckResult{Message: "读不到预发工作负载：" + err.Error(), ViaProbe: true}, nil
	}
	var pick *struct {
		name string
		port string
	}
	for i := range pods {
		if !pods[i].Ready {
			continue
		}
		port := deployunit.SlotProbePort(unit)
		if port == "" && pods[i].ContainerPort > 0 {
			port = fmt.Sprintf("%d", pods[i].ContainerPort)
		}
		pick = &struct {
			name string
			port string
		}{name: pods[i].Name, port: port}
		break
	}
	if pick == nil {
		return &deployunit.GatewayCheckResult{
			Message:  "预发槽没有就绪副本，还不能探活",
			ViaProbe: true,
			Note:     "先等预发 Deployment Ready，再点预发测试或打 Pod。",
		}, nil
	}

	if ctx == nil {
		ctx = context.Background()
	}
	pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	start := time.Now()
	status, body, err := cli.ProxyPodHTTP(pctx, ns, pick.name, pick.port, path)
	out := deployunit.GatewayCheckResult{
		ViaProbe:  true,
		LatencyMs: time.Since(start).Milliseconds(),
		URL:       fmt.Sprintf("pod/%s%s", pick.name, path),
		Route:     path,
		Note:      "控制面经集群打预发 Pod，不经过正式网关。",
	}
	if pick.port != "" {
		out.URL = fmt.Sprintf("pod/%s:%s%s", pick.name, pick.port, path)
	}
	out.RequestText = fmt.Sprintf("GET %s HTTP/1.1\nHost: %s\n\n", path, pick.name)
	if err != nil && status == 0 {
		out.Message = "预发槽探测失败：" + err.Error()
		out.ResponseText = err.Error()
		return &out, nil
	}
	out.StatusCode = status
	out.ResponseText = slotProbeBody(body)
	if status >= 200 && status < 300 {
		out.OK = true
		out.Message = "预发槽探测路径应答正常"
		return &out, nil
	}
	if status == http.StatusNotFound {
		out.Message = fmt.Sprintf("预发 Pod 没有这条探测路径（HTTP %d）", status)
		return &out, nil
	}
	out.Message = fmt.Sprintf("预发槽返回 HTTP %d", status)
	return &out, nil
}

func slotProbeBody(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	if !utf8.Valid(body) {
		return "（响应体不是文本，已省略）\n"
	}
	text := string(body)
	if len(text) > 4096 {
		text = text[:4096] + "\n…（已截断）\n"
	}
	return text
}
