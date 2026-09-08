# 平台标准模板与跨空间凭证作用域设计

> **状态**：**定稿**（2026-09-08）— 共识冻结，以本文为 P0–P3 实施依据；变更须修订决策表 §10  
> **实施规划**：见 **§13**  
> **权威入口**：[`README.md`](./README.md)（模板隔离现状）、[`../secret/README.md`](../secret/README.md)（跨空间引用）  
> **关联**：[`DESIGN.md`](./DESIGN.md)（编排 UI）、内置模板 `docs/templates/`、系统空间 `mcenter/namespace.SYSTEM_NS_CODE`

---

## 1. 问题与目标

### 1.1 要解决什么

1. **平台标准流水线模板**（Go/Java/Web CI 等）放哪、谁能改、谁能用？  
2. **业务空间**是否各自维护一份模板与凭证？  
3. 模板「开放给全员」时，**执行权限与 Secret 解析**落在哪个空间，才既好用又安全？  
4. **平台托管 CI Agent** 时，业务 Run 如何合法打到 system 池（跨 NS 平台选人），又不打开业务互打？

### 1.2 目标

| 目标 | 说明 |
|------|------|
| 分层治理 | 平台标准 vs 业务定制，职责清晰 |
| 执行隔离 | 记账在业务空间；Docker Job + SharedDir **只共享数据**；Secret 禁入 shared、仅按 Task 注入；Fork 冻结步可上平台机 |
| 凭证集中 | 平台级凭据**一处维护**，业务空间**引用**而非复制密文 |
| 权限正交 | 「能看见/选用」≠「能 Fork」≠「能跑」≠「能改平台资源」≠「能改 SharePolicy」；**Fork 独立授权**以防风险面随可跑用户扩散 |

### 1.3 非目标（本期不强制实现）

- 立刻把前端 `docs/templates` JSON 全部迁成系统空间 DB 记录（可分阶段）  
- 业务空间在系统空间上下文中直接 Run  
- 自动把系统空间密文同步成各空间明文副本  

---

## 2. 一句话结论

```text
平台标准模板 → 系统空间（或 platform 作用域）+ 全员只读选用
业务流水线模板 → 各自业务空间，必须保留
「开放」= 选用 / 引用运行权，不是共管权，也**不是**默认 Fork 权

执行 → 记账在业务空间；Fork 冻结平台步骤（可删不可改）可上平台机；新增步仅本空间 Runner
平台凭证 → SharePolicy + reference；**SharedDir 只共享数据，Secret 禁入、仅按 Task 注入容器**
Agent → **跨 NS 平台选人**（仅业务→system CI 池，见 §5.5.2c）；本空间优先；禁止业务互打
```

---

## 3. 行业对照

| 产品形态 | 模板 | 凭证 |
|----------|------|------|
| GitLab / Azure DevOps / 云效 | 组织/官方模板，项目内使用或派生 | 项目/环境变量；上层可下发 |
| GitHub Actions reusable workflow | 中央仓库 `uses:` 引用 | secrets 默认不跨仓泄漏，显式传递；org/env secrets 授权取用 |
| Jenkins Shared Library | 共享脚本定义 | Credentials 绑定 Folder/Job，非每项目复制密码 |
| Vault / K8s ExternalSecrets | — | 中央存储 + policy；各 ns 引用或同步 |

**共性**：共享的是**定义与授权取用**；执行上下文与默认密钥边界仍在**项目/空间**。

---

## 4. 空间与资源分层

### 4.1 空间角色

| 空间 | Code（示例） | 职责 |
|------|--------------|------|
| 系统空间 | `system` | 平台模板、平台凭证、**平台 CI Agent（Runner 池）**、平台标准 Job |
| 业务空间 | `default` / 团队 ns | 业务模板、业务 Secret、可选自建 Agent、运行与制品；开通平台 CI **凭据**（reference） |

系统空间对普通业务用户：**尽量不可见写入口**；平台模板市场以「只读货架」呈现。

### 4.2 模板分层

| 层级 | 存放 | 谁写 | 谁读/选用 | 谁执行 |
|------|------|------|-----------|--------|
| 平台标准模板 | 系统空间（或 `scope=platform`） | 平台管理员 | 有流水线权限的业务用户 | **不在系统空间代跑**；Fork 或引用后在业务空间 Run |
| 业务模板 | 业务空间 | 空间管理员/研发 | 本空间 | 本空间（`run_roles` 等） |
| 个人草稿（可选） | 业务空间或会话 | 本人 | 本人 | 本空间 |

### 4.3 「开放」的精确定义

| 允许 | 不允许 |
|------|--------|
| 看见平台模板列表/详情（只读） | 普通用户改/删系统空间模板 |
| **引用运行**（`platform_ref`，零改图） | 用系统空间身份替业务跑流水线 |
| **Fork**（另授权，见 §4.4） | 仅有跑权限就自动获得 Fork |
| 在业务空间 Run（本空间模板或 ref） | 未授权读取系统空间 Secret 明文 |
| 按 SharePolicy 解引用平台凭证 | 默认全员可改 SharePolicy |

### 4.4 Fork 权限独立控制（防风险扩容）

Fork 会在业务空间落下**可删冻结步 + 可增本机步**的副本，编辑面与混合调度面都大于纯引用运行。若「能跑平台模板 ≈ 能 Fork」，攻击面会随研发人数扩散。

**定稿：Fork 与选用 / 引用运行 / 普通 Run 权限正交，单独授予。**

| 能力 | 建议权限码 | 典型授予 | 说明 |
|------|------------|----------|------|
| 看货架 | `flow.template:read` | 空间内研发 | 只读平台/本空间模板 |
| 引用运行 | `flow.pipeline:run` + 可读模板 | 研发 | 零改图跑钉死版本；**不含** Fork |
| **Fork 平台模板** | **`flow.template:fork`**（新建，独立） | 空间管理员 / 模板负责人 | 创建冻结快照副本；**不**由 `run` 或 `read` 隐含 |
| 改本空间 Fork 副本（删冻结步、加新步、改边） | `flow.template:manage` | 同空间有模板管理权者 | 管的是业务空间对象 |
| 同步/升级平台版本（重写冻结集） | `flow.template:fork` 或 `manage` | 同 Fork 级 | 只升不降；写审计 |
| 改系统空间平台模板/Job | 平台管理角色 | 平台管理员 | 与业务 Fork 分离 |

强制规则：

1. `POST Fork`（或等价 API）**必须**校验 `flow.template:fork`（当前业务空间 scope）；403 时文案区分「可引用运行，但无 Fork 权限」。  
2. **禁止**用 `flow.template:manage` 或 `flow.pipeline:run` 冒充 Fork 权（manage 管本空间已有模板；run 只跑）。  
3. 无 Fork 权的默认路径：货架 → **引用运行**；需要定制时向管理员申请 Fork 权或请人代 Fork。  
4. 审计：Fork / 同步升级记录 `operator`、`source_template_id`、`source_version`、`target_namespace`。  
5. 内置角色绑定：默认**不要**把 `flow.template:fork` 打进「人人可跑 CI」的角色；与 `pipeline:run` 拆开。

```text
能看 ≠ 能跑 ≠ 能 Fork ≠ 能改本空间模板 ≠ 能改平台源
         │
         ├─ 多数人：platform_ref（风险面 = 货架基线）
         └─ 少数人：Fork（风险面 = 基线 + 删步 + 本机新步）
```

## 5. 执行模型（安全硬规则）

### 5.1 硬规则

1. **`RunPipeline` / Expand 的 `Namespace` = 调用方当前业务空间**（Token 空间），不得静默改成 `system`。  
2. **Secret / 制品登记 / 审计** 按运行 Namespace（业务空间）解析与落账；**Agent 选人**见 §5.5（冻结步 vs 新增步）。  
3. 平台模板若被**直接引用**（未 Fork），Expand 仍写入**业务 Namespace**；仅定义来自平台源。  
4. 审计必含：`runtime_namespace` + 可选 `source_template_id`（平台源）+ `template_id`（本空间副本或引用 id）。

### 5.2 选用即复制（Fork）——冻结平台步 + 可增删

```text
系统空间：平台模板 @pinned
    │ Fork（写入 frozen_steps 快照：job_id+version+步骤指纹）
    ▼
业务空间副本：
  · 冻结步：不可改步骤信息（Job/env/runner/入参绑定等）；可删；可改边/依赖（可选）
  · 新增步：任意本空间编排；选人仅本空间 Runner
    │ Run
    ▼
冻结步：行为与 platform_ref 一致 → 本空间优先，否则平台 Runner
新增步：仅本空间 Agent
```

**价值**：减流程（删冻结步）、加定制（新步本机），同时**保持与公开模板相同的平台执行语义**。  
**权限**：须 `flow.template:fork`（§4.4）；无此权只能走 §5.3 引用运行。  
要「多几个平台标准步且仍打平台机」→ 换含这些步的平台模板，或「同步/升级平台版本」重写冻结集——**不要**在 Fork 里自由加平台 Job 仍宣称与货架一致。

### 5.3 只读引用运行（platform_ref）

```text
货架 @pinned → Run（仅运行参数覆盖，不改图）
→ 全部为平台步骤 → 同「冻结步」选人规则
```

与 Fork 冻结步 **行为一致**；Fork 只是允许多「删除」和「本机新增」。

### 5.4 明确禁止

- 业务用户在系统空间点「运行」跑业务 CI  
- 跨空间自动注入系统空间 Secret **而不经** SharePolicy + reference  
- 因「模板在 system」绕过业务空间 `run_roles` / 流水线权限  
- **Agent 公开可调度**；**篡改冻结步仍用平台 Runner**（指纹不一致则平台资格失效）

### 5.5 Agent / Fork：冻结步模型（定稿）

#### 5.5.0 为何用冻结，而不是「任意可信 Job」

| 方案 | 与公开模板一致性 | 安全 |
|------|------------------|------|
| 任意挂 system Job 即可上平台机 | 差：Fork 可拼出货架没有的图仍打平台机 | 中：挡自建 Job，不挡乱改 env/换 Job |
| **冻结原步（可删不可改）+ 新步仅本机** | **好：平台步语义与引用运行一致** | **更好：不能改步、不能用新步蹭平台机** |

恶意仓打平台机：公开模板引用运行**本来就有**（业务参数）。Fork 目标是**不比引用运行更宽**，而不是消到零。

#### 5.5.1 冻结步规则与指纹规格

Fork 时服务端写入快照（**客户端不可伪造**；保存模板时服务端重算指纹）：

```text
frozen_step = {
  step_key,                 // 稳定键（建议平台源 step id / name，Fork 后不可改）
  job_id,
  job_version,              // 钉版本；同步只升不降
  step_fingerprint,         // 见下方规范
  platform_runner_ok: true  // 仅快照写入为 true；指纹失败则运行时视为 false
}
template.fork_meta = {
  source_template_id,
  source_template_version,
  forked_at, forked_by,
  platform_runner_ns: "system",   // 或配置项
  platform_runner_env: "ci"       // 见 §5.5.2b；冻结步 env 与此对齐
}
```

**`step_fingerprint` 规范（P0 必须实现）**

对下列字段做 **canonical JSON**（键排序、无多余空白）后 SHA-256：

| 纳入指纹 | 字段 | 说明 |
|----------|------|------|
| ✅ | `job_id` | |
| ✅ | `job_version` | |
| ✅ | `agent_lable` 全量（含 `env_name`） | 禁改 env 逃逸 |
| ✅ | `schedule_agent` / 指定 Agent（若有） | 禁止绑他人机 |
| ✅ | 步骤级 `runner_spec` 覆盖 | |
| ✅ | 步骤级 Secret 名绑定列表（有序） | 防加挂高敏 Secret |
| ✅ | `workspace_affinity` / `uses_workspace` | 与亲和调度一致 |
| ✅ | 步骤 `with` / 默认入参中 **非「运行时可覆盖」** 的绑定 | 见下 |
| ❌ | 边 / `depends_on` | 允许改依赖不伤资格 |
| ❌ | UI 坐标 `ui_x/ui_y` | |
| ❌ | 模板级运行参数（git_url 等）在 **Run 请求** 中的值 | 与 platform_ref 一致，不进指纹 |

**运行时可覆盖 vs 冻结默认值**：平台模板声明 `run_params`（如 `git_url`、`image`）。仅这些名允许在 Run 时覆盖；步骤里写死的其它默认值进指纹，改则失效。

| 操作 | 是否允许 | 平台 Runner |
|------|----------|-------------|
| 删除冻结步 | ✅ | — |
| 修改冻结步体（上表纳入指纹的字段） | ❌ 默认 **拒绝保存**；若绕过导致指纹变 → `platform_runner_ok` 失效，该步仅本机 |
| 新增节点 | ✅ | ❌ **仅本空间**（即使选 system Job） |
| 调整边/依赖 | ✅ | 不影响 |
| Run 时填 `run_params` | ✅ | 冻结步仍可上平台机 |
| 同步平台升级 | ✅ 只升不降 | 重算快照（§5.6） |

#### 5.5.2 选人规则

```text
若 step 仍在 fork 快照中
   && platform_runner_ok && fingerprint(step)==快照
   && Job 为 system/platform + published && version 匹配（钉死或已允许升级）
   && step.agent_lable.env_name == fork_meta.platform_runner_env（或平台池允许集）
→ 合法 agent.ns = { runtime_ns, platform_runner_ns }，本空间优先

否则 → 仅 { runtime_ns }
```

`is_public` ≠ 可上平台机。无 `fork_meta` 的纯业务模板 ⇒ **默认无平台 Runner**。

#### 5.5.2b 平台 Runner 池模型（定死，避免 env 逃逸）

| 项 | 定稿 |
|----|------|
| 默认池 | **单一 CI 池**：`platform_runner_ns=system`，`platform_runner_env=ci` |
| 平台 Agent | 登记在 system，`label.env=ci`（或等价）；不按业务 `dev/prod` 拆多敏感池 |
| 冻结步 env | Fork 时 **强制写入** `env_name=ci`（或模板声明的平台池名）；用户不可改 |
| 本空间专机 | 若 runtime_ns 存在同 env=`ci` 的 Agent → 优先本机（专机也可挂 `ci`） |
| 多池（P3） | 仅当平台显式配置 `allowed_pools`；冻结步只能落在 Fork 时写入的那一个 pool |

禁止：Fork 后把冻结步 `env_name` 改成 `prod` 以打到更敏感机器。

#### 5.5.2c 术语：跨 NS 平台选人（合法边与算法）

**定义**：`task.namespace`（业务）≠ `agent.namespace`（平台），但调度仍合法。  
**本期唯一允许的跨 NS**：`业务 ns → system`（平台 CI 池）。**不是**业务 A → 业务 B。

```text
场景（要做）：
  ns-shop 跑平台 Web CI，本空间没有 Agent
  → 有效冻结步 / platform_ref 步骤
  → 选人查 agent:idx:system:ci
  → Dispatch 到 system 的平台机
  → 审计/制品/Secret 仍记 ns-shop

场景（不做）：
  ns-shop 的任意 Job → ns-other 的 Agent     ❌
  ns-shop 的新增本机步 → system 平台机         ❌
  无 fork_meta 的导入草稿 → system             ❌
```

**与现状 Dispatch 的关系**

| 现状 | 目标（P1 后门禁打开后） |
|------|------------------------|
| 索引只查 `agent:idx:{task.ns}:{env}` | 本空间优先查 `task.ns`；若无候选且步骤 **PlatformEligible**，再查 `agent:idx:{platform_runner_ns}:{platform_runner_env}` |
| `session.ns == task.ns` 否则失败 | 增加例外：`PlatformEligible && session.ns == platform_runner_ns && env 匹配` |
| 指定 `schedule_agent` | 仍须 Agent.ns ∈ 合法集合；禁止指定其它业务空间的 Agent |

**`PlatformEligible(step)`（实现函数名建议）**

```text
true 当且仅当：
  (exec_mode == platform_ref
     && 定义来自平台钉死版本
     && 步骤为该版本图中的步)
  || (有 fork_meta
     && step 在冻结快照中
     && platform_runner_ok
     && fingerprint 匹配
     && Job system/platform + published + version OK
     && env_name == platform_runner_env)
且：步骤所需 Secret 均满足 S2（无 L3+ 被迫上平台机）
且：runtime_ns 平台配额未用尽
```

**选人伪代码**

```text
env := step.env_name  // 冻结步应为 ci
ids := Candidates(task.ns, env)
if len(ids)==0 && PlatformEligible(step):
  ids = Candidates(platform_runner_ns, platform_runner_env)
  cross_ns = true
else:
  cross_ns = false
pick RR + TryIncr
Dispatch(session):
  if cross_ns:
    require session.ns == platform_runner_ns
  else:
    require session.ns == task.ns || session.ns == ""
审计字段：cross_ns_platform_schedule=true|false, agent_namespace, runtime_namespace
```

**产品文案**：控制台勿写「跨租户调度」；写 **「使用平台 CI Runner」**。对内/设计文档可用「跨 NS 平台选人」专指业务→system。

#### 5.5.3 Job 版本：只升不降

- Fork / platform_ref：钉 `job_version`（或 content digest）。  
- 同步升级：目标 version **≥** 当前；禁止降级；禁止改 `job_id` 仍自称冻结。  
- 平台撤回 version：该步失败或强制升级，**禁止静默换成其它内容**。

#### 5.5.4 Workspace 亲和

同一 `workspace_affinity` 组：

- 全员有效冻结步 → 可钉同一平台 Agent（本空间优先）。  
- **含任一新增步 / 指纹失效步** → **整组仅本空间**。  
- 编辑器：向冻结亲和组拖入新步时，提示「整组将改为仅本空间 Runner」。

#### 5.5.5 执行隔离：Docker + SharedDir 只共享数据（Secret 禁入）

**前提**：现有插件 Job 多在 **Docker** 跑，容器已提供进程/文件系统边界；Pipeline `shared/<pipelineTaskId>` 跨步传源码/制品，与 [`WORKSPACE_AFFINITY_DESIGN`](../pipeline/WORKSPACE_AFFINITY_DESIGN.md) 一致，**产品上可接受**。

**定稿硬规则（关掉「共享盘泄密」）**

```text
SharedDir = 只共享数据（代码、构建产物、报告…）
Secret    = 禁止进入 SharedDir；仅平台按 Task 注入当前容器（密封 → 解封 → env/内存）
```

| 通道 | 允许 | 禁止 |
|------|------|------|
| `shared/<pipelineRunId>`（如挂载 `/workspace/shared`） | 业务数据、约定构建路径 | Secret 明文/密文文件、含凭据的 `.env`、kubeconfig、token 文件 |
| Task 私有 WorkDir | 插件临时文件（Task 结束删除） | 把 Secret 写入随后会进 shared 的路径 |
| 平台注入（本步 Job 声明的 Secret / 短时令牌） | 仅当前 Task 容器 | 写入 SharedDir；留给后续 Job 读的文件；落在 shared 下的 env 文件 |

**S0 实现约束**

1. 与 Dispatch「Secret 不落盘」对齐，并**显式包含 SharedDir**。  
2. `InjectEnv` / `SCRIPT_WORKSPACE_ENV_FILE`：只在 **Task 私有目录**；**不得**含 Secret；Secret 与普通 params 分通道。  
3. 插件规范：禁止 `echo $TOKEN > $SHARED/...`；平台标准 Job 评审检查。  
4. 多租户：按 `pipelineRunId` 隔离目录；终态 WorkspaceGC（已有）。  
5. 可选 P2：容器只读 rootfs，仅 data 子目录 rw。

**安全结论（回答「这样有没有安全问题」）**

| 风险 | 本规则 |
|------|--------|
| 同 Pipeline 后步从 shared 读前步 Secret | ✅ **设计上消除** |
| 同 Agent 其它 run 读你的 shared Secret | ✅ 无 Secret 进 shared + 目录隔离/GC |
| 本容器内恶意载荷读已注入 env | ❌ 仍在（单 Task 信任边界）；S1 短时令牌 / S2 高敏不上平台机 |
| 容器逃逸 | ❌ 正交，靠运行时加固 |

**因此：共享盘只共享数据 + Secret 只走平台按 Task 注入，在设计上可以认为没有「Secret 经 SharedDir 被别的 Job 访问」问题。** 剩余风险收窄为「单容器内」与多租户清理，不再把 SharedDir 当 Secret 主战场。

| 层 | 方案 | 落地阶段 |
|----|------|----------|
| **S0 必做** | 上表硬规则 + 密封注入 + Task 私有清理 + 日志脱敏 | P0/P1 |
| **S1** | 短时令牌（见下） | P2 |
| **S2** | L3+ / 生产部署类：拒绝上平台 Runner | P2 与选人同检 |
| **S3/S4** | 强沙箱 / build-push 分池 | P3 |

**S1 短时令牌（接口草图）**

```text
Dispatch 前（控制面，业务 ns 上下文）：
  若步骤声明需要 registry / devops_api_token 类：
    1) 按 reference 校验 Share + AccessPolicy
    2) TokenBroker.Mint({
         kind: registry|devops_api,
         runtime_ns, task_id, agent_id,
         ttl: 15m,
         scopes: 步骤声明的最小权限
       })
    3) 将短时凭证密封进 task payload，不把长寿命 Secret 原文下发平台机
  长寿命 Secret 仅用于 Broker 换票，不出平台 Runner 边界
```

Broker 实现可挂在 flow-server；失败则该步不可上平台机（回退本机或失败，可配）。

#### 5.5.5b 插件 / Agent 契约（可测）

控制面 Expand 后下发两类参数，**禁止混写**：

| 通道 | 内容 | Agent 行为 |
|------|------|------------|
| `input_params`（明文/非密） | git_url、路径、开关等 | 可进 Task 私有 `intput.env`；**禁止**进 SharedDir |
| `input_params_sealed` / Secret 展开结果 | 凭据、短时令牌 | **只**注入当前容器 env（或 mem fd）；**禁止**写任何磁盘文件（含私有 WorkDir、SharedDir、日志） |
| SharedDir 挂载 | 仅数据 | 容器内路径如 `/workspace/shared`；插件只读写业务文件 |

**Agent 实现清单（S0）**

1. 解封 Secret 后设 env → 跑容器 → Task 终态后 **立刻丢弃** 明文（进程退出即无）。  
2. 禁止把 sealed 通道 merge 进 `InjectEnv` 落盘逻辑。  
3. 日志 / 结果上报：对已知 Secret 名与值做红act。  
4. WorkspaceGC：只删 SharedDir 数据；不假设其中有 Secret。  
5. 单测：`SecretEnvNeverWrittenUnderSharedDir`；`InjectEnvFileContainsNoSecretKeys`。

**平台标准 Job 清单**

- JSON `extension` 声明 `required_secrets[]`（名）与 `writes_shared: true|false`。  
- Code review：无 `echo`/`cp` Secret → `$SHARED` / `/workspace/shared`。  
- 需要登录 Registry：读 env 中短时令牌，不写 `~/.docker/config.json` 到 SharedDir（若必须写 docker config，仅 Task 私有且 Task 结束删除）。

#### 5.5.6 配额（P1 必做）

| 维度 | 规则 |
|------|------|
| 并发 | 每 `runtime_ns` 在平台池 `max_concurrent`（默认如 5，可配置） |
| 队列 | 超限排队或拒绝并提示 |
| 审计 | 每次平台选人记 `runtime_ns, agent_id, template_id, fork|ref` |

无配额不上线平台 Runner。

#### 5.5.7 否定项

- 空间级「是否允许平台 Runner」安全开关  
- `is_public` 充当平台可信  
- 改冻结步仍打平台机  
- `pipeline:run` / `template:manage` 隐含 Fork  

#### 5.5.8 体验与编辑器约束（P1）

| UI | 行为 |
|----|------|
| 冻结步节点 | 只读徽章「平台冻结 · 可平台 Runner」；表单字段 disabled |
| 删冻结步 | 允许；二次确认 |
| 新增步 | 徽章「仅本空间 Runner」；无本机 Agent 时运行按钮 disabled + reason |
| 无 `template:fork` | 货架只显示「引用运行」，Fork 按钮 disabled + reason |
| 同步升级 | 独立入口；展示 Diff（平台新增/删除/变更步）；确认后重写冻结集 |

#### 5.6 同步升级语义（冲突处理）

```text
输入：当前 Fork 副本 + 平台模板 target_version（≥ 当前 source_version）
```

| 情况 | 处理 |
|------|------|
| 平台步仍在、用户未删 | 更新 job_version / 指纹为平台新内容（只升） |
| 用户已删某冻结步 | **保持删除**（不恢复），除非用户勾选「恢复平台删除的步骤」 |
| 平台新增步 | 默认 **加入为新冻结步**；可勾选跳过 |
| 用户新增本机步 | **原样保留**，仍仅本机 |
| 边/依赖 | 尽量保留用户边；与新步冲突时用平台默认边并提示 |
| 降级 | API 拒绝 |

权限：`flow.template:fork` 或 `flow.template:manage`。写审计。

#### 5.7 双轨过渡（内置 JSON ↔ system 落库）

| 阶段 | 行为 |
|------|------|
| 现在 | 前端 `docs/templates` 导入草稿；**无**平台 Runner 资格（无 fork_meta） |
| P1+ | 平台模板落 system 后：货架走 DB；Fork 才写 fork_meta |
| 导入草稿 | 等同纯业务模板，默认不上平台机，避免「导入 JSON 刷平台算力」 |

#### 5.8 主路径用户旅程（完整性）

```text
【日常研发 · 无 Fork】
  开通平台 CI 凭据（reference）
  → 货架选模板 → 引用运行（填 run_params）
  → 冻结语义步骤打 CI 池（有本机 ci 则优先）
  → SharedDir 传代码/制品；Secret 按步注入

【空间模板负责人 · 有 Fork】
  flow.template:fork → Fork（env 钉 ci，写 fork_meta + 指纹）
  → 删不需要的冻结步 / 加本机通知步
  → Run：冻结步可平台机；新步须本空间 Agent
  → 可选：同步升级平台版本（§5.6）

【无本机又要加本机步】
  编辑器禁用运行并说明原因；或先去掉新步 / 自建 Agent
```

#### 5.9 P1 实现检查清单（开工用）

| # | 项 | 验收要点 |
|---|----|----------|
| 1 | `POST .../template/fork` | 校验 `flow.template:fork`；写 `fork_meta`+指纹；env=`ci` |
| 2 | 保存模板 | 改冻结体 → 400；删/加/改边 OK |
| 3 | **跨 NS 平台选人** | PlatformEligible 才查 `system:ci`；非 Eligible 仍硬隔离；单测覆盖 §5.5.2c 正反例 |
| 4 | 亲和 | 组含新步 → 整组本空间；全冻结可钉同一平台机 |
| 5 | 配额 | 超限可观测（排队或拒绝文案） |
| 6 | Secret 通道 | sealed 不落盘；SharedDir 无凭据文件（单测） |
| 7 | 引用运行 | 无 fork 权可跑；有 run 即可；同样可跨 NS 平台选人 |
| 8 | 同步升级 | Diff + 只升不降 + 冲突表 |
| 9 | UI | 「使用平台 CI Runner」；冻结徽章；Fork disabled reason |
| 10 | 审计 | `cross_ns_platform_schedule` + ns/template/agent |

**P1 未完成前：Dispatch 保持「task.ns == agent.ns」硬隔离，不上线跨 NS 平台选人。**

---

## 6. 凭证集中维护（与执行隔离兼容）

### 6.1 痛点

平台级凭证（如 `devops_api_token`、公司 Harbor）**不可能**在每个业务空间维护一份密文。  
业务空间开通引用后，若与普通 Secret **同权可改/可扩引用**，易被乱用导致泄露面扩大。

### 6.2 解法：Share + **托管平台 CI 引用（Managed Platform CI Ref）**

| 角色 | 做法 |
|------|------|
| 系统空间 | 创建**值类型** Secret；配置 `SharePolicy.mode=allowlist` + `allowed_namespaces` |
| 业务空间 | **仅允许**经「开通平台 CI」生成托管 `reference`（本地无密文）；禁止野建同名/改绑 |
| 取明文 | 校验引用方 AccessPolicy → 解引用一次 → 校验目标仍 Share 本 ns → 使用目标密文 |
| 流水线 | `${registry}` / `${devops_api_token.*}` 解析到**本空间同名托管引用** |

```text
系统空间
  └─ Secret「registry」（密文）+ Share → [ns-a, ns-b]
        │
        ▼ 开通平台 CI（托管 reference，冻结）
业务空间 A/B
  └─ Secret「registry」(managed platform_ci ref) ──► 系统空间目标
业务空间 Run
  └─ 解析 → 本空间托管引用 → AccessPolicy + Share 校验后读目标密文
```

#### 6.2.1 托管引用契约（定稿）

约定名（平台 CI 池，可配置扩展）：`devops_api_token`、`registry`。

| 字段 / 行为 | 规则 |
|-------------|------|
| `secret_kind` | 必须 `reference` |
| `secret_label.source` | 强制 `platform_ci` |
| `secret_label.managed` | 强制 `true`（服务端权威，客户端不可伪造开通） |
| 创建入口 | **仅** `POST …/secret/provision_platform_ci`（幂等）；普通 `CreateSecret` **拒绝**约定名与 `source=platform_ci` |
| 冻结 | 禁止改 `ref_secret_id` / 改成 value / 写本地密文 / 对本条设 Share |
| 关闭开通 | 允许 `Delete`（有 manage）；删后可再开通 |
| AccessPolicy | 可调（控制谁能用）；建议默认收紧到 pipeline/job，勿长期 L1 全 open（演进） |
| 权限不扩展 | 有引用 ≠ 能改 system 密文/Share；能跑流水线 ≠ 能管目标 |

#### 6.2.2 三权分立

| 能力 | 权限 / 角色 |
|------|-------------|
| 改系统密文 / SharePolicy | 平台管理员（system + secret:manage） |
| **开通 / 再开通平台 CI** | **`flow.secret:provision_platform_ci`**（默认 `biz_dev`、`ns_admin`；**不**由 `pipeline:run` 隐含） |
| 改本空间普通 Secret | `flow.secret:manage` |
| 删托管引用（关闭开通） | `flow.secret:manage` |
| 流水线解析使用 | 运行时 AccessPolicy + Share（有 run 即可，不必 manage） |

### 6.3 与模板的约定

- 平台模板入参继续用**稳定 Secret 名**（如 `devops_api_token`、`registry`）。  
- 业务空间**必须**开通托管引用：凭证管理 → **「开通平台 CI」**（后端 API）；禁止依赖逐个「跨空间引用」作为主路径。  
- **空间私有凭证**（团队云账号等）仍只存业务空间，不进系统空间；**不得**占用平台 CI 约定名。

### 6.4 权限正交（模板 + 凭据）

| 能力 | 谁 / 权限 |
|------|-----------|
| 改系统空间凭证密文 / SharePolicy | 平台管理员 |
| **开通平台 CI 托管引用** | **`flow.secret:provision_platform_ci`** |
| 管理本空间普通 Secret / 删除托管引用 | `flow.secret:manage` |
| 看平台/本空间模板 | `flow.template:read` |
| 引用运行平台模板 | `flow.pipeline:run`（+ 可读模板） |
| **Fork 平台模板** | **`flow.template:fork`（独立，不隐含于 run）** |
| 改本空间模板（含 Fork 副本增删步） | `flow.template:manage` |
| Run 本空间流水线 | `flow.pipeline:run` / `run_roles` |
| 改平台模板 / 平台 Job | 平台管理员 |

### 6.5 行业对照（决策依据）

| 模式 | 结论 |
|------|------|
| 复制密文到子空间 | ❌ 已否定 |
| Share + 野引用同权 | ❌ 易扩权（本补丁修正） |
| 托管引用 + 冻结 + 开通/使用/平台维护分立 | ✅ 对齐 GitLab protected vars / Vault path 授权 / 云 AssumeRole「用不持有」 |
| S1 短时令牌（平台 Runner） | ✅ 与托管引用正交，P2 继续 |

---

## 7. 端到端数据流

```text
┌─────────────────────────────────────────────────────────┐
│ system：平台模板/Job + 平台 CI Agent(env=ci) + Secret     │
└───────┬─────────────────────┬───────────────────────────┘
        │ platform_ref / Fork冻结步（可跨 NS 平台选人）
        │ reference 凭据
        ▼
┌─────────────────────────────────────────────────────────┐
│ 业务空间 ns-x：task.namespace=ns-x                      │
│  · 本空间有 ci Agent → 优先本机                         │
│  · 否则 PlatformEligible → agent.ns=system（平台选人）   │
│  · 新增步 / 非 Eligible → 仅本空间 Agent                 │
└─────────────────────────────────────────────────────────┘
```

---

## 8. 与现状差距与演进

### 8.1 现状（实现时需对齐）

| 项 | 现状 | 目标 |
|----|------|------|
| 模板隔离 | 按 Namespace 过滤 | 平台只读货架 + Fork/引用 |
| 内置 JSON | 前端导入草稿 | 导入无 fork_meta；落库后才有平台 Runner |
| Secret 跨空间 | SharePolicy + reference；一键开通已有前端 | 保持；S1/S2 增强 |
| Agent | 硬隔离 task.ns==agent.ns | **跨 NS 平台选人**：仅业务→system:ci 且 PlatformEligible（§5.5.2c） |
| Fork 权限 | **`flow.template:fork` 已进 enum/catalog**（biz_dev / ns_admin） | Fork API 强制校验 |
| Secret / SharedDir | 密封 + `secret_env_deny_keys`；InjectEnv 过滤 Secret 键；SharedDir 禁 Secret（S0 单测绿） | ✅ |
| 配额 | Redis `max_concurrent` per runtime_ns | ✅ |

### 8.2 阶段总览（详见 §13）

| 阶段 | 目标一句话 | 打开跨 NS 平台选人？ |
|------|------------|---------------------|
| **P0** 基线 | 权限/契约/数据模型就位，调度仍硬隔离 | ❌ |
| **P1** 主路径 | Fork+冻结+Eligible 选人+Secret S0+配额+UI | ✅（门禁：§5.9） |
| **P2** 加固 | S1 短时令牌、S2 高敏禁上平台机、版本硬钉 | 已开则加固 |
| **P3** 可选 | 强沙箱 / 分池 / 多 pool | 可选 |

---

## 9. 验收标准（产品/安全）

1. 非平台管理员无法修改系统空间平台模板与平台 Secret 密文。  
2. 业务空间 Run 的 `pipeline_task.namespace` 恒为业务空间。  
3. 未 Share 的系统 Secret，业务空间无法创建 reference，也无法取明文。  
4. 已 Share 的系统 Secret，业务空间仅通过 reference + AccessPolicy 取用；审计可追溯到目标 id。  
5. 业务空间经「开通平台 CI」生成**托管** reference；普通 Create 不得占用约定名；托管引用冻结改绑。  
6. 开通权 `flow.secret:provision_platform_ci` 与 `pipeline:run` / 普通 `secret:manage` 野建引用正交。  
6. 平台模板升级不自动改写业务空间未钉版本的运行行为（Fork 模式默认满足；引用模式必须钉版本）。  
7. 本空间有可用 Agent（同平台池 env=`ci`）时，不落到平台 Runner。  
8. **仅指纹有效的冻结步**可调度平台 Runner；新增步 / 被改步仅本空间。  
9. Fork 禁止改冻结步信息；只允许删冻结步、加新步；默认拒绝保存改体。  
10. 平台池默认单一 `ci`；冻结步 env 钉死。  
11. Job/模板同步只升不降；冲突按 §5.6。  
12. 亲和组不得跨平台机与业务机；workspace 用后必清。  
13. Secret：SharedDir **禁止**落 Secret（§5.5.5）；S0 必做；S2：L3+ 不上平台机；S1 按阶段。  
14. 每 runtime_ns 平台 Runner 配额；无配额不上线。  
15. Fork API 无 `flow.template:fork` → 403；`pipeline:run` 不能 Fork。  
16. 默认：`biz_dev` / `ns_admin` 有 Fork；含 `pipeline:run` 的测试/成员角色无 Fork。  
17. 前端导入 JSON 草稿无 fork_meta，默认不上平台 Runner。  
18. **否定**空间级平台 Runner 安全开关；`is_public` ≠ 可上平台机。  
19. Agent：`input_params_sealed` 永不落盘；`InjectEnv` 文件无 Secret、不在 SharedDir（§5.5.5b）。  
20. §5.9 通过前不打开跨 NS 平台选人；打开后仅业务→system，禁止业务互打。  
21. 审计带 `cross_ns_platform_schedule`；UI 文案为「使用平台 CI Runner」。

---

## 10. 决策记录

| 决策 | 选择 | 原因 |
|------|------|------|
| 平台模板存放 | 系统空间 / platform 作用域 | 与 `system` 定位一致；行业标准库模式 |
| 开放语义 | 只读选用，非共管 | 防误删与权限扩散 |
| 执行落点 | 业务空间（记账） | 权限/审计/制品/Secret 解析在业务 ns；防「系统身份代跑」 |
| 平台凭证 | 系统维护 + 引用 | 避免每空间复制密文；复用已有 Share/reference |
| 算力落点 | 本空间优先；否则 **跨 NS 平台选人**→system:ci | 托管 CI 主场景 |
| 跨 NS 范围 | **仅** 业务→system（PlatformEligible） | 禁止业务↔业务 |
| Fork | 冻结可删不可改 + 可增本机步 | 保定制 |
| Fork 权限 | `flow.template:fork` 独立；biz_dev/ns_admin | 防风险随 run 用户扩容 |
| 指纹 | canonical 字段集 §5.5.1 | 改步即失效 |
| 平台池 | 默认唯一 `ci` | 简单、难逃逸 |
| 同步 | §5.6 冲突表 | 完整生命周期 |
| Secret / SharedDir | **共享只共享数据**；Secret 仅 Task 注入 | 关掉跨 Job 经盘读密 |
| 插件/Agent 契约 | sealed≠落盘；SharedDir≠凭据（§5.5.5b） | 可测、可评审 |
| Secret@平台机 | S0 契约 + S2；S1 缩窗口 | 单容器残留用令牌收敛 |
| S3 强沙箱 | P3 可选 | Docker+禁 Secret 已覆盖共享盘主风险 |
| 空间 Runner 开关 | 否定 | — |
| `is_public` | 仅可见 | 不授予平台 Runner |

---

## 11. 相关代码与文档

| 路径 | 说明 |
|------|------|
| `server/mcenter/namespace/const.go` | `SYSTEM_NS_CODE` |
| `server/mcenter/permission/enum.go` | `PermFlowTemplateFork` |
| `server/mcenter/permission/catalog.go` | fork 目录与角色绑定 |
| `server/flow/template/` | 模板模型与 Expand |
| `server/flow/secret/README.md` | 跨空间引用 |
| `web/src/utils/secret.js` | 一键开通 CI 凭据 |
| `web/src/pages/develop/SecretList.vue` | 开通入口 |
| `server/flow/agent/DISPATCH_DESIGN.md` | 调度与 NS 校验 |
| `server/flow/pipeline/WORKSPACE_AFFINITY_DESIGN.md` | 亲和组 |
| `agent/script/` + `docker_runner` | InjectEnv / SharedDir 挂载；S0 契约落地处 |
| `docs/templates/` | 内置 JSON（过渡期无 fork_meta） |
| `docs/templates/IMPORT.md` | 导入与 CI 凭据 |

---

## 12. 优化后自评

| 维度 | 上一轮 | 本轮（设计） | 说明 |
|------|--------|--------------|------|
| 功能合理性 | 9.0 | **9.2** | §5.5.2c 把跨 NS 场景/正反例/算法写死，减少歧义 |
| 功能完整性 | 9.0 | **9.2** | PlatformEligible + 选人伪代码 + 审计字段 |
| 安全性（设计） | 8.5 | **8.5** | 合法边收窄为业务→system，不变 |
| 安全性（未实现） | 5.5 | **5.5→P1 后 ≥7.5** | §5.9 门禁 |

**上线门禁**：§5.9 全绿后打开跨 NS 平台选人；建议并行 S2。设计已冻结，实施按 **§13**。

---

## 13. 实施规划（定稿后开工）

### 13.1 原则

1. **先契约后开闸**：P0/P1a 完成前，Dispatch **禁止**跨 NS；P1 全绿再开 `业务→system:ci`。  
2. **竖切可演示**：每子阶段结束要有可点路径（哪怕平台选人仍关）。  
3. **单测先行**：`PlatformEligible`、指纹、Secret 不落 SharedDir 必须有自动测试。  
4. **文档唯一真相**：本文件 §5 / §5.9 / §13；冲突以决策表 §10 为准。

### 13.2 依赖关系

```text
P0 基线 ─────────────────────────────────────────┐
  ├─ P0.1 权限已有（fork 码）                      │
  ├─ P0.2 模型 fork_meta / fingerprint             │
  └─ P0.3 Agent Secret 通道审计（S0 缺口列表）      │
         │                                         │
         ▼                                         │
P1a Fork + 冻结编辑（仍同 NS 选人）◄────────────────┤
         │                                         │
         ▼                                         │
P1b PlatformEligible + 配额 + Secret S0 单测        │
         │                                         │
         ▼                                         │
P1c 打开跨 NS 平台选人 + UI「平台 CI Runner」+ 审计 ─┘
         │
         ▼
P1d platform_ref + 同步升级
         │
         ▼
P2 S1/S2/版本硬钉 → P3 可选增强
```

### 13.3 P0 — 基线（约 0.5–1 周）

| ID | 工作包 | 主要改动面 | 交付 / 退出标准 |
|----|--------|------------|-----------------|
| P0.1 | 权限落地确认 | `permission` 已含 `flow.template:fork`；启动同步角色 | catalog 可见；biz_dev/ns_admin 有码；test 角色无 |
| P0.2 | 数据模型 | `template`：`fork_meta`、冻结步快照/指纹字段；迁移 | Create/Describe 能读；**`fork_meta` 仅 `Fork` 写入**（Create 剥离伪造）；无调度行为变更 |
| P0.3 | S0 差距清单 | `agent/script` InjectEnv vs sealed；插件抽样 | 清单见 [`S0_SECRET_CHANNEL_GAP.md`](./S0_SECRET_CHANNEL_GAP.md)；**本阶段可不改 Agent 代码** |
| P0.4 | 配置项 | `platform_runner_ns=system`、`platform_runner_env=ci`、`max_concurrent` | [`platform_config.go`](./platform_config.go)；默认关跨 NS `cross_ns_platform_schedule=false` |

**P0 退出**：模型+配置+权限就绪；**feature flag `cross_ns_platform_schedule=false`**。

### 13.4 P1 — 主路径（约 2–4 周，建议拆 4 竖切）

#### P1a — Fork 与冻结（不开关闸）

| 工作包 | 改动面 | 退出标准 |
|--------|--------|----------|
| Fork API | `template` iface/api/impl：`Fork`；`RequiredPerm(fork)` | 403 无 fork 权；成功写 fork_meta、env=ci、指纹 |
| Update 守卫 | 保存模板拒改冻结体 | 改 job/env → 400；删步/加步/改边 OK |
| 前端编辑器 | 冻结徽章、字段 disabled、删确认 | 符合 §5.5.8 |
| 单测 | fingerprint canonical、Fork 权限 | CI 绿 |

#### P1b — Eligible 逻辑 + Secret S0 + 配额（仍可 flag 关）

| 工作包 | 改动面 | 退出标准 |
|--------|--------|----------|
| `PlatformEligible` | `agent` 或 `pipeline` 调度前纯函数 | 正反例单测 §5.5.2c |
| 选人双查（flag 关时第二路不启用） | `run_task` / presence | 代码路径存在；flag=false 行为=今日硬隔离 |
| 配额 | Redis/计数 per runtime_ns | 超限错误码+文案 |
| Secret S0 | Agent：sealed 不进 InjectEnv 落盘；不写 SharedDir | 单测 §5.5.5b |
| 亲和 | 含新步整组本空间 | 与 WORKSPACE_AFFINITY 单测 |

#### P1c — 开闸跨 NS 平台选人

| 工作包 | 改动面 | 退出标准 |
|--------|--------|----------|
| Dispatch NS 例外 | `dispatcher`：Eligible + session.ns=system | 非 Eligible 仍 mismatch |
| feature flag=true | 配置/灰度 | 预发验证后再全量 |
| 审计字段 | `cross_ns_platform_schedule` | 日志/任务可见 |
| 前端文案 | 「使用平台 CI Runner」 | 无「跨租户」字样 |
| 联调 | system 注册 env=ci Agent；业务空间无本机跑冻结模板 | 任务在平台机执行、namespace 仍为业务 |

#### P1d — 引用运行 + 同步升级

| 工作包 | 改动面 | 退出标准 |
|--------|--------|----------|
| platform_ref Run | Expand 从平台钉死版本；可无本空间副本 | 有 run 无 fork 可跑 |
| Sync 升级 | API Diff + §5.6 冲突 | 只升不降；用户已删步默认不恢复 |
| 货架 UI | 引用运行主按钮；Fork 按权显示 | disabled reason |

**P1 总退出** = §5.9 十条全绿 + flag 可开。

### 13.5 P2 — 加固（约 1–2 周）

| ID | 内容 | 退出标准 |
|----|------|----------|
| P2.1 | Job/模板 version 硬钉与撤回策略 | ✅ 降级 Sync **400**；Expand 钉版不一致明确失败；Fork/Sync 钉 `job_version` |
| P2.2 | S2：L3+ Secret 步骤拒绝平台选人 | ✅ `ApplyS2PlatformDeny` + Peek 等级；单测 + 编辑器文案 |
| P2.3 | S1 TokenBroker（registry/api 短时令牌） | ✅ `SecretMaterialTokenBroker` + Expand 闸门；Ticket 可 Redeem；完整 Agent 兑换后续 |
| P2.4 | 开通凭据与 Run 引导打通 | ✅ `platform_ci_status` + 详情/Run 页引导开通 |
| P2.5 | **托管平台 CI 引用** | ✅ Provision API + Create 守卫 + 冻结；`provision_platform_ci` 权限 |

### 13.6 P3 — 可选增强

| 项 | 说明 |
|----|------|
| 平台模板落库替换 docs/templates 导入 | 导入草稿仍无 fork_meta |
| build/push 分池、多 pool | 非 SharedDir 安全所必需 |
| gVisor/Kata 等 | 单容器残留加固 |

### 13.7 建议排期与人力切分

| 角色 | P0 | P1a | P1b | P1c | P1d | P2 |
|------|----|-----|-----|-----|-----|-----|
| 控制面 Go（template/pipeline/agent） | 模型/配置 | Fork/守卫 | Eligible/配额 | Dispatch 开闸 | ref/sync | S2/version |
| Agent Go | S0 审计 | — | Secret 落盘修复 | 联调 | — | Broker 消费 |
| 前端 Vue | — | 冻结编辑 | — | Runner 文案 | 货架 ref/Fork | 凭据引导 |
| 平台运维 | system 备 ci Agent | — | — | 预发开闸 | — | — |

可 **P1a ∥ P0.3/P1b Secret** 并行；**P1c 必须在 P1a+P1b 之后**。

### 13.8 风险与缓冲

| 风险 | 缓解 |
|------|------|
| Dispatch 例外写宽导致业务互打 | Eligible 单测 + code review 检查表；禁止 `agent.ns` 为其它业务 ns |
| InjectEnv 已含 Secret 历史行为 | P1b 必修；开闸前 blocker |
| 无平台机时体验差 | 明确错误码；文档要求 system 至少 1 台 ci Agent |
| 文档与实现漂移 | PR 描述引用 §13 工作包 ID |

### 13.9 实施进度（2026-09-08）

| 阶段 | 状态 | 备注 |
|------|------|------|
| P0 | ✅ | 权限/模型/`S0_SECRET_CHANNEL_GAP`/`flow_platform_scope` flag=false |
| P1a | ✅ | Fork API、冻结守卫、编辑器冻结 UX |
| P1b | ✅ | PlatformEligible+Expand 打标、双查路径（flag 关）、配额 Redis、Secret S0 过滤、亲和整组本机 |
| P1c | ✅ 代码就绪 | Dispatch `AllowPlatformNS`；**默认 flag 仍 false**，运维显式打开 `cross_ns_platform_schedule` |
| P1d | ✅ 主路径 | 货架、Fork/Sync、**引用运行**（业务 ns 解析 system 公开模板，任务记业务 ns）；Sync `dry_run` Diff 确认 Modal |
| P2 | ✅ 主路径 | P2.1~P2.5 已落地 |
| P3 | ⏸ | 可选增强，未开工 |

**开闸步骤（P1c）**：确认 §5.9 + S0 联调绿 → 配置 `cross_ns_platform_schedule=true` → system 至少 1 台 `env=ci` Agent。  
**引用运行**：业务空间选平台货架模板 → Run；控制面 `ResolveTemplateForRun` 回退 system 公开模板；Expand 用 `JobNamespace=system`、`Namespace=业务`。  
**Sync UX**：详情页先 `dry_run` 预览 Diff，确认后落库；可选恢复已删冻结步 / 跳过平台新增步。  
**货架/编辑器**：Market `include_system` +「引用运行」；Fork 新增步徽章「仅本空间 Runner」；内置 JSON 导入标明无平台 Runner。  
**冒烟**：`make smoke-platform-scope`（需 `make run-server`）；覆盖货架/Fork/Sync dry_run/冻结指纹守卫/开通 CI/保留名拒绝。
