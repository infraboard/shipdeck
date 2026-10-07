package clusterproxy

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent"
)

// fakeAgentStore 单测桩：记录写入次数与写入内容 ✓（**不发散**到 DB ✓）。
type fakeAgentStore struct {
	ag          *agent.Agent
	describeErr error
	updateErr   error
	updates     []map[string]string
	describeN   int
}

func (f *fakeAgentStore) Describe(context.Context, string) (*agent.Agent, error) {
	f.describeN++
	if f.describeErr != nil {
		return nil, f.describeErr
	}
	return f.ag, nil
}

func (f *fakeAgentStore) UpdateLabels(_ context.Context, _ string, labels map[string]string) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	// 存副本：调用方后续若就地改 map，不该影响"已写入"的记录 ✓
	cp := make(map[string]string, len(labels))
	for k, v := range labels {
		cp[k] = v
	}
	f.updates = append(f.updates, cp)
	return nil
}

// withFakeStore 装上桩 store 与固定集群身份 ✓（测试收尾自动 `Reset` ✓）。
func withFakeStore(t *testing.T, clusterID string) *fakeAgentStore {
	t.Helper()
	t.Cleanup(Reset)
	f := &fakeAgentStore{}
	agentStoreForBind = func() agentStore { return f }
	if clusterID != "" {
		ResolveClusterIDFunc = func(context.Context, string) (string, error) { return clusterID, nil }
	}
	return f
}

// TestPlanClusterRefBind 绑定计划是**纯函数** ✓：只合并一个键、幂等、不改入参 ✓。
func TestPlanClusterRefBind(t *testing.T) {
	tests := []struct {
		name      string
		existing  map[string]string
		clusterID string
		wantOK    bool
		want      map[string]string
	}{
		{
			name:      "无标签：写入 cluster_ref",
			clusterID: "fac-k8s-1",
			wantOK:    true,
			want:      map[string]string{LabelClusterRef: "fac-k8s-1"},
		},
		{
			name:      "已有其它标签：保留并追加",
			existing:  map[string]string{"env": "dev", "gateway": "gw-1"},
			clusterID: "fac-k8s-1",
			wantOK:    true,
			want:      map[string]string{"env": "dev", "gateway": "gw-1", LabelClusterRef: "fac-k8s-1"},
		},
		{
			name:      "已是目标值：不写库（幂等）",
			existing:  map[string]string{"env": "dev", LabelClusterRef: "fac-k8s-1"},
			clusterID: "fac-k8s-1",
			wantOK:    false,
		},
		{
			name:      "已是目标值（含空白）：不写库",
			existing:  map[string]string{LabelClusterRef: "  fac-k8s-1  "},
			clusterID: "fac-k8s-1",
			wantOK:    false,
		},
		{
			name:      "值不同：覆盖为当前集群",
			existing:  map[string]string{"env": "dev", LabelClusterRef: "fac-old"},
			clusterID: "fac-k8s-2",
			wantOK:    true,
			want:      map[string]string{"env": "dev", LabelClusterRef: "fac-k8s-2"},
		},
		{
			name:      "集群身份为空：不动（宁可不动，也不写空值）",
			existing:  map[string]string{"env": "dev"},
			clusterID: "   ",
			wantOK:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := len(tt.existing)
			got, ok := planClusterRefBind(tt.existing, tt.clusterID)
			if ok != tt.wantOK {
				t.Fatalf("changed = %v, want %v", ok, tt.wantOK)
			}
			if len(tt.existing) != before {
				t.Fatalf("入参 map 被就地修改了：%v", tt.existing)
			}
			if !tt.wantOK {
				if got != nil {
					t.Fatalf("不需要写库时不应产出标签，got %v", got)
				}
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("标签集 = %v, want %v", got, tt.want)
			}
			for k, v := range tt.want {
				if got[k] != v {
					t.Fatalf("标签 %s = %q, want %q（整体 %v）", k, got[k], v, got)
				}
			}
		})
	}
}

// TestBindAgentToCluster_首次绑定：解析集群 → 合并写入 ✓。
func TestBindAgentToCluster_首次绑定(t *testing.T) {
	f := withFakeStore(t, "fac-k8s-1")
	f.ag = &agent.Agent{
		Id: "agent-1",
		CreateAgentRequest: agent.CreateAgentRequest{
			Label: map[string]string{"env": "dev"},
		},
	}

	note, err := BindAgentToCluster(context.Background(), "env-1", "agent-1")
	if err != nil {
		t.Fatalf("绑定失败: %v", err)
	}
	if len(f.updates) != 1 {
		t.Fatalf("应写入 1 次，实际 %d 次", len(f.updates))
	}
	if got := f.updates[0][LabelClusterRef]; got != "fac-k8s-1" {
		t.Fatalf("%s = %q, want fac-k8s-1", LabelClusterRef, got)
	}
	if got := f.updates[0]["env"]; got != "dev" {
		t.Fatalf("既有标签 env 被丢弃：%v", f.updates[0])
	}
	if !strings.Contains(note, "fac-k8s-1") {
		t.Fatalf("提示语未说明绑定了哪个集群: %q", note)
	}
}

// TestBindAgentToCluster_幂等：重装（已是目标值）**不写库** ✓。
func TestBindAgentToCluster_幂等(t *testing.T) {
	f := withFakeStore(t, "fac-k8s-1")
	f.ag = &agent.Agent{
		Id: "agent-1",
		CreateAgentRequest: agent.CreateAgentRequest{
			Label: map[string]string{"env": "dev", LabelClusterRef: "fac-k8s-1"},
		},
	}

	note, err := BindAgentToCluster(context.Background(), "env-1", "agent-1")
	if err != nil {
		t.Fatalf("绑定失败: %v", err)
	}
	if len(f.updates) != 0 {
		t.Fatalf("已是目标值时不应写库，实际写入 %v", f.updates)
	}
	if !strings.Contains(note, "最新") {
		t.Fatalf("提示语应说明已是最新: %q", note)
	}
}

// TestBindAgentToCluster_失败语义：解析/取记录/写库失败都要**明确报错** ✓（不静默 ✓）。
func TestBindAgentToCluster_失败语义(t *testing.T) {
	t.Run("集群身份解析失败", func(t *testing.T) {
		f := withFakeStore(t, "")
		ResolveClusterIDFunc = func(context.Context, string) (string, error) {
			return "", errors.New("环境没有 k8s 设施")
		}
		if _, err := BindAgentToCluster(context.Background(), "env-1", "agent-1"); err == nil {
			t.Fatal("解析失败应报错")
		}
		if f.describeN != 0 {
			t.Fatal("解析失败就不该去查 agent")
		}
	})

	t.Run("agent 身份为空", func(t *testing.T) {
		withFakeStore(t, "fac-k8s-1")
		if _, err := BindAgentToCluster(context.Background(), "env-1", "   "); err == nil {
			t.Fatal("身份为空应报错（否则会写到一个不知道谁的记录上）")
		}
	})

	t.Run("agent 不存在", func(t *testing.T) {
		withFakeStore(t, "fac-k8s-1")
		if _, err := BindAgentToCluster(context.Background(), "env-1", "agent-x"); err == nil {
			t.Fatal("记录不存在应报错")
		}
	})

	t.Run("写库失败", func(t *testing.T) {
		f := withFakeStore(t, "fac-k8s-1")
		f.ag = &agent.Agent{Id: "agent-1"}
		f.updateErr = errors.New("db down")
		if _, err := BindAgentToCluster(context.Background(), "env-1", "agent-1"); err == nil {
			t.Fatal("写库失败应报错")
		}
	})

	t.Run("查记录失败", func(t *testing.T) {
		f := withFakeStore(t, "fac-k8s-1")
		f.describeErr = errors.New("db down")
		if _, err := BindAgentToCluster(context.Background(), "env-1", "agent-1"); err == nil {
			t.Fatal("查询失败应报错")
		}
	})
}

// TestBindAgentToCluster_集群身份与 Probe 同源 ✓：一次解析同时决定标记值 ✓。
func TestBindAgentToCluster_与Probe同一解析(t *testing.T) {
	var gotEnv string
	t.Cleanup(Reset)
	agentStoreForBind = func() agentStore {
		return &fakeAgentStore{ag: &agent.Agent{Id: "agent-1"}}
	}
	ResolveClusterIDFunc = func(_ context.Context, envID string) (string, error) {
		gotEnv = envID
		return "fac-k8s-9", nil
	}
	if _, err := BindAgentToCluster(context.Background(), "env-9", "agent-1"); err != nil {
		t.Fatalf("绑定失败: %v", err)
	}
	if gotEnv != "env-9" {
		t.Fatalf("应把**环境 Id** 交给统一解析，得到 %q", gotEnv)
	}
}
