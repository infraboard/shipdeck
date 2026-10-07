# service_instance

多态运行成员：Pod / Container / VM …

- `SyncServiceInstances`：
  - **K8s**：按 DeployUnit.`Target.facility_ref` / `facility_pool`（兼容 `cluster_*`）经 `facility.ResolveFacilityAccess` 解析凭证，REST 列 Pod 并 Upsert；失败回退占位副本
  - 其它平台：按期望副本生成 `replica-N` 占位

## 实例时间列（启动 / 就绪 / 运行时长）

| 字段 | 取值 | 为什么 |
|---|---|---|
| `started_at` | 容器**最近一次启动时刻**：`state.running.startedAt` → `state.terminated.startedAt` → `lastState.terminated.startedAt`（多容器取最早 ✓ `kube.mapPod` ✓） | 只认 running 会把 Completed / CrashLoopBackOff 实例显示成"未启动" ✗（假话 ✗）。三处都没有（Pending / ContainerCreating，容器从没起来过）⇒ `nil` ✓ |
| `ready_at` | Pod `Ready` 条件的 `lastTransitionTime`，**仅当条件为 True** ✓ | k8s 的权威"什么时候就绪" ✓；条件为 False 时它带的是"什么时候变得不就绪"，不能当就绪时间用 ✗ |
| `uptime`（前端算 ✓） | `now - started_at`，**只在实例"此刻在跑"时显示** ✓ | 已退出实例照算会一路往上涨 ✗；准确值需要 `finished_at`（未采集 ⇒ `OPEN_ITEMS.md` A15 ✓） |

**合并规则只写一处** ✓：`MergeInstanceTimes`（`times.go` ✓，纯函数 + `times_test.go` ✓）。
k8s 同步是**覆盖式**写状态 ✓ ⇒ 取不到时间（Pending / Waiting）时必须**保留既有值** ✓，
否则「启动时间」会在列表里闪成 `-` ✗。`UpsertServiceInstance` 与 `UpdateServiceInstanceStatus` 都走它 ✓。

- 详见上级 [READMD.md](../READMD.md)
