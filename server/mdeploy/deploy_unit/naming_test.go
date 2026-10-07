package deployunit

import "testing"

// 命名不变量：显式声明优先，否则回落单元名。
// 这条规则原先散落 4 个包各自实现，是「Service 选不到 Pod」那类静默故障的根因，
// 现在只此一处，用测试钉住。
func TestWorkloadNameInvariant(t *testing.T) {
	unit := k8sUnit()
	unit.Name = "fallback-name"

	if got := WorkloadName(unit); got != "fallback-name" {
		t.Fatalf("未声明时应回落单元名，got %q", got)
	}

	SetWorkloadName(unit, "declared-name")
	if got := WorkloadName(unit); got != "declared-name" {
		t.Fatalf("显式声明应优先，got %q", got)
	}

	// 空白值不算声明：不能被写成空字符串把名字清掉
	SetWorkloadName(unit, "   ")
	if got := WorkloadName(unit); got != "declared-name" {
		t.Fatalf("空值不应覆盖已有声明，got %q", got)
	}
}

func TestWorkloadContainerName(t *testing.T) {
	unit := k8sUnit()
	if got := WorkloadContainerName(unit); got != "" {
		t.Fatalf("未声明时容器名应为空（交由清单决定），got %q", got)
	}
	SetWorkloadContainerName(unit, " app ")
	if got := WorkloadContainerName(unit); got != "app" {
		t.Fatalf("容器名应去除空白，got %q", got)
	}
}

func TestWorkloadNameNilSafe(t *testing.T) {
	if got := WorkloadName(nil); got != "" {
		t.Fatalf("nil 单元应返回空，got %q", got)
	}
	SetWorkloadName(nil, "x") // 不应 panic
	if got := WorkloadContainerName(nil); got != "" {
		t.Fatalf("nil 单元容器名应为空，got %q", got)
	}
}

// KindSpec 为 nil 时写入要能自建 map，否则静默丢名字。
func TestSetWorkloadNameInitializesKindSpec(t *testing.T) {
	unit := k8sUnit()
	unit.WorkloadSpec.KindSpec = nil
	SetWorkloadName(unit, "created")
	if unit.WorkloadSpec.KindSpec == nil {
		t.Fatal("应自建 KindSpec")
	}
	if got := WorkloadName(unit); got != "created" {
		t.Fatalf("写入后读取应为 created，got %q", got)
	}
}
