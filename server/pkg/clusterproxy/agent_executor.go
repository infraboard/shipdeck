package clusterproxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/task"
)

// ErrUnverifiable 表示"平台无法从自身位置判定"（≠ 不可达 ✓）。
//
// 这是本轮 502 的教训 ✓：把"无法判定"当成"可达"放行 ✗ 会破坏安全属性；
// 当成"不可达" ✗ 会让平台凭自己的网卡误杀集群内地址（真实误撤过一条能用的灰度路由 ✗）。
// ⇒ 上层必须**不改变现状** ✓（不切流、也不撤路由 ✓）。
var ErrUnverifiable = errors.New("无法从平台侧判定集群内地址（需由集群内 agent 执行 ✓）")

// ErrChannelUnavailable 集群**通道**不可用（无在线 agent / 下发失败 / 等待超时 ✓）。
//
// 与 `ErrUnverifiable` 的关系 ✓：两者都表示"**平台没能从集群内拿到结论**" ✓，
// 区别只在调用方语境（探测 vs 控制面调用 ✓）；上层都必须**不要**把它当成
// "对端说不行" ✗（那会把"通道不通"误判成"网关拒绝" ✗）。
var ErrChannelUnavailable = errors.New("集群通道不可用（无在线 agent / 下发失败 / 等待超时 ✓）")

// ErrNotImplemented 能力尚未接入（exec / apply / observe 属会话 6 的 S6 范围 ✓）。
//
// 明确报错 ✓，不静默假装成功 ✗（否则调用方会以为"观测过了" ✗）。
var ErrNotImplemented = errors.New("clusterproxy: exec/apply/observe 尚未接入（会话 6 S6 范围）")

// LabelClusterRef agent 与集群的绑定标签键 ✓。
//
// 落在 `devops_agents.label`（JSON 列 ✓，模型无独立 cluster 列 ✓，见 §9.2）。
// 值 = **物理集群身份** ✓（`k8s:<host:port>` ✓，由 `ClusterIdentity` 从设施的接入地址派生 ✓）
// —— 与"每集群一个 agent"的架构一致 ✓：多环境共集群时**各环境解析出同一个身份** ✓
// （此前取"环境那一条设施的 Id" ✗ ⇒ 同一 agent 被互相覆盖 ⇒ 只有最后安装的环境能探测 ✗，见 A29 ✓）。
const LabelClusterRef = "cluster_ref"

// ProbeTaskName 与 agent 侧 `agent/tasks/probe_runner` 注册名一致 ✓（勿改单边 ✗）。
const ProbeTaskName = "probe"

const (
	// probeTaskTimeout 下发给 agent 的探测任务超时（秒 ✓）。
	probeTaskTimeout = 5
	// probeWaitTimeout 平台侧同步等待结果的上限 ✓。
	probeWaitTimeout = 8 * time.Second
	// probePollInterval 轮询 DescribeTask 的间隔（先短轮询 ✓，见 §9.2-3）。
	probePollInterval = 150 * time.Millisecond
)

// HTTP 调用（控制面 ✓）的任务名与参数/响应键。
//
// ⚠️ **必须与 agent 侧一致** ✓：`agent/tasks/http_call` 的 `TASK_NAME` / `ParameterKey` / `ResponseKey` ✓。
// 与 `ProbeTaskName` 同样**刻意不 import agent 包** ✓（server 不依赖 agent 运行时 ✓）——
// 但**有契约用例守着** ✓：`http_call_contract_test.go` 直接比对两边的常量 ✓
// （改单边 ⇒ 用例红 ✓，不靠口头约定 ✗）。
const (
	HTTPCallTaskName    = "http_call"
	httpCallRequestKey  = "request"
	httpCallResponseKey = "response"
	httpCallTaskTimeout = 10
	httpCallWaitTimeout = 15 * time.Second
)

// AgentExecutor 通过**集群内 agent**执行集群内动作（v1 ✓，会话 6 S5 的落地 ✓）。
//
// 时钟/解析均**按调用时**取 ioc 服务 ✓ ⇒ 构造零副作用 ✓（便于单测替换 ✓）。
type AgentExecutor struct{}

var _ Executor = (*AgentExecutor)(nil)

// ResolveClusterID 环境 → **集群身份**（物理集群 ✓，`k8s:<host:port>` ✓）。
//
// 这是"环境 → 集群"的**唯一**解析入口 ✓（复用既有 `facility.PickK8sForEnvironment` ✓
// 与 `facility.EffectiveAPIEndpoint` ✓，不新造第二套 ✓）。调用点已持有 `RouteContext.EnvironmentId` ✓。
//
// 身份**按物理集群归一**（`ClusterIdentity` ✓）而不取"环境那一条设施的 Id" ✗：
// 多环境共集群时只有归一才让同一个 agent 对所有环境都成立 ✓（真实故障见 A29 ✓）。
//
// 实现体见 `ResolveClusterIDFunc` ✓（暴露为变量**仅为单测注入** ✓ ——
// 生产只有一处实现 ✓，不构成"两个入口" ✗）。
func ResolveClusterID(ctx context.Context, environmentID string) (string, error) {
	return ResolveClusterIDFunc(ctx, environmentID)
}

// GatewayInCluster 该环境（可选 preferRef 钉定某套网关 ✓）的网关**是否位于集群内** ✓。
//
// 这是"业务 Service 暴露方式该用 ClusterIP 还是 NodePort"的**唯一判据来源** ✓
// （网关在集群内 ⇒ 业务用 ClusterIP + Service DNS ✓；网关在集群外 ⇒ 才需要 NodePort ✗）。
// 判据与 `gatewayclient.New` **完全一致** ✓：都按 Admin 地址形态分类 ✓（集群内地址 ⇒ 经 agent ✓）。
//
// 复用既有解析入口 ✓（`facility.ResolveGatewayAccess` ✓），不新造第二套"网关在哪"的判定 ✗。
func GatewayInCluster(ctx context.Context, environmentID, preferRef string) (bool, error) {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return false, fmt.Errorf("environment_id 为空，无法判定网关位置")
	}
	endpoint, _, _, err := facility.ResolveGatewayAccess(ctx, environmentID, preferRef)
	if err != nil {
		return false, err
	}
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return false, fmt.Errorf("环境 %s 的网关设施未填写 Admin 地址，无法判定网关是否在集群内", environmentID)
	}
	kind, err := ClassifyEndpoint(endpoint)
	if err != nil {
		return false, fmt.Errorf("无法识别网关地址 %q 的形态：%w", endpoint, err)
	}
	return kind == AddressClusterInternal, nil
}

// ResolveClusterIDFunc 解析实现（默认真查设施 ✓；单测可替换以脱离 DB ✓）。
var ResolveClusterIDFunc = resolveClusterIDViaFacility

func resolveClusterIDViaFacility(ctx context.Context, environmentID string) (string, error) {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return "", fmt.Errorf("environment_id 为空，无法解析集群身份")
	}
	fac, err := facility.PickK8sForEnvironment(ctx, environmentID, "", "")
	if err != nil {
		return "", err
	}
	if fac == nil {
		return "", fmt.Errorf("环境 %s 未解析到 k8s 设施", environmentID)
	}
	clusterID := ClusterIdentity(fac)
	if clusterID == "" {
		return "", fmt.Errorf("环境 %s 的 k8s 设施 %s 没有可用的接入地址（address 或 host:port），无法确定集群身份", environmentID, fac.Id)
	}
	return clusterID, nil
}

// resolveAgentForCluster 找**绑定该集群且在线的** agent（`label.cluster_ref = clusterID` ✓）。
//
// QueryAgent 会为每条结果 overlay 会话状态 ✓ ⇒ `Status` 即"是否在线" ✓，
// 因此这里**不需要**再单独查 presence ✓。
func resolveAgentForCluster(ctx context.Context, clusterID string) (*agent.Agent, error) {
	clusterID = strings.TrimSpace(clusterID)
	if clusterID == "" {
		return nil, fmt.Errorf("cluster_id 为空")
	}
	req := agent.NewQueryAgentRequest()
	req.PageSize = 50
	req.SetEnabled(true)
	req.SetLable(LabelClusterRef, clusterID)
	set, err := agent.GetService().QueryAgent(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("查询集群 %s 的 agent 失败: %w", clusterID, err)
	}
	if set == nil || len(set.Items) == 0 {
		return nil, fmt.Errorf("集群 %s 没有绑定 agent（需在 agent 的 label.%s 写该集群身份 ✓，安装集群 agent 时由平台幂等写入 ✓）", clusterID, LabelClusterRef)
	}
	for _, ag := range set.Items {
		if ag != nil && ag.Status == agent.STATUS_ONLINE {
			return ag, nil
		}
	}
	return nil, fmt.Errorf("集群 %s 的 agent 均不在线（共 %d 个）", clusterID, len(set.Items))
}

// Probe 由**集群内视角**判定地址可达性 ✓。
//
// 失败语义（与 `traffic/backend_probe.go` 对齐 ✓，勿改 ✗）：
//   - 无在线 agent / 下发失败 / 超时 / 通道不可用 ⇒ 返回 `ErrUnverifiable` ✓（**不可信**，上层保持现状 ✓）；
//   - 探到不通 ⇒ `Reachable=false` + `Reason` ✓（**可信的不可达** ✓）；
//   - 探通 ⇒ `Reachable=true` ✓。
func (e *AgentExecutor) Probe(ctx context.Context, clusterID string, t Target) (*ProbeResult, error) {
	addr := strings.TrimSpace(t.Address)
	if addr == "" {
		return nil, fmt.Errorf("探测地址为空")
	}

	ag, err := resolveAgentForCluster(ctx, clusterID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnverifiable, err)
	}

	taskIns := buildProbeTask(ag, t)
	// 下发**必须**走平台任务入口 `task.Service.RunTask` ✓（唯一入口 ✓，与 crontab / asset_sync /
	// pipeline / apprelease 等 6 处调用方一致 ✓）——**不要**改成内层
	// `agent.Service.RunTask` ✗（真实故障 ✓，2026-10-07）：内层不推进状态 ⇒ `CheckpointDispatch`
	// 把任务落成「等待处理」✗ ⇒ 结果回来时 `releaseOccupancy(prev=等待处理)` 判「本来就不占槽」
	// ⇒ Redis 占槽**只增不减** ✗ ⇒ 第 4 次探测起恒被 `SCHEDULE_OCCUPANCY_FULL` 拒 ✗
	// ⇒ 上层只拿到 ErrUnverifiable ⇒ 切流被拒 ✗（守门用例见 `entry_guard_test.go` ✓）。
	dispatched, err := task.GetService().RunTask(ctx, taskIns)
	if err != nil {
		return nil, fmt.Errorf("%w: 下发探测任务失败: %v", ErrUnverifiable, err)
	}
	if dispatched == nil || strings.TrimSpace(dispatched.Id) == "" {
		return nil, fmt.Errorf("%w: 探测任务未返回任务 Id", ErrUnverifiable)
	}

	done, err := WaitTaskResult(ctx, dispatched.Id, probeWaitTimeout)
	if err != nil {
		return nil, err
	}
	return probeResultFromTask(done, addr), nil
}

// buildProbeTask 组装探测任务（复用**现有** task 通道 ✓，不新建基建 ✗）。
//
// 三处必填的来由（都是既有约定 ✓，勿省 ✗）：
//   - Namespace：agent 所在空间 ⇒ 否则 `occupySpecified` 判"不属于当前空间" ✗；
//   - ScheduleAgent：钉到解析出的 agent ✓（否则会被调度到别的集群 ✗）；
//   - AgentLable[env_name]：`TaskSpec.Validate` 要求非空 ✓，且用于环境暂停判定 ✓。
func buildProbeTask(ag *agent.Agent, t Target) *task.Task {
	spec := task.NewTaskSpec()
	spec.Name = ProbeTaskName
	spec.Namespace = ag.Namespace
	spec.Description = fmt.Sprintf("集群内探测 %s", strings.TrimSpace(t.Address))
	spec.ScheduleAgent = ag.Id
	spec.TimeoutSecond = probeTaskTimeout
	spec.InputParams = map[string]string{"address": strings.TrimSpace(t.Address)}
	if p := strings.TrimSpace(t.Protocol); p != "" {
		spec.InputParams["protocol"] = p
	}
	if p := strings.TrimSpace(t.Path); p != "" {
		spec.InputParams["path"] = p
	}
	spec.AgentLable = map[string]string{"env_name": strings.TrimSpace(ag.Label["env"])}
	spec.Label = map[string]string{"source": "clusterproxy_probe"}
	return task.NewTask(spec)
}

// probeResultFromTask 把任务终态映射为探测结论（纯函数 ✓，可单测 ✓）。
func probeResultFromTask(done *task.Task, addr string) *ProbeResult {
	out := &ProbeResult{
		Viewpoint: "cluster", // **结论来自集群内** ✓ —— 排查"谁在观测"时看这个 ✓
		Detail:    fmt.Sprintf("agent probe %s", addr),
	}
	if done == nil {
		out.Reason = "探测任务无结果"
		return out
	}
	status := done.Status // Task 内嵌 TaskStatus ⇒ Status/Message 均为提升字段 ✓
	out.Reachable = status == task.STATUS_SUCCESS || status == task.STATUS_SKIP
	if out.Reachable {
		return out
	}
	out.Reason = strings.TrimSpace(done.Message)
	if out.Reason == "" {
		out.Reason = fmt.Sprintf("集群内探测失败（%s）", status)
	}
	return out
}

// HTTP 由**集群内 agent**代发一次 HTTP 调用 ✓（控制面：网关 Admin API ✓，见 §10 ✓）。
//
// 与 `Probe` 共用**同一条**通道与**同一个**下发入口 ✓（`task.GetService().RunTask` ✓，
// 见 §9.5 不变式 ① ✓）—— 这就是"集群内动作只有一个入口"的落地 ✓。
//
// 失败语义（与 `Probe` 对齐 ✓，勿改 ✗）：
//   - 无在线 agent / 下发失败 / 等待超时 ⇒ `ErrChannelUnavailable` ✓（通道不通 ✗ ≠ 网关拒绝 ✗）；
//   - 拿到响应 ⇒ 原样返回 ✓（**含 4xx/5xx** ✓ ⇒ 调用方能区分"401 key 不对" ✓ 与"连不上" ✗）。
func (e *AgentExecutor) HTTP(ctx context.Context, clusterID string, req HTTPRequest) (*HTTPResponse, error) {
	url := strings.TrimSpace(req.URL)
	if url == "" {
		return nil, fmt.Errorf("HTTP 调用地址为空")
	}
	ag, err := resolveAgentForCluster(ctx, clusterID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrChannelUnavailable, err)
	}

	taskIns := buildHTTPCallTask(ag, req)
	// 与 Probe 同一条路径 ✓：**必须**走平台任务入口（唯一入口 ✓，不变式 ① ✓）。
	dispatched, err := task.GetService().RunTask(ctx, taskIns)
	if err != nil {
		return nil, fmt.Errorf("%w: 下发 HTTP 调用任务失败: %v", ErrChannelUnavailable, err)
	}
	if dispatched == nil || strings.TrimSpace(dispatched.Id) == "" {
		return nil, fmt.Errorf("%w: HTTP 调用任务未返回任务 Id", ErrChannelUnavailable)
	}

	done, err := WaitTaskResult(ctx, dispatched.Id, httpCallWaitTimeout)
	if err != nil {
		return nil, err
	}
	return httpResponseFromTask(done, url)
}

// buildHTTPCallTask 组装 HTTP 调用任务（与 `buildProbeTask` 同构 ✓：三处必填同理 ✓）。
func buildHTTPCallTask(ag *agent.Agent, req HTTPRequest) *task.Task {
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	url := strings.TrimSpace(req.URL)
	payload, _ := json.Marshal(map[string]any{
		"url":     url,
		"method":  method,
		"headers": req.Headers,
		"body":    req.Body,
		// Host 覆写必须**单独传** ✓（塞 headers 会被 Go 的 net/http 静默丢掉 ✗，
		// 见 HTTPRequest.Host ✓）—— 网关按 Host 染色，丢了就等于测错泳道 ✗。
		"host": strings.TrimSpace(req.Host),
	})

	spec := task.NewTaskSpec()
	spec.Name = HTTPCallTaskName
	spec.Namespace = ag.Namespace
	spec.Description = fmt.Sprintf("集群内 HTTP 调用 %s %s", method, url)
	spec.ScheduleAgent = ag.Id
	spec.TimeoutSecond = httpCallTaskTimeout
	spec.InputParams = map[string]string{httpCallRequestKey: string(payload)}
	spec.AgentLable = map[string]string{"env_name": strings.TrimSpace(ag.Label["env"])}
	spec.Label = map[string]string{"source": "clusterproxy_http"}
	return task.NewTask(spec)
}

// httpResponseFromTask 把任务终态映射为响应（纯函数 ✓，可单测 ✓）。
//
// **有响应 ≠ 成功** ✓：只要任务成功且回传了 response，就原样返回（含 4xx/5xx ✓）。
func httpResponseFromTask(done *task.Task, url string) (*HTTPResponse, error) {
	if done == nil {
		return nil, fmt.Errorf("%w: HTTP 调用任务无结果（url=%s）", ErrChannelUnavailable, url)
	}
	status := done.Status
	if status != task.STATUS_SUCCESS && status != task.STATUS_SKIP {
		reason := strings.TrimSpace(done.Message)
		if reason == "" {
			reason = fmt.Sprintf("集群内 HTTP 调用失败（%s）", status)
		}
		return nil, fmt.Errorf("%w: %s", ErrChannelUnavailable, reason)
	}
	raw := strings.TrimSpace(done.Output[httpCallResponseKey])
	if raw == "" {
		return nil, fmt.Errorf("%w: 集群内 HTTP 调用未回传响应（url=%s）", ErrChannelUnavailable, url)
	}
	out := &HTTPResponse{}
	if err := json.Unmarshal([]byte(raw), out); err != nil {
		return nil, fmt.Errorf("%w: 解析集群内 HTTP 响应失败: %v", ErrChannelUnavailable, err)
	}
	return out, nil
}

// Exec / Apply / Observe 属会话 6 的 S6 范围（尚未接入 ⇒ 明确报错 ✓，不假装成功 ✗）。
func (e *AgentExecutor) Exec(context.Context, string, ExecRequest) (*ExecResult, error) {
	return nil, ErrNotImplemented
}

func (e *AgentExecutor) Apply(context.Context, string, []byte) (*ApplyResult, error) {
	return nil, ErrNotImplemented
}

func (e *AgentExecutor) Observe(context.Context, string, string, Ref) (*Observed, error) {
	return nil, ErrNotImplemented
}
