// Package httpcall 提供**集群内 HTTP 调用**能力（TaskRunner 插件 ✓）。
//
// 为什么需要它（docs/CLUSTER_AGENT_ARCHITECTURE.md §10 ✓）：
// 平台的**产品语义**是"网关是**环境集群内**的服务" ✓ ⇒ 平台对网关 **Admin API** 的调用
// 也是"集群内动作" ✓ ⇒ 必须由**集群内 agent** 代发 ✓。
//
// 若让平台本机直连 ✗（受管隧道 / NodePort ✗），就等于把
// "平台恰好能看见集群"当成前提 ✗ —— 这正是会话 1–5 反复出问题的根因 ✓
// （端口漂移 ⇒ 502 ✗；平台本机判集群内地址 ⇒ 误判 ✗）。
//
// 与 probe_runner 的分工 ✓：
//   - probe_runner：只回答"通不通"（不读/不回传响应体 ✓，探针语义 ✓）；
//   - http_call   ：**代发一次真实 HTTP 调用并回传状态码/响应头/响应体** ✓（控制面语义 ✓）。
// 二者都走**同一条** Executor 通道 ✓，不新增第二套执行入口 ✓。
package httpcall

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/agent/tasks"
)

const (
	// TASK_NAME 任务名（平台侧 clusterproxy 按此名下发 ✓）。
	TASK_NAME = "http_call"
	// ResponseKey 响应在 OutputParams 里的键（平台侧按此键取回 ✓）。
	ResponseKey = "response"
	// ParameterKey 调用参数在 InputParams 里的键（JSON 编码一个 CallRequest ✓）。
	ParameterKey = "request"
	// maxBodyBytes 响应体回传上限：控制面响应（路由/上游 JSON）都是 KB 级 ✓；
	// 设上限是为了避免误配把它们当通用下载通道用 ✗。
	maxBodyBytes = 1 << 20
)

func init() {
	tasks.RegisterTaskRunner(TASK_NAME, &CallRunner{})
}

// CallRunner 集群内 HTTP 调用。
type CallRunner struct{}

// CallRequest 一次调用的入参。
type CallRequest struct {
	Method  string            `json:"method,omitempty"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
	// Host 覆写请求的 `Host` ✓（网关按 Host 染色分发路由 ✓：预发/灰度泳道靠它命中本泳道路由 ✓）。
	//
	// 必须是**独立字段** ✗ 不能塞进 Headers ✓：Go 的 `net/http` 写请求时**只认 `req.Host`** ✓、
	// Header 里的 `Host` 会被跳过 ✗ ⇒ 塞 Headers 等于静默不生效 ✗（探活会打到默认路由 ✗）。
	Host string `json:"host,omitempty"`
}

// Response 一次调用的结果（**可回传** ✓）。4xx/5xx 也是"有响应" ✓ ⇒ 不是传输错误 ✗。
type Response struct {
	StatusCode int                 `json:"status_code"`
	Header     map[string][]string `json:"header,omitempty"`
	Body       string              `json:"body"`
}

// Run 执行调用。参数经 `InputParams["request"]`（CallRequest 的 JSON）传入 ✓。
func (r *CallRunner) Run(ctx context.Context, in *tasks.RunTaskRequest) (*script.ExecutionResult, error) {
	if in == nil {
		return nil, fmt.Errorf("请求为空")
	}
	raw := strings.TrimSpace(in.InputParams[ParameterKey])
	if raw == "" {
		return nil, fmt.Errorf("缺少 %s 参数", ParameterKey)
	}
	req := &CallRequest{}
	if err := json.Unmarshal([]byte(raw), req); err != nil {
		return nil, fmt.Errorf("解析 %s 失败：%w", ParameterKey, err)
	}
	timeout := 10 * time.Second
	if in.TimeoutSecond > 0 {
		timeout = time.Duration(in.TimeoutSecond) * time.Second
	}

	start := time.Now()
	resp, err := Call(ctx, req, timeout)
	end := time.Now()
	res := &script.ExecutionResult{
		Command:   fmt.Sprintf("http_call %s %s", strings.ToUpper(defaultMethod(req.Method)), req.URL),
		StartTime: start,
		EndTime:   &end,
		Duration:  end.Sub(start),
	}
	if err != nil {
		// **传输层**失败才判失败 ✓（连不上/DNS 不通/超时 ✓）——
		// 4xx/5xx 属于"调用成功、业务报错" ✓，必须把状态码与响应体原样交回平台 ✓，
		// 否则平台会把"网关返回 401（key 不对）"误判成"网关不可达" ✗（真实踩到过类似误判 ✓）。
		res.ExitCode = 1
		res.Error = err.Error()
		return res, nil
	}
	res.Success = true
	res.ExitCode = 0
	res.Message = fmt.Sprintf("HTTP %d", resp.StatusCode)
	if in.TaskLogCallBack != nil {
		in.TaskLogCallBack(fmt.Sprintf("http_call %s %s ⇒ HTTP %d（%d bytes）",
			strings.ToUpper(defaultMethod(req.Method)), req.URL, resp.StatusCode, len(resp.Body)))
	}
	if res.OutputParams == nil {
		res.OutputParams = make(map[string]string, 1)
	}
	blob, mErr := json.Marshal(resp)
	if mErr != nil {
		return nil, fmt.Errorf("编码响应失败：%w", mErr)
	}
	res.OutputParams[ResponseKey] = string(blob)
	return res, nil
}

// Call 执行一次 HTTP 调用（纯逻辑 ✓，可单测 ✓）。
//
// 约定 ✓：只要**拿到了响应**就返回 Response（含 4xx/5xx ✓）；
// 只有传输层失败（拨号/DNS/超时/读体失败 ✓）才返回 error ✓。
func Call(ctx context.Context, req *CallRequest, timeout time.Duration) (*Response, error) {
	if req == nil {
		return nil, fmt.Errorf("请求为空")
	}
	url := strings.TrimSpace(req.URL)
	if url == "" {
		return nil, fmt.Errorf("URL 为空")
	}
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "http://" + url
	}
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	var bodyReader io.Reader
	if req.Body != "" {
		bodyReader = strings.NewReader(req.Body)
	}
	hreq, err := http.NewRequestWithContext(ctx, defaultMethod(req.Method), url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("构造请求失败：%w", err)
	}
	if req.Body != "" {
		hreq.Header.Set("Content-Type", "application/json")
	}
	for k, v := range req.Headers {
		if strings.TrimSpace(k) == "" {
			continue
		}
		hreq.Header.Set(k, v)
	}
	// Host 覆写要在 Header 之后设置 ✓（`net/http` 只认 `req.Host` ✓，Header 里的 Host 会被忽略 ✗）。
	if host := strings.TrimSpace(req.Host); host != "" {
		hreq.Host = host
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(hreq)
	if err != nil {
		return nil, fmt.Errorf("HTTP 调用失败：%w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败：%w", err)
	}
	return &Response{StatusCode: resp.StatusCode, Header: resp.Header, Body: string(raw)}, nil
}

func defaultMethod(m string) string {
	m = strings.ToUpper(strings.TrimSpace(m))
	if m == "" {
		return http.MethodGet
	}
	return m
}
