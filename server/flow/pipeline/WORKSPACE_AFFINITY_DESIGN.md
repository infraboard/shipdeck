# Pipeline Workspace 亲和性设计

> **状态**：Phase 1–3 已落地（2026-09-07）；Phase 3.1 模板 Workspace UI 已落地；原生 s3:// SDK 为后续增强  
> **关联**：[`PRODUCT_DESIGN.md`](./PRODUCT_DESIGN.md)、[`README.md`](./README.md)、[`../agent/DISPATCH_DESIGN.md`](../agent/DISPATCH_DESIGN.md)、[`../../agent/script/`](../../../agent/script/)、[`../../agent/tasks/docker_runner/`](../../../agent/tasks/docker_runner/)  
> **定稿原则**：**本机共享目录只在同 Agent 上正确**；需要共享盘的步骤必须显式声明 workspace 亲和，编排层负责钉死 `schedule_agent`；跨 Agent 交付走参数链或外置制品，不假装本机盘可穿透。  
> **Secret**：SharedDir **只共享数据**；Secret **禁止**写入 `shared/`，仅由平台按 Task 密封注入当前容器（见 [`../template/PLATFORM_SCOPE_DESIGN.md`](../template/PLATFORM_SCOPE_DESIGN.md) §5.5.5）。与 Dispatch「Secret 不落盘」一致，且显式包含 SharedDir。

---

## Phase 1 实现对照（2026-09-07）

| 设计项 | 实现 | 偏差 / 备注 |
|--------|------|-------------|
| TaskSpec `uses_workspace` / `workspace_affinity` | ✅ `task/model.go` | — |
| Pipeline `workspace_affinity` / `workspace_gc` / `workspace_anchor_agent_id` | ✅ `pipeline/model.go` | `workspace_gc` 仅落库，执行在 Phase 2 |
| Catalog 枚举 | ✅ `pipeline/catalog.go` | — |
| `ResolveWorkspaceAffinity` + 选锚单飞 | ✅ `workspace_affinity.go` + orchestrator | 同轮写锚后可继续调度兄弟步（设计已修订） |
| `TrySetWorkspaceAnchor` CAS | ✅ `impl/persist.go` | — |
| 锚点回填（排队后补 Agent） | ✅ `EnsureWorkspaceAnchorFromTasks` | **设计补充**：原 §5.2 未写 Advance 入口回填 |
| 模板展开拷贝 | ✅ `template/expand.go` + TemplateSpec 字段 | — |
| Job `extension.uses_workspace` | ✅ `BuildTaskFromJob` + 插件 JSON | — |
| 单元测试 | ✅ `workspace_affinity_test.go` | — |
| UI | ✅ | Phase 2 步骤开关；Phase 3.1 模板级 backend/GC/URI |
| SharedDir GC | ❌ | Phase 2 |

### Phase 1 Review：设计是否需修订

1. **选锚同轮推进**（已写入 §5.3）：首步同步带回 Agent 后，同轮 sticky 兄弟钉住调度，优于一律 defer。  
2. **锚点回填**：容量排队时 RunTask 可能暂无 `ScheduledAgentId`；Advance 入口 `EnsureWorkspaceAnchorFromTasks` 从已调度 sticky 步回填——建议正式写入 §5.2。  
3. **`image_push` 默认 uses_workspace=true**：对 `mode=copy` 偏保守；步骤可 `workspace_affinity=none` 解除。可接受，Phase 2 UI 提示即可。  
4. **max_retry 钉锚**：依赖 `ScheduleAgent` 持久化在 Task 上；重试路径若清空 `ScheduleAgent` 需再测（Phase 1.1）。  
5. **不进入 Phase 2 的阻塞项**：无。正确性闭环可验收。

---

## 1. 背景

### 1.1 典型场景

| # | 场景 | 依赖 | 当前风险 |
|---|------|------|----------|
| A | `git_clone` → `image_build` → `image_push` | 源码 / OCI 在 Agent 本机 `shared/` | 三步各自 RR 选 Agent，多机同 `env` 时 build/push 读空目录 |
| B | 构建产物落盘 → 扫描 / 打包 | 中间文件在 shared | 同上 |
| C | 仅传镜像 digest / 测试报告路径字符串 | `${upstream.param}` | **不需要**同机；走控制面参数即可 |
| D | 构建直接 `push=true`，下游 remote copy | Registry | **不需要**同机；外置解耦 |

### 1.2 产品目标

1. **正确性**：声明使用 Pipeline Workspace 的步骤，保证落在同一 Agent。
2. **兼容**：不破坏现有 `env_name` / `feature` / 手工 `schedule_agent`；不要求所有步骤 sticky。
3. **可解释**：调度日志与 UI 能看出「因 workspace 亲和钉到 agent-X」。
4. **生命周期**：`shared/<pipelineRunId>` 有创建边界与回收策略，避免盘占满。
5. **演进**：为外置 workspace（对象存储 / PVC）留接口，但不阻塞 v1。

### 1.3 行业对照

| 模式 | 代表 | 与本方案关系 |
|------|------|--------------|
| Same node / sticky workspace | Jenkins、部分自建 CI | v1 主路径：同 Agent sticky |
| Workspace 声明 | Tekton Workspace | Step / Pipeline 声明 `uses_workspace` |
| Runner tags | GitLab / GHA `runs-on` | 继续用 `env_name` + `feature` 选池；亲和在池内钉死 |
| PVC / volumeClaimTemplates | Argo Workflows | v2 可选外置；v1 不引入 |
| Artifact store | Registry / S3 | 与 sticky **正交**：大文件可走外置，免亲和 |

---

## 2. 现状与缺口

### 2.1 已有：本机 SharedDir（Agent）

| 概念 | 作用域 | 宿主机路径 | 容器内 |
|------|--------|------------|--------|
| WorkDir | 单 Task | `{work_prefix}/<taskId>` | 任务私有 |
| SharedDir | **一次 Pipeline 运行** | `{shared_prefix}/<pipelineTaskId>` | 默认 `/workspace/shared` |

赋值（Agent 收任务时）：

```text
WorkDir    = task.Id
SharedDir  = task.PipelineTaskId   // 空则退化为 shared 根（独立 Job）
```

`docker_runner` 将 `SHARED_DIR_ABS` bind-mount 进容器。插件（`git_clone` / `image_build` / `image_push`）读写该挂载点。

**结论**：目录模型正确（按 pipeline run 隔离），但是 **agent-local**。

### 2.2 已有：调度旋钮（控制面）

| 旋钮 | 行为 | 是否跨步骤自动 |
|------|------|----------------|
| `agent_lable.env_name` | 在线候选池 | 每步独立 |
| `agent_lable.feature` | 池内过滤 | 每步独立 |
| `schedule_agent` | 硬钉指定 Agent | **否**（编排不自动填） |
| 进行中 sticky | ACK/Confirm 后不换人 | 仅单 Task 生命周期 |

### 2.3 缺口（必须补）

```text
Pipeline run P
  ├─ T1 git_clone  ──Select──► Agent A   shared/P ← 有代码
  ├─ T2 image_build──Select──► Agent B?  shared/P ← 空（若 B≠A）
  └─ 参数 ${T1.commit_sha} 始终可用（控制面），磁盘不可用
```

1. **无阶段亲和**：编排器不读取上游 `ScheduledAgentId` 写入下游 `ScheduleAgent`。
2. **无 Workspace 契约**：步骤不声明「我依赖 shared」，调度无法区分「必须 sticky」与「任意节点」。
3. **Shared 生命周期弱**：未见 pipeline 终态统一 GC；独立 Job 落全局 `shared/` 有碰撞风险。
4. **模型漂移**：`TaskSpec.GetWorkDir()`（`pipelineId/taskId`）未被 Agent 使用（实际 `WorkDir=t.Id`）。
5. **UI 缺口**：`schedule_agent` / 亲和策略前端几乎不可配。

---

## 3. 核心设计：两层数据面 + Workspace 亲和

### 3.1 数据面分层（定稿）

```text
┌─────────────────────────────────────────────────────────────┐
│  Data Plane A · 控制面参数                                    │
│    Output / InputParams / ${node.param}                       │
│    适用于：digest、路径字符串、小配置、开关                     │
│    正确性：与 Agent 落点无关                                   │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│  Data Plane B · Pipeline Workspace（本机盘）                   │
│    Agent: shared/<pipelineTaskId> → 容器 /workspace/shared     │
│    适用于：git tree、OCI layout、制品与大报告（run 作用域）       │
│    正确性：同一 pipeline run 内，uses_workspace 步骤必须同 Agent │
│    注意：语言依赖缓存（Maven/Go/pip）不放这里，见 Data Plane B′  │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│  Data Plane B′ · Agent Build Cache（本机盘，跨 run）            │
│    Agent: cache/ns/<namespace>/buildkit、lang/*（不随 WorkspaceGC） │
│    适用于：BuildKit 层 + RUN --mount=type=cache；shell 包缓存   │
│    运维：POST /agents/{id}/cache/prune；见 BUILD_CACHE_DESIGN     │
│    正确性：加速用；换 Agent 冷启动。见 image_build/BUILD_CACHE   │
└─────────────────────────────────────────────────────────────┘

（演进）Data Plane C · 外置制品
    Registry / 对象存储 / RWX PVC
    适用于：水平扩展 Agent 池、跨区；亲和降为性能优化；
    image_build 的 cache_ref（Registry 层缓存）亦属此类
```

**禁止**：用「碰巧同 env」代替 Data Plane B 的正确性。  
**禁止**：把 `~/.m2` / GOMODCACHE 塞进 SharedDir 当「持久依赖缓存」。

### 3.2 一句话策略

> **谁写 / 读 Pipeline Workspace，谁进入同一 sticky 组；组内首步自由调度，后续步 `ScheduleAgent = 组锚点 Agent`。**

---

## 4. 模型

### 4.1 亲和策略枚举

挂在 **Pipeline 运行级**（可默认）与 **Step / Task 级**（可覆盖）。

| 值 | 含义 |
|----|------|
| `none` | 不参与 workspace 亲和；仅按 env/feature 调度（默认，兼容现状） |
| `pipeline` | 加入本 run 的默认 workspace sticky 组 |
| `same_as:<node>` | 钉到指定上游节点实际落到的 Agent（节点名 = DAG node / task 显示名） |

Pipeline 级默认建议：

| 字段 | 类型 | 默认 | 说明 |
|------|------|------|------|
| `workspace_affinity` | enum | `none` | `none` \| `pipeline` |
| `workspace_gc` | enum | `on_success` | 见 §7 |

Step / Task 级：

| 字段 | 类型 | 默认 | 说明 |
|------|------|------|------|
| `workspace_affinity` | enum/string | 继承 pipeline | `none` \| `pipeline` \| `same_as:<node>` |
| `uses_workspace` | bool | `false` | **显式声明**读写 shared；为 true 且未设 affinity 时等价 `pipeline` |

**定稿**：

- `uses_workspace=true` ⇒ 有效亲和至少为 `pipeline`（除非显式 `none` 且产品允许——**不允许**：`uses_workspace` 与 `none` 互斥，校验失败）。
- 手工 `schedule_agent` **优先级高于**亲和推导；冲突时：若手工值与亲和锚点不一致 → **调度前失败**（避免静默踩空盘）。
- Job 市场可提供建议：`git_clone` / `image_build`（非纯远程 push）默认 `uses_workspace=true`（导入 JSON / 文档约定；模板展开时写入 Task）。

### 4.2 Sticky 组与锚点

```text
StickyGroup(pipelineRunId, groupKey="default")
  anchor_agent_id   // 首个成功占槽并 Confirm/开工 的成员
  member_task_ids[]
```

- v1 仅支持 **一个默认组**（`groupKey=default`），对应唯一 `shared/<pipelineTaskId>`。
- 首个进入组且需要调度的 Task：**自由 Select**（仍受 env/feature）；占槽成功后写入 `anchor_agent_id`（落在 PipelineTask 扩展字段或编排内存+持久化）。
- 后续组内 Task：`ScheduleAgent = anchor_agent_id`，走现有 `occupySpecified`。
- `same_as:build`：锚点取该节点的 `ScheduledAgentId`（须已成功调度；未就绪则本步不可跑——DAG 依赖应保证，否则报错）。

### 4.3 与现有字段关系

| 字段 | 角色 |
|------|------|
| `PipelineTaskId` | SharedDir 键；不变 |
| `ScheduledAgentId` | 实际上报/回写的落点；亲和读取源 |
| `ScheduleAgent` | 下发前钉死的目标；亲和 **写入** 此字段 |
| `AgentLable` | 仍用于首步选池与非 sticky 步骤 |

---

## 5. 编排流程

### 5.1 Advance 插入点

现有：

```text
GetNextRunnableTasks → InjectOutputParams → RunTask
```

改为：

```text
GetNextRunnableTasks
  → InjectOutputParams
  → ResolveWorkspaceAffinity   // 新增：写 ScheduleAgent / 校验
  → RunTask
```

`ResolveWorkspaceAffinity(p, t)` 伪代码：

```text
eff = effectiveAffinity(p, t)  // none | pipeline | same_as:X
if eff == none:
  return

if t.ScheduleAgent != "":
  // 手工钉死：若已有 anchor 且不一致 → error
  return

switch eff:
  case pipeline:
    anchor = p.WorkspaceAnchorAgentId  // 持久化字段
    if anchor == "":
      // 首步：不写 ScheduleAgent，RunTask 后由回调写入 anchor
      return
    t.ScheduleAgent = anchor
  case same_as:node:
    up = p.FindTaskByNode(node)
    if up.ScheduledAgentId == nil:
      return error("affinity upstream not scheduled")
    t.ScheduleAgent = *up.ScheduledAgentId
```

### 5.2 锚点写入时机

| 时机 | 行为 |
|------|------|
| Advance 入口 | `EnsureWorkspaceAnchorFromTasks`：锚点空时从已有 `ScheduledAgentId` 的 sticky 步回填 |
| 首个 sticky 步 `RunTask` 成功返回且带 `ScheduledAgentId` | 若 anchor 空，CAS 写入 `WorkspaceAnchorAgentId` |
| Confirm / 状态回写刷新 `ScheduledAgentId` | 若与 anchor 不一致 → 告警；v1 以 Schedule 时写入为准 |
| 锚点 Agent 离线导致后续 `occupySpecified` 失败 | 任务失败 / 可按 `max_retry`；**v1 不自动换锚点**（换锚点 = 丢盘） |

**定稿**：Workspace sticky 的正确性优先于可用性——锚点不可用则失败，而不是换机重跑（除非启用外置 workspace 或 `clean` 重克隆策略，见 §8）。

### 5.3 并行 Fan-out

同组并行首批（多个 sticky 步同时 runnable 且尚无 anchor）：

| 方案 | 选择 |
|------|------|
| A. 串行化选锚：编排对 sticky 组加「选锚锁」，只放行一个首步 | **v1 采用** |
| B. 都自由调度，谁先 Confirm 谁为锚，其他若不同机则失败/重钉 | 竞态复杂，不做 |

即：`ResolveWorkspaceAffinity` 在 anchor 为空时，对 `pipeline` 组使用选锚单飞（`anchorFlightTaken`）：仅允许一个成员不带 `ScheduleAgent` 进入 `RunTask`。

- 若该步同步带回 `ScheduledAgentId` 并写入锚点，**同轮**后续 sticky 成员可立即钉住并调度。
- 若尚未写出锚点（仅占槽/排队），同轮其余 sticky 成员 `Defer`，留待下一轮 Advance。

跨 Advance 并发另用 DB `TrySetWorkspaceAnchor` CAS。

### 5.4 重试 / Rerun / Checkpoint

| 场景 | 行为 |
|------|------|
| 同一步 max_retry | 保持 `ScheduleAgent=anchor`；不换机 |
| 整步 Rerun（人工） | 默认仍钉 anchor；UI 可提供「释放亲和并重选」（会清空/重建 shared，需确认） |
| Pipeline 从 checkpoint 续跑 | 恢复 `WorkspaceAnchorAgentId`；若该 Agent 已不在线 → 失败并提示 |
| 仅非 sticky 步失败重试 | 不影响 anchor |

---

## 6. Job / 模板 / 插件约定

### 6.1 推荐默认（文档 + 导入 JSON）

| 插件 | `uses_workspace` | 说明 |
|------|------------------|------|
| `git_clone` | `true` | 写入 shared |
| `image_build` | `true`（默认） | 读 context；若 `push=true` 且不读本地 context 可文档说明例外 |
| `image_push` mode=`oci`/`local` | `true` | 读本机 OCI / docker.sock 侧镜像 |
| `image_push` mode=`copy` | `false` | 纯远程，可不 sticky |
| 扫描类读 shared 报告 | `true` | |
| 纯 API 上报插件 | `false` | |

### 6.2 模板展开

`template.Expand` 将 Step 上的 `workspace_affinity` / `uses_workspace` 写入 `TaskSpec`（Extras 或一等字段，实现时定；**推荐一等字段**便于校验与 UI）。

Pipeline 运行创建时拷贝模板 / 请求上的 `workspace_affinity` 默认值。

### 6.3 与 docker_runner `git_url` 的关系

Runner 级宿主机 `git_url` clone 与插件 `git_clone` **并存**：

- 推荐流水线：**插件 `git_clone` + workspace 亲和**（可观测、可输出 commit）。
- Runner 内置 clone 仍写同一 `SHARED_DIR_ABS`；若使用，该 Job 也必须 `uses_workspace=true`。

---

## 7. Shared 生命周期

### 7.1 路径不变式

```text
{shared_dir_prefix}/{pipelineTaskId}/...
```

- `pipelineTaskId` 非空：仅 Pipeline 子 Task 使用该路径。
- 独立 Job（`PipelineTaskId==""`）：**禁止**依赖「与其它 Job 共享」语义；v1 可继续落 `shared/` 根，但文档标明不安全；v1.1 改为 `shared/job/<taskId>`。

### 7.2 GC 策略（`workspace_gc`）

| 值 | 行为 |
|----|------|
| `on_success` | Pipeline 成功终态后，由控制面下发 `WorkspaceGC` 命令给 **anchor Agent**（或广播带 pipeline id，仅 anchor 有目录）删除 `shared/<id>` |
| `on_terminal` | 成功/失败/取消均 GC |
| `retain` | 不自动删（调试）；靠磁盘水位 / 运维任务 |

v1 最低要求：

1. Agent 支持按 `pipeline_task_id` 删除 shared 子目录的命令或本地 reap 钩子。
2. 控制面在 Pipeline 进终态时触发（失败重试策略与 `on_terminal` 配合）。
3. WorkDir 按 Task 清理的现有逻辑不变；**SharedDir 不随单 Task 结束删除**。

### 7.3 与 DISPATCH_DESIGN 对齐

DISPATCH_DESIGN：「离开 executing 清 workspace」指 **Task WorkDir**。  
本文补充：**Pipeline SharedDir 绑定 run 生命周期 + anchor Agent**，不得在中间步骤结束时删除。

---

## 8. 失败语义与逃生舱

| 失败 | 用户可见 | 处理 |
|------|----------|------|
| 锚点 Agent 离线 / 占槽失败 | 「Workspace 亲和 Agent 不可用」 | 失败；可选人工「清除锚点并从头 clone」（显式危险操作） |
| `uses_workspace` + `schedule_agent` 冲突 | 校验错误 | 拒绝调度 |
| 并行双首步竞态 | 不应发生 | 选锚锁 |
| 插件未声明 uses_workspace 却读 shared | 运行期踩空 | 文档 + 后续静态建议；v1 不强制扫描插件 |

**逃生舱（产品可选，非 v1 必做）**：

- 步骤输出 `workspace_uri=s3://...` + 下载插件 → 解除 sticky。
- `image_build.push=true` + `image_push.mode=copy` → 不依赖本机盘。

---

## 9. UI / API

### 9.1 API / 模型（实现清单）

- `PipelineTask`：`workspace_affinity`、`workspace_anchor_agent_id`、`workspace_gc`
- `TaskSpec`：`uses_workspace`、`workspace_affinity`
- Catalog / OpenAPI 描述上述字段
- 调度日志：`affinity=pipeline anchor=agent-xxx`

### 9.2 前端

- 模板步骤：开关「使用流水线共享目录」→ `uses_workspace`
- 高级：亲和 `none / 跟随流水线 / 跟随指定节点`
- Pipeline 详情：展示锚点 Agent、shared 路径提示
- 与现有 Agent 环境（`env_name`）选择并存；sticky 不替代环境选择

---

## 10. 分阶段落地

### Phase 1 — 正确性闭环（优先）

1. 模型字段 + 校验（`uses_workspace` ↔ affinity）
2. Orchestrator `ResolveWorkspaceAffinity` + 选锚锁
3. 锚点持久化与重试钉死
4. 插件 JSON / README 默认 `uses_workspace`
5. 设计文档交叉链接（本文、pipeline README、DISPATCH_DESIGN 短节）

### Phase 2 — 生命周期与可观测

1. SharedDir GC 命令 + Pipeline 终态触发 ✅  
2. 独立 Job shared 路径改为 `shared/job/<taskId>` ✅  
3. UI 开关与锚点展示 ✅（模板步骤 + 运行详情指标 + 步骤面板）  
4. 对齐 `GetWorkDir()` 与 Agent（返回 `task.Id`）✅；新增 `GetPipelineSharedDir()`

### Phase 2 实现对照（2026-09-07）

| 设计项 | 实现 | 偏差 / 备注 |
|--------|------|-------------|
| `MSG_TYPE_WORKSPACE_GC` | ✅ `0x36` | — |
| Agent 删 `shared/<pipelineId>` | ✅ `handleWorkspaceGC` + 路径越界校验 | — |
| 终态触发 GC | ✅ `notifyAfterTerminal` + `stopPipelineTasks` | cancel/timeout 也走 `on_terminal`/`on_success` 策略 |
| `on_success` 默认 | ✅ | 取消/失败默认不删（需 `on_terminal`） |
| 独立 Job `shared/job/<id>` | ✅ Agent `read_message` | 旧落在 shared 根的目录不自动迁移 |
| UI | ✅ | 模板级 `workspace_gc` / backend / URI 见 Phase 3.1 |
| GetWorkDir | ✅ 对齐 task.Id | — |

### Phase 2 Review

1. **GC 与 cancel 路径**：已补 `stopPipelineTasks`，设计原只写 `finalizeFromDAG`——完善。  
2. **NoSession 静默成功**：锚点离线时 GC 不阻塞终态；可能留盘——可接受，靠运维清盘。  
3. **模板级 workspace_gc UI**：✅ Phase 3.1 已补。
4. **不进 Phase 3 阻塞项**：无。外置 workspace 仍属可选演进。

---

### Phase 3 — 外置（可选）

1. Workspace 驱动接口：`local`（默认） / `object_storage` ✅  
2. 亲和在 `object_storage` 模式下可降为 soft（性能） ✅  
3. Agent 经 `WORKSPACE_URI`（http/https tar.gz）Pull/Push 同步 ✅  
4. 终态删除远端对象（HTTP DELETE）✅  

### Phase 3 实现对照（2026-09-07）

| 设计项 | 实现 | 偏差 / 备注 |
|--------|------|-------------|
| Driver 接口 | ✅ `WorkspaceDriverFor` / SoftAffinity / ObjectURI | — |
| `workspace_backend` / `workspace_object_uri` | ✅ Pipeline + Template | — |
| Soft 亲和 | ✅ 不强制选锚单飞；钉死失败可降级 | — |
| 对象同步 | ✅ Agent tar.gz HTTP PUT/GET | **未内置 s3:// SDK**；需 http(s) 兼容网关 |
| 远端 GC | ✅ 控制面 HTTP DELETE | 依赖对象存储支持 DELETE |
| Catalog | ✅ `workspace_backends` | — |
| UI 配置后端 | ✅ 模板编辑 + 模板详情 + 运行详情 | catalog 下发选项 |

### Phase 3 Review

1. **刻意不做原生 S3**：避免新依赖；`s3://` 显式拒绝并提示用 http(s) 网关。若生产要直连 MinIO，可再加 SDK 驱动而不改编排语义。  
2. **软亲和正确性**：依赖同步成功；Push 失败会把成功步骤打成失败——合理。  
3. **404 Pull**：视为空 workspace（首步），允许。  
4. **三阶段完成**：Phase 1–3 均已落地；Phase 3.1 补齐模板级 UI。

### Phase 3.1 — 模板 Workspace UI（2026-09-07）

1. 模板编辑：`workspace_backend` / `workspace_gc` / `workspace_object_uri` / `workspace_affinity` ✅  
2. 模板详情「运行策略」展示上述字段 ✅  
3. 前端 catalog 接入 `workspace_*` 选项与标签 map ✅  
4. 对象存储保存前校验 http(s) URI ✅  
5. 运行详情 GC/后端文案优先走 catalog ✅  

剩余增强：原生 `s3://` SDK（非阻塞）。

---

## 11. 非目标（v1）

- 多 sticky 组 / 多 shared 卷
- 跨 Agent 实时文件同步、NFS 强依赖
- 用主机指标做 sticky 打分
- 自动「丢锚换机并静默继续」（会破坏正确性）

---

## 12. 验收用例

| # | 用例 | 期望 |
|---|------|------|
| 1 | 单 env 双 Agent；三步均 `uses_workspace` | 三步 `ScheduledAgentId` 相同；build 能看到 clone 代码 |
| 2 | 仅第三步 `image_push mode=copy` 且 `uses_workspace=false` | 第三步可落另一 Agent |
| 3 | 首步成功后锚点 Agent 下线，第二步调度 | 明确失败，不静默换机 |
| 4 | 手工 `schedule_agent` 与锚点不一致 | 调度前拒绝 |
| 5 | 两 sticky 步同时 runnable 且无锚点 | 仅一个先跑；另一个下轮钉锚点 |
| 6 | Pipeline 成功 + `workspace_gc=on_success` | anchor 上 `shared/<id>` 被删 |
| 7 | 仅 `${param}` 传 digest、无 uses_workspace | 行为与现网一致（可多机） |

---

## 13. 决策记录

| 决策 | 选择 | 理由 |
|------|------|------|
| 正确性 vs 可用性 | 锚点不可用则失败 | 换机 = 空盘，比失败更难查 |
| 默认亲和 | `none` | 兼容现网；插件显式 `uses_workspace` 开启 |
| 并行选锚 | 锁 + 单飞 | 避免双机写同一逻辑 workspace |
| 存储 | 继续本机 shared | 匹配现有 docker_runner / 插件；外置留 Phase 3 |
| 写入字段 | 复用 `ScheduleAgent` | 已有 occupySpecified，改动面小 |

---

## 14. 参考路径（实现时）

| 模块 | 路径 |
|------|------|
| 编排插入点 | `server/flow/pipeline/orchestrator.go` |
| 任务字段 | `server/flow/task/model.go` |
| 指定 Agent 调度 | `server/flow/agent/impl/run_task.go` |
| SharedDir 赋值 | `agent/connect/read_message.go` |
| Shared 前缀 | `agent/script/interface.go` `WithSharedPrefix` |
| 挂载 | `agent/shells/docker_runner.sh` |
| 模板展开 | `server/flow/template/expand.go` |
