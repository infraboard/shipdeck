package scheduler

type ALGORITHM string

const (
	ALGORITHM_ROUND_ROBIN  ALGORITHM = "round_robin"  // 轮询调度
	ALGORITHM_CPU_FIRST    ALGORITHM = "cpu_first"    // CPU 型任务优先
	ALGORITHM_MEMORY_FIRST ALGORITHM = "memory_first" // 内存型任务优先
	ALGORITHM_BEST_FIT     ALGORITHM = "best_fit"     // 最优匹配
)
