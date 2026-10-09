# 发布中心整体设计（mdeploy）

> **状态：设计评审通过（2026-08 第五轮 — 发布会话动作统一人工细节）**  
> **范围**：部署单元（DeployUnit）、部署动作（ServiceDeploy）、流量控制（Traffic）概念与字段定义  
> **本期落地**：部署单元 + 部署动作 + **流量账本与 APISIX 执行面**（见 [traffic/DESIGN.md](./traffic/DESIGN.md)，A–F 已实施）  
> 实施摘要与包索引：[READMD.md](./READMD.md)  
> AI：发布会话进助手 Pack / 告警变更关联 — [AI_INTEGRATION_DESIGN.md](../../docs/AI_INTEGRATION_DESIGN.md)

---

## 文档索引

| 章节 | 内容 | 本期 |
|------|------|------|
| [§1 目标与边界](#1-目标与边界) | **编排上移原则**、术语、**产品命名**、范围外 | — |
| [§2 总体架构](#2-总体架构) | 三域 + 周边包 | — |
| [§3 部署单元](#3-部署单元-deployunit) | 载体 + 发布档案 + 泳道完整性 + **详情页 Tab** | **落地** |
| [§4 部署动作](#4-部署动作) | **发布会话**（人工介入）+ 原子 Deploy / TrafficOp | **落地** |
| [§5 流量控制](#5-流量控制-traffic) | TrafficOp 原子 API + 记账；**执行面见 [traffic/DESIGN.md](./traffic/DESIGN.md)（A–F 已实施）** | **账本 + APISIX 执行面** |
| [§6 生产发布路径](#6-生产发布路径) | 验证 → 标准 → 行业场景映射 | — |
| [§7 落地计划](#7-落地计划) | 分期与评审清单 | — |

相关子域设计：[apprelease/DESIGN.md](./apprelease/DESIGN.md)（**应用发布 / 发版单**）、[deploy_config/DESIGN.md](./deploy_config/DESIGN.md)（应用配置）、[deploy_unit/DEPLOY_CONFIG_UI.md](./deploy_unit/DEPLOY_CONFIG_UI.md)（部署配置 UI）  
Demo 全覆盖验收（I1–V6 已闭环，C7 环境缺口）：[AI_CD_FIRST_CLASS.md](../../docs/AI_CD_FIRST_CLASS.md)  
发布完成后的维护主视图（缺口清单；落地只扩现有对象外延）：[DEPLOY_UNIT_MAINTENANCE.md](../../docs/DEPLOY_UNIT_MAINTENANCE.md)  
Day-2 用户模型（克制：单元 / 发版单 / 网关；切片 1 已落地）：[DEPLOY_DAY2_CONCEPTS.md](../../docs/DEPLOY_DAY2_CONCEPTS.md)  
部署统计（环境 / 空间观察 Tab；日预聚合）：[DEPLOY_STATS.md](../../docs/DEPLOY_STATS.md)

---

## 1. 目标与边界

### 1.1 一句话

**发布中心（mdeploy）**管理：服务在某环境下**以什么槽位形态长期运行**、**每一次怎么发布**、以及（规划中的）**谁接多少流量**。

产品入口：运维部署 → **服务部署**。列表主资源：**部署单元**；交互式发布产生：**发布会话**；每次容量变更仍落 **部署记录**（`ServiceDeploy`）。

### 1.2 测试 vs 生产

| 环境 | 部署单元 | 发布方式 |
|------|----------|----------|
| 测试 | 通常 `standard/single/stable` 单槽 | `rolling` / `recreate` **直发**（可不经会话；单批一次到位） |
| 生产 | 验证槽 + 标准槽并存 | Pipeline 编排**何时开会话**；**人工细节**均在会话内以**发布会话动作**逐步执行 |

### 1.3 三层模型：Pipeline 编排 × 发布会话 × 原子动作（**核心设计原则**）

```text
┌─────────────────────────────────────────────────────────────┐
│  Pipeline / Blueprint（只编排宏观流程）                        │
│  · 先预发 → 再开会话 → 等待会话完成 → 下一应用 …              │
│  · 步骤执行到「发布会话」节点时 【阻塞等待】 直到用户办结会话    │
└───────────────────────────┬─────────────────────────────────┘
                            │ 创建 / 等待
                            ▼
┌─────────────────────────────────────────────────────────────┐
│  ReleaseSession（发布会话 — 人工介入工作区）                   │
│  · 蓝绿：扩容 idle 槽 → 用户验证 → 切流 → 缩旧槽 …            │
│  · 灰度/金丝雀：调权、晋升下一步 …（均在会话内由用户触发）       │
│  · 容量分批 +N/-N、VM 逐台下一批 …（发布会话动作，可多次执行）   │
│  · 不自动跑完全流程；暴露「当前可执行动作」供用户操作           │
│  · 用户「完成会话」→ Pipeline 才继续                           │
└───────────────────────────┬─────────────────────────────────┘
                            │ 每次操作落审计
                            ▼
┌──────────────────────┐  ┌──────────────────────┐
│ ServiceDeploy（原子） │  │ TrafficOp（原子）     │
│ 单 unit、单次 Pipeline│  │ 单 lane 切流/调权     │
└──────────────────────┘  └──────────────────────┘
```

| 层 | 管什么 | **不管什么** |
|----|--------|----------------|
| **Pipeline** | 阶段顺序；**何时创建发布会话**；**等待 `session.completed`** 后续步 | 蓝绿第几步、切流按钮、金丝雀权重数值；**分批扩缩、逐台下一批** |
| **ReleaseSession** | 会话类型、**发布会话动作**（可多次）、人工推进、办结；关联 `blueprint_run_id` | 自动串联预发→生产全链路；不替代 Pipeline 排期 |
| **ServiceDeploy** | 对**一个** unit **一次**容量/版本变更（rolling 等）；由会话动作或直发创建 | 跨 unit；不内嵌「四阶段自动状态机」；**不**承载会话级分批编排 |
| **TrafficOp** | 对 **lane** **一次**切流/调权/白名单 | 发布会话是否该结束；审批人 |

**与「编排上移」的关系（定稿）**

- **编排上移** = 宏观流程在 Pipeline，**不在** ServiceDeploy 里自动跑完蓝绿/金丝雀全流程。  
- **人工介入在会话内** = 蓝绿切流、灰度放量、验证确认、**容量分批、VM 逐台推进**等 **在 ReleaseSession 里由用户触发**（**发布会话动作**），不是 Pipeline 逐步代调每个 API。  
- **Pipeline 阻塞点** = 流水线执行到「发布会话」步骤 → 创建 `ReleaseSession` → 状态 `awaiting_user` → **Pipeline 挂起** → 用户于会话内完成操作并 **办结会话** → Pipeline 收到完成信号后继续。

**发布会话动作（Release Session Action）— 人工细节统一入口（定稿）**

凡需**人工判断、人工推进、可暂停、可分批**的操作，**一律**通过 `POST /release_session/{id}/action` 触发，产品/API 统一称为 **发布会话动作**（`SESSION_ACTION`）。

- **同一会话可执行多次动作**；每次动作落审计子记录（`ServiceDeploy` / `TrafficOp` / 会话 `progress` 更新）。  
- Pipeline **只**负责 `release_session.open` 与等待 `complete`；**不负责**代用户点「下一批」「下一台」「切流」「放量」等细节。  
- **容量轴分批**（+N/-N 分多批）、**VM 逐台**（sequential 下一批）与 **流量轴**（切流/调权）**同级**：都是会话内的发布会话动作，不是 Pipeline 步骤。

| 人工细节 | 发布会话动作（可多次） | 产生的子记录 |
|----------|----------------------|--------------|
| 扩容新色 +N（可分批） | `deploy.roll`（指定 `batch_size` / `target_replicas`） | ServiceDeploy ×N |
| 缩旧色 -N（可分批） | `deploy.roll`（缩容参数） | ServiceDeploy ×N |
| VM 逐台 / sequential 下一批 | `deploy.continue_batch` | 同条 ServiceDeploy 的 `advance` |
| 蓝绿切流 | `switch_traffic` | TrafficOp |
| 金丝雀/灰度放量 | `promote_weight` | TrafficOp ×N |
| 人工验证闸门 | `ack_verify` | progress |

**Pipeline ↔ 会话握手（定稿）**

```text
Pipeline 步骤: release_session.open
  → POST /release_session { session_type, lane_id, blueprint_run_id, ... }
  → 返回 session_id；Pipeline 标记 awaiting_session（挂起）

用户在「发布会话」UI:
  → session.action/deploy.roll          （子 ServiceDeploy；可多次 = 分批扩缩）
  → session.action/deploy.continue_batch（sequential 下一批 / VM 逐台）
  → session.action/switch_traffic       （TrafficOp，蓝绿）
  → session.action/promote_weight       （TrafficOp，金丝雀/灰度）
  → … 人工验证、暂停、重试 …

用户或策略办结:
  → POST /release_session/{id}/complete
  → session.status = completed
  → 回调 Pipeline / Blueprint → 后续步骤继续
```

**会话类型 `session_type`（catalog）**

| 类型 | 会话内典型人工动作（非自动） | 关联 DeployUnit 形态 |
|------|---------------------------|----------------------|
| `direct` | 单次或多次 `deploy.roll`（含分批），可选确认后办结 | `single` |
| `blue_green` | 对侧 +N → 观察 →（异常：对侧 -N）/（正常：主版本 -N）循环至主版本 0 | `blue_green` lane（双集群 + 共用 LB） |
| `canary` | `canary` 验证槽升版 → **promote_weight** 渐进 → `stable` 主版本池升版 → 缩 `canary` | `multi_slot` lane（`stable` + `canary`） |
| `slot_rollout` | 另一对等槽升版（整版）→ **promote_weight** 0%→100% → 旧槽缩 0 | `multi_slot` lane（`slot_a` + `slot_b`，对等可交替） |
| `gray` | 临时灰度验证槽 + 白名单（不切主流量）→ 同一会话进入正式方式再切流 | 发布**阶段**的灰度白名单验证载体，临时、可能回收 |
| `sequential` | VM 逐台：`deploy.roll` + 多次 `deploy.continue_batch` → complete | `single` / VM |

**禁止**

- Pipeline **逐步代用户** 调 `switch` / `promote` / `continue_batch` / 分批 `deploy.roll`（那是把编排又塞回流水线细节）。  
- ServiceDeploy **内置**自动四阶段 Controller（无人值守跑完蓝绿）。  
- 会话未 `complete` 时 Pipeline **静默继续**下一步。

### 1.4 三域正交（载体 / 动作 / 流量）

```text
载体（DeployUnit）        长期：跑在哪、什么槽位角色
动作（ReleaseSession）     一次发布会话：人工推进；**多次发布会话动作**
子动作（ServiceDeploy）    会话内对【单个 unit】一次容量/版本变更（单批原子）
子动作（TrafficOp）        会话内对【lane】一次切流/调权
```

**禁止混用：**

| 字段 | 层级 | 含义 |
|------|------|------|
| `platform` + `kind` | 载体拓扑 | k8s deployment、vm blue_green… |
| `capacity_class` + `release_shape` + `slot_role` | 发布档案 | 标准/验证、蓝绿槽、泳道内角色 |
| `ServiceDeploy.strategy` | 一次**原子**动作 | rolling / recreate / sequential / custom（**非**跨阶段编排器） |
| `kind=blue_green`（VM） | 载体拓扑 | 双主机组骨架 ≠ 一次切流策略 |

### 1.5 容量轴 vs 流量轴

| 轴 | 操作 | 渐进？ | 执行者 | 本期 |
|----|------|--------|--------|------|
| **容量轴** | 副本/实例 +N、-N | 可分批、可暂停 | **ReleaseSession**（**发布会话动作**：多次 `deploy.roll` / `deploy.continue_batch`） | **落地**（直发单批 P0；分批 P1 会话） |
| **流量轴** | 切换活跃槽、调权重 | 蓝绿：**由就绪副本自动推权重**；canary **人控渐进**；灰度离散切流 | **ReleaseSession** + traffic 自动同步 / `promote_weight` / `switch_traffic` | **P1 账本 + APISIX** |

> **容量轴与流量轴在会话内同级**：均需人工推进时，**不**由 Pipeline 代执行分批或逐台；Pipeline 只等待会话 `complete`。

蓝绿分批（**副本驱动自动权重**，详见 [release_session/BLUE_GREEN_CAPACITY_TRAFFIC.md](./release_session/BLUE_GREEN_CAPACITY_TRAFFIC.md)）：

会话详情页现场态统一走 `sync_live`（自动轮询 +「立即同步」兜底）；分层见 [release_session/README.md](./release_session/README.md)「现场同步模型」。

```text
每批循环（人定 N，如 N=2）：
  ① expand_new     对侧集群 +N（新版本）           ← deploy.roll + target_replicas
  ② auto_weight    Ready 后按就绪占比写网关权重     ← 平台自动 SetWeights（用户不手填%）
  ③ observe        观察入口与业务指标
  ④a rollback     异常：对侧 -N                     ← 自动调权
  ④b shrink_old   正常：主版本集群 -N（可攒批一次缩）← 自动调权；禁止扩旧侧
直至主版本实例数为 0 → ack_verify → complete
```

**示例**：主版本 10 Ready → 对侧 +1 Ready → 网关约 9%/91% → 观察 → 主侧 -1 → … → 主侧 0、对侧全量。

> 两集群挂**共用 LB（同一 Upstream）**；**流量比例 = f(Ready 副本)**，由平台在 Ready 变化后写入，不要求用户逐步 `switch_traffic`。`switch_traffic` 仅作纠偏逃生口。禁在新侧 Ready=0 时缩满载旧侧。

### 1.6 术语表

产品文案与模型字段一一对应，**禁止混用口语「灰度」**：

| 术语 | 模型表达 | 含义 | UI 建议文案 |
|------|----------|------|-------------|
| **预发** | 会话阶段 `pre` + 单元 `pre_release` | 全量副本、不接**主流量**。南北向独立 Host；东西向本阶段 chain_tag。不是主轴 `type=pre` 环境，也不是 Program 工作台 | 预发 |
| **全链路工作台** | `ReleaseProgram` | 正式阶段多服务并进、入口白名单、再切全量 | 全链路 |
| **全链路染色** | `release_tag` / 预发 `chain_tag_pre` | 注册 metadata + 透传 + 按标选实例 | 染色 |
| **灰度白名单验证（阶段）** | 会话 `release_phase=gray` + 单元 `release_shape=gray` | 临时验证槽 + 网关白名单。已生效且槽可达才进入。完成灰度后只删规则；验证槽临时、**可能回收**。不切主流量。`session_type` 仍是正式方式，开会话时就按正式槽档案写入 | 灰度白名单验证 |
| **金丝雀放量** | `ReleaseSession(canary)` + `promote_weight` | 两槽**不对等**：`stable`（主版本池）+ `canary`（验证槽）；权重渐进，收尾升 stable、缩 canary | 金丝雀发布 |
| **灰度滚动** | `ReleaseSession(slot_rollout)` + `promote_weight` | 两槽**对等、可交替**：`slot_a`/`slot_b`；另一槽先起完整新版本，权重 0%→100%，旧槽缩到 0。**最终发布状态** | 灰度滚动 |
| **蓝绿分批** | `ReleaseSession(blue_green)` + 分批扩缩 + **Ready 驱动自动权重** | 人控每批 N；平台按就绪副本写网关；禁扩旧侧 | 蓝绿分批 |
| **暗启动** | 会话内仅完成 expand，未 `switch_traffic` | 已扩容未接主流量 | 扩容验证 |
| **泳道** | `lane_id` | 同一服务+环境下，多 DeployUnit 的逻辑分组 | 发布泳道 |
| **槽位** | `slot_role` | 泳道内**逻辑角色**，lane 内唯一。语义化：`stable`/`canary`（金丝雀，不对等）、`slot_a`/`slot_b`（灰度滚动，对等）、`blue`/`green`（蓝绿）、`pre_release`/`gray`（阶段验证） | 槽位 |
| **发布会话** | `ReleaseSession` | 人工介入工作区；**发布会话动作**可多次；办结后 Pipeline 继续 | 发布会话 |
| **发布会话动作** | `SESSION_ACTION` | 会话内用户触发的单步操作（扩缩批、逐台、切流、调权…） | 发布动作 |
| **部署记录** | `ServiceDeploy` | 发布会话动作或直发时，**一次单批原子**部署审计 | 部署记录 |
| **载体拓扑** | `platform` + `kind` | 基础设施如何承载（K8s Deployment、VM 双组…） | 运行形态 |
| **发布档案** | `capacity_class` + `release_shape` + `slot_role` | 该单元在发布体系中的角色 | 发布类型 |

**口语「灰度发布」映射规则（按三条正交轴判断）：**

发布体系有三条**互相正交**的轴，最容易混的是两个「灰度」，命名必须带全称：

1. **发布阶段 `release_phase`**：`pre`（预发）→ `gray` → `formal`（正式）。阶段里的部署都是**验证性**的（预发槽、灰度白名单验证槽），临时、可能回收、不接主流量。
2. **发布形态 `release_shape`**：泳道内槽位结构。`standard`：`single`/`blue_green`/`multi_slot`；`validation`：`pre_release`/`gray`。
3. **正式方式 `session_type`**：正式阶段用什么方法发，**也是部署最终状态**：`direct`/`sequential`/`blue_green`/`canary`/`slot_rollout`。

- **灰度白名单验证**（阶段/形态 `gray`，界面「灰度白名单验证」）：打**已初始化的持久灰度槽**，不在会话里再建临时槽。会话写白名单；规则已生效且灰度槽可达后才验证。完成灰度、取消或失败只撤规则。不切主流量。见 [gateway/DESIGN.md](./gateway/DESIGN.md) §9。
- **灰度滚动**（正式方式 `slot_rollout`，界面「灰度滚动」）：A/B **对等**双槽交替，另一槽先起完整新版本，权重 0%→100%，旧槽缩到 0。**真切主流量、是最终发布状态**。
- **金丝雀**（正式方式 `canary`）：`stable`（主版本池）+ `canary`（验证槽），两槽**不对等**，少部分流量抽检后升 stable、权重回 0%。
- **预发阶段**打本环境 `pre_release` 槽，直发；主流量不切。人走独立 Host（§4.6.11.2）；多服务调用链走阶段染色（§4.6.11.3），不是正式全链路工作台。
- **不要**把「灰度白名单验证（阶段）」与「灰度滚动 / 金丝雀（正式方式）」混为同一流程。禁止只写「灰度」。

**`blue_green` 形态 vs `multi_slot` 形态选型：**

| 选型 | 槽位 | 流量模式 | 典型场景 |
|------|------|----------|----------|
| `blue_green` | 固定 2 集群，对等 | 共用 LB；**副本驱动自动权重**（人控 +N/-N） | 网关、网络前置、四层/七层代理 |
| `multi_slot` + `canary` | `stable` + `canary`，**不对等** | 权重渐进（人控 %）：`canary=w%`、`stable=100-w%` | 小流量抽检 → 升主版本池 → 收回 |
| `multi_slot` + `slot_rollout` | `slot_a`/`slot_b`（可续 `slot_c`…），**对等可交替** | 权重渐进（人控 %）：候选槽 = `w%`（由 `deploy.roll` 落槽决定），另一槽 = 余量 | 整版新版本先起 → 0%→100% → 旧槽退场 |

> **`multi_slot` 两种正式方式**：`canary`（金丝雀，`stable`+`canary`）与 `slot_rollout`（灰度滚动，`slot_a`+`slot_b`）。槽位角色语义化后，lane 用哪套角色即确定用哪种方式，**不再靠猜**。档案未声明时默认 `slot_rollout`（灰度滚动），因「整版先起再接量」比金丝雀更稳。
> `release_shape=blue_green` 描述双槽载体；蓝绿**默认**由平台按 Ready 同步 Upstream 权重，见 [release_session/BLUE_GREEN_CAPACITY_TRAFFIC.md](./release_session/BLUE_GREEN_CAPACITY_TRAFFIC.md)。`switch_traffic` 仅为纠偏/逃生，不是每批必点。

> `slot_role` 命名规约：**语义化、lane 内唯一**。金丝雀用 `stable` / `canary`（不对等）；灰度滚动用 `slot_a` / `slot_b`（可扩展 `slot_c`…，对等）；蓝绿用 `blue` / `green`；阶段验证用 `pre_release` / `gray`。**lane 内角色集合必须与 `intended_session_type` 自洽**，否则 `lane_incomplete`。

### 1.7 范围外（本期及近端不做）

以下能力**不归 mdeploy 发布中心**，避免 scope 膨胀；需要时在文档或 Pipeline 层对接：

| 能力 | 归属建议 |
|------|----------|
| 影子流量 / 流量镜像 | Service Mesh / 可观测性平台 |
| Feature Flag / 动态开关 | 独立特性开关系统或配置中心 |
| 基于指标/SLO 的自动晋升或自动回滚 | P3+ 与 Traffic + 告警联动；本期仅人工 `Advance` |
| 数据库 Schema 迁移闸门 | Pipeline 步骤；mdeploy 只消费「迁移完成」信号 |
| 全链路压测环境编排 | 可归 `validation` 槽，编排逻辑在 Pipeline |
| Ingress Controller / Mesh 写操作 | Traffic Adapter（P3），本期不实现 |
| 多区域主动-主动流量调度 | `lane_id` 可扩展；区域级编排另立专题 |
| **生产发布路径编排** | **Flow Pipeline / Blueprint**（§1.3）；mdeploy 只暴露原子能力 |
| **ServiceDeploy 内嵌自动多阶段状态机** | 无人值守跑完蓝绿；改由 ReleaseSession + **发布会话动作** |
| **Pipeline 代执行分批扩缩 / VM 逐台下一批** | 改由会话内 `deploy.roll` / `deploy.continue_batch` |

### 1.8 产品命名（定稿）

避免「部署配置」一词多义，产品文案与 Tab 命名约定如下：

| 代码 / 包 | 产品名 | 说明 |
|-----------|--------|------|
| `deploy_unit` | **部署单元** | 长期载体；创建向导「创建部署单元」 |
| `deploy_config` | **应用配置** | 配置块、关联、发布与回滚；详情 Tab「应用配置」 |
| `deploy_spec` / `workload_spec` | **部署配置** / **运行规格** | 副本、CPU/内存、暴露与投放参数；详情 Tab **`workload`**，见 [DEPLOY_CONFIG_UI.md](./deploy_unit/DEPLOY_CONFIG_UI.md) |
| `service_instance` | **运行实例** | Pod/VM 等运行成员 |
| `service_deploy` | **部署记录** | 单次发布动作审计 |

> **DeployConfig** 为历史组合根表名（1:1 惰性创建），产品面统一称 **应用配置**，不再称「部署配置」。

---

## 2. 总体架构

```text
                    flow.AppService
                           │
              cmdb.Environment / FacilityPool
                           │
         ┌─────────────────┴─────────────────┐
         ▼                                   ▼
   ReleaseLane（逻辑，lane_id）          deploy_control
         │                              Evaluate 门禁
         ▼                                   │
   DeployUnit × N ──1:1── DeployConfig       │
         │                                   │
         ├── ServiceInstance（运行成员）       │
         │                                   ▼
         └── ReleaseSession（发布会话）◄── Pipeline 等待办结
                    │
                    ├── ServiceDeploy（原子部署，可多条）
                    ├── TrafficOp（原子流量，可多条）
                    └── flow.Pipeline（单次 deploy 的执行）
```

### 2.1 包职责

| 包 | 对象 | 设计章节 |
|----|------|----------|
| `deploy_unit` | DeployUnit、发布档案 | §3 |
| `release_session`（P1） | ReleaseSession、会话动作 | §4.1 |
| `service_deploy` | ServiceDeploy（原子） | §4.2 |
| `traffic`（P1 账本 / P3 执行） | TrafficOp | §5 |
| `deploy_config` | **应用配置**（配置块、发布版本） | [deploy_config/DESIGN.md](./deploy_config/DESIGN.md) |
| 部署配置 UI | 运行面概览 + 平台专属编辑 | [deploy_unit/DEPLOY_CONFIG_UI.md](./deploy_unit/DEPLOY_CONFIG_UI.md) |
| `service_instance` | Pod/VM 成员 | READMD §6 |
| `deploy_control` | 窗口、策略白名单 | [deploy_control/README.md](./deploy_control/README.md) |
| `gateway` | 网关管理视图 | [gateway/DESIGN.md](./gateway/DESIGN.md) |

平台客户端与清单校验不放本目录，见 [`server/pkg`](../pkg/README.md)（`kube` / `vm` / `aws` / `apisix`）。网关 **登记** 在 cmdb Facility（`kind=gateway`），与 K8s 同级。

---

## 3. 部署单元（DeployUnit）

### 3.1 定义

`AppService × Environment × Platform/Kind` 的**长期管理对象**，承载期望态（制品、副本、暴露声明）与**发布档案**。

表：`mdeploy_deploy_units`

**两套唯一键（正交，不可混为一谈）：**

| 键 | 字段 | 用途 |
|----|------|------|
| **载体唯一键** | `(namespace, service_id, environment_id, platform, kind, name)` | 入库、列表、与 CMDB/设施绑定 |
| **发布槽位键** | `(namespace, service_id, environment_id, lane_id, slot_role)` | 泳道内槽位身份；`lane_id` 非空时生效 |

**命名约定（P0 定稿）：**

- 多槽场景下，**`name` 必须区分槽位**，推荐 `{service_slug}-{slot_role}`，例如 `order-api-blue`、`order-api-green`。  
- **`slot_role` 是发布语义主键**；`name` 为人类可读展示名，二者通过创建向导一并生成。  
- 单槽 `single`：`name` 可与服务 slug 相同（如 `order-api`），`slot_role=stable`，`lane_id` 为空。

**载体 `kind` vs 发布 `release_shape`（组合规则）：**

| 场景 | 推荐 `platform/kind` | 推荐 `release_shape` | 说明 |
|------|---------------------|----------------------|------|
| K8s 蓝绿 | `k8s/deployment` × 2 单元 | `blue_green` | 两 Deployment，通过 Service/LB 切流 |
| VM 蓝绿（双机组） | `vm/blue_green` 或 `vm/instance_group` × 2 | `blue_green` | `kind=blue_green` 是 VM **双组骨架**，≠ 一次切流策略 |
| K8s 金丝雀 | `k8s/deployment` × 2 单元 | `multi_slot` + `intended_session_type=canary` | 两槽 `stable` + `canary`（不对等） |
| K8s 灰度滚动 | `k8s/deployment` × 2 单元 | `multi_slot` + `intended_session_type=slot_rollout` | 两槽 `slot_a` + `slot_b`（对等可交替） |
| 测试直发 | `k8s/deployment` | `single` | 单槽滚动 |
| 有状态 | `k8s/statefulset` | `single` | 一般**不用**蓝绿；用 `rolling`，有序由 K8s 保证 |
| 无服务器 | `aws/lambda` 等 | `single` | 无槽位/会话，一次发布即替换版本（载体特例） |

> **禁止**：`release_shape=blue_green` 且 `kind=blue_green` 表达同一语义——前者是发布档案，后者是 VM 拓扑；可组合使用，但含义不同（见 §1.3）。

### 3.2 载体字段（已有，不变）

| 维度 | 字段 | 说明 |
|------|------|------|
| 身份 | `namespace`, `app_id`, `service_id`, `environment_id`, `env_name`, `name` | |
| 拓扑 | `platform`, `kind`, `instance_model` | k8s/vm/aws + deployment/blue_green… |
| 投放 | `target` | `facility_ref`, `facility_pool`, `k8s_namespace`, `host_group_id`… |
| 期望态 | `workload_spec`, `exposure`, `deploy_spec_id`, `spec_profile` | |
| 生命周期 | `status`, `phase`, `ready_replicas`… | 管理态 vs 运行态 |

### 3.3 发布档案（Release Profile，P0 落地）

在 `CreateDeployUnitSpec` 扩展：

| 字段 | 类型 | 说明 |
|------|------|------|
| `lane_id` | string | 发布泳道 ID；`single` 可空 |
| `capacity_class` | enum | `standard` / `validation` |
| `release_shape` | enum | 见 §3.4 |
| `slot_role` | enum | 泳道内槽位角色 |
| `traffic_binding` | JSON | 流量绑定**记账**（§5.2），本期不驱动切流 |

**默认值**：未填 → `standard` + `single` + `stable`。

### 3.4 容量大类与发布形态

**容量大类 `capacity_class`**

| 值 | 中文 | 接公网主流量 |
|----|------|--------------|
| `standard` | 标准集群 | 是 |
| `validation` | 验证集群 | 否或极受限 |

**发布形态 `release_shape`**

| capacity_class | release_shape | 中文 | 槽位数 |
|----------------|---------------|------|--------|
| standard | `single` | 单版本 | 1 |
| standard | `blue_green` | 蓝绿双版本 | 2（对等） |
| standard | `multi_slot` | 多槽多版本（金丝雀 / 灰度滚动） | 2（可扩展 ≥2） |
| validation | `pre_release` | 预发验证 | 1 |
| validation | `gray` | 灰度白名单验证槽 | 1 |

**槽位 `slot_role`（lane 内唯一、语义化）**

| release_shape | 允许 slot_role | 语义 |
|---------------|----------------|------|
| `single` | `stable` | 单槽直发 |
| `blue_green` | `blue`, `green` | 对等双集群 |
| `multi_slot` + `canary` | `stable`, `canary` | 主版本池 / 金丝雀验证槽（**不对等**） |
| `multi_slot` + `slot_rollout` | `slot_a`, `slot_b`（可续 `slot_c`…） | 对等槽（**可交替**） |
| `pre_release` | `pre_release` | 预发验证槽 |
| `gray` | `gray` | 灰度白名单验证槽 |

### 3.5 发布泳道 `lane_id`

- 同一 `service_id + environment_id` 下，将多个 DeployUnit 归为一组。  
- 除 `single` 外 **必须** `lane_id`。  
- P1 可升级为 `ReleaseLane` 独立资源；P0 用字符串 ID。  
- **Day-2（已拍板）**：不把 Lane 做成第二套创建向导，也不升成用户要学的「承接面 / Serving」。双槽仍是一对部署单元；人在单元运行面看承接 / 对端 / 权重。见 [DEPLOY_DAY2_CONCEPTS.md](../../docs/DEPLOY_DAY2_CONCEPTS.md)。  
- **ID 规则（定稿）**：`{service_slug}-{environment}-{purpose}`，例如 `order-api-prod-serving`；冲突时后缀 `-2` 或短 UUID。

**Lane 内完整性（创建/更新时校验）：**

| `release_shape` | lane 内必须存在的 `slot_role` | 同一 lane 内一致字段 |
|-----------------|------------------------------|----------------------|
| `blue_green` | 恰好 `blue` + `green` 各 1 | `capacity_class`、`release_shape`、`platform`（`kind` 可同可异，通常相同） |
| `multi_slot` + `canary` | 恰好 `stable` + `canary` 各 1（**不对等**） | `capacity_class`、`release_shape`、`platform`、`intended_session_type` |
| `multi_slot` + `slot_rollout` | 恰好 `slot_a` + `slot_b`（可续 `slot_c`…，**对等可交替**） | 同上 |
| `pre_release` / `gray`（持久） | **分 lane**：预发 1 槽独占验证泳道（独立 Host 入口）；灰度 1 槽不与预发共 lane（灰度走正式入口白名单） | `capacity_class=validation` |

- 禁止同一 lane 内重复 `slot_role`。  
- 禁止 `blue_green` lane 只有单槽（创建向导应**成对创建**）。  
- 各槽位 **应用配置（DeployConfig）独立**（1:1）；蓝绿两槽可关联相同公共配置块，私有块按槽维护。

**示例（生产）**

```text
order-api @ prod
├── lane: order-api-prod-pre          预发槽；网关 Route Host=pre.shop.xxx.com
├── lane: order-api-prod-gray         灰度槽；不单独占公网 Host，走 serving 白名单
└── lane: order-api-prod-serving
      ├── unit: order-api-blue        (standard/blue_green, is_active=true)
      └── unit: order-api-green       (standard/blue_green, is_active=false)
```

### 3.6 校验规则

- `ValidateReleaseProfile`：大类 × 形态 × 槽位合法组合。  
- 非 `single` 必须 `lane_id`。  
- **Lane 完整性**：见 §3.5 表（`blue_green` 成对、`slot_role` 不重复）。  
- `ApplyReleaseDefaults` + `DefaultTrafficBinding`（见 §5.2）。

### 3.7 API（规划）

- `GET /deploy_unit/catalog` 增加：`capacity_classes`, `release_shapes`, `slot_roles`, `traffic_providers`  
- 列表筛选：`lane_id`, `capacity_class`, `release_shape`, `slot_role`

### 3.8 代码索引（已落地）

| 文件 | 内容 |
|------|------|
| `deploy_unit/release_enum.go` | 枚举 |
| `deploy_unit/release_model.go` | `TrafficBinding` |
| `deploy_unit/release_validate.go` | 校验与默认 |
| `deploy_unit/model.go` | 发布档案字段 + Describe `lane_integrity` |
| `deploy_unit/lane_integrity.go` | 泳道一致性 / 完整性 |
| `deploy_unit/catalog.go` + `release_catalog.go` | catalog 选项 |
| `deploy_unit/impl` | Create/Update 挂钩；Describe 附完整性提示 |
| 前端创建向导 | `DeployUnitCreate*` / Form；蓝绿旧路由 redirect |

设计评审与用户视角缺口：[deploy_unit/REVIEW.md](./deploy_unit/REVIEW.md)。

### 3.9 部署单元详情 — 页面结构（定稿）

**Hero**：单元身份、`phase`。无进行中会话时：测试/允许直发 → 主按钮「快速部署」；生产或 `direct_deploy=deny` → 主按钮「看这次发布 / 去发版」，「快速部署」进更多。有会话 → 「继续发布会话」。运行时运维（重启 / 停止 / 释放 / 删除）在更多菜单，按状态机 `v-if` 显隐。

**运行面概览**（Hero 与 Tab 之间，**全 Tab 常驻**，**≤3 行**）：

| 行 | 内容 |
|----|------|
| L1 | 健康 + phase + 就绪 `ready/desired` |
| L2 | 环境 · 平台/形态 · 运行包（一行） |
| L3 | 运行状态一句 +「查看诊断」→ 弹窗（issues / conditions） |

CD 交卷（Describe 水合，不落库；权威：[AI_CD_FIRST_CLASS.md](../../docs/AI_CD_FIRST_CLASS.md) §5.4）：

- `last_release`：`outcome` = succeeded \| failed \| cancelled \| in_progress（会话状态映射；**禁止**只凭 `phase=running` 当发版成功）
- `access`：`url` / `host` / `blocker`（`not_applicable` \| `exposure_off` \| `gateway_missing`）；URL = Exposure.external_url 或环境网关 `dataplane_url` + path

Day-2 外延（同一条运行面，不新 Tab；权威：[DEPLOY_DAY2_CONCEPTS.md](../../docs/DEPLOY_DAY2_CONCEPTS.md)）：

- `traffic_binding.is_active` → 「承接流量 / 未承接」；一对槽时运行面写清「当前由 {对端名} 承接」（`lane_integrity.siblings`）
- 网关权重摘要（观测）；「网关」深链设施详情 `?tab=metrics`（含自动挑选到的设施），不在单元上点切流
- 「看这次发布」优先 `last_release.application_release_id`（发版单），否则会话 / 服务部署；列表批量水合同字段
- 「回上一版」：切片 9 单元独立页选版（直发无发版单也能进）。切片 3 把双槽赶到发版单的主入口 **废止**。权威 [DEPLOY_UNIT_ROLLBACK.md](../../docs/DEPLOY_UNIT_ROLLBACK.md)
- 部署记录「回滚」**禁止行内无对照 POST**。双槽 **有 Diff** = 本命令（适配器切流 + 换本槽快照）；**无 Diff** = 不是版本回滚（会话或补救只恢复切流）
- **调整副本**：运行面按钮；`instance_ops` `scale`；有进行中发布会话时 UI **与 API** 均禁用；封网 / 不在变更窗口时 **与重启/停止** 一并禁用（`Evaluate` `source=operate`，不过直发门禁）
- 不健康时运行面第二跳「打开未就绪实例日志」（不是 Hero 主按钮）
- 服务部署列表：健康（落库运行态推导）、最近发布、`unhealthy` 筛选；`?service_id=` / `?environment_id=` 钉在 URL（切片 7）
- 服务详情不拆维护 Tab：基础信息「各环境部署」芯片 → 单元 / 列表（M7）
- 应用配置未注入：「去发版」（配置管理页同样有）；快速部署仍是测试短路径（生产/禁止直发时收进更多，不当 Hero 主按钮）

不把名称、运行域、目标引用等字段网格铺在概览区；完整观测字段进诊断弹窗。详见 [deploy_unit/DEPLOY_CONFIG_UI.md](./deploy_unit/DEPLOY_CONFIG_UI.md) §3。

| Tab `key` | 产品名 | 内容 |
|-----------|--------|------|
| `workload` | **部署配置** | 平台专属组件：期望态（副本、镜像、资源、访问）；K8s = Deployment + Service；**双模式**可视化 / YAML |
| `config` | **应用配置** | 配置块关联、私有项、发布历史（`deploy_config`） |
| `instances` | 运行实例 | `ServiceInstance`、日志/终端、实例级运维 |
| `deploys` | 部署记录 | `ServiceDeploy` 历史；成功行「回滚到此版」进独立选版页（切片 9） |
| `events` | 操作记录 | `pipeline_events` 聚合 |

> 旧 Tab `basic`（基础信息）合并入 **`workload`（部署配置）**；URL `?tab=basic` 兼容重定向到 `workload`。

**部署配置 Tab 组件约定**：按 `platform/kind` 注册独立 View / Edit，禁止混排；校验须 K8s dry-run 通过后才可保存（见 [DEPLOY_CONFIG_UI.md](./deploy_unit/DEPLOY_CONFIG_UI.md)）。

---

## 4. 发布会话与部署动作

### 4.1 ReleaseSession（发布会话）

**定义**：一次需要**人工介入**的发布工作区。两种作用域：

1. **泳道模式**（`blue_green` / `canary` / `gray` / `sequential`）：以 `lane_id` 协调泳道内全部 DeployUnit；切流/调权在泳道级执行。  
2. **直发简易模式**（`direct` + `deploy_unit_id`）：仅协调 **1 个**部署单元，即部署单元详情页「**快速部署**」入口；与泳道作用域互斥（`deploy_unit_id` 与 `lane_id` 不可同时填）。

Pipeline 创建会话后**挂起等待**；用户在会话内执行部署动作；**办结**后 Pipeline 才继续。

**作用域（定稿）**

```text
泳道模式:
  ReleaseSession scope = (namespace, service_id, environment_id, lane_id, session_type)
  协调边界：一条泳道内全部 DeployUnit（如 blue + green）
  deploy.roll / continue_batch：作用于【单个】deploy_unit_id（可多次）
  switch_traffic / promote_weight：作用于【整条】lane

直发简易模式（快速部署）:
  ReleaseSession scope = (namespace, service_id, environment_id, deploy_unit_id, session_type=direct)
  仅 1 个 deploy_unit_id；无 lane 级切流
  部署单元页「快速部署」= CreateReleaseSession(direct, deploy_unit_id) → deploy.roll

  禁止：一个会话跨多条 lane；跨 lane 编排由 Pipeline 多段 release_session.open + 闸门完成
```

同一 `service_id + environment_id + lane_id` 同时仅允许 **1 个**活跃泳道会话。  
同一 `deploy_unit_id` 同时仅允许 **1 个**活跃直发简易会话。

表：`mdeploy_release_sessions`（P1 落地；P0 可先用 `ServiceDeploy` + `session_type` 过渡）

**办结后可见性（定稿）**：过程时间线（TrafficOp 账本 + 子部署）+ 单元快照 + 列表账本摘要。详见 [release_session/VISIBILITY.md](./release_session/VISIBILITY.md)。

**核心字段**

| 字段 | 说明 |
|------|------|
| `id` | 会话 ID |
| `session_type` | `direct` / `sequential` / `blue_green` / `canary`（金丝雀） / `slot_rollout`（灰度滚动） / `gray`（灰度白名单验证，阶段） |
| `lane_id` | 泳道模式作用域（与 `deploy_unit_id` 互斥） |
| `deploy_unit_id` | 直发简易模式：单单元快速部署（`direct`） |
| `service_id` / `environment_id` | 冗余便于列表 |
| `status` | `open` / `awaiting_user` / `completed` / `failed` / `cancelled` |
| `blueprint_run_id` | 关联 Pipeline；办结时回调续跑 |
| `pipeline_wait_token` | Pipeline 挂起句柄（与 flow 约定） |
| `artifact_*` / `config_release_no` | 会话级目标制品/配置（子动作可继承） |
| `available_actions` | 当前 UI 可展示的操作（catalog 驱动，§4.3） |
| `progress` | 会话进度摘要：当前阶段提示、最近 TrafficOp、子 deploy 列表 |

**状态机（会话级，非自动推进）**

```text
open → awaiting_user（等待用户操作）
         │
         ├── 用户执行 session.action（产生子 ServiceDeploy / TrafficOp）
         ├── 仍 awaiting_user（可多次操作）
         └── complete / cancel / fail
awaiting_user → completed  → 回调 Pipeline 继续
```

- **无**自动 `expand→verify→switch→retire` 串联；UI 根据 `available_actions` 引导，**用户点击**才触发子动作。  
- `verify` 可为纯人工确认（`POST .../ack_verify`），不绑 Pipeline。

**并发**

- 同一 `lane_id` 同时仅 **1 个** `status ∈ {open, awaiting_user}` 的会话。  
- 会话内对同一 `deploy_unit_id` 同时仅 1 条进行中的 `ServiceDeploy`。

**API（P1）**

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/release_session` | 创建；Pipeline 或人工入口 |
| GET | `/release_session/{id}` | 详情 + `available_actions` |
| POST | `/release_session/{id}/action` | 执行会话内动作（§4.3） |
| POST | `/release_session/{id}/complete` | **办结** → 回调 Pipeline |
| POST | `/release_session/{id}/cancel` | 取消会话 |

### 4.2 ServiceDeploy（原子部署记录）

**定义**：对**一个** `deploy_unit_id` 的**一次**容量/版本变更，绑定**一次** Flow Pipeline 执行。  
可由 Pipeline 直调（无会话），或由 **ReleaseSession 内** `deploy.roll` 动作创建（带 `release_session_id`）。

| 字段 | 说明 |
|------|------|
| `deploy_unit_id` | 唯一目标 unit |
| `release_session_id` | 可选；会话内创建时必填 |
| `strategy` | `rolling` / `recreate` / `sequential` / `custom` |
| `artifact_*` / `config_release_no` | 本次变更内容 |
| `deploy_source` | `direct` / `blueprint` / `breakglass` |
| `blueprint_run_id` | 直发或会话继承 |

**`ServiceDeploy.advance`**：仅 `sequential` **同一条** ServiceDeploy 内的 `continue_batch` / `sync`（**单批原子**内的进度）。  
**生产路径**：由 **`session.action` → `deploy.continue_batch`** 触发，**不由 Pipeline 直接代调**。测试/直发可 API 直调 `POST /service_deploy/{id}/advance`（P0 兼容）。  
**不**用于会话级切流/晋升（那些走 §4.3 `session.action`）。

**并发锁**：同一 `deploy_unit_id` 仅 1 条活跃 ServiceDeploy。

### 4.3 发布会话动作 `SESSION_ACTION`（人工触发）

用户在发布会话 UI 或 API 触发；每次动作产生审计子记录，**不**自动进入下一阶段。**同一会话可执行多次动作**。

| 动作 | 产生 | 适用 session_type | 说明 |
|------|------|-------------------|------|
| `deploy.roll` | 子 `ServiceDeploy` | 全部 | 对指定 `deploy_unit_id` rolling/recreate/…；**可多次** = 分批 +N/-N |
| `deploy.continue_batch` | 同条 ServiceDeploy `advance` | `sequential`、`direct`（VM 逐台） | 推进 sequential **下一批**；用户在会话内点击 |
| `deploy.config_only` | 子 `ServiceDeploy` | 全部 | 仅配置（P0） |
| `switch_traffic` | `TrafficOp` | `blue_green`, `gray` | 离散切流（蓝绿切槽；灰度白名单验证阶段在标准槽升版后切主流量） |
| `promote_weight` | `TrafficOp` | `canary`, `slot_rollout` | 调权一步；可多次直到 100% |
| `apply_whitelist` | `TrafficOp` | `gray` | 旧实现：会话内填平台头并直送灰度槽。目标模型见 gateway §9：写入规则、盖标、按标签选槽 |
| `ack_verify` | 会话 progress 更新 | `blue_green`, `canary`, `slot_rollout`, `gray` | 人工确认验证通过（纯闸门） |
| `complete` | 会话 `completed` | 全部 | 办结，Pipeline 继续 |

**容量分批 vs 逐台下一批**

| 场景 | 发布会话动作模式 | 说明 |
|------|----------------|------|
| 蓝绿 expand/retire 分多批 | 多次 `deploy.roll`（不同 `batch_size` / `target_replicas`） | 每批一条 ServiceDeploy |
| VM sequential 逐台 | 一次 `deploy.roll` + 多次 `deploy.continue_batch` | 同一 ServiceDeploy 内 advance |
| K8s rolling 单批直发 | 直调 `deploy.roll`（不经会话，测试常用） | P0 已支持 |

**蓝绿分批会话内操作顺序（UI 指引，非强制自动）**

| 推荐步骤 | 发布会话动作 | 说明 |
|----------|--------------|------|
| ① 对侧扩容 | `deploy.roll` → 对侧集群（+N，如 +2） | 本批新版本实例 |
| ② 观察验证 | `ack_verify` 或看 LB/指标 | 确认新增 N 个正常 |
| ③a 回滚本批 | `deploy.roll` → 对侧（-N） | 异常时执行；主版本不动 |
| ③b 缩减主版本 | `deploy.roll` → 主版本集群（-N） | 正常时执行 |
| ④ 循环 | 重复 ①–③ | 直至主版本 0 |
| ⑤ 办结 | `complete` | 新版本全量在对侧 |

**示例**：主版本 20 → +2 验活 → -2 得 18+2 → 再 +2 → … → 0+20。

**金丝雀会话（`stable` + `canary`，两槽不对等）（UI 指引）**

| 推荐步骤 | 发布会话动作 | 说明 |
|----------|--------------|------|
| ① 拉起金丝雀 | `deploy.roll` → `canary` 验证槽（v2，少量副本） | 容量轴 |
| ② 渐进调权 | `promote_weight` 5%→20%→…→100% | `canary=weight%`，`stable=余量` |
| ③ 观察 | `ack_verify` / 指标 | 异常：`promote_weight` 0% + `canary` 缩容 |
| ④ 主池升版 | `deploy.roll` → `stable` 主版本池（v2） | 版本对齐 |
| ⑤ 收尾 | `deploy.roll` → `canary` 缩至 0（可选） | 清空金丝雀验证槽 |
| ⑥ 办结 | `complete` | stable 全量承接 |

**权重映射（金丝雀，定稿）**：`stable=100-w%`、`canary=w%`；不依赖 `is_active`。

**灰度滚动会话（`slot_a` + `slot_b`，对等可交替）（UI 指引）**

| 推荐步骤 | 发布会话动作 | 说明 |
|----------|--------------|------|
| ① 起整版新槽 | `deploy.roll` → 另一对等槽（完整版本、全量副本） | 候选槽由落槽动态决定，**不假定 `slot_b`** |
| ② 渐进放量 | `promote_weight` 0%→N%→…→100% | 候选槽=weight%，另一槽=余量 |
| ③ 观察（可选） | `ack_verify` / 指标 | 异常：`promote_weight` 0% 收回 |
| ④ 旧槽退场 | `deploy.roll`/`deploy.scale` → 旧槽缩到 0 | 办结要求候选槽 100% |
| ⑤ 办结 | `complete` | 下一轮 A/B 对调 |

**权重映射（灰度滚动，定稿）**：候选（新）槽 = `w%`，另一槽 = `100-w%`；候选槽由会话 `deploy.roll` 落在哪一槽决定（A/B 交替），不假定 `slot_b`。

**灰度白名单验证阶段（UI 指引）**

| 推荐步骤 | 发布会话动作 | 说明 |
|----------|--------------|------|
| ⓪ 自动验证槽 | 波次进入灰度 | 克隆当前主流量槽（金丝雀泳道克隆 `stable`；灰度滚动泳道克隆 `slot_a`/`slot_b` 中的主流量槽），provision `ephemeral_gray_unit_id` |
| ① 验证槽升版 | `deploy.roll` → 临时验证槽 | 新版本。标准 A/B 槽不动 |
| ② 白名单 | 选 key、填值，保存即写入网关规则 | 已生效且临时槽入口可达后，命中才进入该槽。槽不可达则留在线上并写明原因 |
| ③ 完成灰度 | 标记删除规则 | 插件确认已删除后才能进正式。临时槽可留到会话办结或取消，确认删除后不再接流量 |

**VM 逐台会话**：`deploy.roll`（`strategy=sequential`）→ 用户多次 `deploy.continue_batch` → `complete`。

### 4.4 部署策略 `DEPLOY_STRATEGY`（仅用于 ServiceDeploy 子动作）

| 策略 | 说明 |
|------|------|
| `rolling` | 默认 |
| `recreate` | 停旧起新 |
| `sequential` | VM 逐台；批内续跑由 **`deploy.continue_batch`**（发布会话动作）触发 |
| `custom` | Pipeline 自定义 |

**废弃**：`strategy=blue_green` / `canary` 作为 ServiceDeploy 策略 — 改由 **`session_type`** + §4.3 会话动作表达。

### 4.5 StrategySpec / DeployProgress

仅描述**单条** ServiceDeploy 的 Pipeline 参数与批内进度（同第三轮 §4.4–4.5，不含 `session_phase` / `canary_weight`）。

### 4.6 直发 vs 会话

| 入口 | 场景 | Pipeline |
|------|------|----------|
| `POST /service_deploy` 无 session | 测试/简单生产单槽 | 可选不经过会话 |
| `POST /release_session` | 生产蓝绿/金丝雀/灰度 | **必须**等待 `complete` |

### 4.7 回滚

**发布回滚（产品主叙事）**：完成的会话允许回滚；中途取消须收口接流；多服务由发版单编排。权威：[RELEASE_ROLLBACK.md](../../docs/RELEASE_ROLLBACK.md)。

**维护期（单元已在跑）**：统一命令是 **部署单元版本回滚**（独立 `POST /deploy_unit/{id}/rollback`，权限 `mdeploy.deploy:rollback`，须执行审批）。目标 = 本单元 `success` 或 `rollback_success` 快照。`deploy_intent=rollback`，状态走回滚族，不得记进正向部署次数。Evaluate `source=rollback`：过窗口，不过 `direct_deploy`/published。选版对照独立页。权威：[DEPLOY_UNIT_ROLLBACK.md](../../docs/DEPLOY_UNIT_ROLLBACK.md)。观察面：[DEPLOY_STATS.md](../../docs/DEPLOY_STATS.md)。

**发布过程中（会话未办结）**：不是单元回滚命令；发版单补救成员回滚同样拒绝。取消/失败 → 先 `RestoreBaselineServing` 再关会话。

**办结后**：`completed` 可 `POST .../rollback`；`completed` **不**阻止同单元下一场正向会话。若后续成功发布已覆盖本场，旧会话 `rollback_available=false`。

| 类型 | 做法 |
|------|------|
| 账本回滚（流量在错槽、版本已对） | 会话内 `switch_traffic` / `promote_weight`；办结后走会话「回滚」或补救只切流 |
| 制品/配置回滚（有会话） | 办结后会话「回滚」内调 `RollbackDeployUnit`；进行中可 `deploy.roll` 钉旧版 |
| 取消发布会话 | `cancel`：先收回基线接流，再回收验证类资源并关会话；Pipeline 按失败/取消策略处理 |
| 办结后本服务回开场基线 | `POST /release_session/{id}/rollback` → `rolled_back` |
| 发版单多服务 | 补救编排：优先转调各会话 rollback；否则按 Diff 调单元命令（apprelease §4.8） |

- **仅配置发布（正向）**：P0，`deploy.config_only`。回滚到纯配置快照仍走单元回滚命令。  
- **紧急热修**：`breakglass` + 可 `direct` 会话或直发。回滚 **不** 用破窗豁免封网。  
- **发版单多服务**：见上表与 [RELEASE_ROLLBACK.md](../../docs/RELEASE_ROLLBACK.md)。

### 4.7.1 会话关闭 · 资源回收（唯一入口）

**规矩**：灰度白名单**规则**与灰度**验证槽**是**成对**的验证类资源，随会话活到关闭；回收只在会话关闭时发生，
唯一入口 `reclaimSessionResources`（`release_session/impl/reclaim.go`），办结 / 取消 / 失败 / 办结后回滚四路都走它，幂等。

| 资源 | 关闭动作 | 为什么 |
|---|---|---|
| 白名单规则 `gray_whitelist` | 标记删除 + 撤带标路由 | 关闭后带标请求不再进验证槽 |
| 灰度验证槽 `gray_slot` | 持久槽**缩到 0**；临时槽（`ephemeral_gray`）删除 | 释放算力但保留档案；下次 `deploy.roll` 自动拉起 |
| 网关染色 `gateway_tag` | 撤 `x-release-tag` 注入 | 不再给入口挂本场标签 |

**关闭前可见** ✓：`ReleaseSession.ReclaimPlan`（读时计算，纯函数 `BuildReclaimPlan` + `ReclaimFacts`）
给前端逐条渲染"撤什么 / 缩什么 / 删什么"，文案由**后端下发**（前端不维护枚举映射）。
回收失败不阻断关闭，写 `progress.BlockReason` 供重试。

**曾经的错（勿回归）**：旧逻辑在灰度阶段做完就删规则（`holdGrayUntilRuleDeleted`）却留着槽跑 ⇒
「规则没了、算力还在占」。也不在发版单打开下一阶段时提前撤规则（已移除 `releaseFinishedGraySlots` 调用）。
阶段推进 `pre → gray → formal` **不再**动白名单、**不再**缩槽。

**边界**：预发验证槽归属发版单（同环境多会话共用，不在会话关闭时收）；正式流量槽归各自发布方式。
详见 [release_session/README.md](./release_session/README.md#会话关闭--资源回收统一入口)。

### 4.8 API 汇总

见 §4.1、§4.2；TrafficOp 路径见 §5.5。  
Catalog：`session_types`, `session_actions`, `strategies`, `traffic_ops`。

### 4.9 代码现状与迁移

| 现状 | 目标态 |
|------|--------|
| `strategy=blue_green/canary` 绑在 ServiceDeploy | 迁到 `ReleaseSession` + `session.action` |
| `advanceBlueGreenSwitch` / `advanceCanaryStep` | 迁到 `POST /release_session/{id}/action` |
| 无 `ReleaseSession` 表 | **P1** 新增；P0 可先直发 `rolling` |
| 单 unit rolling | P0 保留 |

---

## 5. 流量控制（Traffic）

> **账本与会话：已定稿（本节）。**  
> **P3 执行面：独立 APISIX + Admin API，已实施（A–F）** → [traffic/DESIGN.md](./traffic/DESIGN.md)  
> 网关设施与管理视图 → [gateway/DESIGN.md](./gateway/DESIGN.md)  
> 客户端：[`server/pkg/apisix`](../pkg/apisix/README.md)（已接线 traffic Adapter + gateway 只读总览）。

### 5.1 定义

**流量控制**回答：在多个并存槽位/版本之间，**请求如何路由**。

与部署动作分离：

- 部署动作改**容量**（有多少副本跑新版本）。  
- 流量控制改**路由**（有多少请求打到新版本）。

### 5.2 单元侧记账：`traffic_binding`（P0 随 DeployUnit 落地）

```go
type TrafficBinding struct {
    Provider   TRAFFIC_PROVIDER  // lb | ingress | mesh | manual
    BackendRef string            // LB pool / listener / backend 资源 ID
    IsActive   bool              // 仅 blue_green：是否为当前「主流量」离散主槽
    Policy     *TrafficPolicy    // 仅 validation/gray 验证槽：白名单规则（P3 消费）
}

type TrafficPolicy struct {
    Uids          []string
    Accounts      []string
    Headers       map[string]string
    WeightPercent int   // 勿用于生产 canary；见下方语义说明
}
```

**字段语义（边界定稿）**

| 字段 | 适用场景 | 不适用 |
|------|----------|--------|
| `is_active` | **`release_shape=blue_green` 离散主槽**（恰好一 true、一 false） | `multi_slot` 金丝雀/灰度滚动（多槽同时接流） |
| `Policy`（白名单） | 旧字段。生效名单在网关规则清单（gateway §9） | 生产 serving 泳道调权 |
| 生产金丝雀/灰度滚动权重 | `promote_weight` → lane 级 `BuildWeightSplit`（见下） | `DeployUnit.Policy.WeightPercent`；`is_active` |

**`promote_weight` 槽位映射（按语义角色，P2 定稿）**

- **金丝雀**（泳道内 `multi_slot` + `stable` + `canary`，均 `standard`）：  
  - `canary`（验证槽）= `weightPercent`  
  - `stable`（主版本池）= `100 - weightPercent`  
- **灰度滚动**（泳道内 `multi_slot` + `slot_a`/`slot_b` 这类对等槽，均 `standard`）：  
  - 候选（新）槽 = `weightPercent`（候选槽由会话 `deploy.roll` 落在哪一槽决定，**不假定 `slot_b`**）  
  - 另一槽 = `100 - weightPercent`  
- 不依赖 `traffic_binding.is_active`（与蓝绿分批离散主槽区分）。  
- 回滚：`promote_weight` 0%（金丝雀）+ 缩验证槽；灰度滚动 `promote_weight` 0% 收回。

**默认 provider 与 `is_active`**（与 `DefaultTrafficBinding` 一致；serving 默认 **apisix**）

| 场景 | provider | is_active |
|------|----------|-----------|
| standard / single / stable | `apisix` | true |
| standard / blue_green / blue | `apisix` | true（**初始活跃槽，定稿默认 blue**） |
| standard / blue_green / green | `apisix` | false |
| standard / multi_slot / slot_a… | `apisix` | **不设主槽语义**（默认全 false；权重在 Session promote） |
| validation / pre_release | `apisix` | true（只接**预发 Route**，不是正式 serving） |
| validation / gray | `apisix` | false（按本场标签进入；白名单规则在网关清单，不在槽的 `Policy` 里） |

### 5.3 规划实体：`TrafficRoute`（P3，本文仅定义）

```go
// 包：traffic（规划）
type TrafficRoute struct {
    Id            string
    LaneId        string
    ServiceId     string
    EnvironmentId string
    Provider      TRAFFIC_PROVIDER
    GatewayRef    string           // 统一入口：LB VIP / Ingress / Mesh VS
    Rules         []TrafficRule    // 优先级有序
    DesiredState  TrafficSplit     // 各 slot_role → weight 或 whitelist
    ObservedState TrafficSplit     // Adapter 回写
    Revision      int64
}

type TrafficRule struct {
    Match   TrafficPolicy          // 命中条件
    Target  SLOT_ROLE              // 转发到哪个槽位
    Weight  int                    // 可选，与 Match 组合
}
```

### 5.4 Traffic Adapter 接口（规划）

```go
type TrafficAdapter interface {
    // 蓝绿离散切流：将 active 从 source 切到 target
    SwitchBlueGreen(ctx, route TrafficRoute, from, to SLOT_ROLE) error
    // 金丝雀/多槽：设置权重
    SetWeights(ctx, route TrafficRoute, split TrafficSplit) error
    // 灰度：应用白名单规则
    ApplyWhitelist(ctx, route TrafficRoute, policy TrafficPolicy) error
    // 观测当前后端状态
    Observe(ctx, route TrafficRoute) (TrafficSplit, error)
}
```

**默认实现**：`provider=lb` → CMDB/LB API 切换 backend pool。

### 5.5 TrafficOp 与发布会话

切流/调权 **在发布会话内由用户触发**（`session.action` → `switch_traffic` / `promote_weight`），产生 `TrafficOp` 审计记录；**不由 Pipeline 逐步代调**。

```text
POST /release_session/{id}/action { action: switch_traffic, to_slot_role: green }
  1. 校验会话 status=awaiting_user、session_type=blue_green|gray
  2. TrafficAdapter（Admin API / Webhook）Ensure + PATCH
  3. 成功后更新 lane 内 DeployUnit.traffic_binding.is_active（账本）并写 TrafficOp
  4. 刷新 session.available_actions
```

独立 `POST /traffic/switch` 仍保留（直调/Debug）；生产路径推荐经 **ReleaseSession**。

**本期**：步骤 2 执行面成功后，再更新账本 `is_active` 并写 TrafficOp（见 [traffic/DESIGN.md](./traffic/DESIGN.md) §6.3）。  
历史兼容：`backend_ref=https://...` 仍可作为 webhook URL（读时打 warning）；APISIX 节点请填 `host:port`。

### 5.6 不做的（流量包）

- 不实现具体云厂商 LB SDK  
- 不做 Ingress Controller 写操作  
- 不做 Service Mesh VirtualService 下发  
- 不做自动权重爬坡（Pipeline 循环调用 `traffic.set_weight` + 外部指标，P3+）

---

## 6. 生产发布路径

### 6.1 编排边界（定稿）

**Pipeline 只编排宏观流程**；遇到需要人工蓝绿/灰度/金丝雀时，创建 **ReleaseSession** 并 **挂起等待办结**。

```text
Pipeline 模板示例
  Step A: release_session.open { type: direct }     → deploy.roll → complete（可全自动）
  Step B: [闸门] 集成测试
  Step C: release_session.open { type: blue_green, lane_id }
          → Pipeline 【阻塞】awaiting_session
          → 用户在会话 UI：扩 idle → 验证 → 切流 → 缩旧 → complete
          → Pipeline 继续
  Step D: release_session.open { type: canary, lane_id }
          → 用户多次 promote_weight → complete
```

- Pipeline **不**在 Step C 内逐步调用 switch/promote API。  
- 会话 **未** `complete` 时，Pipeline **不得**进入 Step D。

**Flow 落地（P2）**：官方 Job 插件 `plugins/mdeploy/release_session_open` 对应 `release_session.open`——创建会话、可选 `pipeline_wait_token` 回调，或默认轮询直至 `complete`；任务 `output` 回写 `release_session_id` 供详情页跳转工作台。Flow 原生 `awaiting_session` 节点可后续补齐，当前以插件为推荐挂起方式。

### 6.1.1 全链路发布（ReleaseProgram）

跨服务共享染色时，用 **ReleaseProgram** 作编排壳（见 [release_program/README.md](./release_program/README.md)）：

```text
Pipeline / 人工
  → release_program.open（N 个同型 ReleaseSession + 共享 release_tag）
  → 用户在各 Session 内 deploy / 切流 / ack_verify
  →（可选）sync_entry_gateway：入口 lane 注入 x-release-tag
  → program.complete（全员 verified + 入口已染色，除非 force）
  → 成员 Session 办结时清入口 tag
```

| 层级 | 管什么 | 不管什么 |
|------|--------|----------|
| **ReleaseProgram** | 共享 tag、成员矩阵、入口染色、办结/取消 | 单服务权重百分比、deploy.roll |
| **ReleaseSession** | 单服务切流 / 调权 / 验证 | 跨服务顺序硬闸门（order 为软约束） |

**定稿边界**：不做成 Flagger 自动爬坡；不在 Program 层代调 switch/promote；Program 级「一键全员权重回滚」不做（各 Session 内回退）。网关联调：`make smoke-apisix-release-program`。

### 6.2 参考路径（非强制，仅供编排模板参考）

```text
① release_session(direct) → deploy.roll → complete     （预发）
② [Pipeline 闸门]
③ release_session(gray) → 灰度槽验证 → 标准槽升版 → switch → 缩灰度槽 → complete
④ [Pipeline 闸门]
⑤ release_session(blue_green) → 用户会话内扩→验→切→缩 → complete
⑥ Pipeline 结束
```

测试环境可省略 ①–④，直接 `single/rolling` 或简化蓝绿。大促/小服务可只用 ⑤ 的子集或 `single+rolling`。

### 6.3 形态与会话类型

| release_shape | ReleaseSession 类型 | 会话内发布会话动作 |
|---------------|---------------------|-------------------|
| single | `direct` | deploy.roll（可单批直发）→ complete |
| blue_green | `blue_green` | 对侧 +N → 验活 → 主版本 -N（或异常对侧 -N）循环 → complete |
| multi_slot + `canary`（`stable`+`canary`） | `canary` | `canary` 验证槽 deploy → promote ×N → `stable` 主版本池升版 → 缩 `canary` → complete |
| multi_slot + `slot_rollout`（`slot_a`/`slot_b`） | `slot_rollout` | 另一对等槽 deploy（整版）→ promote 0%→100% → 旧槽缩 0 → complete。A/B 交替 |
| multi_slot（会话阶段） | 灰度白名单验证（内部 `gray`） | 自动验证槽 → 白名单已生效且槽可达 → 完成灰度并等到规则已删除。不切主流量。正式方式在开会话时按正式槽档案定下（档案 `intended` 为 `canary`/`slot_rollout`；`shape=gray` 是灰度档案，**禁止**静默改成金丝雀/灰度滚动；档案不明确时非生产默认直发） |
| pre_release | `direct` | deploy.roll |
| single（VM） | `sequential` | deploy.roll → continue_batch ×N → complete |

### 6.4 行业场景映射表

用户口语 → 模型字段 → 策略 → 流量（本期/P3）：

| 用户说法 / 场景 | release_shape | session_type | 会话内关键动作 |
|----------------|---------------|--------------|----------------|
| 测试/开发直发 | single | `direct` + `deploy_unit_id` | deploy.roll（快速部署） |
| 预发全量验证 | pre_release | `direct` | deploy.roll → complete |
| 灰度白名单验证阶段 | multi_slot + `canary`/`slot_rollout` | 会话阶段，内部 `gray` | 自动验证槽 → 按标签进入 → 规则已删除后才进正式。正式方式开会话时已按正式槽档案定下 |
| 生产金丝雀 | multi_slot + `canary`（`stable`+`canary`） | `canary` | `canary` 升版 → promote ×N → `stable` 升版 → 缩 `canary` → complete |
| 生产灰度滚动 | multi_slot + `slot_rollout`（`slot_a`+`slot_b`） | `slot_rollout` | 另一对等槽升版（整版）→ promote 0%→100% → 旧槽缩 0 → complete |
| 网关/网络前置蓝绿分批 | blue_green | `blue_green` | 对侧 +N 验活 → 主版本 -N，人控每批个数 |
| VM 逐台 | single | `sequential` | deploy.roll → **deploy.continue_batch** ×N → complete |
| 暗启动 | blue_green | `blue_green` | 仅扩 idle，未 switch |
| 仅配置变更 | single | `direct` | deploy.config_only |
| Pipeline 多阶段 | * | 多段 `release_session.open` | 段间等待 complete |
| K8s 有状态滚动 | standard | single | rolling | `deploy.roll` ×1 |
| 生产单槽直发 | standard | single | rolling | Pipeline 可选跳过验证槽 |
| Pipeline 多阶段发布 | * | * | * | 组合 §6.1 原子 API |
| Serverless 发版 | standard | single | rolling / custom | `deploy.roll` ×1 |

**未覆盖且见 §1.7**：影子流量、Feature Flag、指标自动回滚、A/B 长期分桶。

**场景覆盖自检**

| 类别 | 覆盖情况 |
|------|----------|
| 滚动 / 重建 / 逐台（会话内 continue_batch） | ✓ §1.3、§4.3、§6.4 |
| 预发 / 灰度发布槽 | ✓ §3.4、§6.4 |
| 回滚（账本/制品/配置） | ✓ §4.8 |
| 有状态 / Serverless | ✓ §4.3 |
| 蓝绿四阶段 + 暗启动 | ✓ §1.5、§4.6（Pipeline 模板） |
| 金丝雀渐进 + multi_slot | ✓ §1.3、`traffic.set_weight`（P3） |
| 编排上移 + 发布会话人工介入 | ✓ §1.3、§4.1 |
| **容量分批 / VM 逐台 = 发布会话动作** | ✓ §1.3、§1.5、§4.3 |
| Pipeline 等待 session.complete | ✓ §1.3、§6.1 |
| 蓝绿/金丝雀在会话内操作 | ✓ §4.3 |
| 范围外 | ✓ §1.7 |

---

## 7. 落地计划

### 7.1 分期

| 阶段 | 部署单元 | 部署动作（原子） | 流量（原子） |
|------|----------|------------------|--------------|
| **P0** | 发布档案、catalog | 直发 `deploy.roll`、仅配置 | `traffic_binding` 记账 |
| **P1** | 蓝绿双单元向导 | **`ReleaseSession`** + `session.action`；迁离内置 Controller | `/traffic/switch` 账本；会话内切流 |
| **P2** | lane DB 约束 + §3.5 完整性校验 | `release_session_open` 插件 + 任务 output 链发布会话；可选 `pipeline_wait` 回调 | — |
| **P3** | — | — | 执行面：**APISIX Admin API**（[traffic/DESIGN.md](./traffic/DESIGN.md) A–F 已实施）；Webhook 保留给 `lb`/`mesh`；云厂商 SDK 仍不做 |

> P0 直发；P1 **发布会话** + Pipeline 等待办结，**不**做自动四阶段 Controller。

### 7.2 评审检查清单（第五轮）

**核心原则**

- [x] Pipeline **只编排宏观流程**；执行到发布会话节点时 **阻塞等待** `complete`（§1.3、§6.1）  
- [x] **ReleaseSession**：蓝绿切流、灰度/金丝雀晋升、**容量分批、VM 逐台**等 **在会话内由用户触发**（**发布会话动作**，§1.3、§4.1、§4.3）  
- [x] ServiceDeploy / TrafficOp = 发布会话动作产生的 **原子子记录**（审计 + 单次/单批执行）  
- [x] **禁止** Pipeline 逐步代调 switch/promote/**continue_batch**/分批 deploy；**禁止** ServiceDeploy **自动**跑完四阶段  

**实施门禁**：✅ P0 可编码；P1 落地 `ReleaseSession` + Pipeline `awaiting_session` 握手。

---

## 8. 变更记录

| 日期 | 说明 |
|------|------|
| 2026-08 | 初稿：发布中心三域设计；流量仅接口 |
| 2026-08 | 评审修订：§1.5 术语表、§1.6 范围外、§3.1/§3.5 命名与 lane 完整性、§4.1 会话归属、§4.3 策略矩阵、§4.8 回滚分类、§5.2 `is_active` 边界、§6.3 行业场景映射、§7.2 评审结论 |
| 2026-08 | 第四轮：§1.3 三层模型（Pipeline 等待 + ReleaseSession 人工介入 + 原子子动作）；§4 重写；§5.5/§6 对齐 |
| 2026-08 | 第五轮：§1.3 **发布会话动作**统一人工细节；§1.5 容量轴执行者改为 ReleaseSession；§4.3 增 `deploy.continue_batch`、分批扩缩；§6.3/§6.4 VM 逐台对齐 |
| 2026-08 | P2 实施：`lane_id+slot_role` 部分唯一索引、泳道完整性校验、`release_session_open` 插件与 Pipeline 任务链 |
| 2026-09 | §6.1.1 ReleaseProgram：共享 tag + 入口染色办结门禁；`smoke-apisix-release-program` |
| 2026-09 | DeployUnit：§3.8 已落地索引、§5.2 默认 apisix；Describe `lane_integrity`；`REVIEW.md` + `smoke-deploy-unit-lane` / `smoke-mdeploy-mainstream` |
| 2026-09-13 | **AI CD I1**：Describe 水合 `last_release` + `access`；`intended_session_type`；会话切流 action 子集审批。权威 [AI_CD_FIRST_CLASS.md](../../docs/AI_CD_FIRST_CLASS.md) |
| 2026-09-14 | **AI CD V 闭环后**：权威文指针与 [AI_CD_FIRST_CLASS.md](../../docs/AI_CD_FIRST_CLASS.md) 对齐；补救办结 / Program 办结门禁见 apprelease / release_program |
| 2026-09-14 | **C14**：原生 k8s ExtraEnv 合并生效配置；`deploy.config_only` 沿用 live 镜像；auto_latest bind 保留成员 `config_release_no` |
| 2026-09-15 | **切片 9**：单元版本回滚；独立 `deploy:rollback` + 审批；`deploy_intent` 预留成功率/回滚率。权威 [DEPLOY_UNIT_ROLLBACK.md](../../docs/DEPLOY_UNIT_ROLLBACK.md) / [DEPLOY_STATS.md](../../docs/DEPLOY_STATS.md) |
| 2026-10-01 | **发布回滚**：§4.7 对齐 [RELEASE_ROLLBACK.md](../../docs/RELEASE_ROLLBACK.md)。办结会话可回开场基线；`completed` 不挡下一场；被后续发布覆盖则关闭路径 B |
| 2026-10-09 | **会话关闭资源回收**：§4.7.1 新增。规则与灰度验证槽成对活到关闭；唯一入口 `reclaimSessionResources`（幂等）；`ReclaimPlan` 读时下发 + 关闭确认框逐条展示；移除阶段推进/发版单级的提前撤规则 |
