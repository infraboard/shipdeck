package httpcall

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/agent/tasks"
)

func TestCallReturnsResponseOn4xx(t *testing.T) {
	// 真实事故回归：网关返回 401（Admin Key 不对）时，
	// 必须让平台看到 **401 + 响应体** ✓，而不是"不可达" ✗。
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error_msg":"invalid api key"}`))
	}))
	defer srv.Close()

	resp, err := Call(context.Background(), &CallRequest{URL: srv.URL + "/apisix/admin/routes"}, 3*time.Second)
	if err != nil {
		t.Fatalf("拿到响应不应报错：%v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("状态码应为 401，实际 %d", resp.StatusCode)
	}
	if !strings.Contains(resp.Body, "invalid api key") {
		t.Fatalf("响应体应原样回传，实际 %q", resp.Body)
	}
}

func TestCallSendsMethodHeaderBody(t *testing.T) {
	var got struct {
		method string
		key    string
		body   string
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 128)
		n, _ := r.Body.Read(buf)
		got.method = r.Method
		got.key = r.Header.Get("X-API-KEY")
		got.body = string(buf[:n])
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	_, err := Call(context.Background(), &CallRequest{
		Method:  "PUT",
		URL:     srv.URL + "/apisix/admin/routes/r1",
		Headers: map[string]string{"X-API-KEY": "k-1"},
		Body:    `{"uri":"/x"}`,
	}, 3*time.Second)
	if err != nil {
		t.Fatalf("调用失败：%v", err)
	}
	if got.method != http.MethodPut || got.key != "k-1" || !strings.Contains(got.body, "/x") {
		t.Fatalf("请求未按参数送达：%+v", got)
	}
}

func TestCallOverridesHost(t *testing.T) {
	// 网关按 Host 染色分发路由（预发/灰度泳道 ✓）⇒ 覆写必须**真的生效** ✓。
	// 真实坑：把 Host 塞进 Headers 会被 net/http 静默丢掉 ✗ ⇒ 探活打到默认路由 ✗
	//（表现为"测了别的泳道还返回 200"✗，比报错更难查 ✗）。
	var gotHost, gotHeaderHost string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHost = r.Host
		gotHeaderHost = r.Header.Get("Host")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	_, err := Call(context.Background(), &CallRequest{
		URL:     srv.URL + "/payments/version",
		Host:    "pre.demo-payment-prod-slot-b.local",
		Headers: map[string]string{"X-Gray-Uid": "u10001"},
	}, 3*time.Second)
	if err != nil {
		t.Fatalf("调用失败：%v", err)
	}
	if gotHost != "pre.demo-payment-prod-slot-b.local" {
		t.Fatalf("Host 覆写未生效，服务端看到 %q", gotHost)
	}
	if gotHeaderHost != "" {
		t.Fatalf("Host 只该走 req.Host（Header 里的 Host 会被忽略 ✗），实际 Header 里还有 %q", gotHeaderHost)
	}
}

func TestCallTransportFailureIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close() // 关掉 ⇒ 传输层失败

	if _, err := Call(context.Background(), &CallRequest{URL: url}, time.Second); err == nil {
		t.Fatal("连不上必须报错（这是控制面判'不可达'的唯一依据）")
	}
}

func TestRunnerReturnsResponseInOutputParams(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-APISIX-Version", "3.18.0")
		_, _ = w.Write([]byte(`{"total":0}`))
	}))
	defer srv.Close()

	in := tasks.NewRunTaskRequest(t.TempDir(), TASK_NAME)
	blob, _ := json.Marshal(&CallRequest{URL: srv.URL + "/apisix/admin/routes"})
	in.InputParams[ParameterKey] = string(blob)
	in.TimeoutSecond = 5

	res, err := (&CallRunner{}).Run(context.Background(), in)
	if err != nil {
		t.Fatalf("Run 失败：%v", err)
	}
	if !res.Success || res.ExitCode != 0 {
		t.Fatalf("应成功，实际 success=%v exit=%d err=%s", res.Success, res.ExitCode, res.Error)
	}
	raw := res.OutputParams[ResponseKey]
	if raw == "" {
		t.Fatal("必须把响应放进 OutputParams，否则平台取不回")
	}
	got := &Response{}
	if err := json.Unmarshal([]byte(raw), got); err != nil {
		t.Fatalf("响应必须是可解析 JSON：%v", err)
	}
	if got.StatusCode != 200 || got.Body != `{"total":0}` || got.Header["X-Apisix-Version"][0] != "3.18.0" {
		t.Fatalf("响应内容不符：%+v", got)
	}
}

func TestRunnerMissingParameter(t *testing.T) {
	in := tasks.NewRunTaskRequest(t.TempDir(), TASK_NAME)
	if _, err := (&CallRunner{}).Run(context.Background(), in); err == nil {
		t.Fatal("缺参数必须报错（不要假装成功）")
	}
}

// 守住"注册名"这条契约：平台按 TASK_NAME 下发，改名会让整条通道静默失配。
func TestRunnerRegistered(t *testing.T) {
	if tasks.GetTaskRunner(TASK_NAME) == nil {
		t.Fatalf("runner %q 必须注册", TASK_NAME)
	}
	if ParameterKey == "" || ResponseKey == "" {
		t.Fatal("参数/响应键不能为空")
	}
}
