package impl

import (
	"errors"
	"strings"
	"testing"
)

// TestComponentCredentialAgentID 绑定用的 agent 身份**只**取自凭证密钥 metadata ✓
// （与 agent 自己 `application.toml` 里的取值**同一处** ✓ ⇒ 不会绑错 agent ✓）。
func TestComponentCredentialAgentID(t *testing.T) {
	tests := []struct {
		name string
		cred *componentCredential
		want string
	}{
		{name: "未声明凭证（nil）", cred: nil, want: ""},
		{name: "无 metadata", cred: &componentCredential{Value: "k"}, want: ""},
		{name: "metadata 里没有 agent_id", cred: &componentCredential{Metadata: map[string]string{"x": "1"}}, want: ""},
		{name: "有空白", cred: &componentCredential{Metadata: map[string]string{"agent_id": "  a1  "}}, want: "a1"},
		{name: "正常", cred: &componentCredential{Metadata: map[string]string{"agent_id": "a1"}}, want: "a1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cred.agentID(); got != tt.want {
				t.Fatalf("agentID() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestAppendRegisterNote 绑定结果必须**如实体现在登记消息**里 ✓：
// 失败要写明原因（不静默 ✗），成功要说明绑到了哪个集群 ✓，且**不推翻**已完成的登记 ✓。
func TestAppendRegisterNote(t *testing.T) {
	t.Run("成功：追加一句", func(t *testing.T) {
		out := &RegisterResult{Message: "已自动登记设施"}
		appendRegisterNote(out, "已绑定集群 fac-1", nil)
		if !strings.Contains(out.Message, "已自动登记设施") || !strings.Contains(out.Message, "fac-1") {
			t.Fatalf("消息应保留原登记结论并带上绑定结果: %q", out.Message)
		}
	})

	t.Run("失败：写明原因，且登记结论仍在", func(t *testing.T) {
		out := &RegisterResult{Message: "已自动登记设施", FacilityId: "fac-1"}
		appendRegisterNote(out, "", errors.New("环境没有 k8s 设施"))
		if out.FacilityId != "fac-1" {
			t.Fatal("绑定失败不应丢掉设施 Id（设施确实登记成功了）")
		}
		if !strings.Contains(out.Message, "环境没有 k8s 设施") || !strings.Contains(out.Message, "集群绑定未完成") {
			t.Fatalf("消息应如实写明绑定失败原因: %q", out.Message)
		}
	})

	t.Run("无话可说：不动消息", func(t *testing.T) {
		out := &RegisterResult{Message: "已自动登记设施"}
		appendRegisterNote(out, "   ", nil)
		if out.Message != "已自动登记设施" {
			t.Fatalf("空说明不应改消息: %q", out.Message)
		}
	})

	t.Run("消息为空：直接用说明", func(t *testing.T) {
		out := &RegisterResult{}
		appendRegisterNote(out, "已绑定集群 fac-1", nil)
		if !strings.Contains(out.Message, "fac-1") {
			t.Fatalf("消息为空时应写上说明: %q", out.Message)
		}
	})

	t.Run("nil 结果不 panic", func(t *testing.T) {
		appendRegisterNote(nil, "x", errors.New("y"))
	})
}
