# 应用发布整体方案（Application Release）

> **状态：P0–P3 已关单；P3+ 进行中（2026-08-30）**  
> P3 候选已落地（含 Webhook Provider 骨架）；飞书/钉钉/企微 SDK 延期（见 §17.17）。P3+ 见 **§18**。 
> **包路径**：`server/mdeploy/apprelease`（本文为权威设计）  
> **决策**：采用 **方案 1 — 构建与发布分离**；流水线不做发布流程编排器；Blueprint **冻结**。  
> **产品入口**：研发交付 → 发版计划 → **应用发布**（发版单列表；单据可跨多应用多服务；与「应用管理」分立）  
> **同域协作**：`release_session` / `release_program` / `service_deploy` / `deploy_control` / `deploy_unit`  
> **跨域调用**：`flow/application` · `flow/artifact` · `flow/pipeline`（只读/触发；flow **不得**反向依赖本包）  
> **分期纪律**：见 **§15** — 阶段落地后必须 Review；偏差先补设计；关单后才进下一阶段。P2.5 见 **§16**（已关单）；P3 见 **§17**。

---

## 0. 一句话与决策摘要

**应用发布**管理的是：一次发版要带上 **哪些应用下的哪些服务**、发哪个变更、过哪些环境、质量是否合格、何时打开执行面——  
**一张发版单 = 多服务发布意图**（成员默认可跨多个应用；`application_id` 只是可选主应用标签，不是「整单只属于一个应用」）。  
**不管**蓝绿第几步、切流百分比、逐台下一批（那些在发布会话 / 全链路里由人推进）。

| 议题 | 定稿 |
|------|------|
| 发版单范围 | **多应用 × 多服务** 成员集；非「每应用一张单」；与全链路「同环境多服务」对齐意图侧 |
| 主路径 | 制品门槛 + 环境推进 + 打开 Session/Program |
| 流水线 | 构建 / 推送登记制品 / **可选** open+wait；**不**编排发布细节 |
| 全链路发布 | 某一环境内多服务执行面，从发版单阶段一键进入，不合并菜单 |
| Blueprint | **Frozen**；不做 UI；概念迁入发版单；不扩展 |
| 与「版本迭代」 | **已收敛**：删掉「应用列表伪装应用发布」；**应用发布** = 发版单列表单入口；应用元数据仍在「应用管理」 |
| 回滚 | 发版前锁定 baseline（ServiceDeploy + WorkloadSpec）；默认人工逐服务（§4.8） |
| 热修 | 同系统 `path_profile=hotfix` 缩短路径；非独立引擎（§4.9） |
---

## 1. 行业背景与设计原则

### 1.1 对标实践（2024–2026）

| 实践 | 要点 | 对本方案的映射 |
|------|------|----------------|
| **DORA / Continuous Delivery** | 构建一次、可重复部署；缩短 Lead Time；部署频率与变更失败率解耦 | 发版单推进环境，不每次为生产重编 |
| **Artifact Promotion / SLSA** | 不可变制品 + 证据；跨环境晋升同一 digest，不重建 | `AppArtifact` × 环境登记 + `promoted_from_id`；gate 挡部署 |
| **Progressive Delivery**（Argo Rollouts / Flagger / Spinnaker 放量） | CI 与「放量策略」分离；人工/自动闸门在交付侧 | `ReleaseSession` / `ReleaseProgram` = 放量工作台 |
| **Platform Engineering · Golden Path** | 默认铺好路：准入、环境路径、一键开会话；高级用户可旁路 | 应用发布向导 = paved road；单元页直发受 `deploy_control` 约束 |
| **GitHub Environments / GitLab Deployments** | 环境保护规则、所需检查、审批 | 环境 `gate_enabled` / `on_fail` + 发版单阶段确认 |
| **Change / Release Record**（ITIL 轻量版 / 云效「应用发布」） | 每次发布可审计：发了谁、卡在哪、关联执行面 | `ApplicationRelease` 发版单 |

**刻意不采用**：以「每应用一条超长发布流水线」作为默认产品模型（Spinnaker 全流水线编排的重路径）——与已定稿的 mdeploy 三层模型冲突，且运维放量细节不适合塞进 DAG。

### 1.2 设计原则（铁律）

1. **构建 ≠ 发布**：Pipeline 产出并登记制品；发布消费制品。  
2. **意图 ≠ 执行**：发版单表达「要发」；Session/Program 表达「怎么放量」。  
3. **门槛在门口**：质量不合格不得进入目标环境的部署动作（已有 CreateServiceDeploy block）。  
4. **编排上移有限度**：宏观「何时开会话」可挂 Pipeline；**人工细节只在会话**（见 [DESIGN.md](../DESIGN.md) §1.3）。  
5. **环境是推进轴**：阶段按 Environment 生命周期与类型（测试 / 预发 / 生产），不是按流水线节点名。  
6. **同一 digest 晋升**：跨环境靠推送 Job + 目标环境 `RegisterArtifact`，禁止「生产再 build 一次当发布」。

---

## 2. 目标与非目标

### 2.1 目标

- 研发发起一次可回溯的 **跨应用多服务** 发版，看清各成员在各环境的制品与门槛状态。  
- 测试环境可快速投放；生产默认走会话 / 全链路，而不是单元页随意直发。  
- 质量门成为发布默认「门口」，而不是流水线里散落的 if。  
- 与现有 Session / Program / Artifact / DeployUnit **增量组合**，少造平行宇宙。

### 2.2 非目标（本期不做）

- 用流水线逐步代点切流 / 调权 / 分批（禁止，已定稿）。  
- 复活 Blueprint 为产品主路径或补齐 Blueprint 前端。  
- 内置跨环境「一键 docker 复制」（晋升仍走 Job；发版单只触发或校验）。  
- 替代 CMDB 环境生命周期或 mcenter 权限模型。  
- 多租户跨 Namespace 联合发版。

---

## 3. 总体架构

### 3.1 分层（替代旧「Blueprint 编排层」叙事）

```text
┌──────────────────────────────────────────────────────────────────────────┐
│ 产品意图层（新 · mdeploy/apprelease）                                       │
│   ApplicationRelease（发版单）                                             │
│   · 变更身份 / **跨应用成员服务** / 环境阶段 / 门槛 / 执行面 / 回滚补救         │
└─────────────────────────────────┬────────────────────────────────────────┘
                                  │ open / bind / complete / remediation
┌─────────────────────────────────▼────────────────────────────────────────┐
│ 执行层（已有 · mdeploy）                                                   │
│   ReleaseProgram → ReleaseSession → ServiceDeploy / TrafficOp            │
│   deploy_control.Evaluate（source=application_release）                    │
└─────────────────────────────────┬────────────────────────────────────────┘
                                  │ 选制品 / gate（调用 flow）
┌─────────────────────────────────▼────────────────────────────────────────┐
│ 门槛与产物（flow/artifact）· 应用元数据（flow/application）                 │
└─────────────────────────────────┬────────────────────────────────────────┘
                                  │ 构建 / 制品晋升（调用 flow）
┌─────────────────────────────────▼────────────────────────────────────────┐
│ 执行器（flow/pipeline）  构建 · 推 registry · RegisterArtifact · 可选 wait   │
└──────────────────────────────────────────────────────────────────────────┘
```

### 3.1.1 为什么在 mdeploy，不在 flow（定稿）

| 判据 | 结论 |
|------|------|
| 核心动作 | 打开/等待 Session·Program、CaptureBaseline、Remediation、`deploy_source` —— 全是 **发布/部署中心** 语义 |
| 主依赖 | `release_session` / `release_program` / `service_deploy` / `deploy_unit` / `deploy_control` |
| 对 flow 的关系 | **调用** Application（成员）、Artifact（门槛/晋升登记）、Pipeline（构建与 `request-promote`） |
| 若放 flow | 发布状态机进流水线域，与「Pipeline 不做发布编排器」及 mdeploy 边界打架；跨包回写 Session 变扭 |
| 产品菜单在「研发交付」 | **信息架构 ≠ 包边界**；云效等也常「应用发布」入口在交付，实现仍在发布/部署域 |

依赖方向（允许）：

```text
mdeploy/apprelease  →  mdeploy/*（同域）
mdeploy/apprelease  →  flow/application | artifact | pipeline（只读/触发）
flow/*              ✗  不得依赖 apprelease（避免环）
```

### 3.2 域职责矩阵

| 域 | 管什么 | 不管什么 |
|----|--------|----------|
| **Application / AppService** | 仓库、服务元数据、criticality | 某次发了哪个版本 |
| **ApplicationRelease（新 · mdeploy）** | 一次发版意图、环境阶段、关联会话/Program、回滚补救、关单 | roll / 切流细节；不跑 Pipeline 引擎 |
| **Artifact** | 环境可用性、证据、gate 评估 | 发几次、怎么放量 |
| **Pipeline** | 构建与推送执行；可选打开执行面并等待 | 发布阶段状态机（那是发版单的事） |
| **ReleaseSession / Program** | 人机协同放量、染色、办结 | 跨环境晋升策略 |
| **DeployUnit** | 长期槽位与发布形态 | 发版计划 |
| **Blueprint** | （冻结）历史多计划编排 | 新需求一律不进 |

### 3.3 与旧 Blueprint 的关系

| Blueprint 曾提供 | 方案去向 |
|------------------|----------|
| apps × stages 计划矩阵 | **不迁**；阶段改由发版单 `stages[]` 表达 |
| `RunBlueprintPipeline` | 构建继续直接 RunPipeline；发布不经蓝图 |
| stage admission / owner / confirm | **语义**迁入发版单阶段（P1+）；实现从简 |
| Close + outcome | 发版单关单 |
| `deploy_source=blueprint` | 过渡期并存；新路径打 `application_release`（或中性 `release`） |
| UI | **永不做**；文档标 Frozen |

---

## 4. 核心领域模型

### 4.1 ApplicationRelease（发版单）

一次「可审计的 **多服务** 发布意图」：`members[]` 才是单据主体，**可跨多个应用**（与全链路「一次放多个服务」同构；产品名「应用发布」≠ 单应用单据）。

```text
ApplicationRelease
  id / namespace
  application_id           // 可选「主应用」标签：列表筛选 / 晋升模板参数；省略则回填首个成员应用
                           // ⚠️ 不是整单归属边界；跨应用成员时仅作展示/筛选锚点
  name                     // 展示名，如「2026-08-30 支付域联调发版」
  release_version          // 业务版本号（可选，展示用）
  change_ref               // git tag / sha / MR（变更身份，推荐必填其一）
  change_kind              // code | config_only | mixed（默认 code；§17.6）
  path_profile             // standard | hotfix（见 §4.9）；默认 standard
  status                   // draft | in_progress | completed | aborted | failed
  outcome                  // success | failed | aborted | rolled_back（关单时）
  target_path[]            // 有序环境阶段定义（可来自空间默认路径；hotfix 可裁剪）
  members[]                // 本次要发的 AppService（**可跨应用**；一单可 N 个应用 × M 个服务）
  stages[]                 // 运行态：每环境一阶段（主轴按环境，不按应用拆单）
  current_stage_key        // 当前焦点阶段
  labels / remark / create_by / timestamps
```

> **`mode` 不定在整单上**：`single` / `full_link` 是每次 `open-execution` 的入参（测试常 single，生产才可能 full_link）。  
> **不要**按「一个应用一张发版单」建模；多应用同环境联调 / 联发是一等公民。

### 4.2 ReleaseMember（成员）

发版单真正管的对象是服务成员；不同成员的 `application_id` 可以不同。

```text
ReleaseMember
  service_id
  application_id           // 该服务所属应用；创建时可省略，服务端按 service 回填
  role                     // optional: entry | normal（全链路入口提示）
  config_release_no        // 可选：本单意图钉住的配置组合发布号（§4.10.3）
```

### 4.3 ReleaseStage（环境阶段 · 运行态）

**阶段键 = environment_id**（或稳定 `env_code`），不是自由字符串 `dev/test/prod` 枚举——与 CMDB 环境模型对齐。

```text
ReleaseStage
  stage_key                // 建议 = environment_id
  environment_id
  order                    // 推进顺序
  status                   // pending | ready | releasing | verified | passed | failed | skipped | rolling_back
  admission                // none | pending | passed | failed
                           // 卡点：open-execution / 生产直发前（非「点进阶段」瞬间）
  gate_snapshot            // 进入本阶段时的门槛摘要（只读快照）
  min_soak_minutes         // 可选；passed 前最短观察窗（§4.10.5）；默认 0
  verified_at              // 进入 verified 的时间；soak 计时起点
  baseline                 // 发版前锁定的回滚基线（§4.8）；open-execution 前写入
  service_bindings[]:
      service_id
      artifact_id          // 本环境「目标」制品（强制同 environment_id）
      deploy_unit_id
      session_id           // 本服务当前执行会话（single 或 Program 成员）
      config_release_no    // 可选钉住
  execution_ref:
      release_session_id   // 单服务时
      release_program_id   // full_link 时
      pipeline_task_id
      remediation_id       // 若处于回滚补救（§4.8）
```

**详情页成员行（准备轴 ≠ 发布进展）**

发版单仍是意图 Hub，不把切流/调权/分批搬进本表。人到这页要回答的是：**每个服务怎么发、发到哪了**。禁止用「制品→基线→执行→门禁」四绿点冒充已发完。

| 轴 | 列 | 何时算完 |
|----|----|----------|
| 准备 | 制品、基线、门禁 | 能开执行 / 能推进；**不是**服务已上线 |
| 发布进展 | **发布类型**、**发布状态** | 会话 `completed` 才算该服务在本环境发完 |

- **发布类型**：来自成员会话 `session_type`（catalog：直发 / 金丝雀 / 蓝绿分批 / 灰度 / 逐台）。全链路再标「全链路」，类型仍是成员会话的金丝雀/灰度/蓝绿。未开会话：显示「未开」，不猜。
- **发布状态**：成员会话 status（catalog）。`awaiting_user` / `open` = 还在放量；只有 `completed` 才绿。副文案用 `phase_hint`（等待操作、权重、已切流），链到会话详情。
- 阶段顶栏「发布」计数 = **已办结 / 成员数**，全员办结才标绿。禁止「有会话」就绿。
- Describe 水合 `member_executions[]`（按 stage_key + service_id；不落库）。`executions[]` 仍是阶段级摘要，不能替代成员行。

### 4.4 状态机

**发版单**

```text
draft ──开始──► in_progress ──关单──► completed (outcome=success|failed|aborted)
                     │
                     └──► failed（不可恢复的系统失败，少用；优先关单 aborted/failed）
```

**阶段**

```text
pending → ready（全部成员制品已绑定）
       → releasing（已打开 Session/Program）
       → verified（会话侧已验证 / Program 成员 verified 策略满足）
       → passed（阶段完成，可进入下一环境）
       ↘ failed
打回（retreat，非 pending）：→ ready（清空执行面；下游已触达一并打回）
跳过：skipped（非必经环境，需权限）
回滚中：rolling_back（补救进行中）
```

**阶段操作（状态机驱动，仅展示当前态允许的动作；≤3 直出，超出进「更多」）**

| 状态 | 阶段动作 |
|------|----------|
| pending | 准入相关（若待审）；有部分绑定时可晋升 |
| ready | 准入；开全链路（≥2 成员）；晋升；打回 |
| releasing | **验证**；强制重开；晋升；补救（有基线）；打回 |
| verified | **通过并推进**；晋升；补救；打回 |
| failed | 补救；打回 |
| rolling_back | （补救区操作） |
| passed / skipped | 无阶段写操作 |

服务行独立：绑定/换制品、采/刷基线、开执行、看会话。

阶段 `passed` **不**自动改下一环境运行态；由用户（或策略）「推进到下一阶段」显式触发——符合 Progressive Delivery「显式晋升」习惯。

### 4.5 默认环境路径（空间级配置，可覆盖）

发版单创建时可选用空间默认 **晋升主轴**（见 §4.6），例如：

```text
dev(feature) → test(business) → staging(integration) → pre(uat) → prod(online)
```

只引用 **active** 环境；`setup` / `retired` 不可入路径（见环境 LIFECYCLE）。  
**压测 / 安全等并行环境不进主轴**，挂在验证轨（§4.6）。

### 4.6 测试复杂性：晋升主轴 × 验证轨（行业定稿）

#### 4.6.1 行业怎么拆（不要串成一条长流水线）

行业里（GitHub Environments、GitLab Deployments、Harness、云效/CodeArts、DORA 语境下的 CD）几乎都把「测试」拆成两层，而不是：

```text
❌ 开发 → 功能测 → 集成测 → 压测 → 安全测 → 生产   （全部串行阶段）
```

| 层 | 管什么 | 形态 |
|----|--------|------|
| **晋升主轴 Promotion Path** | 制品「被允许出现在哪一类环境」；有序、少数、可审计 | 发版单 `stages[]` |
| **验证轨 Verification Tracks** | 某次发版还要证明哪些质量点；可并行、可跳过、可多套环境 | 挂在主轴某阶段上的 track；产出 **证据** |
| **证据门槛 Evidence Gate** | 进入下一主轴阶段前，AND 哪些 evidence kind 必须过 | 复用 `artifact` Quality Profile + 阶段策略 |

对应本平台已有能力：

| 已有 | 用法 |
|------|------|
| `Environment.type` | `dev / test / staging / pre / prod / dr` → **主轴层级** |
| `Environment.purpose` | `feature / business / loadtest / integration / uat / …` → **同层用途拆分 / 验证轨落点** |
| 多套并行测试环境 | 多个 Environment 同行 `type=test`、不同 `name`（如 `test-biz` / `test-perf-a`） |
| Artifact 六项证据 + misc | CI/CD Job 写证据；门禁读证据，不读「测完没有」口口相传 |
| DeployUnit × lane | 同环境隔离流量/数据，不必为每种测试新建环境（轻量场景） |

#### 4.6.2 推荐拓扑

```text
构建流水线（Shift-left，不占发版阶段）
  unit_test / coverage / sast / sca / image_scan → 写进制品证据
        │
        ▼
┌──────────────────────── 发版单 · 晋升主轴（有序）────────────────────────┐
│                                                                          │
│  [dev · feature] ──► [test · business] ──► [staging] ──► [pre] ──► [prod]│
│       │                    │                  │            │             │
│       │                    │ 验证轨（并行）     │            │             │
│       │                    ├─ track: e2e/功能   │            │             │
│       │                    ├─ track: 集成（可与 staging 合并）              │
│       │                    ├─ track: 压测 ──► env test-perf-*（可多套）   │
│       │                    └─ track: 安全/渗透 ──► env 或仅证据 Job        │
│                                                                          │
└──────────────────────────────────────────────────────────────────────────┘
        进入下一主轴阶段前：主轴环境部署成功 + 必选 track 全部 passed（证据 gate）
```

**原则：**

1. **主轴短**：通常 3～5 段（开发 → 业务测试 → 集成/预发 → 生产）；不要为每种测试类型加一段主轴。  
2. **验证轨宽**：功能 / 集成 / 压测 / 安全是 **并行轨**，不是下一站火车票。  
3. **能左移的不占环境**：单测、SAST、SCA、镜像扫在构建流水线完成，进发版单前就应基本过门。  
4. **要环境的才部署**：E2E、联调、压测、部分安全测试 → 部署到 `type+purpose` 匹配的环境（或泳道）。  
5. **多套并行**：同一 `purpose=loadtest` 可有多套 Environment 实例；发版单 track 绑定「其中一套」或「池中领取」。  
6. **过轨的产出是证据**，不是「再开一张发版单」。

#### 4.6.3 验证轨模型（挂在主轴阶段上）

```text
ReleaseStage（主轴，environment_id = 业务测试环境）
  tracks[]:
    track_key          // e2e | integration | loadtest | security | custom
    required           // 是否挡住 advance 到下一主轴阶段
    status             // pending | deploying | running | passed | failed | skipped
    environment_id     // 可选：并行落到另一套环境（压测机房）；空=用主轴环境
    purpose            // 期望 purpose，创建/绑定时校验
    artifact_bindings  // 若落另一环境，需该环境制品（可同 digest 晋升登记）
    evidence_reqs[]    // 期望的 evidence kind + 阈值引用（或复用 profile）
    execution_ref      // session_id / pipeline_task_id / 外部检测单号
    owner / note
```

| track_key（建议 catalog） | 典型落点 | 证据去向 |
|---------------------------|----------|----------|
| `e2e` / `functional` | 主轴 `test+business` 或同环境 | misc `e2e` 或分型表（后续） |
| `integration` | `staging+integration`（可升为主轴一段） | misc / 联调报告 |
| `loadtest` | **并行** `test+loadtest`（可多实例） | misc `loadtest`（p99、错误率） |
| `security` | CI 已覆盖 SAST/SCA；环境侧渗透用独立 env 或外部工单 | 已有 `sast/sca/image_scan` + misc |
| `uat` | 主轴 `pre+uat` | 人工 admission |

**小型团队**：可不建 tracks，只靠主轴 + 制品 QualityEval。  
**中型**：主轴 3 段 + 压测/安全两条 optional/required tracks。  
**大型**：压测环境池 + 必选轨 + criticality 决定哪些轨 required。

#### 4.6.4 多套测试环境并行

```text
空间内环境实例（示例）：

  type=dev   name=dev-feature     purpose=feature
  type=test  name=test-biz        purpose=business     ← 主轴「测试」段
  type=test  name=test-perf-a     purpose=loadtest     ← 轨 A
  type=test  name=test-perf-b     purpose=loadtest     ← 轨 B（并行另一场压测）
  type=test  name=test-sec        purpose=general      ← 安全轨（可后续加 purpose=security）
  type=staging name=staging       purpose=integration
  type=prod  name=prod            purpose=online
```

发版单行为：

- 主轴阶段绑定 `test-biz`：业务回归部署与验证。  
- track `loadtest` 可选绑定 `test-perf-a`（或从池分配）：**同 change_ref / 同 digest** 推送到该环境并登记制品 → 部署 → 压测 Job 写证据 → track.passed。  
- 两套压测互不阻塞对方；**主轴 advance** 只看 `required=true` 的轨。

池化（P3）：`environment_pool` 按 purpose 租借，避免发版单写死机器名。

#### 4.6.5 和流水线、会话的分工（测试场景）

| 活动 | 谁做 |
|------|------|
| 单测 / 覆盖率 / SAST / SCA / 镜像扫 | **构建 Pipeline** → 证据 |
| 部署到测试/压测环境 | 发版单阶段或 track：`open-execution` 或直发 |
| 跑 E2E / 压测脚本 | **Pipeline / Job**（测完写证据）；或外部平台回调证据 API |
| 人工点确认「业务验收通过」 | 阶段/轨 `admission` 或 `ack` |
| 生产放量 | **ReleaseSession / Program**（与测试轨无关） |

禁止：把「功能→集成→压测→安全→生产」画成一条发布流水线 DAG 当作发版状态机。

#### 4.6.6 进入下一主轴阶段的门禁（汇总）

```text
advance(stage → next) 当且仅当：

  1. 本阶段部署意图已完成（直发成功或 Session completed）
  2. 本阶段所有 required tracks 均为 passed 或 skipped(有权)
  3. 目标阶段制品已绑定且 QualityEval 按 criticality × 环境 on_fail 通过
  4. 若 next 为生产：admission 策略满足（人工确认 / 审批）
```

#### 4.6.7 环境 purpose 缺口（可选增强）

现有 catalog 已覆盖业务测试 / 压测 / 联调 / UAT。若安全测试长期占独立环境，可在 `TYPE_TEST` 下增补：

- `purpose=security`（安全测试 / 渗透）

未增补前：用 `test+general` 专环境 + track_key=`security` 表达即可。

### 4.7 不同环境对「生产发布」要求不同（审批 / 直发 / 质量门）

#### 4.7.1 行业怎么处理

行业把「进这个环境要满足什么」做成 **环境级保护规则（Environment Protection Rules）**，而不是全局一套生产策略。对标：

| 产品 | 做法 |
|------|------|
| **GitHub Environments** | 每环境可配：Required reviewers、Wait timer、Prevent self-review、Deployment branches |
| **GitLab Protected Environments** | 按环境指定谁能 deploy；与 CI job `environment:` 绑定 |
| **Azure DevOps / Harness** | Environment / Pipeline 上挂 Approvals、Checks；生产与预发规则可不同 |
| **云效 / CodeArts** | 环境开启「发布审批」；不同环境开关独立 |

共性拆成 **三道不同性质的门**（不要揉成一个「要不要审核」布尔就完事）：

```text
① 质量门（机器）     制品证据 / QualityEval —— 已有
② 路径门（客观约束）  能否直发、封网窗口、策略白名单 —— deploy_control 已有
③ 审批门（人）       谁点头才能 open-execution / 推进 —— **P2.5 已落地** builtin Ticket + SoD（OA Provider 后置）
```

「有的生产要审核、有的不要」= **按 Environment 实例配置③**（再叠加①②），例如：

| 环境 | is_production | require_approval | direct_deploy | 说明 |
|------|---------------|------------------|---------------|------|
| 内部演示 prod-demo | true | **false** | allow 或 deny | 生产级但低合规 |
| 支付 prod-pay | true | **true** | deny | 必须发版单 + 人批 |
| 灰度 prod + canary | true | true / 轻量确认 | deny | 可与正式在线不同审批人 |
| 灾备 dr | true | true | deny | 常与 prod 同级或更严 |

#### 4.7.2 我们已落地 vs 缺口

| 能力 | 落点 | 状态 | 作用 |
|------|------|------|------|
| `Environment.is_production` | CMDB | **已落地** | 派生默认管控；标识生产级 |
| `Environment.require_approval` | CMDB + 环境表单/列表标签 | **已落地** | 为 true 时 ensure Ticket；open-execution 要求 admission=passed |
| `DeployPolicy.direct_deploy` | `mdeploy/deploy_control` | **已落地并硬接入** | 生产默认 `deny` 单元页直发；须受控来源或破窗 |
| 封网窗口 / 策略白名单 | deploy_control | **已落地** | 客观「何时可发」 |
| 制品 `gate_enabled` / `on_fail` | artifact × 环境 | **已落地** | 按环境宽严不同的质量门 |
| 发版单阶段 `admission` | apprelease | **P2.5 已落地** | Ticket 终态同步；兼容 lite Admit/Reject |
| 审批引擎（待办/通过/驳回/禁自批） | apprelease + env SoD | **P2.5 builtin + P3 个人待办** | 空间全部 / 仅我的；OA Provider 后置 |

权威边界（已有文档）：

- `deploy_control`：**不管「谁批」**；`RequireApproval` 不驱动本包。  
- `AUTHZ_DESIGN`：产品审批门闸留在业务流，**不并进 mcenter Policy**。

#### 4.7.3 定稿：三门放行 + 审批薄域（Provider）；流水线不当审批引擎

**放行顺序（不变）**

```text
CreateServiceDeploy / open-execution(env=X) 之前：

  [CMDB]     环境可部署？（lifecycle BlocksDeploy）
  [Artifact] 若 gate_enabled → QualityEval（on_fail=block|warn）
  [Control]  Evaluate → 窗口 / 白名单 / direct_deploy vs source
  [Release]  若 env.require_approval == true
               → 发版单本阶段 admission 必须为 passed（背后是 ApprovalTicket 终态）
               → 否则拒绝（提示去审批 / 打开 OA 链接）
             若 require_approval == false
               → 跳过人工审批门（质量门与路径门仍生效）
```

**配置真相源**：`Environment.require_approval`（每环境实例可不同）。  
**不**新建「生产全局必须审批」。

**产品立场**

- 企业多级 / 表单 / 抄送 / 条件分支 → **对接飞书 / 钉钉 / 企微**，流程定义留在 OA。  
- 未接入时 → 平台 **builtin 内置审批** 兜底（功能够用，刻意比 OA 窄）。  
- **禁止**用流水线 DAG 实现「审批模板 ≈ 企业审批流」。

**为什么不用 Pipeline 当审批引擎**

| 做法 | 问题 |
|------|------|
| 审批节点 = Job，模板 = 流水线模板 | 与「流水线不管人工细节」冲突；和 Session wait 重复 |
| 追求与飞书同功能的模板 | 在 CI 里重做 OA，边界失控 |
| 待办在流水线运行页 | 体验差；OA 待办应在 IM |
| 驳回后改单再审 | Pipeline 终态与业务单纠缠 |
| 发版 / 授权 / 破窗都要审 | 每类一条「审批流水线」→ 模板爆炸 |

行业：GitHub Environment reviewers、GitLab approvals、Harness Approvals 都是 **独立门闸记录**；流水线最多 **等待** 该记录。飞书/钉钉是外部 Provider。

**推荐结构**

```text
业务单据（发版单阶段等）
  → ApprovalTicket（薄域）
       provider: builtin | feishu | dingtalk | wecom
       status: pending | approved | rejected | canceled
       → admission 同步为 passed | failed
  → 放行 open-execution

流水线（可选）：Job approval_wait 挂起直到 Ticket 终态
               （同款 release_session_open wait，不是审批 UI）
```

**「审批模板」= 策略配置，不是 Pipeline Template**

```text
ApprovalPolicyTemplate
  provider              // 默认 builtin；空间可切 OA
  builtin:
    approver_roles[] / approver_users[]
    mode: any | all     // P2 只做这两种
    forbid_self: true
    timeout_hours
  external:             // feishu/dingtalk/wecom
    oa_template_code    // 流程在 OA 侧维护
    form_field_mapping  // 发版单字段 → OA 表单
```

环境 `require_approval=true` 时选用空间默认或环境覆盖的 Template。

**builtin 够用清单**

| 做 | 不做 |
|----|------|
| 角色/指定人待办、通过/驳回+意见 | 可视化多级表单设计器 |
| 禁自批、简单超时 | 转交/加签/条件分支/抄送树 |
| 站内「我的待办」 | 与飞书待办双写（OA 模式以下游为准） |

**API 衔接**

```text
POST .../stages/{stage_key}/request-admission  → 确保 Ticket(pending)
POST .../approvals/{ticket_id}/admit|reject      → 仅 builtin Provider
OA Webhook                                       → Ticket 终态 → admission
```

**流水线唯一合法角色**：可选 `approval_wait` 挂起；禁止用多人确认节点仿 OA。

**外部 OA（P3）**：创建实例 → 用户在 IM 批 → 回调 Webhook → Ticket 终态；平台只存映射与审计。

#### 4.7.4 与 deploy_control 的配合（Blueprint 冻结后）

| 场景 | 预期 |
|------|------|
| 生产 `direct_deploy=deny` + `require_approval=true` | 必须发版单 → 人批 admission → `source=application_release` 开会话/部署 |
| 生产 `direct_deploy=deny` + `require_approval=false` | 必须发版单（或破窗），但**可无人批**直接 open-execution |
| 非生产默认 `direct_deploy=allow` | 日常调试仍可单元页直发；发版单可选 |
| 破窗 breakglass | 仍走 deploy_control；**不自动豁免** require_approval（除非破窗策略显式声明） |

`deploy_source`：新路径用 `application_release`；旧 `blueprint` 只读兼容。Evaluate 在 `direct_deploy=deny` 时承认 `application_release` 与合法破窗（P2 改 Evaluate）。

### 4.8 回滚 / 补救（Rollback · 定稿落地）

#### 4.8.1 原则

1. **发版前锁定基线**：进入某环境执行（`open-execution`）之前，把该环境各成员「当前可回滚目标」写入 `stage.baseline`，之后不以「此刻线上漂移」覆盖（除非显式 RefreshBaseline，需权限）。  
2. **基线来自已有部署事实**，不另造影子库：优先 **最近一次成功的 `ServiceDeploy`**，并与 **DeployUnit.workload_spec.artifact_*** 对齐校验。  
3. **默认人工逐服务回滚验证**（`remediation_mode=manual`）；自动批量仅作显式选项，适合低 criticality / 演练。  
4. 发版单只编排意图与进度。成员执行 **按 Diff 分叉**（权威：[DEPLOY_UNIT_ROLLBACK.md](../../../docs/DEPLOY_UNIT_ROLLBACK.md) §0.2）：有制品/配置 Diff → 有切流形态则先 `RestoreBaselineServing`，再进程内 `RollbackDeployUnit`（须 `deploy:rollback`，**不再** HTTP 202）；无 Diff 且切流偏离 → **只**恢复切流，不写 `ServiceDeploy`。  
5. **维护期单单元换版本**主入口是单元独立页，**不是**本补救。不另做「回退对象」。双槽有 Diff 也可在单元页滚（适配器含切流）；禁止再规定「多槽必须进发版单才能换版本」。无 Diff 的错流：会话未办结走会话动作；办结后走本补救「只恢复切流」。  
6. **关单后仍可补救**：`completed` / `aborted` / `failed` 不重开整张单 status，仍允许对本阶段 `POST .../remediation`（须已有 baseline）。办结后阶段仍落到 `failed`（原 §4.8.4）；发版单 `outcome` 保持关单时的值。

#### 4.8.2 基线快照模型

```text
StageBaseline（写入 stage.baseline，按成员）
  captured_at
  capture_reason          // open_execution | manual_refresh
  members[]:
    service_id
    deploy_unit_id
    // 回滚指针（至少填一类，推荐齐全）
    baseline_service_deploy_id   // 最近 success 的 ServiceDeploy.id（首选）
    artifact_id / artifact_ref / artifact_tag / artifact_digest
    config_release_no            // 若有配置钉扎
    workload_artifact_tag        // 捕获时 WorkloadSpec 上的标识（对照用）
    lane_id / slot_role           // 采集时的泳道与槽；蓝绿切回流用 slot_role
    source                       // service_deploy | workload_spec | mixed
    note                         // 如「无成功部署记录，仅 workload 期望态」
```

**捕获算法（每个 member × 目标环境）**

```text
1. 解析 DeployUnit（service_id × environment_id × 默认 lane/slot 策略）
2. QueryServiceDeploy：deploy_unit_id + status=success，按 create_at DESC 取 1 条
   → 记 baseline_service_deploy_id + artifact_* + config_*（来自记录及 spec_snapshot）
3. 读 DeployUnit.workload_spec.artifact_id/ref/tag
   → 若与步骤 2 的 digest/tag 不一致：仍以 ServiceDeploy 为准写入 baseline，
     并在 note 标记 drift_warning（UI 提示「期望态与最近成功部署不一致」）
4. 若无任何 success 部署：允许仅用 workload_spec 作为弱基线；
   若二者皆空 → 该成员 baseline=empty，回滚按钮 disabled 并说明原因
5. 原子写入 stage.baseline；此后 open-execution 才允许进行
```

已有能力对齐：

| 已有 | 用途 |
|------|------|
| `ServiceDeploy` + `spec_snapshot` 中 artifact_digest 等 | 审计与回滚源 |
| `POST /service_deploy/rollback`（`from_service_deploy_id`） | 按历史成功记录重建一次部署 |
| `RollbackFromDeployId` | 新记录溯源 |
| `WorkloadSpec.artifact_*` | 单元当前期望制品标识 |
| Session 内 `deploy.roll` / 切流 | 生产形态下的人工回滚放量 |

#### 4.8.3 补救单（Remediation）

```text
ReleaseRemediation
  id
  application_release_id
  stage_key / environment_id
  mode                    // manual（默认）| auto_batch
  status                  // pending | in_progress | completed | aborted | failed
  target                  // baseline（默认，回到发版前快照）
                          // | specified（指定某次历史 ServiceDeploy / artifact）
  members[]:
    service_id
    baseline_service_deploy_id / artifact_id   // 从 baseline 拷贝或用户改指
    status                // pending | rolling | verified | done | skipped | failed
    session_id / service_deploy_id             // 本次回滚产生的执行
    verified_by / verified_at
```

#### 4.8.4 默认流程：人工逐服务（推荐）

```text
发版单阶段异常或用户主动「发起回滚」
  → POST .../stages/{key}/remediation { mode: manual }
  → 基于 stage.baseline 生成 Remediation
  → UI：成员列表，每服务 CTA「回滚该服务」

对单个服务（用户已点「回滚」= 已确认目标=基线；进程内执行，不再 HTTP 202）：

  0. **先判 Diff**（该成员 live/最近成功 vs `baseline_service_deploy_id`）
     · 无 Diff 且切流已在基线 → 该行 disabled
     · 无 Diff 且切流偏离 → **只做步骤 1**，成员 verified；不产生 ServiceDeploy、不计回滚次数
     · 有 Diff → 步骤 1（有切流形态时）+ 步骤 2
  1. **收回流量**（有泳道/切流形态时；直发无 lane 则跳过）
     · 金丝雀 / 多槽 canary·gray：`PromoteWeight(weight_percent=0)` → 100% slot_a
       禁止按 `baseline.deploy_unit_id` 切到 slot_b（采集时末次成功可能在金丝雀槽）
     · 蓝绿：`SwitchTraffic(to=baseline.slot_role)`（采集时的接流色）
     · 灰度（SHAPE_GRAY）：`SwitchTraffic` 到基线槽
     内部 Go 调 traffic.RestoreBaselineServing，落 TrafficOp 账本；**不** 202、**不**开会话
  2. **对齐制品**：`RollbackDeployUnit(to=baseline_service_deploy_id)`（回滚族状态；须 `deploy:rollback`）
  3. 有步骤 2 时：成员 status=verified/done；交卷面 `last_release` 取该回滚部署（outcome=rolled_back），
     不是正向 Session「已办结」
  4. 发版单成员行 overlay 补救态：已按基线回滚，不计入「发布 n/N 已办结」
  5. 全部必回成员 done → Remediation.completed
     → CompleteRemediation 将阶段 rolling_back → failed，并清空 execution_ref
     → 同环境执行锁与 open-execution busy 409 随即解除
     → 发版单可 close(outcome=rolled_back) 或继续修复后重推（新 change_ref 建议新单）
```

流量恢复失败不得把成员标成成功（制品已滚也标 failed，允许再点回滚）。直发无流量形状 = 只做制品回滚仍算该成员成功。

**禁止默认**：一键对全员自动 rollback 且无人确认（高 criticality）。

#### 4.8.5 可选：自动批量

```text
mode=auto_batch 仅当：
  · 用户显式选择，且
  · 空间策略允许，且
  · 成员 criticality 均 ≤ 阈值（如仅 low/medium）
行为：按 baseline 顺序（或 entry 最后）对**有 Diff** 的成员批量 `RollbackDeployUnit` 并自动 complete（仅 direct 形态）；无 Diff 成员跳过，不造回滚记录。  
蓝绿/金丝雀形态仍强制落入 manual（自动不替人看验证）。manual 的切流分叉见 §4.8.1。
```

#### 4.8.6 与正向发布的关系

| 时机 | 行为 |
|------|------|
| `open-execution` 前 | **必须** CaptureBaseline（幂等：已有则跳过，除非 refresh） |
| 正向 Session 进行中 | baseline 不变；**禁止**创建补救、禁止成员回滚、禁止单元版本回滚。切流/钉旧版只走会话。须先办结或取消正向 |
| 热修单 | 同样捕获基线；按基线回仍回本单 baseline（通常是事故前版本）；执行仍按 Diff 分叉 |

#### 4.8.7 API（补）

```text
POST /{id}/stages/{stage_key}/capture-baseline
POST /{id}/stages/{stage_key}/remediation          // 创建补救
POST /{id}/remediations/{rid}/members/{service_id}/rollback  // 开单服务回滚
POST /{id}/remediations/{rid}/members/{service_id}/ack-verify
POST /{id}/remediations/{rid}/complete
```

### 4.9 热修通道（Hotfix · 独立设计）

#### 4.9.1 是否符合行业主流？

| 做法 | 行业评价 |
|------|----------|
| **同一套发布系统 + 缩短路径（fast-track）** | **主流推荐**（MinimumCD「Single Path to Production」、Octopus「Debunking the Hotfix Pipeline Myth」）：紧急变更仍走熟悉、可审计的同一条路，只裁剪非必要站与轨 |
| 另建独立「热修流水线/热修产品」跳过门禁 | **反模式**：紧急时用最少验证的路径，往往引入更大事故；两套路径长期分叉 |
| 仅 breakglass 单元页直发 | 应急逃生，**不是**热修主叙事；审计重、易滥用 |

**定稿**：热修 = `path_profile=hotfix` 的 **ApplicationRelease 特例**，**不是**第二套编排引擎，也不是 Pipeline 模板市场里的「热修流水线」。  
与 breakglass 正交：热修仍走发版单 +（通常）审批/会话；破窗是管控豁免。

#### 4.9.2 热修发版单行为

```text
ApplicationRelease.path_profile = hotfix

创建时必填：
  · incident_ref / reason（事故单号或原因，审计）
  · change_ref（修复提交）
  · members（通常子集，blast radius 最小）

路径裁剪（**P2 落地口径**）：

  · **不**强制 HotfixPathPolicy 硬拦；创建时可由用户自选或 **套用软建议**
    （`GET /suggest-path`：hotfix 建议 test→prod 或仅 prod）
  · 空间 Extras 自定义类型序 / 环境覆盖 = **后置**
  · 验证轨：仍不强制 tracks；critical 保留制品 gate
  · 质量门：仍执行；on_fail=block 的生产门 **不豁免**（除非破窗）
  · 审批：builtin Ticket + SoD；hotfix 独立 ApprovalPolicyTemplate = 后置
  · 执行：生产默认 Session；full_link 仅当 ≥2 服务必须同泳道同发

仍必须：
  · CaptureBaseline（§4.8）
  · deploy_source=application_release
  · 完整事件与关单 outcome
```

#### 4.9.3 与 standard 对比

| | standard | hotfix |
|--|----------|--------|
| 主轴 | 空间默认全路径 | 缩短（策略配置） |
| 验证轨 | 按 criticality 必选 | 默认不挡；可策略强制少数 |
| 审批模板 | 默认 / 环境 | 可换 hotfix 模板 |
| 基线回滚 | 有 | 有（更关键） |
| 构建 | 同一构建/晋升体系 | **同一**；禁止「热修专用未扫制品」入生产（gate 说了算） |

#### 4.9.4 产品入口与界面口径（P2 软引导）

- 应用发布创建页：路径档卡片 + 右侧引导（典型路径 / 怎么选 / 场景 / 创建后步骤）。  
- **路径与档位关系（定稿）**：
  - **硬要求**：≥1 可用环境；热修另须 `incident_ref` 或 `remark`。  
  - **软引导**：标准建议完整主轴（有什么站勾什么站，不强制 4 站）；热修建议 ≤2 站（测试→生产或仅生产），过长黄字可提交。  
  - **不**硬拦热修路径长度；**P3 已落地** `suggest-path` 软建议 + 一键套用。  
- 列表用标签 `hotfix` 区分。  
- **不做**独立顶级菜单「热修中心」。
- 文案原则：热修 = 同系统缩短路径 + 强制原因；**不是**第二套流水线，**不**豁免生产 quality block。

### 4.10 其他运营项（按行业主流定稿）

#### 4.10.1 成员应用并发锁（G3）

```text
约束：同一 namespace + environment_id 下，任意「成员应用集合有交集」的两单
      至多一个 stage 处于 releasing | rolling_back
      （一单可跨多应用：成员上每个 application_id 都参与互斥，
       避免「支付应用单」与「支付+账务联发单」在同环境同时放量）

冲突：open-execution / remediation 返回 409 + 进行中的 release_id
例外：不同环境可并行（测与产同时存在两单的不同 stage）
```

#### 4.10.2 阶段打回（G4）

```text
POST /{id}/stages/{stage_key}/retreat
  · 目标 stage + 下游「已触达」（非 pending/skipped）→ status=ready
  · 清空 execution_ref（保留 remediation_id）、bindings[].session_id、verified_at
  · **不**删 baseline；再次 open-execution 前可 capture-baseline?force_refresh
  · 按环境重新套用 admission（require_approval → pending，否则 none）
  · 焦点 current_stage_key 回到被打回 stage
  · 已关闭发版单不可打回 → 开新单
  · 不引入 needs_reverify 枚举（与 ready 同义，避免状态膨胀）
```

#### 4.10.3 配置与代码同单（G5）

- 成员/绑定可带 `config_release_no`（已有 ServiceDeploy 字段）。  
- 捕获 baseline 时一并快照配置发布号；回滚默认连同配置回退（与 `RollbackServiceDeploy` 拷贝行为一致）。  
- 纯配置发布：可建 `change_kind=config_only` 发版单（P2）；仍走同套阶段/审批。

#### 4.10.4 职责分离 SoD（G6）

```text
环境治理：
  forbid_self_approve: true（默认）
  executor_roles[]     // 可执行 open-execution 的角色
  approver_roles[]     // 可 admit 的角色

空间策略（可配置，§17.12）：
  apprelease.require_critical_sod_disjoint
  · 开：发版单含 critical 成员时，审批环境的 approver∩executor 必须为空
  · 关（默认）：仅环境编辑软提示，不硬拦
```

例外：**平台超级管理员**（有效超管）可自批准入，便于联调与验收；普通用户仍受 `forbid_self_approve` 约束。空交集门禁是 **角色集配置** 约束，不提供超管绕过（应改环境角色或关空间开关）。

#### 4.10.5 Soak 观察窗（G9）

- `stage.min_soak_minutes`：对标 GitHub Environment wait timer；默认 **0**。  
- **计时**：`advance(mark_passed=false)` → `verified` + 写 `verified_at`。  
- **放行 `mark_passed=true`**：
  - `min_soak_minutes == 0`：允许从 `releasing`（或任意非终态）直接 `passed`（可不经 verified）。  
  - `min_soak_minutes > 0`：必须已是 `verified` 且 `now - verified_at >= min_soak`，否则 400。  
- 创建时可经 `target_path[].min_soak_minutes` 写入阶段。

#### 4.10.6 变更来源约束（G10）

- 环境或空间策略：`allowed_change_ref_patterns`（如仅 `refs/tags/v*` 或 main SHA）。  
- 生产/hotfix 可不同；校验在 start / bind-artifacts。

#### 4.10.7 通知（G7）

- 先发齐 `flow/event`（created/started/admission_*/execution_*/stage_advanced/closed/promote_requested）。  
- **出站 Webhook**：空间 `apprelease.notify_webhook_url`（§18.1）；兼容飞书自定义机器人 JSON。  
- 官方 IM SDK / 通知中台 → 仍延期。

#### 4.10.8 明确非目标（防膨胀）

- 自研大 OA；流水线仿审批流；GitOps 替代 Session；发版单内镜像复制/迁移引擎；跨 NS 发版；Blueprint UI；默认全自动指标回滚（G8 留 P3 Provider）。

---

## 5. 端到端主路径

### 5.1 黄金路径（Golden Path）

```text
① 构建流水线
   build → push(env=test registry) → RegisterArtifact(test)
   → QualityEval（criticality × profile）

② 创建发版单（应用发布）
   选 members（可跨多个应用的多个服务；一单管整次联发）+ change_ref
   选路径 test → staging → prod（主轴按环境，不按应用拆）
   绑定各成员在 test 的制品（校验 environment_id + gate）

③ 测试主轴阶段（如 test-biz）
   部署到业务测试环境 → 功能/回归
   并行验证轨（可选）：
     · loadtest → test-perf-* 部署 + 压测 Job 写证据
     · security → 安全环境或仅证据
   required 轨全部 passed 后才可 advance

④ 晋升到预发/生产制品
   触发「晋升流水线」或 Job：同 digest 推目标 registry
   → RegisterArtifact(target, promoted_from_id=…)
   → 发版单绑定目标环境制品；gate 再评

⑤ 生产阶段
   open-execution 前 CaptureBaseline
   execution_mode=single|full_link → Session / Program
   用户在工作台 roll / 切流 / 验证 → complete
   → 发版单阶段 passed → 关单 outcome=success

⑥ 若需回滚（任意已执行阶段）
   基于 baseline → Remediation(mode=manual 默认)
   → 逐服务回滚验证 → outcome=rolled_back 或修复后新单
```

> 开发部署 = 主轴首段 `dev`；测试复杂性 = **主轴一段 + 多轨并行**（§4.6）；热修见 §4.9。### 5.2 质量门口（发布准入）

```text
进入某阶段「releasing」或创建 ServiceDeploy 之前：

  对每个 member：
    1. 存在 artifact_id 且 artifact.environment_id == stage.environment_id
    2. 若环境 gate_enabled：
         QualityEval 按 AppService.criticality + 平台 Profile
         on_fail=block → 拒绝；warn → 可释放但 UI 强提示
    3. DeployUnit 存在且环境 active
```

**原则**：门槛是 **策略**，不是流水线步骤；流水线只负责把证据写进制品。

### 5.3 流水线扮演的角色（收窄）

| 允许 | 禁止 |
|------|------|
| 构建、测试、扫描、推镜像、RegisterArtifact | 用节点模拟蓝绿四阶段 |
| `release_session_open` / `release_program_open` + wait | 代调 switch / promote / continue_batch |
| 晋升推送 Job | 作为发版单状态机的唯一实现 |

发版单 **可以没有** 关联流水线（纯手工选已有制品开会话）——这对热修 / 二次放量很重要。

### 5.4 全链路发布的位置

```text
应用发布（意图：可跨应用多服务 · 可跨环境推进）
    └── 某一生产阶段 open-execution(execution_mode=full_link)
            └── ReleaseProgram（同环境 · 多服务 · 共享 release_tag）
                    └── N × ReleaseSession
```

- **应用发布（发版单）**：这次要发 **哪些服务（可跨应用）**，以及它们在 **多个环境** 间怎么推进。  
- **全链路发布（Program）**：某一环境内，这些服务怎么 **一起放量**。  
二者正交，菜单分离；深链互通。一单多应用时，生产阶段 `full_link` 的成员集即发版单 `members[]`（或其子集策略，见 open-execution）。

---

## 6. 产品信息架构

### 6.1 菜单（定稿）

```text
研发交付
  └── 发版计划
        ├── 应用管理          ← Application 元数据（仓库/服务）
        ├── 应用发布          ← 发版单列表（跨应用多服务发布意图；唯一发布入口）
        └── 应用制品

运维部署
  ├── 服务部署（DeployUnit）
  ├── 发布会话
  └── 全链路发布（ReleaseProgram）
```

说明：
- 菜单名「应用发布」是产品入口；**单据语义是多服务发版单**，不是「点进某个应用再只发该应用」。  
- 应用详情可保留「发布」Tab 作深链（筛该应用相关发版单）；**不再**用应用列表充当「应用发布」菜单。  
- 准入待办页路由保留（`/develop/release-approvals`），**不占侧栏**；从发版单列表/详情进入即可。

### 6.2 页面职责

| 页面 | 职责 |
|------|------|
| 应用管理 | 应用与服务元数据；详情 Tab：**概览 / 服务 / 发布 / 制品摘要 / 操作记录** |
| 应用发布（列表） | **跨应用**发版单列表；可按主应用筛选；主 CTA「新建发版单」；创建后回本列表 |
| 发起发布向导 | 独立页：选 **多应用多服务成员** + 环境路径（禁止 Modal） |
| 发版单详情 | Hero + 阶段时间线 + **跨应用成员矩阵** + 跳转 Session/Program |
| 应用制品 | 保持现有；发版向导内嵌选品（按成员服务选） |
| 全链路/会话 | 保持运维执行面；展示来源发版单链接 |

### 6.3 应用详情「发布」Tab（深链，非主入口）

- 当前各环境：最新可用制品、gate 灯、运行版本（若可从 DeployUnit 读）。  
- **CD 就绪（I1）**：`GET /visible-environments` + `GET /cd-readiness`（`mdeploy.release:read`，OpenAPI）；Hub **禁止**再直调 `GET /environment` 当唯一源。阻塞码走本包 `catalog.cd_blockers`。  
- 与本应用相关的进行中发版单（该应用在 `members[]` 或主应用标签命中）。  
- 主 CTA：**发起发布**（可预填本应用服务为成员；用户仍可继续添加其他应用的服务）。  
- disabled 时必须说明原因：无服务 / 无可用制品 / 环境未 active / catalog 会挡 open-execution 的 blocker（`access_unbound` 仅警告）。

---

## 7. API 草图（包 `mdeploy/apprelease`）

> 前缀：`/api/devops-server/v1/application_release`（或 `/apprelease`）  
> Catalog：`GET .../catalog` —— 前端禁止私自 OPTIONS。

| API | 说明 |
|-----|------|
| `POST /` | 创建 draft（成员 + 路径） |
| `GET /{id}` | 详情 + `executions[]` / `admissions[]` 水合 |
| `GET /approvals` | **P2.5 已落地**：准入 Ticket 列表（待办/历史） |
| `GET /suggest-path` | **P3 已落地**：按 path_profile 软建议环境序（HotfixPathPolicy；不强制） |
| `GET /visible-environments` | **I1**：发版可见环境；`release:read`；不要求 `cmdb.env:read` |
| `GET /cd-readiness` | **I1**：服务×环境就绪；blocker / warning catalog 同源 |
| `open-execution` `session_type` | **I1**：空则按 DeployUnit 档案推断；`multi_slot` 禁止静默 `direct`；须 `intended_session_type` |
| `change_kind` 字段 | **P3 进行中**：code \| config_only \| mixed（catalog）；见 §17.6 |
| 空间 Extras `allowed_change_ref_patterns` | **P3 进行中**：Start/写路径校验 change_ref |
| `POST /{id}/stages/{stage_key}/request-promote` | **P2.5 已落地**：触发晋升模板 `RunPipeline`；写入 `execution_ref.promote_pipeline_task_id` |
| `PATCH /{id}` / `PUT /{id}` | **P2.5 已落地**：draft 可改成员/路径；in_progress 仅 name/remark/change_ref 等展示字段 |
| `POST /{id}/start` | draft → in_progress；设焦点与首阶段 admission；**不**强制已绑制品（制品在 bind / open 强制） |
| `POST /{id}/stages/{stage_key}/bind-artifacts` | 绑定本环境制品。`service_id`+`auto_latest`：单服务合并绑定；无 `service_id` 的 `auto_latest`：全员绑定。制品未齐保持 `pending`，齐则 `ready`。无可用制品 → `APPRELEASE_NO_AVAILABLE_ARTIFACT` |
| `POST /{id}/stages/{stage_key}/capture-baseline` | 锁定回滚基线。`service_id`：只采该成员并合并；空则全员采集。`force_refresh` 刷新已有成员 |
| `POST /{id}/stages/{stage_key}/open-execution` | 先保证 baseline；入参 `execution_mode=single\|full_link`；admission 门；同阶段重开见 §15.4 |
| `POST /{id}/stages/{stage_key}/advance` | `mark_passed=false`→verified；`true`→passed（含 soak） |
| `POST /{id}/stages/{stage_key}/retreat` | 阶段打回 |
| `POST /{id}/stages/{stage_key}/admit` | **P2-lite 兼容**：准入通过（有 pending Ticket 时委托 Ticket 决裁） |
| `POST /{id}/stages/{stage_key}/reject-admission` | **P2-lite 兼容**：准入驳回 |
| `POST /{id}/stages/{stage_key}/request-admission` | **P2.5 已落地**：确保 builtin ApprovalTicket(pending) |
| `POST /approvals/{ticket_id}/admit` | **P2.5 已落地**：builtin Ticket 通过 → admission=passed |
| `POST /approvals/{ticket_id}/reject` | **P2.5 已落地**：builtin Ticket 驳回 → admission=failed |
| `POST /{id}/stages/{stage_key}/remediation` | 发起回滚补救（默认 manual） |
| `GET /remediations/{rid}` | 补救单详情 |
| `POST /remediations/{rid}/members/{sid}/rollback` | 单服务回滚 |
| `POST /remediations/{rid}/complete` | 补救办结 |
| `POST /{id}/close` | 关单 + outcome |

关联字段回写：

- `ReleaseSession.application_release_id`（新列；`blueprint_run_id` 保留兼容）  
- `ReleaseProgram.application_release_id`  
- `ServiceDeploy.deploy_source = application_release`（新增枚举；旧 `blueprint` 只读兼容）

事件（`flow/event`）：

- `application_release.created|started|stage_advanced|execution_opened|baseline_captured|remediation_*|closed`

权限：

- 写操作：`application_release.create|advance|close|remediation`（authz catalog 后续补）。  
- 热修创建可要求更高 perm（如 `application_release.hotfix`）。  
- SoD：approver_roles / executor_roles（§4.10.4）。
---

## 8. 前端与交互规约（对齐现有 Skills）

- 列表 / 详情 / 表单：Hero + 卡片；直角按钮；Tab 锚定 `?tab=`。  
- 发起发布、发版单详情：独立页，不用 Modal 塞复杂流。  
- 返回：足迹返回，否则落到「应用发布」列表。  
- 主按钮 disabled：Tooltip / 文案写清原因。  
- 枚举：一律 catalog。

---

## 9. 分期落地

### P0 — 叙事与入口（可无新表）

1. ~~菜单收敛：应用管理 + 应用发布（发版单列表）单入口~~ **已落地**  
2. ~~应用详情增加「发布」Tab~~ **已落地**（`AppReleaseOverviewPanel`）  
3. ~~文档迁至 mdeploy/apprelease~~ **已落地**

### P1 — 发版单 MVP

1. ~~表 + 包骨架~~ **已落地**（`mdeploy_application_releases` / remediations）  
2. ~~Create / Bind / Open Session / Advance / Close~~ **已落地**  
3. ~~CaptureBaseline~~ **已落地**  
4. ~~Remediation manual~~ **已落地**  
5. ~~并发锁~~ **已落地**  
6. ~~发版单列表/详情/发起向导~~ **已落地**（`/develop/release-records*`）  
7. ~~Session 回写 application_release_id~~ **已落地**  
8. 主轴按环境；暂不强制 tracks — **已落地**

### P2 — 生产、全链路、热修与管控衔接（**已关单 · 2026-08-30**）

**已接线并收口**

1. `open-execution` `full_link` → `ReleaseProgram`  
2. P2-lite admission：`admit` / `reject-admission` + `forbid_self`  
3. `deploy_source=application_release` Evaluate + Session roll  
4. `path_profile=hotfix` + incident/remark；路径人手裁剪  
5. `retreat` + soak / `verified_at`  
6. C4 执行面终态同步；禁重开；事件最小集；双向跳转  

**移出 → P2.5 / P3**：见 §16。

### P3 — 体验与治理

1. OA Provider（飞书/钉钉/企微）。  
2. 空间默认主轴/轨/热修策略；环境池。  
3. 通知通道；DORA 衍生指标。  
4. 可观测门禁 Provider（可选）。  
5. ~~多应用薄批次~~ **已落地**：一单 `members[]` 可跨应用；不再单列为后置能力。

## 10. 验收标准（P1）

1. 从应用详情或「应用发布」列表发起发版单（可含 **多应用多服务** 成员）→ 绑定 test 制品 → 打开 Session → 办结 → 阶段 passed → 关单 success。  
2. gate `on_fail=block` 的制品无法 `open-execution` / 无法 CreateServiceDeploy。  
3. 跨环境不能选错 `environment_id` 的制品。  
4. 发版单详情可一跳进入对应 Session；Session 可一跳回发版单。  
5. 全程 **无** Blueprint API 调用；流水线仅可选出现在构建/晋升。  
6. 同环境两单若成员应用集合有交集，第二单 open-execution 冲突（§4.10.1）。

---

## 11. 风险与缓解

| 风险 | 缓解 |
|------|------|
| 发版单做成第二套 Program | 发版单禁止 roll/切流 API；只 open/bind/advance/close/remediation |
| 用户仍去单元页直发生产 | `deploy_control` 对生产 deny direct；引导发版单 |
| 晋升体验断层 | P2 `request-promote`；不把推送逻辑写入 apprelease |
| 基线为空无法回滚 | Capture 时明确 empty + disabled 原因；引导先有成功部署 |
| 热修变成逃逸门禁 | hotfix 不豁免生产 quality block；与 breakglass 分权 |
| 自动批量回滚误伤 | 默认 manual；auto 仅低 criticality + 显式选择 |
---

## 12. 文档与代码索引

| 文档 | 关系 |
|------|------|
| **本文** | 应用发布权威方案（`mdeploy/apprelease`） |
| [README.md](./README.md) | 本包索引 |
| [../DESIGN.md](../DESIGN.md) | 发布中心三层模型 |
| [../READMD.md](../READMD.md) | mdeploy 包索引 |
| [../release_program/README.md](../release_program/README.md) | 全链路执行面 |
| [../discovery/RELEASE_PROGRAM.md](../discovery/RELEASE_PROGRAM.md) | Program 产品模型 |
| [../deploy_control/README.md](../deploy_control/README.md) | 直发/破窗管控 |
| [../service_deploy/](../service_deploy/) | 部署记录与 rollback API |
| [../../flow/application/README.md](../../flow/application/README.md) | 应用/服务元数据（被引用） |
| [../../flow/artifact/DESIGN.md](../../flow/artifact/DESIGN.md) | 制品与质量门（被调用） |
| [../../flow/README.md](../../flow/README.md) | Pipeline 执行器 |
| [../../flow/blueprint/README.md](../../flow/blueprint/README.md) | **Frozen** |
---

## 13. 评审清单

- [ ] 同意包归属：`mdeploy/apprelease`（非 flow）  
- [ ] 同意方案 1 + Blueprint 冻结 + 菜单「应用发布」  
- [ ] 同意主轴 × 验证轨、三门、审批 Ticket+Provider  
- [ ] 同意回滚 / 热修 / §4.10；P1 含 baseline/remediation/并发锁  
- [ ] `deploy_source` = `application_release`
---

## 14. 行业对比总评与缺口清单（2026-08-30 review）

### 14.1 总评

相对主流（DORA CD、Artifact Promotion、GitHub/GitLab Environments、Progressive Delivery、云效应用发布），本方案在 **分层、制品门槛、环境推进、放量工作台、审批 Provider** 上方向正确。  
原缺口 G1–G7 与模型澄清已落入 **§4.8–§4.10**；下文保留对照与非目标，避免范围回潮。

### 14.2 已对齐（保持）

| 行业能力 | 本方案 |
|----------|--------|
| 构建与部署分离 / 同 digest 晋升 | 原则 1、6 + Artifact |
| 环境保护规则（质量/路径/审批） | §4.7 三门 |
| Progressive Delivery 人机协同 | Session / Program |
| 测试并行轨 vs 串行车站 | §4.6 |
| 审批对接 OA + 薄内置 | §4.7.3 |
| 变更可审计单据 | ApplicationRelease |
| Blueprint 冻结 | 避免双编排 |

### 14.3 高优先级缺口 — 落地状态

| # | 缺口 | 状态 |
|---|------|------|
| G1 | 回滚 / 补救 | **已定稿 §4.8**（baseline + manual 默认） |
| G2 | 热修通道 | **已定稿 §4.9**（path_profile，同系统缩短路径） |
| G3 | 成员应用并发锁 | **已定稿 §4.10.1**（按成员应用集合互斥，非「整单单应用」） |
| G4 | 阶段打回 | **§4.10.2 已按落地修订**；实现已接线；P2 收口验收 |
| G5 | 配置与代码 | **已定稿 §4.10.3**；**未关单**（移出本阶段） |
| G6 | SoD | **已落地** 环境级角色门 + forbid_self；critical 空交集见 §17.12（空间开关） |
| G7 | 通知 | **已定稿 §4.10.7**；事件最小集 = P2；出站 Webhook = **§18.2**；IM SDK 延期 |

### 14.4 中优先级 — 落地状态

| # | 缺口 | 状态 |
|---|------|------|
| G8 | 自动可观测门禁 | 非目标至 P3 Provider |
| G9 | Soak | **§4.10.5 已按落地修订**；实现已接线 |
| G10 | change_ref 约束 | **§4.10.6**；移出本阶段关单 |
| G11 | 持续部署自动晋升 | 保持非目标 |
| G12–G14 | 预览环境 / 列车 / DB 引擎 | 非目标或外围 |
| G15 | 签名强制 | artifact gate 配置 |
| G16 | DR 路径 | 主轴可含 `type=dr` |
| G17 | DORA | P3 从发版单+remediation 衍生 |

### 14.5 模型澄清 — 已拍板

| # | 结论 |
|---|------|
| C1 | `execution_mode` 在 `open-execution` 入参，不挂整单 |
| C2 | 审批卡在 open-execution / 生产直发前 |
| C3 | required 轨失败只挡 advance，不自动整单 failed |
| C4 | Program.completed / 独立 Session.completed → 阶段 **verified**（不自动 passed）；failed/cancelled → 阶段 **failed**。**P2 收口已落地**（`SyncExecutionTerminal`） |
| C5 | 构建不自动建发版单 |

### 14.6 明确非目标

- 自研大而全 OA；流水线仿企业审批流  
- **独立热修引擎 / 热修专用流水线产品**（用 path_profile 代替）  
- GitOps 调谐器替代 Session  
- 发版单内执行镜像复制 / DB migration 引擎  
- 跨 Namespace 联合发版；Blueprint UI  
- 默认全自动指标回滚  

### 14.7 分期（与 §9 一致）

P1：发版单 + baseline + manual remediation + 并发锁（**已关单，带延期项见 §15**）  
P2：hotfix + deploy_source + full_link + admission-lite + retreat/soak（**收口中**）  
P2.5：Ticket/SoD、tracks、promote、HotfixPathPolicy、PATCH、gate_snapshot  
P3：OA / 通知 / DORA / 可观测  

---

## 15. 阶段实施 Review 与关单纪律（2026-08-30）

> **纪律（产品+工程共同遵守）**  
> 1. 每完成一个分期（P0/P1/P2…），必须做 **设计 ↔ 落地整体 Review**。  
> 2. 落地中出现设计未覆盖的场景/分支：**先补本文设计，再改代码或勾选「已落地」**。  
> 3. 只有该阶段 **关单条件全部满足**，才允许开下一阶段实施。  
> 4. 禁止用「部分接线」把分期勾成完成；延期项必须写入本节并调整 §9。

### 15.1 阶段裁决

| 阶段 | 裁决 | 说明 |
|------|------|------|
| **P0** | **关单** | 菜单/Tab/文档迁包与设计一致 |
| **P1** | **关单（带延期）** | MVP 主路径可验收；§15.2 延期项不阻塞 P2，但须在 P2 收口或 P2.5 消化 |
| **P2** | **关单（2026-08-30）** | 工程冒烟通过；产品 QA 见 §15.7 |
| **P2.5** | **关单（2026-08-30）** | §16.4 Review；P3 项明确延期 |
| **P3** | **已关单** | §17.17；Webhook Provider 骨架落地；OA SDK 延期 |
| **P3+** | **进行中** | §18；通知 Webhook 等按痛点 |

### 15.2 P1 对照与延期

| 设计/验收项 | 落地 | 处理 |
|-------------|------|------|
| Create/Bind/Open(single)/Advance/Close | 有 | OK |
| CaptureBaseline + manual Remediation | 有 | OK |
| 同环境成员应用并发锁 | 有（跨发版单，按成员应用集合） | OK；同单重开见 §15.4 |
| 制品跨环境校验 | bind 时校验 | OK |
| 发版单 → Session 跳转 | 详情有 | OK |
| Session → 发版单回跳 | **无** | **P2 收口 R4** |
| `flow/event` 发齐 | **无** | **P2 收口 R5**（最小集） |
| Describe 水合执行面摘要 | **无** | P2 收口或 P2.5 |
| `PATCH` draft | **无** | P2.5 |
| `gate_snapshot` | **无** | P2.5；门禁仍靠 CreateServiceDeploy |
| start 校验首阶段制品 | **无**（有意简化） | **设计已改**：start 不强制；open 强制绑定+基线 |
| apprelease 层二次 QualityEval | **无** | 保持依赖 Deploy 门；P2.5 可加预检 |

### 15.3 审批（P2-lite → P2.5 Ticket）

```text
P2.5（已关单）：
  env.require_approval == true
    → start / advance 进焦点 / retreat 时 ensure ApprovalTicket(pending)
    → POST .../request-admission 幂等 ensure（兜底）
    → POST .../approvals/{id}/admit|reject → Ticket 终态 + admission 同步
    → 兼容 POST .../admit|reject-admission（有 pending Ticket 则委托）
    → open-execution 要求 admission=passed
    → GET /approvals 空间级准入待办/历史（非个人「我的待办」）
  env.require_approval == false
    → admission=none；不建 Ticket；不挡 open-execution

仍不做（→ P3+）：
  · 个人「我的待办」、OA Provider / Webhook
  · critical 强制 approver∩executor 为空
```

**已知**：环境级 SoD + 个人待办 + critical 空交集（空间开关）均已落地；OA Provider 后置。

### 15.4 落地暴露的新分支（设计补全）

#### A. `full_link` 前置条件

```text
execution_mode=full_link 时：
  · session_type ∈ {canary, gray, blue_green}（与 ReleaseProgram 一致）
  · 成员 ≥ 2（来自请求 members 或阶段 bindings）
  · 每成员必有 lane_id（可共用请求级 lane_id）
  · 阶段内对应服务必须已 bind artifact
  · 单服务发版单不可 full_link → 400
```

#### B. 同阶段重复 `open-execution`（原设计未写）

```text
定稿：
  忙等按成员计（一张单多个执行面）：
  · 单服务 open：该服务 bindings.session_id 已有值 → 默认 409；force=true 只废弃该成员会话引用
  · 其它成员即使阶段已是 releasing 也可以继续「去发布」，保留已开成员的 session_id
  · full_link：已有 Program 引用 → 默认 409 / force 废弃 Program 引用；已有单服务会话则允许再开全链路
  force=true（写权限 + 审计）：
    → **默认不**自动 Cancel 旧 Session/Program
    → 可选 cancel_abandoned=true：尽力 Cancel 旧执行面（失败不阻断新开）
    → **保留** baseline / 其它成员 bindings / gate_snapshot
    → 事件 execution_opened 带 force=true、可选 cancel_abandoned 与 abandoned_* 标签
```

#### C. Program / Session 终态与阶段状态（C4）

```text
定稿（已实现）：
  · Program.completed → 匹配 execution_ref 的阶段 → verified + verified_at
  · Program.failed | cancelled → 阶段 failed
  · 独立 Session（无 ReleaseProgramId）同样映射；Program 成员 Session 不单独回写（避免提前 verified）
  · 不自动 passed；passed 仍须显式 advance(mark_passed=true)（含 soak）
  · 已 passed/skipped 的阶段不被终态回写覆盖
```

#### D. Remediation 与正向执行并存

```text
定稿（已实现）：
  补救创建时若 stage.status=releasing → 400
  「先 retreat 或办结 Session/Program」
```

#### E. 热修路径

见 §4.9.2 修订：P2 = 人手缩短路径 + 原因必填；非策略引擎。

### 15.5 P2 关单条件（Checklist）

- [x] 本文 §4.7 / §4.9 / §4.10 / §7 / §9 / §15 与代码行为一致  
- [x] **R2** 同阶段 releasing 禁止重复 open  
- [x] **R3** C4：Program/独立 Session 终态 → verified/failed  
- [x] **R4** Session/Program 详情可跳回发版单；发版单可跳 Program  
- [x] **R5** 最小事件：`created|started|execution_opened|admission_*|stage_advanced|closed`  
- [x] **R6** lite 自批：`forbid_self`（create_by 不得 admit）  
- [x] **R8** §9 移出项不再勾成 P2 完成  
- [x] **工程冒烟**：`go test ./mdeploy/apprelease/...`（busy-open / soak / full_link validate / hotfix reason / self-admit）  

**裁决（2026-08-30）**：**P2 关单**。  
产品端到端冒烟（真实环境 admit→open、full_link 双服务等）见 §15.7，作为上线前 QA，**不阻塞**进入 P2.5 设计与实现（仍建议重启 server 后手工走一遍主路径）。

### 15.6 下一动作

1. ~~设计对齐 + Review~~  
2. ~~P2 收口实现（R2–R6）~~  
3. ~~工程冒烟 + P2 关单~~  
4. ~~进入 P2.5（§16）落地与 Review~~  
5. **P2.5 已关单** → **P3 进行中**（§17）

### 15.7 产品冒烟清单（上线前 QA）

```text
□ require_approval 环境：非创建人 admit → open-execution
□ 创建人 admit 被拒绝（forbid_self）
□ releasing 阶段再次 open → 409/冲突
☑ Session/Program 办结 → 阶段自动 verified（自动化：smoke-apisix-apprelease-program C4）
□ soak>0：未满窗 passed 被拒
□ retreat 后可重新 bind/open；基线仍在
□ hotfix：无事故号创建失败；短路径可创建
☑ full_link：双服务 + 泳道 + canary + 入口网关染色（自动化：smoke-apisix-apprelease-program）
☑ Session/Program 详情可回跳发版单（产品页已落地）
```

工程命令：`make smoke-apisix-apprelease-program`（需本地 APISIX + gateway smoke）。

---

## 16. P2.5 — 审批加深、晋升与草稿能力

> **状态：已关单（2026-08-30）**  
> 原则：仍不把流水线当审批引擎；不恢复 Blueprint UI。

### 16.1 范围（优先级）

| 优先级 | 项 | 说明 | 关单归属 |
|--------|-----|------|----------|
| **P0** | `PUT /{id}` draft | 草稿改成员/路径/备注；in_progress 禁止改路径 | **本阶段** |
| **P0** | open/bind 质量预检 | QualityEval；`on_fail=block` 时拒绝 | **本阶段** |
| **P1** | `gate_snapshot` | bind/open 时写入阶段只读快照 | **本阶段** |
| **P1** | `request-promote` | 晋升 Pipeline；可省略 template_id → 空间默认 Extras | **本阶段** |
| **P1** | Describe 水合 | session/program 摘要；admissions[] | **本阶段** |
| **P2** | ApprovalTicket + `request-admission` | builtin；同步 admission；`GET /approvals` | **本阶段** |
| **P2** | SoD 角色 | 环境 approver_roles / executor_roles + forbid_self_approve | **本阶段** |
| **P3** | HotfixPathPolicy | 自动建议裁剪路径 | **P3 已落地软建议**（硬拦后置） |
| **P3** | tracks / change_ref 正则 / `change_kind=config_only` | 按痛点再开 | **延期 P3** |
| **延后 P3+** | OA Provider、`approval_wait` Job、auto_batch | | **延期**（force 重开已迁 §17） |

### 16.2 P2.5 关单纪律

同 §15：落地 → Review → 偏差补设计 → 关单 → 才进 P3。

### 16.3 落地清单

| 项 | 状态 |
|----|------|
| `PUT /{id}` Update draft/展示字段 | **已落地** |
| bind/open 质量预检 + `gate_snapshot` | **已落地** |
| 草稿编辑独立页 `release-records/:id/edit` | **已落地**（members / path / path_profile / 备注） |
| Describe `executions[]` / `admissions[]` 水合 | **已落地** |
| `request-promote` → RunPipeline | **已落地**（可省略 template_id，回落空间默认） |
| ApprovalTicket + request-admission / admit|reject | **已落地** |
| SoD 角色（approver/executor + forbid_self） | **已落地** |
| 发版准入待办 `GET /approvals` | **已落地**（空间级，非个人「我的待办」） |
| 空间默认晋升模板 | **已落地** |

### 16.4 P2.5 Review 与关单（2026-08-30）

#### 对照结论

| §16.1 本阶段项 | 代码/前端 | 判定 |
|----------------|-----------|------|
| Update draft | `impl.UpdateApplicationRelease`；编辑页 | 一致（动词为 **PUT**，非 PATCH） |
| 质量预检 + snapshot | `evaluateStageGates` @ bind/open | 一致 |
| request-promote | `hydrate_promote.go` + 空间 Extras 回落 | 一致 |
| Describe 水合 | `hydrateDetail` | 一致 |
| Ticket / SoD / 待办 | admission_ticket + api/sod + 列表页 | 一致 |
| HotfixPathPolicy / tracks | — | **有意未做** → P3 |

#### 落地暴露 / 设计补全

| 主题 | 说明 | 定稿 |
|------|------|------|
| HTTP 动词 | 设计早期写 PATCH；实现为 PUT | **以 PUT 为准**（§7 已写） |
| 准入待办 | §15.3 曾写「不做独立待办」 | **已做空间级列表**；个人「我的待办」仍后置 |
| in_progress 展示字段 | API 可改 name/remark 等；前端仅草稿全量编辑页 | **可接受**；in_progress 轻量改备注按需再开 |
| open force 重开 | §15.4B 可选 force | **P3 已落地**（§17.2） |
| critical 空交集 | SoD 角色门已有；强制空交集未做 | **P3 已落地** §17.12 |

#### 关单条件（Checklist）

- [x] §16.1 **P0–P2** 项均已落地或写入延期表  
- [x] §16.1 **P3 / 延后** 未误勾成本阶段完成  
- [x] DESIGN §4.7 / §7 / §15.3 与 Ticket/SoD/待办行为一致（本 Review 已修过时表述）  
- [x] 草稿成员/路径有独立编辑页（非 Modal 硬塞）  
- [x] 工程冒烟：`go test ./mdeploy/apprelease/...` 通过（2026-08-30）  

**裁决（2026-08-30）**：**P2.5 关单**。  
下一阶段 **P3** 见 **§17**。

---

## 17. P3 — 按痛点加深（进行中）

> **状态：进行中（2026-08-30）** → **已关单，见 §17.17**  
> 原则：每开一项先写清范围与验收；不一次吞掉 Hotfix/tracks/OA。

### 17.1 候选池（未开勿勾完成）

| 项 | 说明 | 状态 |
|----|------|------|
| **open-execution `force`** | 废弃旧执行引用后重开 | **已落地** |
| HotfixPathPolicy | 自动建议裁剪路径（软建议优先） | **已落地**（`GET /suggest-path` + 套用按钮；硬拦/空间自定义序后置） |
| **change_kind + change_ref 正则** | 变更类型与空间引用约束 | **已落地**（§17.6；tracks 后置） |
| **tracks 验证轨骨架** | 声明 + 手工决裁 + advance 门 | **已落地**（§17.8；并行执行后置） |
| OA Provider / 个人待办 | 飞书钉钉企微；「我的待办」 | **个人待办 + Webhook Provider 已落地**（§17.10/§17.16）；官方 SDK 延期 |
| critical 强制 approver∩executor 空 | SoD 加深 | **已落地**（§17.12；空间开关） |
| auto_batch 补救 | 低 criticality 批量回滚 | **已落地**（§17.14） |

### 17.2 首切片：`force` 重开执行面

**动机**：Session/Program 卡死、误开模式、或需换会话类型时，不必整单 retreat 清路径。

**范围**

```text
POST .../open-execution
  body.force: bool（默认 false）
  body.cancel_abandoned: bool（默认 false；仅 force=true 时有意义）

force=false（默认，不变）：
  releasing|rolling_back + 有效 execution_ref → 409

force=true：
  · 权限：与 open-execution 相同（写权限 + executor SoD）
  · 内存废弃旧 execution_ref / bindings.session_id；保留 baseline、制品绑定、gate_snapshot
  · 默认不 Cancel 旧 Session/Program
  · 可选 cancel_abandoned=true：尽力 Cancel 旧执行面（失败只记日志，不阻断新开）
  · 继续走既有 single / full_link 创建路径
  · 审计：execution_opened 事件携带 force / abandoned_* / 可选 cancel_abandoned

前端：
  · 阶段已有执行引用时，开执行弹窗展示警告 +「强制重开」确认开关
  · 勾选强制后默认勾选「同时取消旧执行面」
  · 未勾选强制则提交仍走默认（后端 409）；勾选后带 force=true
```

**非目标**：force 绕过 admission / 质量门 / SoD；Cancel 失败阻断新开。

**验收**

- [x] 无 force 时 busy 仍 409  
- [x] force=true 可再开新 Session，旧 id 写入事件标签  
- [x] baseline / 制品绑定保留（实现：仅清 execution_ref 与 session_id）  
- [x] 详情弹窗可强制重开  
- [x] `cancel_abandoned` 可选尽力 Cancel  
- [x] `go test ./mdeploy/apprelease/...` 通过  
- [x] 工程冒烟：`make smoke-apisix-apprelease-program`  

**首切片状态（2026-08-30）**：**已落地**；**cancel_abandoned（2026-09-04）** 已补。

### 17.4 次切片：HotfixPathPolicy 软建议（路径套用）

**动机**：热修仍靠人手勾环境，易勾满主轴；需要「一键套用建议」而非硬拦。

**定稿（本切片）**

```text
GET /application_release/suggest-path?path_profile=standard|hotfix
  · 读取当前空间 status=active 环境
  · 按内置类型序挑站（每 type 至多 1 个，同 type 取 name 序首个）
  · standard：dev → test → staging → pre → prod → dr（有什么站建议什么站）
  · hotfix：仅 test → prod（缺 test 则仅 prod；均缺则尽力回落并 hint）
  · hotfix 建议站数 ≤ 2
  · soft=true：创建/更新仍不强制；不校验「必须等于建议」

前端（创建/草稿编辑）：
  · 环境路径旁「套用建议路径」→ 覆盖当前勾选为建议序
  · 切到 hotfix 且已选 >2 站：软提示可套用（不自动改）

非目标（本切片不做）：
  · 空间 Extras 自定义类型序 / 环境覆盖策略
  · 硬拦「热修路径过长」
  · tracks / 热修专用审批模板
```

**验收**

- [x] suggest-path 对 standard/hotfix 返回有序 environment_id  
- [x] 单测覆盖类型挑选与 hotfix ≤2  
- [x] 创建/编辑页可一键套用  
- [x] 不改变 Create/Update 硬校验（仍仅 ≥1 站 + hotfix 原因）  

**次切片状态（2026-08-30）**：**已落地**。

### 17.6 三切片：变更类型 + change_ref 约束（tracks 后置）

**动机**：候选池「tracks / change_ref / config_only」一次吞会膨胀。本切片先落地 **变更身份与类型**（审计/过滤/空间策略）；完整验证轨执行面另开。

**范围**

```text
1) change_kind（发版单字段）
   · 枚举：code（默认）| config_only | mixed
   · Catalog 下发；创建/草稿可改；详情/列表可展示
   · config_only：Start 时若 members 均无 config_release_no → 400（提示补配置发布号）
   · 不改 open-execution / 质量门 / 审批；不豁免制品绑定

2) change_ref 正则（空间策略）
   · Namespace.Extras 键 apprelease.allowed_change_ref_patterns
   · 值：每行一条 Go regexp（避免逗号拆坏 {n,m}）；空=不约束
   · 非空 change_ref：Create/Update/Start 须命中任一模式
   · 空间已配置模式时：Start 要求 change_ref 非空
   · 空间编辑页可配；与默认晋升模板同区

非目标（本切片不做）：
  · tracks[] 模型 / advance 必选轨 / 并行环境轨执行
  · 环境级 allowed_change_ref_patterns（仅空间）
  · hotfix 专用另一套正则
  · OA / 个人待办
```

**验收**

- [x] catalog 含 change_kinds  
- [x] Create/Update/Start 遵守上述校验  
- [x] 空间可配置 patterns；未配则行为与今日一致  
- [x] 创建/编辑页可选变更类型；详情展示  
- [x] 单测覆盖 regexp OR 与 config_only Start  

**三切片状态（2026-08-30）**：**已落地**。

### 17.8 四切片：验证轨骨架 + advance 门（手工决裁）

**动机**：§4.6 验证轨长期空缺；完整并行环境/Job 执行面过大。本切片落地 **声明 + 手工决裁 + advance 硬门**，执行面后置。

**范围**

```text
ReleaseStage.tracks[]:
  track_key   // catalog：e2e | loadtest | security | integration | custom
  required    // true → 挡住 mark_passed=true
  status      // pending | passed | failed | skipped
  label/note  // 可选展示与决裁备注
  decided_by / decided_at

API：
  PUT  /{id}/stages/{stage_key}/tracks
       body.tracks[] 整表替换（draft / in_progress 且阶段未 passed）
  POST /{id}/stages/{stage_key}/tracks/{track_key}/decide
       body.status=passed|failed|skipped + remark
  Advance(mark_passed=true)：所有 required 须为 passed|skipped，否则 400
  Retreat：轨 status 回 pending，清 decided_*

前端（详情）：
  · 阶段卡片展示轨列表与状态
  · 「配置验证轨」弹窗（catalog 多选 + required）
  · 进行中可「通过 / 跳过 / 失败」决裁
  · 通过并推进时若有未决必选轨：disabled + 原因

非目标：
  · 轨绑定并行 environment_id / 独立 open-execution
  · 压测 Job 自动回写 / evidence_reqs
  · 创建向导强制配轨（本切片详情配置即可）
  · OA / tracks 审批模板
```

**验收**

- [x] catalog 含 track_keys / track_statuses  
- [x] SetTracks + DecideTrack 持久化  
- [x] Advance 硬拦未完成 required  
- [x] Retreat 重置轨  
- [x] 详情可配置与决裁  
- [x] 单测覆盖门禁  

**四切片状态**：已落地。

### 17.10 五切片：个人准入待办（builtin；OA 后置）

**动机**：空间级 `GET /approvals` 混入当前用户不可批的单；审批人需要「我能处理的待办」。完整 OA Provider 过大，本切片只做 **站内个人过滤**。

**范围**

```text
GET /approvals?mine=true|false
  · mine=false（默认 API）：行为与今日一致（空间内 Ticket）
  · mine=true：仅保留「当前用户对阶段环境具备 approver_roles」的 Ticket
  · pending + mine：额外排除禁自批场景下「我是发版单创建人」的单
    （超管 bypass 与 admit 一致，仍可见）
  · 实现：先按 status/ns 扫描（上限 500），内存过滤后再分页
  · 仍受 release:read；决裁仍走既有 SoD

前端（发版准入待办页）：
  · 默认「仅我的」开；可切「空间全部」
  · URL ?mine=1|0 锚定（缺省=我的，URL 干净可不带）
  · Hero 文案区分我的 / 空间

非目标：
  · 飞书 / 钉钉 / 企微 Provider、Webhook、oa_template
  · approver_users 指定人、待办推送角标中台
  · critical SoD 空交集、auto_batch
```

**验收**

- [x] `mine=true` 只返回可批（或超管 bypass）Ticket  
- [x] 禁自批创建人看不到自己的 pending 待办（超管除外）  
- [x] `mine=false` 与今日一致  
- [x] 待办页默认我的；可切全部；刷新保持  
- [x] 单测覆盖可见性规则  

**五切片状态**：已落地。

### 17.12 六切片：critical SoD 空交集（可配置）

**动机**：默认审批/执行角色大量重叠（`ns_admin`/`biz_ops`）；核心服务发版时同一角色既能批又能开执行，SoD 形同虚设。完整「按人拆分」过大；本切片做 **空间开关 + 角色集互斥硬门**。

**范围**

```text
Namespace.Extras:
  apprelease.require_critical_sod_disjoint = "true"|"1"（默认关）

当开关开启且发版单任一成员 AppService.criticality=critical：
  对「RequireApproval=true」的阶段环境：
    ResolveApproverRoles ∩ ResolveExecutorRoles 必须为空
    否则 400，文案列出重叠角色并提示改环境治理角色

校验时机：
  · Start（路径上所有 require_approval 环境，尽早失败）
  · Admit / open-execution（焦点阶段环境；防启动后改角色回退）

前端：
  · 空间编辑：开关「核心服务强制审批/执行角色互斥」
  · 环境表单：审批∩执行非空时黄字提示（开空间开关后会被硬拦）

非目标：
  · 按用户个人拆分（同一人多角色仍可能两边都有）
  · 默认全局强制（避免开箱即挂）
  · OA Provider
```

**验收**

- [x] 开关关：行为与今日一致  
- [x] 开关开 + critical 成员 + 角色重叠 → Start/Admit/Open 400  
- [x] 开关开 + 角色互斥 → 放行  
- [x] 非 critical 成员不触发  
- [x] 空间/环境表单可配可感知  
- [x] 单测覆盖解析与交集门禁  

**六切片状态**：已落地。

### 17.14 七切片：auto_batch 补救（低 criticality）

**动机**：manual 逐服务回滚在演练/低风险环境过慢；完整 Session 自动验证过大。本切片落地 **显式批量 RollbackServiceDeploy**。

**范围**

```text
CreateRemediation mode=auto_batch：
  门禁（全部满足）：
    1) 用户显式选 auto_batch（禁止默认）
    2) 空间 Extras apprelease.allow_auto_batch_remediation=true（默认关）
    3) 发版单成员 AppService.criticality 均 ∈ {low, medium}（有 high/critical → 400）
    4) 阶段已有 baseline；其它与 manual 相同（非 releasing、并发锁）

  行为：
    · 创建补救单后，按 baseline 成员序同步调用 RollbackServiceDeploy
    · 无 baseline_service_deploy_id → 成员 skipped
    · 成功 → member=done + 记 service_deploy_id
    · 失败 → member=failed，继续后续成员
    · 全部 done/skipped → remediation=completed；任一 failed → 保持 in_progress（可手工重试失败成员）

前端：
  · 「补救回滚」弹窗选 manual / auto_batch
  · auto_batch disabled + 原因（空间未开 / 含高危服务）
  · 空间编辑开关

非目标：
  · 蓝绿/金丝雀 Session 自动验证
  · ack-verify 流水线
  · OA Provider
```

**验收**

- [x] mode=manual 行为不变  
- [x] auto_batch 默认被拒（空间未开或高危成员）  
- [x] 合格时批量回滚并可办结  
- [x] 详情可选模式且禁用有原因  
- [x] 单测覆盖 criticality / 空间门  

**七切片状态**：已落地。

### 17.16 八切片：OA Webhook Provider 骨架（飞书钉钉 SDK 后置）

**动机**：builtin 已够用；企业要接外部 OA 时需要 **可回调的 Ticket 通道**，而不是先啃飞书 SDK。本切片落地 **通用 webhook Provider**。

**范围**

```text
APPROVAL_PROVIDER += webhook（catalog）

Namespace.Extras：
  apprelease.approval_provider = builtin | webhook（默认 builtin）
  apprelease.approval_webhook_secret = 共享密钥（webhook 模式必填）
  apprelease.approval_webhook_hint_url = 可选，UI「去外部审批」链接

创建 Ticket（ensurePending）：
  · 按空间 provider 写入 ticket.provider
  · webhook 模式：secret 未配 → 400

决裁：
  · POST .../approvals/{id}/admit|reject → 仅 builtin
  · POST .../approvals/webhook（Auth=false）
       Header X-Approval-Webhook-Secret 或 body.secret
       body: ticket_id, status=approved|rejected, decided_by?, remark?
       · 校验 ticket.namespace 的 secret
       · 仅 provider=webhook 的 pending Ticket
       · 同步 stage.admission（与 builtin 同路径）

前端：
  · 空间编辑：Provider 下拉 + secret + hint URL
  · 待办/详情：webhook Ticket 展示提示；站内通过/驳回 disabled + 原因

非目标：
  · 飞书 / 钉钉 / 企微官方 SDK、模板编码、表单映射
  · 主动 outbound 创建 OA 实例（本切片只收回调）
  · HMAC 签名体（先共享密钥；签名算法后置）
```

**验收**

- [x] 默认 builtin 行为不变  
- [x] 空间切 webhook 后新建 Ticket 为 webhook  
- [x] Webhook 回调可通过/驳回并同步 admission  
- [x] 站内 API 不能决裁 webhook Ticket  
- [x] 密钥错误 / 非 pending → 拒绝  
- [x] 单测覆盖密钥与 provider 门  

**八切片状态**：已落地。

---

### 17.17 P3 Review 关单

| 候选 | 状态 |
|------|------|
| force / Hotfix / change_kind / tracks | **已落地** |
| 个人待办 / critical SoD / auto_batch | **已落地** |
| OA Provider | **Webhook 骨架已落地**（§17.16）；飞书/钉钉/企微 SDK **延期 P3+** |

**裁决（2026-08-30）**：**P3 关单**。下一阶段按产品痛点另开（OA SDK / 通知 / DORA 等）→ **§18**。

### 17.9 P3 关单纪律

同 §15：本切片落地 → 小 Review → 再开下一项；整阶段关单前候选池须有明确「完成 / 延期」表。

---

## 18. P3+ — 运营加深（按痛点）

> **状态：进行中（2026-08-30）**  
> 原则：同 §17 — 每项先写范围与验收；不一次吞 OA SDK / DORA / 通知中台。

### 18.1 候选池

| 项 | 说明 | 状态 |
|----|------|------|
| **发版通知 Webhook** | 关键键事件出站推送（飞书机器人兼容） | **已落地**（§18.2） |
| **空间发版策略表** | 迁出 Namespace.extras；类型化 API | **已落地**（[SPACE_DELIVERY_SETTINGS.md](../SPACE_DELIVERY_SETTINGS.md)） |
| **空间默认主轴类型序** | 发版策略配置类型序；suggest-path 读取 | **已落地**（§18.3） |
| OA 官方 SDK | 飞书/钉钉/企微创建实例 + 回调 | 延期 |
| `approval_wait` Job | 流水线挂起等 Ticket | 延期 |
| DORA 衍生指标 | 从发版单+remediation 统计 | 延期 |
| 可观测门禁 Provider | 自动 soak/指标 | 延期 |

### 18.2 首切片：发版通知 Webhook（出站）

**动机**：§4.10.7 事件已齐；运营需要群里感知「开审 / 开执行 / 关单」，不必等通知中台或 OA SDK。

**范围**

```text
空间 Extras（历史）→ 现写入 **空间发版策略** `notify_webhook_url`：
  apprelease.notify_webhook_url 仅作迁移回落

推送时机：
  RecordReleaseEvent 成功后异步 POST（不阻塞业务 API）
  事件类型 = 既有最小集（created/started/admission_*/execution_opened/
             stage_advanced/closed/promote_requested）

Body（兼容飞书自定义机器人 text + 结构化字段）：
  msg_type / content.text
  event / application_release_id / name / namespace / status /
  current_stage_key / operator / message / labels{}

URL 解析：
  空间发版策略优先；回落环境变量 APPRELEASE_NOTIFY_WEBHOOK_URL
  仅允许 http(s)

前端：
  空间发版策略编辑页配置通知 Webhook URL

非目标：
  · 飞书/钉钉官方 SDK、加签、卡片模板编排
  · 按事件类型细粒度开关 / 订阅人
  · 重试队列 / 死信 / 通知中台
  · 入站回调（与 §17.16 审批 webhook 无关）
```

**验收**

- [x] 配置 URL 后关单/开执行等会 POST；未配置不请求  
- [x] 空间 URL 优先于平台 env  
- [x] 推送失败只打日志，不影响发版单 API  
- [x] 单测覆盖 URL 解析与脱敏  
- [x] 发版策略表单可读写（原 extras 已迁出）  

**首切片状态（2026-08-30）**：**已落地**。

### 18.3 次切片：空间默认主轴类型序

**动机**：§17.4 内置类型序无法表达「本空间没有 staging、主轴要跳过 pre」；计划预留项补齐。

**范围**

```text
SpaceReleasePolicy 新增：
  default_path_profile     // standard|hotfix|空
  standard_path_types[]    // 空=内置
  hotfix_path_types[]      // 空=内置；仍 ≤2 站建议上限

SuggestTargetPath：
  读空间策略对应类型序；hint 标明「空间自定义」

前端：
  发版策略页可编辑；新建发版单预填 default_path_profile

非目标：硬拦路径必须等于建议；按环境 Id 钉死主轴
```

**验收**

- [x] 空间配置 standard 类型序后 suggest-path 按该序  
- [x] 空配置行为与内置一致  
- [x] 新建页预填默认路径档  
- [x] 单测覆盖自定义序  

**次切片状态（2026-08-30）**：**已落地**。

---

## 修订记录

| 日期 | 说明 |
|------|------|
| 2026-08-30 | 初稿：基于方案 1 定稿；对齐 DORA / Artifact Promotion / Progressive Delivery；冻结 Blueprint |
| 2026-08-30 | §4.6：测试复杂性 = 晋升主轴 × 验证轨；对齐 Environment type/purpose 与制品证据；多套并行测试环境 |
| 2026-08-30 | §4.7：环境差异化发布要求；三门模型；`require_approval` 现状与发版单 admission 对接 |
| 2026-08-30 | §4.7.3：审批薄域 + Provider；否定「流水线实现通用审批流」；builtin 兜底与 OA 分工 |
| 2026-08-30 | §14：行业对比总评；缺口与澄清 |
| 2026-08-30 | §4.8 回滚定稿（baseline + manual）；§4.9 热修 path_profile；§4.10 并发/打回/配置/SoD/soak；模型 C1/C2 拍板 |
| 2026-08-30 | **包归属定稿**：ApplicationRelease → `mdeploy/apprelease`；flow 仅被调用（application/artifact/pipeline） |
| 2026-08-30 | 权威设计迁入本目录 `DESIGN.md`；原 `flow/application/APPLICATION_RELEASE.md` 改为指针 |
| 2026-08-30 | **§15 阶段 Review**：P0/P1 关单、P2 未关单；补全 lite 审批/soak/retreat/full_link/重开/C4；纠正提前勾选 |
| 2026-08-30 | **P2 收口实现**：R2–R6；工程冒烟单测；**P2 关单**；新增 §16 P2.5 范围 |
| 2026-08-30 | **P2.5 首切片**：Update draft、bind/open QualityEval 预检与 gate_snapshot |
| 2026-08-30 | **P2.5 次切片**：Describe executions 水合；request-promote → RunPipeline |
| 2026-08-30 | **P2.5 ApprovalTicket**：request-admission；approvals admit/reject；Start/Advance ensure；Describe admissions[] |
| 2026-08-30 | **P2.5 SoD**：环境 approver_roles/executor_roles/forbid_self_approve；admit/open-execution 角色门 |
| 2026-08-30 | **P2.5 准入待办**：GET /approvals 列表页；菜单「发版准入待办」 |
| 2026-08-30 | **跨应用成员**：发版单 members 可跨多个应用；`application_id` 改为主应用可选；并发锁按成员应用集合互斥 |
| 2026-08-30 | **菜单收敛**：删除「应用列表版应用发布」；原发版记录更名为「应用发布」单入口；创建后回列表 |
| 2026-08-30 | **P2.5 空间默认晋升模板**：Extras 键 + RequestPromote 回落；空间表单配置；详情弹窗预填 |
| 2026-08-30 | **P2.5 草稿编辑页**：独立 `/:id/edit` 可改 members/target_path/path_profile；详情「编辑草稿」跳转 |
| 2026-08-30 | **P2.5 Review 关单**：§16.4；Hotfix/tracks/OA/force 明确延期 P3；修 §4.7/§15.3 过时表述 |
| 2026-08-30 | **P3 首切片**：§17；`open-execution force` 废弃旧 ref 重开；详情弹窗强制确认 |
| 2026-08-30 | **P3 次切片**：§17.4 HotfixPathPolicy 软建议；`GET /suggest-path`；创建页「套用建议路径」 |
| 2026-08-30 | **P3 三切片**：§17.6 `change_kind` + 空间 `allowed_change_ref_patterns`；tracks 仍后置 |
| 2026-08-30 | **P3 四切片**：§17.8 tracks 骨架；SetTracks/DecideTrack + Advance 门；详情配置与决裁 |
| 2026-08-30 | **P3 五切片**：§17.10 个人准入待办 `mine=true`；待办页默认仅我的；OA Provider 仍后置 |
| 2026-08-30 | **文案校正**：通篇明确发版单 = 跨应用多服务意图；`application_id` 仅可选主应用标签；删「多应用薄批次」后置表述 |
| 2026-08-30 | **P3 六切片**：§17.12 critical SoD 空交集；空间开关 `require_critical_sod_disjoint`；Start/Admit/Open 硬门 |
| 2026-08-30 | **P3 七切片**：§17.14 auto_batch 补救；空间开关 + criticality≤medium；创建后批量 RollbackServiceDeploy |
| 2026-08-30 | **P3 八切片**：§17.16 OA Webhook Provider；空间切 webhook + `POST /approvals/webhook`；站内不可决裁 |
| 2026-08-30 | **P3 Review 关单**：§17.17；SDK 延期；P0–P3 收口 |
| 2026-08-30 | **P3+ 首切片**：§18；发版通知 Webhook（空间 extras + RecordReleaseEvent 异步出站） |
| 2026-08-30 | **空间交付配置**：`space_release_policy` + `space_build_policy` 双表双 API；详情 delivery Tab；extras 迁移 |
| 2026-08-30 | **P3+ 次切片**：§18.3 空间默认路径档 + 主轴类型序；suggest-path 读策略 |
| 2026-09-13 | **AI CD I1**：visible-environments / cd-readiness / catalog `cd_blockers`；open-execution 按档案推断 session_type。权威 [AI_CD_FIRST_CLASS.md](../../../docs/AI_CD_FIRST_CLASS.md) |
| 2026-09-14 | **补救办结离 rolling_back**：CompleteRemediation 将阶段落到 failed 并清 execution_ref（§4.8.4）；幂等可修已 completed 仍卡锁的单 |
| 2026-09-14 | **发版单详情成员行**：准备轴（制品/基线/门禁）与发布进展（类型+状态）分离；有会话不算发完；Describe 水合 `member_executions` |
| 2026-09-14 | **补救一键回滚含切流**：manual 成员回滚先 RestoreBaselineServing（金丝雀 weight=0 / 蓝绿切回基线槽）再 RollbackServiceDeploy；`last_release.outcome=rolled_back`；成员行 overlay 已回滚 |
| 2026-09-15 | **切片 9 边界**：维护期单单元换版本主入口改为单元页；§4.8 补救按 Diff 分叉；正向会话进行中禁止补救/单元回滚。权威 [DEPLOY_UNIT_ROLLBACK.md](../../../docs/DEPLOY_UNIT_ROLLBACK.md) |
