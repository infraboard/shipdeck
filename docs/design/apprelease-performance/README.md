# 发版卡多服务性能 Review 与加固

## 背景

一个 ApplicationRelease 可能有几十个服务，详情页会同时展示成员服务行、门禁、基线、阶段进度。
此前虽然已经有「焦点阶段才带验证轨」「请求级缓存」等基础优化，但页面仍对每行/每次调用重复计算，
后端详情水合仍存在按服务/按补救单成员的重复 IO。

目标是在不改变业务语义、不新增相似接口的前提下，让小/中/大单都只做与其规模相称的工作。

## 非目标

- 不引入前端虚拟滚动库或重写发版单页面；
- 不修改发布单数据模型、不改变资格/门禁/推进的业务判定；
- 不把整套应用发布流程做成生产 E2E；本轮只做性能加固和本地验证。

## 复核发现

### 前端

1. `stageServiceRows` 在模板多个位置（空态、行操作、`v-for`、多个 helper）被反复调用；每次都会
   `members.map`，且每行都 `bindings.find` / `activePhase.members.find` / `memberExecOf` find，规模是 **O(n²)**。
2. `stageProgress` 在一次渲染被调用多次；内部同样是 per-member find。
3. 一个大单的所有服务行一次性渲染；几十个服务时每行的标签/按钮/菜单 DOM 都被立即创建。
4. 验证轨运行期间每 4 秒 quiet 刷新详情；每次刷新都重新调用 `loadNameMaps`，重新拉环境、应用清单和服务清单。

### 后端

1. `DescribeApplicationRelease` 的绑定水合按每个 `(服务,环境)` 查部署单元，再按部署单元查 live 制品；
   7 服务、3 阶段响应约 40-64KB，但一次请求可达数百条 SQL。
2. `fillMemberServingUnits` / `fillBindingLive` 会对同一环境的多个服务逐一查询。
3. 补救单成员水合 `remediationTrafficAligned` 还会按 service/environment/lane/slot 再查部署单元，服务于同一份详情请求。

## 设计

### 后端：复用现有查询能力，增加批量过滤与请求级预热

- 扩展已有 `QueryServiceDeployRequest`，新增 `DeployUnitIds []string`：一条 `deploy_unit_id IN (...)`
  查询多个单元的部署，不新增概念/接口。缓存键把 ID 集规范化排序，避免同一集合不同顺序导致重查。
- 大单（成员数 ≥ 4）在 `DescribeApplicationRelease` 请求开始前预热：
  - 每个环境一次 `QueryDeployUnit(environment_id=...)` 取回该环境的部署单元，按 service 内存筛选，
    替代逐 `(服务,环境)` Query；只使用 `apreleaseReadCache`，写路径不启用，失败时回退原查询。
  - 对涉及的部署单元，一页/多页 `QueryServiceDeploy(deploy_unit_ids=...)` 批量找线上制品，
    与 `liveArtifactOfUnit` 保持同样的选择条件（`IsSelectableTarget`、非 `IsScaleOnlyDeploy`、ArtifactId 非空），
    找不到仍回退 `unit.WorkloadSpec.ArtifactId`。
  - 补救单的 lane/slot 窄查询在已有环境预热数据里过滤，仍保留原来的同条件回退查询。
- 所有结果只在读请求内共享（`apreleaseReadCache`），不改变隔离、写路径和缓存失效语义。
- 阈值 4：小单保留原有的单格缓存查询，避免为一个小单把整个环境读出来反向放大。

### 前端：索引化、按选中阶段缓存、渐进渲染

- `stageMemberLookups(stage)` 建 binding/phase member/member execution 的 service_id Map；行构建和阶段汇总改为 O(1) 查找。
- `selectedStageRows` computed 缓存选中阶段的全量行；`stageProgressByKey` computed 一次算全阶段汇总，
  解决模板多次调用时的重复计算；依赖变化由 Vue 自动失效。
- 表格默认只渲染前 20 行，底部「展开更多服务（已显示 X / Y）」每次追加 20 行；统计仍基于全量行。
- `loadNameMaps` 的同一 application id 集合结果缓存 60 秒，避免 4s 轮询时重复应用/服务清单请求。
- 保留已有的「只加载选中阶段 tracks」的惰性加载，不引入额外全量接口。

## 验证

### 自动化

- Go 单测：
  - 环境级部署单元预热后，多个服务单格查询不再发 SQL；
  - live 制品批量查询一次调用，无 successful 单元回退 workload 制品，后续读命中缓存；
  - 环境预热数据能正确按 service/environment/lane/slot 过滤；
  - QueryServiceDeploy cache key 包含 DeployUnitIds。
- `go test ./...`、`go vet ./...`、web `type-check`、`build-only`。

### 本地真机测量

同一 MySQL / 同一数据 / 同 8080 API；每个 fixture 先 warm 一次，再重复 3 次取中位数。
基线来自 `git worktree` 的未修改 HEAD `327c305`，优化版为本轮改动。

| Fixture | members | 基线 Questions | 优化 Questions | 基线 ms | 优化 ms |
|---|---:|---:|---:|---:|---:|
| ebb15708 draft, 3 阶段 | 7 | 233 | 104 | 176.4 | 81.5 |
| d00c5571 completed, 3 阶段 | 7 | 508 | 419 | 437.8 | 368.1 |
| 3df3a37a in_progress, 3 阶段 | 7 | 701 | 539 | 667.4 | 504.0 |
| 71f6ff39 draft, 1 阶段 | 30 | 155 | 51 | 103.9 | 41.2 |

说明：`Questions` 为 MySQL 全局计数差值，本地开发机有少量噪声；上表用于相对对比，不作为生产容量承诺。

### 浏览器验证（30 服务）

真实 headless Chrome（CDP）打开 30 服务草稿发版单：

- 初始 `.stage-service-table tbody` 只有 20 行，页面出现「展开更多服务（已显示 20 / 30）」。
- 点击后变成 30 行，展开按钮消失，无 runtime exception；`perf-svc-23` 可见。
- 清理 fixture：关闭 30 服务发版单（aborted），删除 23 个临时服务（通过平台 API）；本地 DB 保留一张已关闭的 perf-review 发版单。

## Review 结论

**本地性能加固通过，业务语义保持一致。** 本轮把服务数放大时最明显的两类放大源
（前端 O(n²) 重算 + 一次性渲染、后端服务×环境逐格查询与 live 制品逐单元查询）收敛为
索引化/缓存/批量。剩余热点（会话结算、补救单更多历史、网关/门禁水合）仍可在后续专项处理；
30 服务单现在从约 155 次语句降到 ~51 次，但并未宣称任意规模恒定成本。
