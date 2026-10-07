package impl

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/flow/secret"

	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// executeHostInstall 主机落点的安装编排。
//
// 与 k8s 路径的关系：**完全独立的一段**（k8s 路径只多了一个分支判断）。
// 这样"主机落点"出问题时不会连累已经稳定的 k8s 安装。
//
// 编排顺序（与 k8s 路径保持同一套语义与阶段名）：
//
//	prepare → deploy:<unit>（生成计划并落地）→ ready:<unit>（等待就绪）
//	→ init_steps（主机侧初始化）→ register（登记设施）
func executeHostInstall(
	ctx context.Context,
	in InstallTarget,
	comp *systemcomponent.Component,
	params systemcomponent.Params,
	placement systemcomponent.Placement,
	o InstallOptions,
	startedAt time.Time,
) (*InstallResult, error) {
	if placement.Kind != systemcomponent.PLACEMENT_HOST {
		return nil, fmt.Errorf("不是主机落点：%s", placement.Kind)
	}
	// 主机落点没有 k8s 单元：快照留空，回滚依据换成"计划 + HostRunner.Remove"
	rec, err := StartInstall(ctx, in, comp, params, "", nil)
	if err != nil {
		return nil, err
	}

	res := &InstallResult{
		InstallId: rec.Id,
		PhaseMs:   map[string]int64{"prepare": time.Since(startedAt).Milliseconds()},
		Steps:     make([]InstallStep, 0, 1),
	}

	// **凭证密钥先就位** ✓：主机落点的配置里同样只有 `${secret:…}` 引用 ✓
	//（与 k8s 路径同一条规则 ⇒ 两个落点不会一个明文一个密文 ✗）。
	if err := ensureComponentCredentialSecret(ctx, in, comp, params); err != nil {
		_ = FinishInstall(ctx, rec.Id, systemcomponent.INSTALL_STATUS_FAILED, "凭证密钥创建失败: "+err.Error(), nil,
			snapshotTimings(res, startedAt))
		return nil, err
	}
	// 主机上没有「应用配置」那一层来解析引用 ⇒ 由落地前的**装饰器**解析 ✓
	//（见 host_secret.go；解析失败直接报错，绝不把占位符写到主机上 ✗）。
	runner := &resolvingHostRunner{
		inner: &LocalDockerHostRunner{BaseDir: hostBaseDir()},
		load: func(ctx context.Context, name string) (*secret.Secret, error) {
			return revealSecretInstanceForResource(ctx, rec, name)
		},
	}
	res.PhaseMs["deploy:"+comp.Id] = 0
	core, cerr := RunHostInstallCore(ctx, comp, params, placement, runner, "", o.Timeout)
	if cerr != nil {
		_ = FinishInstall(ctx, rec.Id, systemcomponent.INSTALL_STATUS_FAILED,
			"主机落点部署失败: "+cerr.Error(), nil, snapshotTimings(res, startedAt))
		notifyf(ctx, NotifyMessage{
			Level:       NotifyLevelCritical,
			ComponentId: comp.Id,
			Namespace:   rec.Namespace,
			EnvID:       rec.EnvironmentId,
			InstallId:   rec.Id,
			Title:       "系统组件主机落点部署失败",
			Message:     shortMsg(cerr.Error()),
			Action:      "检查目标主机可达性与容器运行时；修正后重新安装（主机安装是幂等的）",
			DedupeKey:   "host_install_failed|" + comp.Id + "|" + placement.HostPool,
		})
		return nil, fmt.Errorf("主机落点部署失败: %w", cerr)
	}
	res.PhaseMs["deploy:"+comp.Id] = core.DeployMs
	res.PhaseMs["ready:"+comp.Id] = core.ReadyMs
	res.Steps = append(res.Steps, InstallStep{
		UnitName: comp.Id,
		Ready:    true,
		Message:  fmt.Sprintf("主机落点 %s（%s）", core.Project, placement.HostPool),
		DeployMs: core.DeployMs,
		ReadyMs:  core.ReadyMs,
	})

	// 初始化步骤：主机后端（docker exec），与 k8s 用的是同一份声明
	initStart := time.Now()
	outcomes, ierr := RunInitStepsAs(ctx, rec, nil, params)
	res.PhaseMs["init_steps"] = time.Since(initStart).Milliseconds()
	res.InitSteps = outcomes
	if ierr != nil {
		_ = FinishInstall(ctx, rec.Id, systemcomponent.INSTALL_STATUS_FAILED,
			"主机落点初始化失败: "+ierr.Error(), nil, snapshotTimings(res, startedAt))
		return nil, fmt.Errorf("主机落点初始化失败: %w", ierr)
	}

	// 设施登记：地址是"主机 + 端口"，**跳过受管端口转发**（主机地址本来就直连）
	regStart := time.Now()
	reg, rerr := registerHostFacility(ctx, rec, comp, params, placement, core)
	res.PhaseMs["register"] = time.Since(regStart).Milliseconds()
	if rerr != nil {
		_ = FinishInstall(ctx, rec.Id, systemcomponent.INSTALL_STATUS_FAILED,
			"主机落点设施登记失败: "+rerr.Error(), nil, snapshotTimings(res, startedAt))
		return nil, fmt.Errorf("主机落点设施登记失败: %w", rerr)
	}
	if reg != nil {
		res.Registered = reg.FacilityId != ""
		res.FacilityId = reg.FacilityId
		res.RegisterMessage = reg.Message
	}

	res.TotalMs = time.Since(startedAt).Milliseconds()
	msg := fmt.Sprintf("已部署到主机落点 %s（%s）", core.Project, core.Address)
	_ = FinishInstall(ctx, rec.Id, systemcomponent.INSTALL_STATUS_SUCCESS, msg, nil, snapshotTimings(res, startedAt))
	return res, nil
}

// registerHostFacility 用主机地址登记设施（复用通用设施登记）。
//
// 与 k8s 路径的区别只有"地址怎么来"：主机上没有 Service/DNS/端口转发，
// 地址就是**主机 + 端口**（端口来自落点分配）。
// 探活按组件声明（TCP/HTTP），与安装流程、初始化寻址同一口径。
func registerHostFacility(
	ctx context.Context,
	rec *systemcomponent.InstallRecord,
	comp *systemcomponent.Component,
	params systemcomponent.Params,
	placement systemcomponent.Placement,
	core *HostInstallResult,
) (*RegisterResult, error) {
	if core == nil {
		return nil, fmt.Errorf("缺少主机部署结果")
	}
	if strings.TrimSpace(comp.FacilityKind) == "" {
		return nil, nil
	}
	host, portStr, err := splitHostPort(core.Address)
	if err != nil {
		return nil, err
	}

	probe := probeTCP(host, portStr)
	address := core.Address
	if strings.EqualFold(strings.TrimSpace(comp.ProbeKind), "http") {
		path := strings.TrimSpace(comp.ProbePath)
		if path == "" {
			path = "/"
		}
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		address = "http://" + core.Address
		url := address + path
		probe = func(ctx context.Context) error { return probeFacilityReachable(ctx, url) }
	}

	// 凭证：**统一从组件声明的密钥取密** ✓（与 k8s 路径同一入口 ✓）。
	// 主机上凭证同样"直接在设施里引用密钥 Id" ✓（轮换自动跟随 ✓、平台零明文 ✓）。
	cred, err := loadComponentCredential(ctx, rec, comp, params)
	if err != nil {
		return nil, err
	}
	spec := genericFacilitySpec{
		Kind:    facilityKindOf(comp),
		Address: address,
		Host:    host,
		Port:    portStr,
	}
	switch {
	case cred == nil:
	case cred.facilityCredentialSecretId() != "":
		spec.CredentialSecretId = cred.facilityCredentialSecretId()
	case strings.TrimSpace(cred.Value) != "":
		spec.Credential = fmt.Sprintf(`{"password":%q}`, strings.ReplaceAll(cred.Value, `"`, `\"`))
	default:
		return nil, fmt.Errorf("组件 %s 声明了凭证但取到空值，无法登记", comp.Id)
	}

	return RegisterGenericFacility(ctx, rec, comp, spec, probe)
}

func facilityKindOf(comp *systemcomponent.Component) facility.KIND {
	return facility.KIND(strings.TrimSpace(comp.FacilityKind))
}

// splitHostPort 解析"主机:端口"（两处要用，抽出来避免各写一遍）。
func splitHostPort(addr string) (string, int, error) {
	host, portStr, err := net.SplitHostPort(strings.TrimSpace(addr))
	if err != nil {
		return "", 0, fmt.Errorf("主机地址 %q 不合法: %w", addr, err)
	}
	port, convErr := strconv.Atoi(portStr)
	if convErr != nil || port <= 0 {
		return "", 0, fmt.Errorf("主机端口 %q 不合法", portStr)
	}
	return host, port, nil
}

// hostBaseDir 主机落点的工作目录根 —— 这是**目标主机的属性**，不是平台常量。
//
// 生产（真机）通常是 /var/lib/shipdeck；容器里、或本地验证时必须是可写目录，
// 否则会出现"平台默认路径没权限、安装直接失败"（真实踩到）。
// 用环境变量覆盖：SYSTEM_COMPONENT_HOST_BASE_DIR。
func hostBaseDir() string {
	if v := strings.TrimSpace(os.Getenv("SYSTEM_COMPONENT_HOST_BASE_DIR")); v != "" {
		return v
	}
	return "/var/lib/shipdeck"
}
