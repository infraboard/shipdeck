# 部署管控（deploy_control）

> 状态：**P0 + P1 破窗已落地**（Policy / Window / Evaluate / CreateServiceDeploy 硬接入 / 前端管控页）  
> 包路径：`server/mdeploy/deploy_control`  
> 上级域：[mdeploy READMD.md](../READMD.md)

## 一句话

管生产部署的**客观约束与硬门禁**（何时可发、策略白名单、是否允许单应用直发）。  
**不管**「谁批」、**不管**多应用编排——那两件事在 `flow/blueprint`。

---

## 1. 定位与边界

| 层 | 归属 | 管什么 |
|----|------|--------|
| 环境生命周期 / 生产设施 | CMDB | `BlocksDeploy`、生产 K8s 双活等 |
| **部署客观约束（本模块）** | **`mdeploy/deploy_control`** | **何时可发、策略白名单、是否禁止单应用直发** |
| **多应用发布编排 + 人工确认** | **`flow/blueprint`** | 一次发布编排多个应用；阶段准入 / `awaiting_confirm`；**谁批在这里** |
| 单应用怎么发 | `service_deploy` | 制品快照、Pipeline、蓝绿/金丝雀中途 `Advance` |

```text
Blueprint 发布编排（多应用 × 阶段）
        │  准入 / 确认（谁批：Blueprint 侧，本模块不设计）
        ▼
  对各 App 触发 CreateServiceDeploy
        │
        ▼
  CMDB 环境可部署？ ──已有──
        │
        ▼
  deploy_control.Evaluate ──本模块── 窗口 / 封网 / 策略白名单 / 直发策略
        │ allow
        ▼
  ServiceDeploy + Pipeline ──已有──
        │
        ▼
  策略中途门禁（切流/放量）──已有── 与「发布审批」无关
```

**明确不做**：

- 审批人、审批流、变更单 Approve/Reject、待我审批列表
- 双人复核、申请人禁自批、审批 TTL 消费凭证
- 把 Blueprint 的 admission / confirm 下沉到本包
- 环境级 `max_concurrent_deploys`（发布节奏由 Blueprint 编排，无真实痛点前不加）

`Environment.RequireApproval`：仅作 **环境提示 / 默认 Policy 种子参考**，**不在本模块实现审批引擎**；是否禁止绕过 Blueprint 单应用直发，由 Policy 的 `direct_deploy` 表达。

---

## 2. 实体与字段说明书（审核用）

实体两个：`DeployPolicy`（长期规则）+ `DeployWindow`（时间片规则）；运行时只走 `Evaluate`。

作用域匹配（Policy / Window 共用）：**最具体优先**  
`environment_id` > `env_type`（如 prod）> `namespace` 默认 > 全局默认。

### 2.1 `DeployPolicy` 字段

#### 身份 / 作用域字段

| 字段 | 功能（系统怎么用） | 典型场景 | 默认 / 备注 |
|------|-------------------|----------|-------------|
| `scope_type` | 声明本条策略绑在哪一级：`environment` / `env_type` / `namespace` / `global` | 给「全部生产」定一套规则用 `env_type=prod`；给「支付生产环境」单独加严用 `environment_id` | 必填 |
| `scope_ref` | 作用域取值：环境 ID / `prod` / 空间名 / 空（global） | 与 `scope_type` 成对 | 必填（global 可空） |
| `enabled` | 关闭后本条不参与求值 | 临时停用某空间自定义策略，回退到上层默认 | `true` |
| `timezone` | 本策略关联窗口求值时使用的时区 | 跨境团队或机房在 UTC、业务在东八区时，避免「以为晚上封网、实际算错点」 | `Asia/Shanghai` |

#### 行为字段（P0）

**`direct_deploy`**（`allow` \| `deny`）

- **功能**：控制能否从 DeployUnit 详情页（或任意非 Blueprint 入口）直接调 `CreateServiceDeploy`。`deny` 时只有 `source=blueprint`（或合法 breakglass）才能过 Evaluate。
- **场景**：生产要「一次发布多个应用走蓝图」，防止有人在单元页绕过编排单独推生产。开发/测试保持 `allow`，日常调试不受影响。
- **默认**：prod/dr → `deny`；其它环境 → `allow`。
- **不是什么**：不是审批人配置；不决定谁确认，只决定「能不能绕开 Blueprint」。

**`allowed_strategies`**（策略枚举列表；空=不限制）

- **功能**：`CreateServiceDeploy.strategy` 必须落在白名单内，否则 `STRATEGY_NOT_ALLOWED`。
- **场景**：生产只允许 `rolling` / `canary`，禁止 `recreate`（会短暂中断）或未经验证的 `custom`。预发可以放开全部策略做演练。
- **默认**：空（不限）。有明确生产策略规范时再填。
- **不是什么**：不替代蓝绿/金丝雀中途的 `Advance` 确认，只卡「开跑时选的策略类型」。

**`require_published_config`**（bool）

- **功能**：为 true 时，目标 DeployUnit 的 DeployConfig 必须是 `published`（不能拿 draft 配置发生产）。
- **场景**：配置中心有人改了 LocalItem/绑定但还没 Publish，此时发版会带上未生效/未评审配置；生产强制 published，避免「代码发了、配置是半成品」。
- **默认**：prod/dr → `true`；非生产可 `false`（方便联调）。
- **依赖**：沿用现有 `deploy_config` 的 draft/published，不新造配置生命周期。

#### 行为字段（P1，破窗）

**`breakglass_enabled`**（bool）

- **功能**：允许在 `direct_deploy=deny` 时，以 `source=breakglass` 强行直发（仍过窗口/白名单等其它门禁；默认**不豁免封网**）。
- **场景**：蓝图系统故障、或线上紧急热修必须立刻推单应用；走正规编排来不及。
- **默认**：建议开启但强审计。

**`breakglass_reason_required`**（bool）

- **功能**：破窗请求必须带非空原因；写入审计事件，便于事后追责/复盘。
- **场景**：合规要求「所有生产紧急变更留痕」；没有原因的破窗直接拒。
- **默认**：与 `breakglass_enabled` 同开时为 `true`。

#### 明确不做的字段

| 曾考虑字段 | 为何不做 |
|------------|----------|
| `max_concurrent_deploys` | 环境级并发硬截断；发布节奏应由 Blueprint 编排，易误伤正常多应用列车；无真实痛点 |
| `approver_*` / `min_approvers` / `self_approve` / `ticket_ttl` | 「谁批」属 Blueprint / 外部工单，本包不设计审批 |

#### 与 CMDB 字段的关系

| CMDB 字段 | 在本方案中的角色 |
|-----------|------------------|
| `Environment.IsProduction` | 派生默认 Policy（生产级 → `direct_deploy=deny` 等） |
| `Environment.RequireApproval` | **仅环境提示 / 种子参考**，不驱动本包审批引擎 |
| `Environment.BlocksDeploy` | 仍在 CMDB 生命周期门禁，**先于** Evaluate，不搬进 Policy |

### 2.2 `DeployWindow` 字段

一条窗口 = 一段时间规则（封网或变更窗）。可多条叠加。

| 字段 | 功能（系统怎么用） | 典型场景 | 默认 / 备注 |
|------|-------------------|----------|-------------|
| `kind` | `deny`：命中时段**禁止**部署；`allow`：若存在 enable 的 allow 窗，则**只在这些窗内**允许部署 | 见下方两种模式 | 必填 |
| `scope_type` / `scope_ref` | 同 Policy，窗可挂在环境或 env_type | 「所有 prod 春节封网」vs「仅支付生产封网」 | 必填 |
| `start_at` / `end_at` | 绝对时间段（含时区换算） | 大促 `2026-11-10 00:00`～`2026-11-12 06:00` 封网 | P0 先做绝对时间 |
| `rrule` 或等价周期（可选） | 重复窗口，如每周二 14:00–18:00 | 「生产只允许周二下午变更窗」 | P0 可后置 |
| `timezone` | 本条窗口的时区；空则回落 Policy/默认东八区 | 同 Policy.timezone | 可空 |
| `reason` | 拦截时返回给 API/前端的说明文案 | 「双十一封网，紧急请走破窗」 | 建议必填 |
| `enabled` | 软删除/临时关闭 | 封网提前结束，关掉即可，不必删历史 | `true` |

**两种模式**：

1. **封网（`kind=deny`）**  
   - **功能**：时段内 Evaluate 直接 `WINDOW_DENIED`。  
   - **场景**：大促、监管报送、故障排查——「这段时间谁都别发」（含 Blueprint 触发；默认破窗也不豁免封网）。

2. **变更窗口（`kind=allow`）**  
   - **功能**：一旦作用域下存在至少一条 enable 的 allow 窗，当前时间必须落在其中一条内，否则 `OUTSIDE_CHANGE_WINDOW`。若**一条 allow 都没有**，则不启用「仅窗口可发」约束（只受 deny 约束）。  
   - **场景**：核心系统规定「工作日 10:00–11:30、14:00–16:00 才能变更」。

**求值顺序（固定）**：

1. 命中任一 `deny` → Block（`WINDOW_DENIED`）  
2. 若存在 enable 的 `allow` 且当前不在任一 allow 内 → Block（`OUTSIDE_CHANGE_WINDOW`）  
3. 否则过窗口检查  

### 2.3 `Evaluate` 入参 / 出参

`CreateServiceDeploy` 在 `requireDeployableEnvironment` **之后**、落库跑 Pipeline **之前**调用；前端点「部署」前也可先调预检。

#### 请求字段

| 字段 | 功能 | 典型场景 |
|------|------|----------|
| `namespace` | 租户/空间隔离 | 与现有 mdeploy API 一致 |
| `deploy_unit_id` | 定位单元 → 取 environment、当前配置状态 | 单元页部署 / 蓝图展开到单元 |
| `environment_id` | 可冗余传入；以 Unit 上的为准做校验 | 防串环境 |
| `strategy` | 与 `allowed_strategies` 比对 | 用户/蓝图选定的滚动、金丝雀等 |
| `source` | 部署来源：`direct` \| `blueprint` \| `application_release` \| `breakglass` \| `operate` | 单元页直发 / 蓝图 / 发版单 / 紧急破窗 / **维护扩缩·重启·停止** |
| `blueprint_run_id` | `source=blueprint` 时的关联 ID（审计与溯源） | P0 建议必填以便追查，可不做强存在性校验 |
| `breakglass_reason` | 破窗原因 | `breakglass_reason_required=true` 时必填 |

#### 结果字段

| 字段 | 功能 | 典型场景 |
|------|------|----------|
| `allowed` | 是否放行 | 前端决定按钮可点 / 后端硬拦截 |
| `code` | 机器可读拦截码 | 前端分支文案、引导去蓝图或提示封网 |
| `reason` | 人可读说明（可拼 Window.reason） | UI Toast / API 错误信息 |
| `effective_policy_id` | 命中的策略 ID | 排障：到底用了哪条规则 |
| `matched_window_id` | 命中的封网/窗口 ID（若有） | 排障与审计 |

#### 拦截码

| code | 由谁触发 | 用户侧怎么理解 |
|------|----------|----------------|
| `WINDOW_DENIED` | 命中 `deny` 窗 | 「现在封网，不能发」 |
| `OUTSIDE_CHANGE_WINDOW` | 有 allow 窗但不在窗内 | 「现在不在变更窗口」 |
| `STRATEGY_NOT_ALLOWED` | strategy ∉ 白名单 | 「生产不允许这种发布策略」 |
| `CONFIG_NOT_PUBLISHED` | 配置仍是 draft | 「请先发布配置再部署」 |
| `DIRECT_DEPLOY_DENIED` | `direct_deploy=deny` 且 source 不是 blueprint/合法破窗 | 「请走发布蓝图，不要在单元页直发」 |
| `BREAKGLASS_DISABLED` / `BREAKGLASS_REASON_REQUIRED` | 破窗未开或缺原因 | 「不允许破窗」/「请填写紧急原因」 |

---

## 3. 与 Blueprint 的契约

Blueprint 已有：多应用 × 阶段、admission、`awaiting_confirm`、stage freeze（见 [blueprint/README.md](../../flow/blueprint/README.md)）。

1. **一次业务发布** = Blueprint 编排；其内对每个应用/阶段落到一次或多次 `CreateServiceDeploy`。
2. **人工确认 / 准入 / 谁批** = 只在 Blueprint（或对接的外部系统）；本模块不感知审批人。
3. **本模块**在每次真正 `CreateServiceDeploy` 时做客观门禁。
4. 开发/测试默认 `direct_deploy=allow`；生产默认 `deny`，须 Blueprint 触发或 P1 Breakglass。

---

## 4. 包结构与 API

```text
deploy_control/
  README.md          ← 本文
  model.go / enum.go / interface.go
  impl/
  api/
```

经 [registry.go](../registry.go) blank import 注册。

表：`mdeploy_deploy_policies` / `mdeploy_deploy_windows`

| 能力 | API |
|------|-----|
| Policy CRUD / 生效策略查询 | Ensure / Update / DescribeEffective |
| Window CRUD | Create / Update / Delete / Query |
| 预检 | Evaluate |
| （P1）Breakglass 审计列表 | QueryBreakglassEvents |

权限：改 Policy/Window = ROLE_ADMIN；Evaluate / 被 CreateServiceDeploy 调用 = 部署路径既有权限。**无 Approve API**。

---

## 5. 前端

- DeployUnit 详情「发起部署」：先 `Evaluate`；Block 展示原因；`DIRECT_DEPLOY_DENIED` 引导去 Blueprint。
- 单元维护「调整副本 / 重启 / 停止」：`Evaluate` `source=operate`，**只过窗口**，不过直发 / 配置 published / 策略白名单。`instance_ops` 列表与 Execute 硬拦截。
- **系统设置 → 发布管控**（全局治理，不挂业务空间）：策略 / 变更窗口 / 破窗审计（事后审阅，非事前审批）。
- 管控策略新建/编辑走独立页：`/settings/deploy-control/policies/create`、`.../:id/edit`。
- 运维部署只保留空间内「服务部署」执行；多应用发布、确认操作继续在 Blueprint UI。

---

## 6. 分期

### P0

- `DeployPolicy`（`direct_deploy` / 策略白名单 / published config）
- `DeployWindow`（`deny` 封网 + 可选 `allow` 窗口）
- `Evaluate` + `CreateServiceDeploy` 硬接入（`source` / `blueprint_run_id`）
- 前端预检 + 策略/窗口配置页
- 默认：prod/dr → `direct_deploy=deny`；非生产 → `allow`

### P1

- Breakglass（原因必填 + 强审计）
- 管控看板（封网命中、破窗次数）
- Blueprint 触发路径统一打标 `source=blueprint`

### 非本模块

- Blueprint 侧审批人 / 外部工单 / 通知

---

## 7. 时序

```mermaid
sequenceDiagram
  participant Rel as BlueprintRelease
  participant Deploy as service_deploy
  participant Control as deploy_control
  participant CMDB as environment
  participant Pipe as pipeline

  Note over Rel: 多应用编排；准入确认在 Blueprint 完成
  Rel->>Deploy: CreateServiceDeploy(source=blueprint)
  Deploy->>CMDB: BlocksDeploy / 生产K8s
  Deploy->>Control: Evaluate
  alt 封网或策略不允许
    Control-->>Deploy: Blocked
  else 通过
    Control-->>Deploy: Allowed
    Deploy->>Pipe: RunPipeline
  end
```

单应用直发（非生产或 breakglass）同一 Evaluate，仅 `source` 不同。

---

## 8. 拍板点

1. **谁批不在本模块**：无变更单、无审批人模型、无 Approve API。
2. **多应用发布编排在 Blueprint**：本模块只在 ServiceDeploy 入口做客观门禁。
3. **生产默认禁止 DeployUnit 直发**（`direct_deploy=deny`），须 Blueprint 或后续 Breakglass。
4. **P0 核心**：Policy + Window + Evaluate 硬接入。
5. **`RequireApproval` 不驱动本包审批引擎**，仅环境提示 / 默认种子参考。
6. **不做环境级并发部署上限**；发布节奏由 Blueprint 编排。
