package serviceinstance

import (
	"testing"
	"time"
)

func tptr(t time.Time) *time.Time { return &t }

func TestMergeInstanceTimes(t *testing.T) {
	base := time.Date(2026, 10, 7, 2, 0, 0, 0, time.UTC)
	started := base.Add(10 * time.Minute)
	readyTransit := base.Add(20 * time.Minute)
	now := base.Add(30 * time.Minute)

	cases := []struct {
		name        string
		observed    ServiceInstanceStatus
		prev        InstanceTimes
		wantStarted *time.Time
		wantReady   *time.Time
	}{
		{
			// 线上真实形态：容器运行中 + Ready 条件 True（见 server/pkg/kube/testdata/pod_running_ready.json）
			name: "首次观测到运行且就绪：写入容器启动时间与 Ready 跃迁时间",
			observed: ServiceInstanceStatus{
				Ready:     true,
				StartedAt: tptr(started),
				ReadyAt:   tptr(readyTransit),
			},
			prev:        InstanceTimes{},
			wantStarted: tptr(started),
			wantReady:   tptr(readyTransit),
		},
		{
			// Ready 条件缺失时按「首次观测到 ready=true」记录 now
			name:        "就绪但无跃迁时间：记 now（不能留空）",
			observed:    ServiceInstanceStatus{Ready: true, StartedAt: tptr(started)},
			prev:        InstanceTimes{},
			wantStarted: tptr(started),
			wantReady:   tptr(now),
		},
		{
			// CrashLoopBackOff：容器 state 是 waiting，k8s 不给 running.startedAt
			name:        "重启期取不到启动时间：保留既有，不清空",
			observed:    ServiceInstanceStatus{Ready: false, Phase: "Running", Status: INSTANCE_STATUS_UNHEALTHY},
			prev:        InstanceTimes{StartedAt: tptr(started), ReadyAt: tptr(readyTransit)},
			wantStarted: tptr(started),
			wantReady:   tptr(readyTransit),
		},
		{
			// Pending：从没跑起来过 ⇒ 两个时间都为空（前端显示 -）
			name:        "Pending 且既有为空：保持为空",
			observed:    ServiceInstanceStatus{Ready: false, Phase: "Pending", Status: INSTANCE_STATUS_PENDING},
			prev:        InstanceTimes{},
			wantStarted: nil,
			wantReady:   nil,
		},
		{
			name: "容器重启：新 startedAt 覆盖旧的（运行时长归零）",
			observed: ServiceInstanceStatus{
				Ready:     true,
				StartedAt: tptr(now),
				ReadyAt:   tptr(now),
			},
			prev:        InstanceTimes{StartedAt: tptr(started), ReadyAt: tptr(readyTransit)},
			wantStarted: tptr(now),
			wantReady:   tptr(now),
		},
		{
			name:        "NotReady 但曾就绪：保留历史就绪时间",
			observed:    ServiceInstanceStatus{Ready: false, StartedAt: tptr(started)},
			prev:        InstanceTimes{StartedAt: tptr(started), ReadyAt: tptr(readyTransit)},
			wantStarted: tptr(started),
			wantReady:   tptr(readyTransit),
		},
		{
			name:        "既有就绪、本次就绪但无跃迁时间：保留既有（不刷新成 now）",
			observed:    ServiceInstanceStatus{Ready: true, StartedAt: tptr(started)},
			prev:        InstanceTimes{StartedAt: tptr(started), ReadyAt: tptr(readyTransit)},
			wantStarted: tptr(started),
			wantReady:   tptr(readyTransit),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := MergeInstanceTimes(tc.observed, tc.prev, now)
			if !sameTime(got.StartedAt, tc.wantStarted) {
				t.Fatalf("started_at = %v, want %v", fmtTime(got.StartedAt), fmtTime(tc.wantStarted))
			}
			if !sameTime(got.ReadyAt, tc.wantReady) {
				t.Fatalf("ready_at = %v, want %v", fmtTime(got.ReadyAt), fmtTime(tc.wantReady))
			}
		})
	}
}

func sameTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

func fmtTime(t *time.Time) string {
	if t == nil {
		return "<nil>"
	}
	return t.Format(time.RFC3339)
}
