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
| 发布模型 | **环境编排**。预发 / 灰度 / 正式是发布会话里的阶段，不是环境内的第二套成员表。发版单只做跨服务门槛和一套验证轨（§4.6.11） |
| 全链路发布 | 某一环境内多服务执行面，从发版单阶段一键进入，不合并菜单 |
| Blueprint | **Frozen**；不做 UI；概念迁入发版单；不扩展 |
| 与「版本迭代」 | **已收敛**：删掉「应用列表伪装应用发布」；**应用发布** = 发版单列表单入口；应用元数据仍在「应用管理」 |
| 回滚 | 发版前锁定 baseline（ServiceDeploy + WorkloadSpec）；默认一次回到基线，高/核心成员仍逐服务（§4.8） |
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
5. **编排轴是环境**：主轴按 Environment 推进。预发、灰度、正式是这一次发布会话里的阶段，不是另一种环境，也不是环境卡上的第二轴。验证轨挂在环境上。  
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
| 发布进展 | **发布类型**、**发布状态** | 会话 `completed`，**或** 绑定制品已与集群 live 对齐（免发） |

- **发布方式**（阶段级，见 §4.6.8）：未开执行不猜。开了全链路，阶段上写「全链路」并链到工作台；只开了分服务会话，阶段上写「各自发布」。
- **发布类型**：预发、灰度显示当前会话阶段。正式方式选定后显示直发 / 金丝雀 / 蓝绿分批 / 逐台；还没选时写「未开」。全链路再标「全链路」。未开会话且未对齐 live：显示「未开」。**live == 绑定且无会话**：显示「免发」（不必再开会话）。
- **发布状态**：成员会话 status（catalog）。`awaiting_user` / `open` = 还在放量；`completed` 才绿。无会话但 **集群已运行（live == 绑定）** → 「已对齐」，计入发布办结。副文案用 `phase_hint`，链到会话详情。
- 阶段顶栏「发布」计数 = **已办结（会话完成 ∪ live 对齐）/ 成员数**，全员办结才标绿。禁止「有会话」就绿；**禁止**「已经在跑同一版还逼再开一次会话」。
- 「去发布」在已对齐时降为「强制再发」（配置变、制品未变等）；未对齐时仍直出去发布。
- Describe 水合 `member_executions[]`（按 stage_key + service_id；不落库）。`executions[]` 仍是阶段级摘要，不能替代成员行。

**目标模型（§4.6.11）：** 新建发版单把会话阶段抄进该环境的 `required_phases`。一条会话走完预发、灰度和正式；环境卡仍是一张成员表加一套验证轨。带 `phases` 的旧单只读并提示重建。会话上的 `phase_hint`（等待操作、权重、已切流）是放量提示，界面不要把它叫成会话阶段。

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
打回（retreat，非 pending）：→ ready（清阶段执行面引用与验证结论；**保留**成员上已有会话 Id，便于回看与办结计数；下游已触达一并打回）
  基线冻结不改写。下游若 live≠该阶段冻结基线，回退必须先还原到基线（与单据同一次确认），
  禁止「单据退了、线上还挂着本单版本」。同阶段内只收回流量、不退焦点，仍用独立动作「回上一版」。
  回退后若绑定未变且集群已是该版 → 发布计数认「已对齐」，不必为凑数再发；验证轨仍按规则重做。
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

服务行独立：采/刷基线、开执行、看会话。选制品和换制品只在路径起点、且该环境是 `pending`/`ready`（含打回后）时出现。基线不锁版本；**后续环境只能绑定与上一阶段同源 digest 的制品**（晋升登记，`promoted_from` / 同 digest）。

#### 4.4.1 概念边界（推进 · 晋升 · 运行 · 回退）

| 概念 | 改什么 | 不改什么 |
|------|--------|----------|
| **本单选定** | 路径起点绑定的 digest 血缘 | 不自动出现在下一环境 |
| **已到本环境** | 本阶段绑定与上一阶段同源（同 digest / `promoted_from` 链） | 不等于集群已在跑 |
| **集群已运行** | live == 本阶段绑定 | 不等于「是本单从上一环境晋升来的」 |
| **通过并推进** | 当前阶段 passed，焦点到下一环境 | 不拷镜像、不改下一环境绑定；下一环境若缺同源绑定则拒绝推进 |
| **晋升制品** | 目标环境 Register（logical 同仓库只记账；physical 走推送 Job）+ 绑定 | 不部署 |
| **阶段回退** | 焦点与验证；下游还原到**冻结基线** | 不重采基线 |
| **回上一版** | 当前阶段按冻结基线还原线上 | 可不退焦点 |

UI 禁止再用单独一个「已部署」同时暗示「已到本环境」和「集群已运行」。

晋升模式：

- **logical**（共享 registry / 可拉同一 digest）：目标环境 `RegisterArtifact(digest, promoted_from_id)`，不跑复制 Job。
- **physical**（隔离 registry，默认生产）：`request-promote` 流水线推送后再 Register。

阶段 `passed` **不**自动改下一环境运行态；由用户（或策略）「推进到下一阶段」显式触发——符合 Progressive Delivery「显式晋升」习惯。

### 4.5 默认环境路径（空间级配置，可覆盖）

发版单创建时可选用空间默认 **晋升主轴**（见 §4.6），例如：

```text
dev(feature) → test(business) → prod(online)
生产环境内部：预发 → 灰度 → 正式
```

路径上如果仍排了 `type=pre` 的环境，它是主轴的一站，自己默认只有正式阶段。它和生产环境里的预发阶段是两回事，不要为同一件事排两遍。默认模板不把 `type=pre` 再插进主轴。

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
| `Environment.type` | `dev / test / staging / prod / dr` 是默认主轴。`pre` 只留给还没迁走的旧环境，默认模板不再插入 |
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
│  开发 ──► 测试 ──► 生产                                              │
│    │       │       │                                                    │
│    │       │       ├ 预发：预发单元 · 成员进度 → 发完 → 本阶段验证轨      │
│    │       │       ├ 灰度：灰度槽 · 成员进度 → 发完 → 本阶段验证轨        │
│    │       │       └ 正式：主流量单元 · 成员进度 → 发完 → 本阶段验证轨    │
│    │       └ 默认只有正式                                                 │
│    └ 默认只有正式，通常没有验证轨                                        │
│                                                                          │
└──────────────────────────────────────────────────────────────────────────┘
        进入下一环境：本环境每个已启用阶段都已发布完成，且该阶段必选验证已过
```

**原则：**

1. **主轴短**：通常 2～4 个环节（开发 → 业务测试 → 生产）。预发、灰度、正式排在环节里面，不为此再加主轴环境。不要为每种测试类型加一段主轴。  
2. **验证轨宽**：功能 / 集成 / 压测 / 安全是 **并行轨**，不是下一站火车票。  
3. **能左移的不占环境**：单测、SAST、SCA、镜像扫在构建流水线完成，进发版单前就应基本过门。  
4. **要环境的才部署**：E2E、联调、压测、部分安全测试 → 部署到 `type+purpose` 匹配的环境（或泳道）。  
5. **多套并行**：同一 `purpose=loadtest` 可有多套 Environment 实例；发版单 track 绑定「其中一套」或「池中领取」。  
6. **过轨的产出是挂在 digest 上的证据**，不是「再开一张发版单」，也不是只留在本张发版单上的一句通过。

#### 4.6.3 验证轨（2026-09-29 定稿）

验证轨只回答：「这个环境里，这次还要交出哪类证据？」  
部署是否成功、探针是否就绪、经网关是否走到本服务，是部署结果和部署单元上的连通测试，**不是**一条轨。SAST、SCA、镜像扫描、单测、覆盖率在构建流水线写入制品证据，**不**再占验证轨。

三层，改的频率不同，入口不同：

| 层 | 管什么 | 改一次影响谁 | 主入口 | 不放哪 |
|----|--------|----------------|--------|--------|
| **策略** | 这个环境预填哪些轨、哪条必选 | 同档关键级的发版 | 创建阶段时按环境类型 × 成员最高关键级生成；空间以后可加严，不另做一套脚本 | 不在发版单上临时改必选来绕过 |
| **契约** | 套件在哪个仓库、哪条命令 | 该应用 / 该服务 | 创建应用或服务时配置仓库位置（可指向外部仓库）。命令仍在该仓库的 `.shipdeck/verify.yaml`，平台不保存命令正文 | 不在流水线模板市场为每个服务画一张 DAG；不在发版单填 shell 或改地址 |
| **本次运行** | 这次跑没跑、证据指哪 | 这一张发版单的该发布阶段 | 该阶段成员进度下面的验证：状态、报告、运行 / 通过 / 跳过 / 失败 | 不新开 Tab；不编辑模板 |

```text
ReleaseStage.tracks[]          一个发布阶段里，一种 track_key 一行，彼此并行，无先后。阶段用 step 区分，见 §4.6.11
  track_key                    functional | api | e2e | loadtest | security | integration | custom
  step                         pre | gray | formal。空或 stage 读作正式。一个环境环节里可以有这几步，开哪几步由发版策略决定，见 §4.6.11
  required
  status                       pending | running | passed | failed | skipped
  scope                        application（e2e / integration / loadtest / security）| member（functional / api）
  environment_id               空 = 本阶段环境；非空 = 先把本次 digest 部署到这套环境再跑（压测机房）
  runs[]                       这一行里的多次运行。阶段卡片仍只显示这一行
    subject                    application_id 或 service_id
    pipeline_task_id
    status
    evidence_ids[]
  note / decided_by / decided_at
```

行状态：任一 run 失败则 `failed`。必选、且该出现的套件位置是空的，保持 `pending`。全部应跑的 run 成功才 `passed`。成员没配位置、且该成员不因此必选时，记「无入口」，不算失败。

| track_key | 证明什么 | 范围 | 默认要不要打已部署环境 | 证据 `misc_kind` |
|-----------|----------|------|------------------------|------------------|
| `functional` | 业务功能，可带桩 | 按成员服务 | 否。构建已写出则不必重跑；契约写了 `needs_url` 才对着本环境再跑 | `functional` |
| `api` | 该服务自己的接口契约 | 按成员服务 | 通常要 | `api` |
| `e2e` | 跨服务的用户旅程 | **应用**一条。流量已切到本次版本时打环境入口；还在金丝雀 / 蓝绿 / 灰度未切主流量时打候选，见 §4.6.9 | 要 | `e2e` |
| `loadtest` | 容量与延迟 | 应用一条。`environment_id` 空则打本阶段；非空则先部署到该环境再跑，见 §4.6.4 | 要 | `loadtest` |
| `security` | 环境侧 DAST / 基线扫描 | 应用一条，对着入口 | 要 | `dast`（**不是** `sast` / `sca` / `image_scan`） |
| `integration` | 多服务真实依赖一起工作（可含本次不发布的服务） | **应用**一条，见 §4.6.10 | 要。地址来自该环境已部署的服务，不要求都在发版名单里 | `integration` |
| `custom` | 空间自定 | 不预填 | 看契约 | 同 key |

没有公网入口的成员（例如 Worker）不参与 `e2e` / `loadtest` / `security` 的入口，也不必为此写 E2E。它的进程检查仍走部署探活。

**预填（标准路径，热修不预填。单测不在此列）：**

出现和是否必选分开。没配 `SuiteLocation` 时：该轨按关键级只是可选的，不出现；按关键级是必选的，仍然出现并停在 `pending`（创建页已经把空位置标出来）。配了位置才允许去克隆。

| 轨 | 测试环境 |
|----|----------|
| `e2e` | 配了位置，或成员最高关键级为 critical：出现且必选。都不是则不出现 |
| `api` | 有服务配了位置，或存在 critical 成员：出现。存在 critical 成员时必选，否则可选。critical 成员没配位置则整行停在 `pending` |
| `functional` | 仅当有服务配了位置才出现，默认可选 |
| `integration` | 与 `e2e` 相同 |
| `loadtest` / `security` | 高：仅当配了位置才出现，可选。critical：出现且必选，没配位置也停在 `pending` |
| 开发的正式、生产的正式、任一环节的预发 | 不按上面这张测试表预填。开发和测试默认只有正式这一步；生产默认还有预发和灰度。预发步默认不预填轨，灰度步默认一条 E2E，见 §4.6.11 |

配了位置但该目录的契约没有这条 `command`：不执行，保持 `pending`。平台不编造命令，也不因没写契约自动算通过。

跳过必选轨要单独权限，记下操作者、时间和备注，不和普通发版写入混用。本切片不为此再做一张审批单。

**当前代码：** §4.6.12 第 1 至 5 步已落地。catalog 含 `functional` / `api`，`e2e` 文案为端到端，轨有 `step` 和 `runs`。应用和服务可以保存套件位置；新建标准发版单按发版策略抄下发布阶段，测试环境的正式步按位置和关键级预填。测试插件 `suite_verify` 只读仓库契约里的命令，证据写到制品 misc。发版单不存命令和密码。发版策略可以绑定回归账号，也可以按环境类型勾选预发和灰度。没有 `phases` 的在途单不拆。生产质量门禁可以另选端到端、集成、安全、压测，只认测试或集成环境正式阶段、公网入口的成功 misc。候选和预发入口不算，环境类型对不上也不放行。不改六项默认阈值。

**小型团队**不配套件位置、关键级也不到核心时，测试阶段可以没有轨，只靠主轴部署和构建期六项证据。**中型**按上表预填。**大型**给压测轨填已经存在的 `environment_id`（§4.6.4）。按用途租借环境池仍后置。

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
- `loadtest` 的 `environment_id` 指向已经存在的 `test-perf-a` 时：把本次 digest 部署到那套环境（不新构建）→ 再按 §4.6.9 克隆套件，`TARGET_URL` 用那套环境的入口 → 证据上的 `environment_id` 写 `test-perf-a`。空则打本阶段环境。  
- 两套压测互不阻塞对方；**主轴 advance** 只看 `required=true` 的轨。

池化仍后置：`environment_pool` 按 purpose 租借。现在只允许绑定已有环境，发版单不临时领机器。

#### 4.6.5 和流水线、会话、制品的分工

| 活动 | 谁做 |
|------|------|
| 单测 / 覆盖率 / SAST / SCA / 镜像扫 | **构建 Pipeline** → 六项证据（`flow/artifact` §12） |
| 部署到本阶段环境 | 发版单 `open-execution`（各自发布或全链路）。探活与经网关连通在部署单元上 |
| 功能 / 接口 / E2E / 集成 / 压测 / DAST | **一个**测试插件，按仓库契约跑（§4.6.9、§4.6.10）。不按次生成流水线模板 |
| 人工确认 | 轨上的通过 / 跳过 / 失败。跳过要权限，留下备注 |
| 生产放量 | **ReleaseSession / Program**。与验证轨无关 |
| 下一环境能不能用这版 | 质量门禁读 **digest 上的证据**，不读发版单上的一句「已通过」 |

禁止：把「功能 → 接口 → E2E → 压测 → 安全 → 生产」画成一条发布流水线 DAG；禁止发版单把 shell 或模板 Id 传给执行器。

#### 4.6.6 进入下一主轴阶段的门禁（汇总）

```text
advance(stage → next) 当且仅当：

  1. 本阶段部署意图已完成（直发成功或 Session completed）
  2. 本阶段所有 required tracks 均为 passed 或 skipped(有权)
     passed 来自：本次运行写回的成功证据，或查到的、环境条件相符的已有证据
  3. 目标阶段制品已绑定且 QualityEval 按 criticality × 环境 on_fail 通过
     （含本节写在 digest 上的 misc 证据，一旦该环境的门禁引用了对应 misc_kind）
  4. 若 next 为生产：admission 策略满足（人工确认 / 审批）
```

本环境要点通过时，按 §4.6.11：正式结束线达到（主流量已是本次版本），且正式 purpose 的必选轨已过。预发、灰度的必选轨只卡住下一波次，不单独作为环境通过条件。

#### 4.6.7 环境 purpose 缺口（可选增强）

现有 catalog 已覆盖业务测试 / 压测 / 联调 / UAT。若安全测试长期占独立环境，可在 `TYPE_TEST` 下增补：

- `purpose=security`（安全测试 / 渗透）

未增补前：用 `test+general` 专环境 + track_key=`security` 表达即可。

#### 4.6.8 阶段上的第三问：怎么上（2026-09 补记）

§4.6 拆开了「走到哪个环境」和「要证明什么」。用户在一个环境里还有第三问：**这次怎么放量**。它不是验证轨，也不另开 Tab。

| 问 | 归属 | 主入口 | 不放哪 |
|----|------|--------|--------|
| 走到哪个环境 | 发版单主轴 `stages[]` | 环境条 | 预发、灰度、正式不排成可排序的环境 |
| 这个环境发哪几步 | 会话阶段（`required_phases` 在开单时抄下） | 发布会话里的步骤；发版单只显示门槛 | 环境卡不再按阶段分块 |
| 这一步怎么上 | **正式方式**（直发 / 金丝雀 / 蓝绿 / 逐台 / 全链路） | 进入正式并开执行时选一次 | 预发固定直发，灰度固定走网关白名单盖标；不在验证轨里选 |
| 发完要证明什么 | 环境上的一套验证轨，`purpose` 只表示入口 | 环境卡底部 | 不收染色名单和权重表 |
| 谁能进这次全链路 | 正式阶段的 ReleaseProgram | 全链路工作台；发版单只摘要 | 全链路不用于预发和灰度 |

预发、灰度的做法固定。正式方式在进入正式、第一次开执行时选定，本单本环境内不再改。全链路只作用于已放行的正式阶段。

- **各自发布**：每个服务自己的直发、蓝绿或金丝雀。类型留在服务行。
- **全链路**：多个服务一起走新版本。全链路把这次的白名单写入网关规则，命中盖本场 `x-release-tag`，确认后再切全量。切全量是这条路的第二步，不是再选一种蓝绿或金丝雀。

开发环境通常各自直发，默认只有正式，且不配验证轨。测试环境通常各自发布到该环境，默认也只有正式；要证明什么见 §4.6.3（配了套件位置才出现，核心没配 E2E / 集成也会停在待完成；压测和安全按关键级，彼此并行）。生产默认先预发、再灰度、再正式，开哪几步写在空间发版策略里，见 §4.6.11。小流量不是单独的发布阶段，正式放量时的权重已经能做。

落地顺序：

1. 环境卡展示发布方式。有全链路时带染色摘要和「去全链路」；编辑仍在全链路工作台。（已落地）
2. 全链路入口成员的会话不再各自盖标。（已落地的是染色计划；目标改为入口路由上的网关规则，见 gateway §9）
3. 创建阶段时按环境带上默认验证轨：开发为空，测试默认功能且必选；热修不预填。仍无先后顺序。（已落地。种类以 §4.6.3 为准；当时把功能与 E2E 合成了 `e2e` 一条。）
4. 发版单能看见全链路是否已切全量。切流操作留在会话 / 工作台。（已落地。金丝雀看成员权重是否已收回主槽（0%），蓝绿和灰度看是否已切到主流量槽；发版单只展示这句话）
5. 测试环境再按成员最高关键级带上压测和安全：高为可选，核心为必选；中和低仍只有功能验证。已有发版单不回填。（已落地。安全轨的目标语义是环境侧 DAST，见 §4.6.3，不替代制品上的 SAST/SCA。）
6. 未开执行时，在环境卡「发布方式」上选「走全链路」。阶段操作栏不再重复这个按钮。各自发布仍在服务行「去发布」。（已落地）
7. 未开时按环境说明怎么上：开发写通常各自发布，生产写要一起放量时走全链路。制品没绑够两个服务时，「走全链路」不可点，原因是「全链路至少需要 2 个已绑定服务」。（已落地）
8. 关单之后下一步横幅给出「新建发版单」。已结束的单不再提供「回上一版」；要改线上请新建发版单。已经开始、还没做完的补救仍可收尾。（已落地）
9. 全链路成员行的发布类型跟这次 Program，旁边仍标「全链路」。若这一环境里还有没进全链路的会话，发布方式写明另有几个服务各自发布，不把整个环境说成只有全链路。未开会话仍是「未开」。（已落地）
10. 开执行时只允许一条路。已有各自发布的会话不能再开全链路；已有全链路不能再单独去发布。各自发布里继续开下一个服务仍然可以。已经混开的旧单只展示，不回改。（已落地）
11. 强制重开跟当前这条路。已是全链路就重开全链路，不改成单独去发布。（已落地）
12. 未开时按环境类型写明：测试通常各自发布。集成是进入生产前的环境，默认只有正式。预发是生产环节里的发布阶段，打独立入口，不再占主轴一站。旧的 `type=pre` 环境若还在路径上，自己只有正式。（已落地）

#### 4.6.9 仓库契约、执行插件、证据回写

执行器是插件市场里的**一个**测试 Job（`category=test`）。每次验证轨运行展开这一份已发布插件，传入参数。不按服务、不按发版单生成新的流水线模板。

步骤固定，每一条 `runs[]` 各走一遍：

1. 按 §4.6.10 解析该主体的套件仓库和 ref，浅克隆那一次提交。
2. 只读该目录契约里、与 `SuiteLocation.kind` 相同的 `command`。发版单、接口、插件入参都不能改写命令。契约没有这个 key：这一条 run 不执行。
3. 注入下面的地址、制品 `digest`、`git_sha`。`needs_url: false` 时不注入地址。
4. 执行命令。退出码 0 写成功证据，非 0 写失败证据。成功或失败只看退出码。套件若留下报告文件，插件把它原样上传到该环境的对象存储，证据上只留 `raw_ref` / `report_uri`。展示按文件格式：HTML 用页面打开，Markdown 用 Markdown 打开，纯文本原样打开。平台不解析列，也不规定正文长什么样。推荐自包含的 HTML，因为浏览器能直接打开；不强制。契约里可以用 `report` 指向套件自己的文件；没写时只认目录下的 `report.html`、`report.md`、`report.txt`。没有这份文件就记「这次没有报告」。命令和输出在这次插件任务的终端里，不抄进报告。
5. 这一阶段已经有成功证据时，再次点运行直接沿用，不再克隆。报告上的「重新运行」会新开一次插件任务，跑完用新证据替换这一条的报告。

套件位置决定仓库，契约只决定命令。禁止在应用仓库的 YAML 里再嵌 `services.<名>`；服务的接口和功能测试只认该服务自己的 `SuiteLocation`。

```yaml
# SuiteLocation.path 所指目录下的 .shipdeck/verify.yaml
# 应用级目录可以有 e2e / integration；服务目录只有 api / functional
version: 1
tracks:
  e2e:
    command: npm run test:e2e
    needs_url: true
    report: playwright-report/index.html   # 可选。相对套件目录，内容不限
```

这一发布阶段里、名单上这次要部署的成员，会话还没完成时，依赖它们的应用级轨不开跑。验证在该阶段发布完成之后才开始。名单外的服务用**这一阶段入口上**当前在跑的版本。成员级轨只为配了位置的服务各开一条 run。同一应用在同一阶段只克隆一次。

打哪由发布阶段决定，不由操作者在发版单上另选：

| 发布阶段 | `target_mode` | 注入 |
|----------|---------------|------|
| 预发 | 预发入口 | 该阶段预发单元的地址。不打本环境公网 |
| 灰度 | `candidate` | 灰度槽地址，或入口地址加上这次的染色头。主流量仍是旧版本 |
| 正式 | `public` | 本环境主流量入口。正式的发布完成线是主流量已是本次版本，所以正式的验证不打 5% 金丝雀 |

应用级一次 run 成功后，对**参与本次的每个制品 digest** 各追加一条证据，`report_uri` 相同，payload 带上同伴 digest。下一环境按本服务自己的 digest 就能读到。

外部扫描器不必走克隆。它调已有的证据接口，写上对齐的 `misc_kind`、`environment_id` 和发布阶段 `phase`（`pre` / `gray` / `formal`）。轨发现该 digest 上已有同环境、同阶段的成功证据，就记 `passed`。预发的通过不算灰度或正式的通过。

`needs_url: false` 时，若该 digest 上已有同 `misc_kind` 的成功证据（构建流水线写的也算），轨直接记 `passed`，不再克隆。`needs_url: true` 的证据必须带 `environment_id` 和 `phase`。本发布阶段只承认打在本环境、本阶段（或该轨明确绑定的并行压测环境）上的记录。生产门禁另认「来源环境类型是 test / staging、且阶段是正式」的成功证据，用来放行。预发和灰度的数字、测试环境的 p99，都不当成生产容量。

证据服从 `flow/artifact` §12 与其中的报告设计原则，不新造一套报告库，也不为验证轨再画定制报告页：

| | |
|--|--|
| 挂载 | **digest**。同一内容晋升到生产不复制证据行 |
| 正文 | 对象存储；行上只留 `summary`、`status`、`report_uri` |
| 种类 | `kind=misc`，`misc_kind` 为 `functional` / `api` / `e2e` / `integration` / `loadtest` / `dast` |
| 谓词 | `environment_id`、`phase`（pre / gray / formal）、`target_url`、`git_sha`、`track_key`、同伴 digest。构建期证据可以没有环境和阶段 |
| 历史 | 只追加，失败也留。门禁读最新一条符合种类与环境条件的记录 |
| 谁写 | 该 Job 调已有 `POST /artifact/evidence`。flow 不依赖 apprelease |
| 谁读 | 本阶段轨看 `runs[]` 与证据状态；下一环境 QualityEval 按 misc_kind 引用。核心六项不塞 E2E |

压测、DAST 与功能测试共用这一个插件。时间长、网络要隔离的，在 `SuiteLocation.agent_env_name` 上指定 Agent，不跟构建 Agent 挤在一起。发版单只消费，不改 Agent。

依赖方向不变：`apprelease` 触发 Pipeline；Job 写 Artifact；发版单再读证据。禁止 Job 回调发版单包。

**非目标：**

- 按次生成 DAG，或在发版详情里选流水线模板
- 执行器接受调用方传入的 shell
- 把探活、连通测试、SAST/SCA/镜像扫描做成验证轨
- 按用途临时租借压测环境（§4.6.4 的池）。绑定已有环境并部署同 digest 属于本模型
- 首切片就把 misc 列进核心六项分型表。先走 misc；要列级阈值时再升级独立表

**落地顺序（见 §4.6.12，均已落地）：**

1. catalog 拆开 `functional` / `api`，`e2e` 文案改为端到端；预填改为 §4.6.3。在途单据不迁移。
2. 上架「按仓库契约执行」插件；阶段轨可运行，并把结果写回 digest。
3. 无入口、已有构建证据、`needs_url` 与环境不符这三种情况的状态写进轨的展示和单测。
4. 生产质量门禁可选引用 `e2e` / `integration` / `dast` / `loadtest` 的 misc 证据。不默认改掉现有六项阈值。

#### 4.6.10 套件位置（应用 / 服务上配置）

套件放哪，在创建应用或服务时写成配置，不写进发版单，也不塞进某一个业务服务的发布名单。关键级决定这条配置显不显眼、发版时轨是否必选；不代替用户写出测试代码。创建时允许先空着，缺的是发布门槛上的待完成，不是建档失败。

| 套件 | 配在哪 | 谁跑 | 说明 |
|------|--------|------|------|
| 单元测试 | 服务。空则用应用仓库 | **构建流水线** | 不进验证轨。位置只告诉构建 Job 去哪 |
| 功能测试 | **服务** | 验证轨 `functional`，每个配了位置的服务一条 run | 可带桩。不放在应用上，避免和 E2E 抢归属 |
| 接口测试 | 服务。可指向本仓库子目录或另一个仓库 | 验证轨 `api`，每个配了位置的服务一条 run | `needs_url: false` 时构建证据即可 |
| E2E / 压测 / DAST | 应用。一个 kind 一条位置 | 对应验证轨，每个应用一条 run | 压测可另填 `environment_id`；DAST / 压测可填 `agent_env_name` |
| 集成测试 | **应用**上的一条地址。本仓库子目录或外部仓库 URL | 验证轨 `integration`，每个应用一条 run | 同一应用下的服务共用。多个应用共用时各自填同一个 URL，不另做空间级注册表 |

```text
SuiteLocation（应用或服务上，一种 kind 一条）
  kind             unit_test | functional | api | e2e | integration | loadtest | security
  repo_url         空 = 所属应用的 repo_url
  path             仓库内目录，默认仓库根。该目录下只有 .shipdeck/verify.yaml 的 command
  git_ref          空 = 按下面的规则解析；填了就钉住
  agent_env_name   可选。压测、DAST 与构建 Agent 分开时填写
```

该目录里仍然是 `.shipdeck/verify.yaml` 的对应 `command`。平台只保存位置，不保存命令。

**Ref 怎么取：**

| 配置 | 克隆哪次提交 |
|------|----------------|
| `repo_url` 就是本次制品所在仓库，且 `git_ref` 为空 | 制品的 `change_ref` |
| `repo_url` 是外部仓库，且 `git_ref` 为空 | 该仓库默认分支。当次证据记下解析到的 sha。之后的推送不改已有证据，下一次运行会跟上新提交。对外更稳的是钉 ref |
| `git_ref` 已填 | 这一条钉住的 ref |

有发布才跑，是指阶段上的那一行轨开跑，应用级每个应用一条 run，成员级每个配了位置的服务一条 run。不是每个服务部署各克隆一次应用级套件。单测不在这个「有发布就跑」里。

集成测试证明若干服务在这个环境里用真实依赖能一起工作。参与者和发版成员不是同一个集合：

| | 发版成员 | 不在本次名单里的服务 |
|--|----------|----------------------|
| 跑的时候打哪一版 | 本发布阶段已经部署的这次制品 | 这一阶段入口上正在跑的那一版 |
| 要不要加进发版单 | 已经在 | **不加**，也不为了测试再部署一次 |
| 证据写给谁 | 这些 digest 各追加一条，`report_uri` 相同 | 不新写证据。版本记在证据 payload 的 `peers` 里（服务名 + 当时的 digest），方便复现 |

执行前，这一发布阶段里名单上要部署的成员必须已经完成会话。插件注入 `SERVICE_ENDPOINTS`：服务名到**这一阶段**的地址。预发用预发单元入口，灰度用候选槽或染色头，正式用主流量入口（§4.6.9）。某个被依赖的服务在这一阶段没有正在跑的单元时，轨失败并写明缺谁，而不是把它补进发版单。外部集成仓库即使这次没有任何成员来自它，也按上表的 ref 规则克隆。同一应用每个发布阶段克隆一次。

入口在应用 / 服务的创建和编辑页，跟 `repo_url` 同一组，不新开 Tab。核心把还空着的 E2E、接口、集成位置标出来；高把还空着的压测、DAST 标出来。低关键级同样可以填，只是不因此变成必选轨。

#### 4.6.11 环境编排、会话阶段、验证

应用发布用词不互相借用。

| 用户看到的词 | 是什么 | 不是什么 |
|--------------|--------|----------|
| **环境** | 主轴的一站。开发、测试、生产，各对应一个 CMDB 环境。模型处处相同：一张成员表 + 一套验证轨 | 不是预发、灰度、正式 |
| **会话阶段** | 这一条发布会话里的步骤：预发 → 灰度 → 正式。开单时抄进环境的 `required_phases` | 不是环境卡上的过滤条，不是 `phase_hint` |
| **正式方式** | 进入正式后选一次：直发 / 金丝雀 / 蓝绿分批 / 逐台，或多服务全链路 | 不用于预发和灰度 |
| **验证** | 挂在环境上的证据。`purpose` 只决定打哪套入口、这份通过算哪一步 | 不是部署探活，不代替会话阶段 |

```text
发版单
  成员[]                         整单一份
  环境[]                         编排顺序
    required_phases[]            开单时从发版策略抄下，之后不随策略变
    成员进度[]                   一张表。列上展示该服务会话的当前阶段
    波次                         算出来的：全体结束当前阶段且该 purpose 必选轨已过，才放行下一步
    验证轨[]                     挂在环境上，不按阶段拆块
发布会话                         一服务 × 一环境 × 本单
    当前阶段                     pre | gray | formal
    session_type                 仅正式方式。进入正式后第一次去发布才写，此前为未开
```

新建发版单不再写入环境内的 `phases[]` 成员分块。带 `phases` 的旧单只读，提示重建，不迁进新模型。下文若仍描述「每阶段一套成员进度」，只适用于那些旧单。

开哪几步只在发版策略里按环境类型配置，抄进 `required_phases`。正式不能关，排在最后。发版单上不能把关掉的阶段再打开。热修只有正式。

| 环境类型 | 默认会话阶段 |
|----------|----------------|
| 开发、测试、联调、灾备，以及路径上的 `type=pre` 环境 | 只有正式 |
| 生产 | 预发、灰度、正式 |

路径上的 `type=pre` 环境是主轴的一站，会话只有正式。会话里的预发阶段打的是**本环境**的 `pre_release` 槽。不要为同一件预发排两遍。

| 会话阶段 | 动作 | 结束线（然后才跑该 purpose 的轨） |
|----------|------|-----------------------------------|
| 预发 | 直发到 `pre_release`。缺槽则停住并写明原因，不自动创建 | 预发槽就绪。不切公网 |
| 灰度 | 临时灰度槽 + 写入网关白名单。完成灰度、取消或失败时标记删除。临时槽可留到会话办结 | 验证开始：规则已生效且临时槽入口可达。进入正式：规则已删除。不切主流量 |
| 正式 | 已选定的正式方式 | 主流量已是本场版本 |

没有单独的「进入下一阶段」按钮。结束线达到且发版单波次已放行时，会话里下一步才可点。单服务不能抢跑。集群已经是本场版本的成员视为该阶段已结束。预发的验证在预发槽就绪之后即可运行。灰度的验证在规则已生效且临时槽可达之后即可运行；进入正式还要等规则已删除。都不必等整个环境办结。正式波次放行后，走全链路是把已经在正式阶段的会话并进同一条 Program，不另开会话。回上一版只打正式主流量。

「发布成功」出现在主流量已经是本场版本之后。灰度验证做完，同一场会话继续：把本场版本部署到主版本槽，切流量并观察，直到新版本承接全部流量，主版本发布完成，然后才发布成功并关闭。确认验证之前不切主流量。多阶段只决定先做哪一步。`required_phases` 为空的旧会话，当前还在预发、且灰度还没验证完时，完成这一步进入正式，不在这一步关单。抄了阶段列表的会话仍等全体结束当前阶段、必选轨过了，才一起进入下一步。

环境 `passed`：正式结束线达到，且正式 purpose 的必选轨已过。观察窗只记在这之后。



金丝雀调权、蓝绿切流是正式方式里面的放量，不是会话阶段。金丝雀常见节奏是小流量抽检 → 升主版本槽 → 权重调回 0%；权重仍 >0 时还不能办结正式。不要求先放到 100%。`release_phase=gray` 的会话拒绝切主流量。没有这个标记的旧会话仍按原动作。

预发、灰度的做法固定，不选会话类型，也不走全链路。全链路只在正式波次放行之后，把已经在正式阶段的会话并进同一条 Program。染色名单仍在全链路工作台编辑。带 `phases` 的旧单仍按阶段锁一条路，只读，提示重建。

验证轨挂在环境上。种类仍是功能 / 接口 / 端到端 / 集成 / 压测 / DAST。同一种类可以有多行，用 purpose（`step`）区分，不另造 key。上一用途的通过不记到下一用途。

| purpose | 默认验证 |
|---------|----------|
| 预发 | 不预填。结束线靠预发槽就绪 |
| 灰度 | 一条端到端。应用配了位置则必选；没配则仍出现并停在待完成 |
| 正式 | 测试环境用 §4.6.3。开发、生产的正式不预填，只靠探活和连通 |

环境卡是一张成员表加底部一套验证轨，不按阶段分块，不为阶段再拆 Tab。成员列在预发、灰度时显示当前会话阶段；正式方式选定前写「未开」。顶部一句波次。环境通过之后才出现「推进到下一环境」。只有正式时，这个动作就是「通过并推进」。

回上一版只打正式主流量槽。预发槽和临时灰度槽上的部署不能当作回上一版。

**不在这次做，避免实施时再加：**

- 小流量作为第四个发布阶段
- 按阶段复制一套新的验证轨种类名
- 发版单上临时改开哪几个阶段，或在发版单上编辑染色名单、权重
- 缺预发单元时自动创建单元，或自动往主轴插入 `type=pre` 环境
- 为灰度单独再绑一套账号（灰度与正式都用该环境类型的账号，预发阶段用预发账号，见 §4.6.13）
- 在途发版单拆成多阶段。没有阶段列表的旧单，现有成员进度和轨都算正式
- 按用途租借压测环境、新的染色策略种类、按次生成流水线

策略进 `SpaceReleasePolicy`，摘要在交付 Hub 的发版策略卡（例如「生产：预发 → 灰度 → 正式；开发 / 测试：正式」），编辑在现有发版策略页。详见 [SPACE_DELIVERY_SETTINGS.md](../SPACE_DELIVERY_SETTINGS.md)。没有 `phases` 的在途单，轨步 `stage` 仍读作正式。

生产正式阶段切到主流量之后的回归，就是正式阶段上的验证轨（通常是端到端或集成）。测试环境的正式阶段用测试账号，生产的预发阶段用预发账号，生产的灰度和正式用生产账号。

#### 4.6.13 验证账号

契约里只写账号**名字**。明文放在空间已有的凭证（`domain=delivery`）里，运行时按这次的环境类型取出来，注入给插件进程。发版单、日志和证据摘要都不出现明文。

```yaml
tracks:
  e2e:
    command: npm run test:e2e
    needs_url: true
    secrets:
      - regression_user    # 名字。不是密码，也不是 secret:// 带值
```

```text
空间发版策略里的绑定（只存凭证 Id，不存密文）
  env_type: test | pre | prod
  name:     regression_user
  secret_id: 指向本空间已有凭证
```

同一名字在测试、预发、生产各绑一条。取哪一条看这次验证打的入口：测试环境的正式阶段用测试账号；生产里的预发阶段用预发账号；生产里的灰度和正式用生产账号。不按灰度再单建一种绑定。插件沿用 Job 入参的凭证展开（`flow/secret` ExpandParamMap），把展开结果放进环境变量，变量名就是契约里的名字。套件自己读这个变量。

契约声明了名字、但该环境类型没有绑定：这一条 run 失败，原因写明缺哪个名字。不跳过，也不改用别的环境的账号。名字只允许小写字母、数字和下划线。契约里出现密码或凭证引用串，视为没有合法入口，不执行。

入口：凭证的增删改仍在现有凭证页。发版策略页只做「环境类型 + 名字 → 选一条凭证」，交付 Hub 的发版卡展示已绑定的名字，不展示值。不新开 Tab。

#### 4.6.12 评审结论与实施顺序（2026-09-29）

2026-10-01 起，预发、灰度、正式是发布会话里的阶段，不再是环境卡上的分块。下面这段是 2026-09-29 的评审记录；其中「每个阶段一套成员进度」只适用于带 `phases` 的旧单。现行模型见 §4.6.11 开头。

当时的结论：模型是环境编排。开发、测试默认只有正式；生产默认预发、灰度、正式。预发打 `pre_release` 槽，灰度停在候选，正式才切主流量。小流量不是阶段。验证种类不按阶段另造。旧单不拆阶段。

评审接受、不当作缺口的边界：

- 一种套件位置只跑一个命令。多条业务场景写在仓库那个命令里。
- 外部仓库不钉 ref 时，下一次运行跟上默认分支；已经写下的证据不改。
- 跳过必选轨只记单独权限、操作者和备注，不另做审批单。
- 生产的正式步、以及任一环节的预发步，默认没有轨。灰度步默认一条 E2E。测试环节的正式步仍用 §4.6.3。
- 在途发版单保持现在的轨 key 和手工决裁，不迁移。
- 按用途租借压测环境、染色的新策略种类、按次生成流水线，都不在本次实施里。

实施顺序。上一步没落地，下一步不开工。

| 步 | 做什么 | 做完能看见 |
|----|--------|------------|
| 1 | catalog 增加 `functional`、`api`；`e2e` 文案改为端到端。轨增加 `step`。预填改为 §4.6.3。Advance 仍只认 passed 或有权 skipped | **已落地（代码）。** 新发版单的测试阶段不再出现合并的「功能/E2E」。没配位置的普通应用不长出必选 E2E。核心没配位置的，轨在且停在待完成。在途单不变。运行中的服务要重新编译才生效 |
| 2 | 应用 / 服务保存 `SuiteLocation`。创建和编辑页跟仓库地址同一组，不新开 Tab。核心和高关键级标出还空着的位置 | **已落地（代码）。** 能配地址和目录。新建发版单会按已配位置预填测试轨。还不会克隆。运行中的服务要重新编译才生效 |
| 3 | 插件市场上架一个测试 Job：按 §4.6.10 解析 ref，只读契约命令，写入 misc 证据，填 `runs[]`。`target_mode` 区分候选和公网入口。契约里的账号名字按 §4.6.13 展开后注入，明文不落发版单。已有符合条件的证据可以把轨标为通过 | **已落地（代码）。** 发布完成的阶段可以点运行。插件 `plugins/verify/suite`，Job 名 `suite_verify`，需要先在插件市场发布。没选 Agent 环境、插件未发布、成员没绑定制品，都会停住并写明原因。还在跑的记录会在打开发版单时按任务和证据收成通过或失败。任一运行失败则整条轨失败，并可再跑。功能测试认构建期证据，轨上写「已有构建证据」。没配位置且不因此必选的成员写「无入口」，不算失败；核心成员没位置则整行停在待完成。证据打在别的环境或阶段上，写「已有证据，但不是这一阶段的」。契约没有命令则不执行，保持待完成。应用级轨开跑前，有端口但这一阶段没有入口的成员会让整条轨失败，并写明缺谁；没有端口的成员，以及没有南北向入口的成员，不参与入口。 |
| 4 | 环境内增加发布阶段。策略按环境类型保存列表，正式不可关。创建环境时抄下。每个阶段有自己的部署单元、成员进度和验证轨；一条路按阶段锁，不按整环境锁。预发缺 `pre_release` 单元则该成员停住并写明原因。灰度办结不切主流量。正式办结是主流量已是本次版本，然后才跑正式的验证。热修只有正式。在途单不拆 | **已改到会话阶段（2026-10-01）。** 发版策略页仍按环境类型勾选预发、灰度，正式锁住。新建发版单把列表抄进 `required_phases`，不再写 `phases[]`。一条会话走完预发、灰度和正式。环境卡不按阶段分块。带 `phases` 的旧单只读并提示重建。本行原文里的「阶段条 / 每阶段一套成员」只描述那些旧单 |
| 5 | 生产质量门禁可以选用 `e2e` / `integration` / `dast` / `loadtest` 的 misc 证据。不改核心六项的默认阈值 | **已落地（代码）。** 系统质量档位和空间质量策略各有一块「发布验证」，勾选才写入，不带数字阈值。只在目标环境是生产时生效。按 digest 找成功的 misc，来源环境类型是 test 或 staging，阶段是正式（空和 `stage` 也算正式），入口是公网。预发、灰度，以及打在候选或预发入口上的记录，不算。证据上的环境类型和现场不一致、或现场读不到时，不放行。压测只看有没有成功，不看 p99。测试环境部署不拿这四项挡 |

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
3. **默认一次回到基线**（`remediation_mode=auto_batch`）。回到发版前记下的版本要快：先收回流量，再换制品。空间发版策略默认允许，可关掉后只能逐服务。弹窗里的「开始回上一版」就是确认；高 / 核心成员会先点名，确认后一起执行，不因此改成只能逐个点。  
4. 发版单只编排意图与进度。成员执行 **按 Diff 分叉**（权威：[DEPLOY_UNIT_ROLLBACK.md](../../../docs/DEPLOY_UNIT_ROLLBACK.md) §0.2）：有制品/配置 Diff → 有切流形态则先 `RestoreBaselineServing`，再进程内 `RollbackDeployUnit`（须 `deploy:rollback`，**不再** HTTP 202）；无 Diff 且切流偏离 → **只**恢复切流，不写 `ServiceDeploy`。  
5. **维护期单单元换版本**主入口是单元独立页，**不是**本补救。不另做「回退对象」。双槽有 Diff 也可在单元页滚（适配器含切流）；禁止再规定「多槽必须进发版单才能换版本」。无 Diff 的错流：会话未办结走会话动作；办结后走本补救「只恢复切流」。  
6. **关单后不再新开补救**。`completed` / `aborted` / `failed` 是审计记录，`POST .../remediation` 拒绝，环境卡也不再给出「回上一版」。要回到上一版，新建发版单（或到部署单元页回滚）。关单前已经处于 `in_progress` 的补救可以做完：成员回滚和「完成补救」仍可用。办结后阶段仍落到 `failed`（原 §4.8.4）；发版单 `outcome` 保持关单时的值。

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

#### 4.8.4 兜底：人工逐服务

服务有状态、回退有先后时用这条，不用一次回到基线。例如先停写入方，再回库，再回依赖它的服务。人在成员行上逐个点「回滚该服务」，自己排顺序。无状态、可以一起回的，走 §4.8.5。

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

#### 4.8.5 默认：一次回到基线

```text
弹窗默认 mode=auto_batch。空间发版策略 allow_auto_batch_remediation 默认 true，
入口在空间详情「交付配置 → 发版策略」。关掉后只能人工逐服务。
高 / 核心成员不单独设门：弹窗点名，用户点「开始回上一版」后与其它服务一起执行。
人工逐服务只兜底有状态、必须按顺序回的情况，见 §4.8.4。
行为：按 baseline 成员序，对有 Diff 的成员先按 §4.8.4 收回流量（有切流形态时），再 RollbackDeployUnit，然后办结补救。
无 Diff 且流量已在基线 → 跳过。无 Diff 但切流偏离 → 只收回流量。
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
  · 验证轨：热修不预填。标准路径的预填见 §4.6.3。现行代码仍是测试必选一条「功能/E2E」，高可选压测和安全，核心则这两条必选。制品质量门不豁免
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
| 验证轨 | 见 §4.6.3：配了位置才出现；核心没配 E2E / 集成 / 压测 / DAST 仍必选并停在待完成。现行代码仍是合并的「功能/E2E」 | 不预填 |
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

⑦ 打回后再发（同一张进行中的发版单，见 §5.1.1）
   阶段回退到路径起点，状态回到 ready → 可再选制品（用最新或逐行手选）→ 未部署的服务再发 → 再验证
   后面的环境不另选制品，只接收上一环境晋升来的同一份。基线仍留给「回上一版」
```

> 开发部署 = 主轴首段 `dev`；测试复杂性 = **主轴一段 + 多轨并行**（§4.6）；热修见 §4.9。

### 5.1.1 打回后再发

发版是迭代，不是一次做完。验证不过时，把焦点打回路径起点。起点回到 `ready` 后，可以再选制品，再发，再验证。后面的环境不另选制品。基线只用于回到发版前，不阻止换版。

| 步骤 | 谁做 | 边界 |
|------|------|------|
| 阶段回退 | 阶段「更多」 | 退焦点与验证；下游已触达一并打回。下游若 `live ≠` 该阶段**冻结基线**，同一次确认内先按基线还原，再改单据；还原失败则整次回退失败。禁止重采基线。 |
| 回上一版 | 阶段「回上一版」 | 当前阶段线上回到冻结基线；可不退焦点。补救办结后阶段可以是 `failed`，单仍是 `in_progress`。这时按已选定的制品再去发布，不能改成另一版 |
| 登记新制品 | 流水线 | 新构建属于下一张发版单。本单不在中途改绑 |
| 选定制品 | 仅路径第一段 | `pending`/`ready` 时可以「用最新制品」或逐行手选，阶段打回后同样可以。基线已采集也不锁。`releasing` 及之后不能中途换，先打回就绪。任一成员没有可用制品时，整次自动填充失败，其它行保持原样 |
| 已到本环境 | 成员表制品列 | 本阶段绑定与上一阶段同源（同 digest / `promoted_from` 链）。只说明血缘，不说明集群 |
| 集群已运行 | 成员表制品列 | 绑定与该环境主承接单元 `live_artifact_id` 相同 → 不必再发，**计入发布办结**；不同 → 需再发。没读到线上制品时不标 |
| 后续环境 | 晋升 | 制品只能来自上一环境的同一份。`logical`：同仓库只 Register；`physical`：推送 Job 后再 Register。后续环境没有「用最新制品」，也没有「换制品」 |
| 再发布 | 未到集群的行 | 上一轮会话留着，行上仍可「看会话」。会话已终态且本行未到集群时，重新出现「去发布」，发的仍是本单已选定的那一版。会话还在进行时不新开。**已到集群**时主路径不逼再发；「强制再发」收在更多里（配置变、制品未变） |
| 再验证 | 验证轨 | 起点在 `pending`/`ready` 换了制品 Id 时（含打回后），已通过、已失败的验证轨回到待完成。已跳过的保持跳过。上一轮记录留着回看。制品没变则不动轨。**回退后若绑定未变且集群已对齐，可直接「验证」，不必再开会话** |
| 通过并推进 | 阶段 | 当前阶段须集群已运行（绑定 == live）。成员无会话但已 live 对齐也算发布完成。下一环境若缺同源绑定则拒绝推进（须先晋升，推进不代替晋升）。没读到线上制品的行不因此被拦 |

集群已运行对照的是该服务在该环境**当前接流**的正式单元：有就绪副本的一侧（蓝绿切完后是接流的那一侧，不是已经缩到 0 的另一侧）。线上制品取该单元最近一次真正换过镜像的成功部署，跳过只改副本、不带制品的记录；没有则用工作负载上的制品。`live_artifact_id` 只在详情里抄出，不写入绑定。基线仍是 `open-execution` 首次在优先单元上捕获后冻结的上一版，不跟着切流改；阶段回退 / 再进入**不**自动 RefreshBaseline。

**发布会话详情**（`/ops/release-sessions/:id`）与上表同一语义，不新拆 Tab：Hero / 进度区顶部「本场版本」Hub 对照「本场目标制品 vs 线上运行」，结论标「集群已运行 / 未到集群」；部署单元卡片同步展示该对照。下一步指引在目标未落到线上时优先「快速部署」，禁止未发版就推「确认验证」；线上已是目标版则可直接确认验证。会话已绑定 `artifact_id` 时，快速部署弹窗自动带上并锁定该制品（不可另选），服务端 `deploy.roll` 也拒绝更换，避免与发版单分叉。

起点上的自动填充和手选都保留该行已有的会话、部署单元和配置发布号，并且不发布。阶段打回把起点放回 `ready` 后可以再选制品；基线保留，供回上一版。后续环境即使被打回，也不能在那里换非同源制品。

有预发 / 灰度 / 正式时，各阶段验证轨随制品更换一起回到待完成，已验证或已通过的发布阶段回到发布中。集群已运行对照的仍是正式槽里当前接流的单元，不是预发槽或灰度槽。按阶段分别对照留到下一刀，不在这一刀假装已经按槽判断。

### 5.2 质量门口（发布准入）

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
| `POST /{id}/stages/{stage_key}/request-promote` | `mode=logical`：目标环境 Register 同源 digest + `promoted_from_id` 并绑定；`mode=physical`（默认）：触发晋升模板 `RunPipeline`，写入 `execution_ref.promote_pipeline_task_id` |
| `PATCH /{id}` / `PUT /{id}` | **P2.5 已落地**：draft 可改成员/路径；in_progress 仅 name/remark/change_ref 等展示字段 |
| `POST /{id}/start` | draft → in_progress；设焦点与首阶段 admission；**不**强制已绑制品（制品在 bind / open 强制） |
| `POST /{id}/stages/{stage_key}/bind-artifacts` | 只允许路径起点、且状态为 `pending`/`ready`（含打回后；基线不拒绝）。`service_id`+`auto_latest`：单服务；无 `service_id` 的 `auto_latest`：全员并保留会话。后续环境或正在发布 → 400。无可用制品 → `APPRELEASE_NO_AVAILABLE_ARTIFACT`，整批不改。`live_artifact_id` 只在详情里抄出 |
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
□ retreat 后不改线上、不重选制品；基线仍在。要回到基线用「回上一版」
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
  · standard：dev → test → staging → prod → dr（有什么站建议什么站；不把 type=pre 插进主轴）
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

执行面的定稿已写在 **§4.6.3 / §4.6.9 / §4.6.10**（测试面拆开、仓库契约、一个执行插件、证据挂 digest；集成套件在应用仓库，参与者可以不在发版名单里）。本切片的手工决裁仍然有效，直到那一节的落地顺序开始改代码。不要在发版单上为每条轨再配流水线模板。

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

**动机**：manual 逐服务回滚在演练/低风险环境过慢；完整 Session 自动验证过大。本切片落地批量 RollbackServiceDeploy。现行默认见 §4.8.5：空间开关默认开，弹窗确认后一次回到基线，高 / 核心不再整单拒绝。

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
| 2026-09-29 | **§4.6.3 / §4.6.9 验证轨重定**：功能、接口、E2E、压测、环境侧 DAST 拆开；契约在仓库；一个执行插件按 `change_ref` 跑；报告以 misc 证据挂 digest。现行代码仍是 §17.8 手工决裁 |
| 2026-09-29 | **§4.6.10 集成**：套件放应用仓库，不塞进单个服务，也不新造承载；参与者可以不在发版名单里，用该环境当前在跑的版本 |
| 2026-09-29 | **§4.6.10 套件位置**：创建应用/服务时配置仓库（可外部 URL，多服务共用）；单测只给构建用；集成每个阶段克隆执行一次 |
| 2026-09-29 | **§4.6 补齐裂缝**：E2E/集成没配位置时仅核心必选才出现；功能测试归服务；契约不再嵌 services；一行多 run；压测可绑定已有环境；未切主流量时打候选 |
| 2026-09-29 | **§4.6.11 生产放量**：预发 / 小流量 / 灰度 / 正式是生产阶段内的步骤，不是验证轨也不是四段环境。正式才是阶段完成线 |
| 2026-09-29 | **§4.6.11 改为前置两段**：空间发版策略决定生产是否要求独立预发环境、是否要求灰度；灰度与正式各有验证轨。小流量不作为前置，并入正式放量。测试环境默认同开关关闭，仅供演练 |
| 2026-09-29 | **§4.6.12 评审通过可实施**：结论与五步顺序写入文档。评审前不改代码 |
| 2026-09-29 | **§4.6.13 验证账号**：契约只写名字；空间按测试/预发/生产绑定已有凭证，运行时注入。正式步回归不新造轨种类 |
| 2026-09-29 | **§4.6.12 第 1 步**：catalog 拆出功能与接口，e2e 为端到端，轨增加 step，测试预填按是否核心与套件位置。在途单不迁移。执行器未做 |
| 2026-09-29 | **§4.6.11 发布阶段**：每个环境环节内为预发 / 灰度 / 正式，发版策略按环境类型配置。开发、测试默认只有正式；生产默认三段都开。正式不可关。小流量仍不是单独阶段 |
| 2026-09-29 | **§4.6.11 模型定稿**：环境编排 → 环境内发布阶段 → 阶段发完再验证。每阶段独立部署单元和成员进度。灰度办结不切主流量。旧单不拆 |
| 2026-09-29 | **§4.6.12 第 2 步**：应用与服务保存套件位置，创建页跟仓库放在一起。核心和高关键级标出空位置。新建发版单按位置预填，仍不克隆 |
| 2026-09-29 | **§4.6.12 第 3 步**：套件验证插件只读契约命令并写 misc 证据。发版单记 runs，不记命令和密码。空间发版策略绑定回归账号 |
| 2026-09-29 | **§4.6.12 第 4 步**：发版策略按环境类型保存发布阶段。新建发版单按阶段抄下部署单元、成员进度和验证轨。灰度阶段的会话不切主流量。在途单不拆 |
| 2026-09-29 | **§4.6.12 第 5 步**：生产门禁可选认测试或联调正式阶段的端到端、集成、安全、压测证据。核心六项默认阈值不变 |
| 2026-09-29 | **§5.1.1 打回后再发**：同一张单上对照线上标已部署/未部署；未部署按已选定制品再发。选制品只在路径起点且尚未发布时。后续环境只接收晋升来的同一份 |
| 2026-09-29 | **阶段回退与回上一版分开**：阶段回退只退单据和验证，不回滚部署。回到基线仍走「回上一版」。两种都要，用户分开选 |
| 2026-09-29 | **§4.8.5 回上一版默认一次做完**：空间发版策略默认允许；弹窗默认选它，确认后高/核心一并执行。关掉的入口在空间交付配置 → 发版策略 |
| 2026-09-29 | **§4.8.4 人工逐服务是兜底**：服务有状态、回退有先后时，由人控制每个服务回到上一版的顺序 |
| 2026-09-29 | **§5.1.1 打回起点可再选制品**：路径起点回到 `ready` 后，「用最新制品」和逐行「换制品」重新出现。基线不锁版本。后续环境仍只能晋升 |
| 2026-09-30 | **§4.4.1 / §5.1.1 跨环境制品 IA**：拆「已到本环境 / 集群已运行」；推进不代替晋升；logical/physical 晋升；阶段回退下游必须还原冻结基线，禁止重采基线污染锚点 |
| 2026-09-30 | **血缘闸门落地**：AdvanceStage / OpenExecution 校验同源；`request-promote mode=logical` 登记并绑定；RetreatStage 对下游 Diff 先 auto_batch 还原再退单据 |
| 2026-10-01 | **会话阶段**：预发/灰度/正式归发布会话。新建发版单写 `required_phases`，验证轨挂环境，不再写 `phases[]` 成员分块。`session_type` 只表示正式方式 |
