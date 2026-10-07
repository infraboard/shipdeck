package impl

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// HostInstallResult 主机落点安装的产出。
//
// 刻意**不含数据库记录与设施登记**：那些属于安装编排（接缝 2/4），
// 而这个函数只负责"把期望状态落地并确认真的可用"——
// 它能被独立验证（真部署一次即可），也就能在主流程接线之前先把正确性钉住。
type HostInstallResult struct {
	Project  string
	Address  string // 平台怎么到达它：主机 + 端口（主机落点没有 Service/DNS）
	Ports    map[string]int
	Plan     systemcomponent.HostDeployPlan
	DeployMs int64
	ReadyMs  int64
}

// RunHostInstallCore 主机落点安装核心：生成计划 → 落地 → 等待就绪 → 回传地址。
//
// 就绪判据取自**组件自己的声明**（`ProbeKind` / `ProbePath`）：
// 缓存/消息/数据库走 TCP（端口能建连），网关/对象存储/密钥库走 HTTP。
// 这里不发明判据 —— 组件目录怎么声明，就怎么判。
func RunHostInstallCore(
	ctx context.Context,
	comp *systemcomponent.Component,
	params systemcomponent.Params,
	placement systemcomponent.Placement,
	runner HostRunner,
	projectOverride string,
	readyTimeout time.Duration,
) (*HostInstallResult, error) {
	if comp == nil {
		return nil, fmt.Errorf("component is required")
	}
	if runner == nil {
		return nil, fmt.Errorf("host runner is required")
	}
	if placement.Kind != systemcomponent.PLACEMENT_HOST {
		return nil, fmt.Errorf("RunHostInstallCore 只用于主机落点，当前是 %s", placement.Kind)
	}
	if readyTimeout <= 0 {
		readyTimeout = 3 * time.Minute
	}
	pl := placement.Normalize()
	if err := pl.Validate(); err != nil {
		return nil, err
	}

	// 主端口：平台按它到达组件（与设施登记、初始化寻址用的是同一个口径）
	primary := "admin_port"
	addr, err := systemcomponent.HostAddress(pl, pl.Ports, primary)
	if err != nil {
		return nil, err
	}

	plan, err := systemcomponent.BuildHostDeployPlan(*comp, params, pl, projectOverride)
	if err != nil {
		return nil, err
	}

	deployStart := time.Now()
	if err := runner.Apply(ctx, plan); err != nil {
		return nil, fmt.Errorf("主机落点落地失败: %w", err)
	}
	deployMs := time.Since(deployStart).Milliseconds()

	readyStart := time.Now()
	probe := hostReadyProbe(comp, addr)
	deadline := time.Now().Add(readyTimeout)
	var lastErr error
	for {
		if lastErr = probe(ctx); lastErr == nil {
			break
		}
		if time.Now().After(deadline) {
			return &HostInstallResult{Project: plan.Project, Address: addr, Ports: plan.Ports, Plan: plan,
					DeployMs: deployMs, ReadyMs: time.Since(readyStart).Milliseconds()},
				fmt.Errorf("主机落点部署后 %s 内未就绪: %w", readyTimeout, lastErr)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}

	result := &HostInstallResult{
		Project:  plan.Project,
		Address:  addr,
		Ports:    plan.Ports,
		Plan:     plan,
		DeployMs: deployMs,
		ReadyMs:  time.Since(readyStart).Milliseconds(),
	}
	// 落地后必须还能看到容器在跑：Apply 返回成功不等于进程活着
	// （例如镜像能起但立刻退出）。这一步把"报告装好了、其实没实例"挡在门外。
	n, serr := runner.Status(ctx, plan.Project)
	if serr != nil {
		return result, fmt.Errorf("确认主机落点运行状态失败: %w", serr)
	}
	if n < 1 {
		return result, fmt.Errorf("主机落点没有运行中的容器（服务可能启动后立即退出）")
	}
	return result, nil
}

// hostReadyProbe 按组件声明的探活方式构造就绪判据（纯函数，便于单测）。
func hostReadyProbe(comp *systemcomponent.Component, address string) func(context.Context) error {
	if comp != nil && strings.EqualFold(strings.TrimSpace(comp.ProbeKind), "http") {
		path := strings.TrimSpace(comp.ProbePath)
		if path == "" {
			path = "/"
		}
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		url := "http://" + address + path
		return func(ctx context.Context) error { return probeHTTP(ctx, url) }
	}
	host, portStr, err := net.SplitHostPort(address)
	if err != nil {
		return func(context.Context) error { return fmt.Errorf("主机地址 %q 不合法: %w", address, err) }
	}
	port, convErr := strconv.Atoi(portStr)
	if convErr != nil {
		return func(context.Context) error { return fmt.Errorf("主机端口 %q 不合法", portStr) }
	}
	return probeTCP(host, port)
}
