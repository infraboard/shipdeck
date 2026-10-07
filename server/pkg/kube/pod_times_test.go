package kube

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// testdata/*.json 是**从线上集群 kubectl get pod -o json 抓下来裁剪**的真实 Pod
// （2026-10-07，docker-desktop 单节点；只保留 mapPod 读到的字段）✓ ——
// 不自己编数据，否则用例通过也说明不了线上行为 ✓。
func loadPod(t *testing.T, name string) corev1.Pod {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read testdata %s: %s", name, err)
	}
	var pod corev1.Pod
	if err := json.Unmarshal(raw, &pod); err != nil {
		t.Fatalf("unmarshal testdata %s: %s", name, err)
	}
	return pod
}

func TestMapPodInstanceTimes(t *testing.T) {
	cases := []struct {
		file          string
		wantStartedAt string
		wantReadyAt   string
		wantReady     bool
		// wantMessageContains 断言「卡在哪」的说明（说明列）来自异常条件
		wantMessageContains string
	}{
		{
			// shipdeck-agent-687968fbb4-9tljd：Running 1/1（条件全为 True ⇒ 不硬造说明）
			file:          "pod_running_ready.json",
			wantStartedAt: "2026-10-07T03:06:53Z",
			wantReadyAt:   "2026-10-07T03:07:04Z",
			wantReady:     true,
		},
		{
			// demo-shop-web-test-5dc89fb544-h8x2s：Pending（Unschedulable，无 containerStatuses）
			file:                "pod_pending.json",
			wantStartedAt:       "",
			wantReadyAt:         "",
			wantReady:           false,
			wantMessageContains: "Insufficient memory",
		},
		{
			// mysql-6f8c9586bf-srdd2：CrashLoopBackOff（state=waiting，Ready 条件 False）
			// ⇒ 启动时间取 lastState.terminated.startedAt（上一次运行）
			file:                "pod_crashloop.json",
			wantStartedAt:       "2026-10-07T03:16:50Z",
			wantReadyAt:         "",
			wantReady:           false,
			wantMessageContains: "back-off",
		},
		{
			// demo-shop-web-test-5dc89fb544-h6znf：Succeeded（容器 state=terminated）
			// ⇒ 启动时间取 terminated.startedAt；并未就绪过 ⇒ ready_at 为空
			file:          "pod_succeeded.json",
			wantStartedAt: "2026-10-05T03:56:24Z",
			wantReadyAt:   "",
			wantReady:     false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			pod := loadPod(t, tc.file)
			mapped := mapPod(&pod)
			if got := rfc3339(mapped.StartedAt); got != tc.wantStartedAt {
				t.Fatalf("StartedAt = %q, want %q", got, tc.wantStartedAt)
			}
			if got := rfc3339(mapped.ReadyAt); got != tc.wantReadyAt {
				t.Fatalf("ReadyAt = %q, want %q", got, tc.wantReadyAt)
			}
			if mapped.Ready != tc.wantReady {
				t.Fatalf("Ready = %v, want %v", mapped.Ready, tc.wantReady)
			}
			if tc.wantMessageContains == "" {
				if mapped.StatusMessage != "" {
					t.Fatalf("StatusMessage = %q, want empty", mapped.StatusMessage)
				}
				return
			}
			if !strings.Contains(mapped.StatusMessage, tc.wantMessageContains) {
				t.Fatalf("StatusMessage = %q, want contains %q", mapped.StatusMessage, tc.wantMessageContains)
			}
		})
	}
}

// 「启动时间取最早的一个容器」这一规则要能被用例钉住（多容器 / sidecar 场景）。
func TestContainerStartedAtPicksEarliest(t *testing.T) {
	late := time.Date(2026, 10, 7, 3, 10, 0, 0, time.UTC)
	early := time.Date(2026, 10, 7, 3, 6, 53, 0, time.UTC)
	item := &corev1.Pod{
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{Name: "app", State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: metav1.NewTime(late)}}},
				{Name: "sidecar", State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: metav1.NewTime(early)}}},
				{Name: "waiting", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ContainerCreating"}}},
			},
		},
	}
	got := containerStartedAt(item)
	if got == nil || !got.Equal(early) {
		t.Fatalf("containerStartedAt = %v, want %v", got, early)
	}
}

func rfc3339(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
