package kube

import (
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// TestBlockedReasonsIgnoresEvictedTerminalPod 终态 Pod（Evicted）**不算卡住** ✓。
//
// 输入是 2026-10-08 在 Docker Desktop 上真实踩到的那只残留 Pod
// （`apisix-dddff585b-6tv6k` ✓：`phase=Failed` / `reason=Evicted` ✓，容器 `terminated`
// `ContainerStatusUnknown` ✓，`lastTerminationState.exitCode=137` ✓）——
// 它让**健康**的 Deployment（`ready=1/1 available=1` ✓）被判成"负载卡死" ✗
// ⇒ 网关永远装不回去 ✗。本用例就是"防后人把终态判据拿掉" ✓。
func TestBlockedReasonsIgnoresEvictedTerminalPod(t *testing.T) {
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "apisix-dddff585b-6tv6k"},
		Status: corev1.PodStatus{
			Phase:  corev1.PodFailed,
			Reason: "Evicted",
			ContainerStatuses: []corev1.ContainerStatus{{
				Name:  "apisix",
				Ready: false,
				State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
					ExitCode: 137,
					Reason:   "ContainerStatusUnknown",
					Message:  "The container could not be located when the pod was terminated",
				}},
				LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
					ExitCode: 137,
					Reason:   "ContainerStatusUnknown",
					Message:  "The container could not be located when the pod was deleted.  The container used to be Running",
				}},
			}},
		},
	}
	if got := blockedReasonsForPod(pod); len(got) != 0 {
		t.Fatalf("终态 Pod 不该被判成卡死，得到 %v", got)
	}
}

// TestBlockedReasonsIgnoresCompletedPod Succeeded 同样是终态 ✓（0 退出码本来就是正常结束 ✓）。
func TestBlockedReasonsIgnoresCompletedPod(t *testing.T) {
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "job-1"},
		Status: corev1.PodStatus{
			Phase: corev1.PodSucceeded,
			ContainerStatuses: []corev1.ContainerStatus{{
				Name: "task",
				State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
					ExitCode: 0, Reason: "Completed",
				}},
			}},
		},
	}
	if got := blockedReasonsForPod(pod); len(got) != 0 {
		t.Fatalf("Succeeded Pod 不该被判成卡死，得到 %v", got)
	}
}

// TestBlockedReasonsCatchesCrashLoop 仍在跑/在重启的 Pod 上的 CrashLoopBackOff 依旧要拦 ✓。
func TestBlockedReasonsCatchesCrashLoop(t *testing.T) {
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "apisix-abc-111"},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{{
				Name: "apisix",
				State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{
					Reason:  "CrashLoopBackOff",
					Message: "back-off 40s restarting failed container",
				}},
			}},
		},
	}
	got := blockedReasonsForPod(pod)
	if len(got) != 1 || !strings.Contains(got[0], "反复崩溃重启") || !strings.Contains(got[0], "CrashLoopBackOff") {
		t.Fatalf("CrashLoopBackOff 必须被拦下且说清原因，得到 %v", got)
	}
}

// TestBlockedReasonsCatchesLastNonZeroExitOnRunningPod 仍在跑但上次退出非 0 ⇒ 仍算不可自愈 ✓
// （这正是"终态判据"必须按 **Pod phase** 而不是"有没有非 0 退出码"来切的原因 ✓）。
func TestBlockedReasonsCatchesLastNonZeroExitOnRunningPod(t *testing.T) {
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "apisix-abc-222"},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{{
				Name:                 "apisix",
				LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{ExitCode: 1, Message: "config parse error"}},
				State:                corev1.ContainerState{Running: &corev1.ContainerStateRunning{}},
			}},
		},
	}
	got := blockedReasonsForPod(pod)
	if len(got) != 1 || !strings.Contains(got[0], "上次退出码 1") || !strings.Contains(got[0], "config parse error") {
		t.Fatalf("非终态 Pod 的异常退出必须仍被拦下，得到 %v", got)
	}
}

// TestBlockedReasonsCatchesUnschedulable Pending 且调度失败（非 Unschedulable）仍算不可自愈 ✓。
func TestBlockedReasonsCatchesUnschedulable(t *testing.T) {
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "apisix-abc-333"},
		Status: corev1.PodStatus{
			Phase: corev1.PodPending,
			Conditions: []corev1.PodCondition{{
				Type:    corev1.PodScheduled,
				Status:  corev1.ConditionFalse,
				Reason:  "SchedulingGated",
				Message: "waiting for gate",
			}},
		},
	}
	got := blockedReasonsForPod(pod)
	if len(got) != 1 || !strings.Contains(got[0], "无法调度") {
		t.Fatalf("调度失败必须被拦下，得到 %v", got)
	}
}
