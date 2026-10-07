package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/secret"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/instance_ops/k8sops"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// InitOutcome 单个初始化步骤的结果（透出给安装结果，便于排障）。
type InitOutcome struct {
	Name      string   `json:"name"`
	Ran       bool     `json:"ran"`
	Skipped   bool     `json:"skipped"`
	Reason    string   `json:"reason,omitempty"`
	Persisted []string `json:"persisted,omitempty"`
	Message   string   `json:"message,omitempty"`
}

// RunInitSteps 执行组件的**部署后初始化**步骤（幂等）。
//
// 位置很关键：必须在健康门禁之后（否则容器还没起来）、设施登记之前
// （未初始化的组件不该被登记成"可用设施"）。
func RunInitSteps(
	ctx context.Context,
	rec *systemcomponent.InstallRecord,
	units []*deployunit.DeployUnit,
	params systemcomponent.Params,
) ([]InitOutcome, error) {
	comp, err := systemcomponent.Describe(rec.ComponentId)
	if err != nil {
		return nil, err
	}
	if err := systemcomponent.ValidateInitSpecs(comp.InitSteps); err != nil {
		return nil, err
	}
	return RunInitStepsAs(ctx, rec, units, params)
}

// RunInitStepsAs 与 RunInitSteps 同义（安装与对账共用同一实现）。
func RunInitStepsAs(
	ctx context.Context,
	rec *systemcomponent.InstallRecord,
	units []*deployunit.DeployUnit,
	params systemcomponent.Params,
) ([]InitOutcome, error) {
	comp, err := systemcomponent.Describe(rec.ComponentId)
	if err != nil {
		return nil, err
	}
	if len(comp.InitSteps) == 0 {
		return nil, nil
	}
	ns := strings.TrimSpace(params["namespace"])
	unitByName := map[string]*deployunit.DeployUnit{}
	for _, u := range units {
		if u != nil {
			unitByName[u.Name] = u
		}
	}

	outcomes := make([]InitOutcome, 0, len(comp.InitSteps))
	// **先载入上次留痕的产物**：重复安装时 init 会被跳过、本次不产出密钥，
	// 但后续步骤（unseal）仍要引用它 —— 不载入就会出现
	// "引用了尚不存在的初始化产物"而整个安装失败（真实踩到）。
	collected := loadInitSecrets(ctx, rec)
	for _, spec := range comp.InitSteps {
		outcome := InitOutcome{Name: spec.Name}

		target := unitByName[spec.StepName]
		placement := rec.Placement()
		if placement.Kind != systemcomponent.PLACEMENT_HOST && target == nil {
			return outcomes, fmt.Errorf("初始化步骤 %s 指向的步骤 %q 不存在", spec.Name, spec.StepName)
		}
		var closer func()
		backend, berr := newInitBackend(ctx, placement, comp, target, ns, func(cli *kube.Client) {
			closer = func() { cli.Close() }
		})
		if berr != nil {
			return outcomes, fmt.Errorf("初始化步骤 %s 准备执行环境失败: %w", spec.Name, berr)
		}
		if closer != nil {
			defer closer()
		}

		deployment := ""
		if target != nil {
			deployment = deployunit.WorkloadName(target)
		}
		base := initBaseAddress(spec, params, placement)

		obs, err := observeInit(ctx, backend, spec, ns, deployment, base)
		if err != nil {
			return outcomes, fmt.Errorf("初始化步骤 %s 幂等判定失败: %w", spec.Name, err)
		}
		run, reason := systemcomponent.ShouldRunInit(spec, obs)
		outcome.Reason = reason
		if !run {
			outcome.Skipped = true
			outcomes = append(outcomes, outcome)
			continue
		}

		raw, err := executeInit(ctx, backend, spec, ns, deployment, base, collected)
		if err != nil {
			return outcomes, fmt.Errorf("初始化步骤 %s 执行失败: %w", spec.Name, err)
		}
		outcome.Ran = true
		outcome.Message = shortMsg(raw)

		// 产物必须留痕：提不出来就**整个失败**（否则组件被锁死）
		secrets, err := systemcomponent.ParseInitSecrets(raw, spec.Persist)
		if err != nil {
			return outcomes, fmt.Errorf("初始化步骤 %s 产物提取失败（原始输出已保留在安装结果里）: %w", spec.Name, err)
		}
		for k, v := range secrets {
			collected[k] = v
			outcome.Persisted = append(outcome.Persisted, k)
		}
		outcomes = append(outcomes, outcome)
	}

	if len(collected) > 0 {
		if err := persistInitSecrets(ctx, rec, collected); err != nil {
			return outcomes, err
		}
	}
	return outcomes, nil
}

// observeInit 幂等判定：exec 跑判定命令（读输出）、http 探判定地址（读状态码）。
func observeInit(ctx context.Context, backend initBackend, spec systemcomponent.InitSpec, ns, deployment, base string) (systemcomponent.InitObservation, error) {
	if spec.Kind == systemcomponent.InitActionHTTP {
		if strings.TrimSpace(spec.CheckPath) == "" {
			return systemcomponent.InitObservation{}, nil
		}
		status, err := httpStatus(ctx, base+spec.CheckPath, http.MethodGet, "")
		return systemcomponent.InitObservation{CheckStatus: status, CheckErr: err}, nil
	}
	if len(spec.CheckCommand) == 0 {
		return systemcomponent.InitObservation{}, nil
	}
	pod, err := backend.FindReadyPodForDeployment(ctx, ns, deployment)
	if err != nil {
		return systemcomponent.InitObservation{CheckErr: err}, nil
	}
	out, execErr := backend.ExecInPod(ctx, ns, pod, spec.CheckCommand)
	return systemcomponent.InitObservation{CheckOutput: out, CheckErr: execErr}, nil
}

// executeInit 执行初始化动作，返回原始输出（产物从中提取）。
func executeInit(ctx context.Context, backend initBackend, spec systemcomponent.InitSpec, ns, deployment, base string, produced map[string]string) (string, error) {
	if spec.Kind == systemcomponent.InitActionHTTP {
		method := strings.TrimSpace(spec.Method)
		if method == "" {
			method = http.MethodPost
		}
		_, err := httpStatus(ctx, base+spec.Path, method, spec.Body)
		if err != nil {
			return "", err
		}
		return "", nil
	}
	// 命令里可以引用前面步骤产出的密钥（例如 unseal 用 init 产生的 key）
	command, err := systemcomponent.ExpandInitCommand(spec.Command, produced)
	if err != nil {
		return "", err
	}
	pod, err := backend.FindReadyPodForDeployment(ctx, ns, deployment)
	if err != nil {
		return "", err
	}
	return backend.ExecInPod(ctx, ns, pod, command)
}

// initBaseAddress 初始化动作要打到哪里：http 走组件主地址；exec 不需要地址。
func initBaseAddress(spec systemcomponent.InitSpec, params systemcomponent.Params, placement systemcomponent.Placement) string {
	if spec.Kind != systemcomponent.InitActionHTTP {
		return ""
	}
	// 主机落点：地址是"主机 + 端口"（没有 Service/DNS/端口转发），
	// 端口来自落点分配 —— 与设施登记用的是同一套寻址，避免两处各算一遍。
	if placement.Kind == systemcomponent.PLACEMENT_HOST {
		if addr, err := systemcomponent.HostAddress(placement, placement.Ports, "admin_port"); err == nil {
			return "http://" + addr
		}
	}
	return strings.TrimRight(strings.TrimSpace(params["init_base_url"]), "/")
}

func httpStatus(ctx context.Context, url, method, body string) (int, error) {
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	req, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return 0, err
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

// persistInitSecrets 把初始化产物落成平台密钥（覆盖写：重新初始化后以最新产物为准）。
func persistInitSecrets(ctx context.Context, rec *systemcomponent.InstallRecord, kv map[string]string) error {
	raw, err := json.Marshal(kv)
	if err != nil {
		return err
	}
	name := componentFacilityName(rec.ComponentId, rec) + "-init"
	spec := secret.NewCreateSecretSpec()
	spec.Namespace = strings.TrimSpace(rec.Namespace)
	spec.SecretName = secretNameSanitize(name)
	spec.CreateBy = operatorOr(rec.CreateBy)
	spec.Domain = secret.DOMAIN_OPS
	spec.SecretKind = "general"
	spec.SecretValue = string(raw)
	spec.SecretDesc = "系统组件安装初始化产物（unseal key / root token 等）"
	spec.SecretLabel = map[string]string{"kind": "component_init", "component_id": rec.ComponentId}
	if _, err := secret.GetService().CreateSecret(ctx, spec); err == nil {
		return nil
	}
	// 已存在则覆盖：重新初始化后必须是**最新产物**，沿用旧值会把人锁在外面
	existing, qerr := findSecretByName(ctx, spec.Namespace, spec.SecretName)
	if qerr != nil || existing == nil {
		return fmt.Errorf("保存初始化产物失败（密钥 %s）: %w", spec.SecretName, err)
	}
	upd := secret.NewUpdateSecretRequest()
	upd.SecretId = existing.Id
	upd.UpdateBy = operatorOr(rec.CreateBy)
	upd.SecretValue = string(raw)
	if _, uerr := secret.GetService().UpdateSecret(ctx, upd); uerr != nil {
		return fmt.Errorf("更新初始化产物失败（密钥 %s）: %w", spec.SecretName, uerr)
	}
	return nil
}

// secretNameSanitize 密钥名只允许小写字母/数字/下划线。
func secretNameSanitize(in string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(in)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	return b.String()
}

// loadInitSecrets 读取该组件上次留痕的初始化产物（没有则返回空 map）。
//
// 幂等重装的关键一环：init 被跳过时没有新产物，unseal 这类步骤
// 仍然需要引用上次存下的 unseal key。
//
// **必须走消费方读取路径**：管理端接口"永不返回明文"（GetSecretRequest.WithValue 已废弃），
// 用 Query 只能拿到 Id、值是空的 —— 真实踩到：读回来是空 map，
// 于是 unseal 报"引用了尚不存在的初始化产物"。这里按设施凭证的同一套路径取值。
func loadInitSecrets(ctx context.Context, rec *systemcomponent.InstallRecord) map[string]string {
	out := map[string]string{}
	if rec == nil {
		return out
	}
	name := secretNameSanitize(componentFacilityName(rec.ComponentId, rec) + "-init")
	ins, err := findSecretByName(ctx, strings.TrimSpace(rec.Namespace), name)
	if err != nil || ins == nil {
		return out
	}

	// 资源维度用于授权校验（与设施凭证同一套语义）
	facilityNS, nsErr := resolveFacilityNamespace(ctx, rec)
	if nsErr != nil {
		facilityNS = rec.Namespace
	}
	facID, facName := "", componentFacilityName(rec.ComponentId, rec)
	if fac, fErr := findFacilityByName(ctx, facilityNS, rec.EnvironmentId, facName); fErr == nil && fac != nil {
		facID = fac.Id
	}
	req := secret.NewGetSecretForResourceRequest(ins.Id, secret.RESOURCE_FACILITY, facID, facName)
	sec, rerr := secret.GetService().GetSecretForResource(ctx, req)
	if rerr != nil || sec == nil || strings.TrimSpace(sec.SecretValue) == "" {
		portForwards.warn().Warn().Err(rerr).
			Str("secret", name).
			Msg("读取已留痕的初始化产物失败（值可能不在管理端返回路径上）")
		return out
	}
	if err := json.Unmarshal([]byte(sec.SecretValue), &out); err != nil {
		portForwards.warn().Warn().Err(err).Str("secret", name).Msg("解析初始化产物失败")
		return map[string]string{}
	}
	return out
}

// initBackend 初始化步骤所需的**两个动作**。
//
// 抽象出它的理由：初始化步骤（Vault init/unseal、建库建账号…）声明是**落点无关**的，
// 但它要"进容器执行命令、并读回输出"。k8s 上这是 ExecPod；主机落点上没有 Pod 概念，
// 换成 docker exec —— 语义相同、机制不同。把这两个动作抽成接口，
// 同一份声明就能在两种落点上跑（这正是 P5-4 要求的能力）。
type initBackend interface {
	ExecInPod(ctx context.Context, namespace, podName string, command []string) (string, error)
	FindReadyPodForDeployment(ctx context.Context, namespace, deployment string) (string, error)
}

// hostExecBackend 主机落点的初始化执行后端（docker exec）。
type hostExecBackend struct {
	runner  HostExecer
	project string
	service string
}

// ExecInPod 主机落点上忽略 namespace/pod 参数：容器由 compose 服务名定位。
func (h *hostExecBackend) ExecInPod(ctx context.Context, _, _ string, command []string) (string, error) {
	return h.runner.Exec(ctx, h.project, h.service, command)
}

// FindReadyPodForDeployment 主机上没有 Pod：返回服务名占位，
// 让调用路径与 k8s 完全一致（真正的定位在 ExecInPod 里由 compose 服务名完成）。
func (h *hostExecBackend) FindReadyPodForDeployment(_ context.Context, _, _ string) (string, error) {
	return h.service, nil
}

// newInitBackend 按落点选择初始化执行后端。
//
// k8s：解析集群凭证并用工作负载名定位 Pod（沿用原行为）；
// 主机：用主机执行器 + compose 服务名（与渲染器同一套命名规则）。
func newInitBackend(
	ctx context.Context,
	placement systemcomponent.Placement,
	comp *systemcomponent.Component,
	target *deployunit.DeployUnit,
	namespace string,
	onK8sClient func(*kube.Client),
) (initBackend, error) {
	if placement.Kind == systemcomponent.PLACEMENT_HOST {
		service := systemcomponent.ComposeServiceName(comp.Id)
		return &hostExecBackend{runner: &LocalDockerHostRunner{}, project: service, service: service}, nil
	}
	if target == nil {
		return nil, fmt.Errorf("初始化步骤需要定位部署单元，但该步骤没有对应单元")
	}
	cli, err := k8sops.ResolveClient(ctx, target)
	if err != nil {
		return nil, fmt.Errorf("解析集群凭证失败: %w", err)
	}
	if onK8sClient != nil {
		onK8sClient(cli)
	}
	return cli, nil
}
