# pipeline/dag

流水线任务依赖图：拓扑调度、when 条件、状态汇总与检查点路径计算。

## 职责

| 能力 | API |
|------|-----|
| 建图 / 环检测 | `AddNode` → `BuildEdges` |
| 下一批可跑任务 | `GetNextRunnableTasks(ctx)` |
| when 条件 | `WithEvaluator` + `WhenEvaluator` |
| 状态机 | `UpdateNodeStatus` / `GetDAGStatus` / `IsSuccess`… |
| 序列化 | `Save` / `Load` / `LoadFromJSON` |
| 检查点路径 | `NodesBetween` / `IsAncestor` / `DescendantNames` |
| UI | `ExportGraph` / `PrintGraph` |

业务节点实现 `DAGNoder`；测试与简单场景可用内置 `DAGNode`。

## 快速使用

```go
d := dag.NewDAG().
    WithStrict(true).
    WithEvaluator(dag.NewWhenEvaluator())

_ = d.AddNode(
    &dag.DAGNode{Name: "build"},
    &dag.DAGNode{Name: "test", Dependencies: []string{"build"}},
    &dag.DAGNode{
        Name: "deploy",
        Dependencies: []string{"test"},
        WhenCondition: "params.env == 'prod'",
    },
)
if err := d.BuildEdges(); err != nil { /* 环 */ }

ctx := &dag.EvalContext{Params: map[string]any{"env": "prod"}}
for {
    next := d.GetNextRunnableTasks(ctx)
    if len(next) == 0 {
        break
    }
    for _, n := range next {
        _ = d.UpdateNodeStatus(n.NodeName(), dag.NodeStatusRunning)
        // ... 执行任务 ...
        _ = d.UpdateNodeStatus(n.NodeName(), dag.NodeStatusSuccess)
    }
}
```

## When 条件

内置：`always` / `never` / `on_success` / `on_failure`（空等同 `always`）。

自定义（[expr-lang/expr](https://github.com/expr-lang/expr)，须返回 bool）：

```text
params.env == 'prod'
params.env in ['dev', 'staging']
deps["build"].status == "success"
deps["build"].result.image != ""
```

可用变量：`params`、`deps`（仅**当前节点直接依赖**）、`vars`。

调度规则（`GetNextRunnableTasks`）：

1. 仅 `pending` 节点
2. 直接依赖均已终态（success/failed/skipped/canceled）
3. `on_failure`：至少一个依赖 failed；其它条件：依赖均成功（success/skipped）
4. `Enabled()==false` → 标 `skipped`
5. when 为 false → 标 `skipped`；表达式错误默认**仍执行**（fail-safe）
6. 未挂 `evaluator` 时忽略 when；依赖失败的下游也不会自动 skip（兼容旧行为）

## 节点状态 / DAG 状态

节点：`pending` → `running` → `success` | `failed` | `skipped` | `canceled`

DAG：`not_started` / `running` / `partial` / `success` / `failed` / `canceled`

- 有 `running` 时整体为 `running`（即使已有 failed）
- `IsSuccess`：全部 success 或 skipped
- `canceled` 最终态要求无 failed

## 序列化注意

`Save` 持久化：名称、依赖、状态、`when`、`disabled`。  
**不**持久化 `Data`、业务 `DAGNoder` 实现与 `Result`；Load 后得到的是 `*DAGNode`，业务层需自行重新挂接任务对象。

## 检查点路径

`NodesBetween(checkpoint, target)` = `ancestors(target) ∩ descendants(checkpoint)`，用于多分支 DAG 按检查点重跑时限定重置范围。

## 包文件

```
dag.go         # DAG / DAGNode / 调度与状态
evaluator.go   # WhenEvaluator
path.go        # 祖先/后代/NodesBetween
*_test.go
README.md
```
