package serviceinstance

import "time"

// InstanceTimes 实例生命周期时间：启动时间与就绪时间。
//
// 为什么单独抽出来（真实代价）：k8s 同步是**覆盖式**写状态
// （`UpsertServiceInstance` 直接 `existing.ServiceInstanceStatus = in.ServiceInstanceStatus`），
// 而 Pod 的 `state.running.startedAt` 只在**容器运行中**才有值 ✗ ——
// Pending / CrashLoopBackOff（Waiting 态）取不到 ⇒ 若照原样覆盖，
// 「启动时间」会在实例列表里闪成 `-` ✓（用户要的正是"看出卡在哪"）。
// 所以「本次观测」与「既有记录」的合并规则只写在这一个纯函数里 ✓。
type InstanceTimes struct {
	StartedAt *time.Time
	ReadyAt   *time.Time
}

// Times 取当前记录的启动/就绪时间（作为合并的「既有值」）。
func (s *ServiceInstance) Times() InstanceTimes {
	if s == nil {
		return InstanceTimes{}
	}
	return InstanceTimes{StartedAt: s.StartedAt, ReadyAt: s.ReadyAt}
}

// MergeInstanceTimes 合并「本次观测」与「既有记录」，得到要落库的启动/就绪时间。
//
// 规则（纯函数，用例见 times_test.go）：
//  1. 本次观测到启动时间 ⇒ 覆盖。容器重启后 k8s 会给新的 startedAt ✓，
//     运行时长随之归零，这才是实例列表该显示的语义 ✓。
//  2. 本次取不到启动时间（Pending / Waiting）⇒ 保留既有值 ✓；两者都没有则为 nil，
//     前端显示 `-` + 「未启动」⇒ 一眼看出卡在启动前 ✓。
//  3. 本次就绪：优先用 k8s Ready 条件的 `lastTransitionTime`（权威跃迁时刻 ✓）；
//     拿不到跃迁时间时保留既有值，都没有则记 now（我们**首次**观测到 ready=true 的时刻 ✓）。
//  4. 本次未就绪 ⇒ 保留既有「就绪时间」✓ —— 它表达"上一次什么时候就绪"，
//     清空反而看不出 NotReady 之前是不是就绪过 ✗。
func MergeInstanceTimes(observed ServiceInstanceStatus, prev InstanceTimes, now time.Time) InstanceTimes {
	out := InstanceTimes{StartedAt: prev.StartedAt, ReadyAt: prev.ReadyAt}

	if observed.StartedAt != nil {
		out.StartedAt = observed.StartedAt
	}

	if observed.Ready {
		switch {
		case observed.ReadyAt != nil:
			out.ReadyAt = observed.ReadyAt
		case out.ReadyAt == nil:
			t := now
			out.ReadyAt = &t
		}
	}
	return out
}
