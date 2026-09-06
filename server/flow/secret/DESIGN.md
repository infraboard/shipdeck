# Secret 模型强化设计

> 产品契约与实施说明。对外能力摘要见 [README.md](./README.md)。

## 目标结构

```text
Secret (current value)
  ├── Domain           产品目录归属：delivery | ops（双入口列表拆分）
  ├── OwnerUser / Maintainers  负责人、维护人（人读通知对象；与 Owner SA 正交）
  ├── AccessPolicy     谁可以取明文
  ├── StoragePolicy    engine(application|vault) / MaxVersions / engine_ref
  ├── RotationPolicy   manual | automatic → Job + Crontab Schedule
  ├── LifecyclePolicy  到期（expires_at / max_age）+ NotifyPolicy（全生命周期通知）
  └── SecretVersion[]  独立表历史密文（不进 Event）
```

> **全生命周期通知**（临期 / 逾期 / 轮转成败 / 自动 vs 手动文案）：见 [LIFECYCLE_NOTIFY_DESIGN.md](./LIFECYCLE_NOTIFY_DESIGN.md)。

## 约定

| 点 | 约定 |
|----|------|
| 访问对象 | `job` / `facility` / `environment` / `application` / `pipeline` / `service_account` / `deploy_unit` |
| **产品域** | **`domain=delivery\|ops`**：目录归属；**取密硬边界**（见「产品域」+「统一 SecretRef」） |
| 等级挂钩 | L1 可 open；**L2+ 必须 allowlist**；L4 规则必须落到具体 id/name |
| 外部引擎 | `vault` / `kms` + `engine_ref`；多后端设计见 [STORAGE_BACKEND_DESIGN.md](./STORAGE_BACKEND_DESIGN.md)（Vault 配置可用时默认 `vault`） |
| 取密鉴权 | 明文只走 `GetSecretForResource`，强制 `AuthorizeAccess` + `AuthorizeDomain` |
| Owner SA | 可选 `owner_service_account_id`：以 `resource_kind=service_account` 取密时 Owner 始终允许 |
| 轮转 | automatic 绑同空间 Job+Schedule；labels 互链；**运行时契约见「轮转运行时契约」**（Token / 注入 / Rotate API，**MVP 已落地**） |
| 版本 | 独立表 `mflow_secret_versions`；Event 只记版本号 |
| 写路径 | Create/Update/Rollback/Delete 与 Version、Schedule 标签同事务 |
| 生命周期态 | `pending`（待补值，允许空密文，不可取用）/ `active`（启用，密文必非空）/ `inactive`（停用，不可取用）。跨环境配置复制可 `ensure` 出 `pending` 占位，见 `mdeploy/deploy_config/DESIGN.md` §6.4 / §8.4 |

## 等级矩阵

| Level | Access | MaxVersions | Rotation |
|-------|--------|-------------|----------|
| L1 | 可 open | 默认 5 | 任意 |
| L2 | allowlist | 默认 5 | 任意 |
| L3 | allowlist | >=3 | 任意 |
| L4 | allowlist 具体对象 | >=3 | 推荐 automatic（前端强提醒，不强制） |

## AccessPolicy

```text
mode: open | allowlist
rules[]:
  resource_kind: job | facility | environment | application | pipeline | service_account | deploy_unit
  resource_ids[] / resource_names[]
```

- L2+：`mode=allowlist` 且至少 1 条规则。
- L4：每条规则至少有 id 或 name。
- **Owner**：`owner_service_account_id` 非空时，调用方 `resource_kind=service_account` 且 id 匹配 Owner，跳过白名单。

### 强制鉴权

```text
GetSecretForResource(..., ExpectedDomain, AllowCrossDomain)
  → AuthorizeDomain(sec, expected, allowCross)
  → AuthorizeAccess(sec, kind, id, name)
```

挂接点：

| 调用方 | 位置 | 默认 ExpectedDomain |
|--------|------|---------------------|
| Facility 凭证 | `cmdb/facility/resolve.go` | `ops` |
| Env 云账号 | 读 `cloud_account_secret_id` 明文处 | `ops` |
| DeployConfig merge | `mdeploy/deploy_config/impl/merge.go` | `ops` |
| DeployTemplate Render | `mdeploy/deploy_template` | `ops` |
| Job / Plugin 参数 | `flow/secret/expand.go` | `delivery` |
| 管理端 API | **永不**返回明文；仅脱敏 | — |

跨域：须显式 `AllowCrossDomain=true`（配合 SharePolicy / 引用类型），默认拒绝并返回 `secret_domain_mismatch`。

## StoragePolicy

```text
engine: application | vault | kms
engine_ref: 外部路径（Vault 自动生成；application 可空）
max_versions: 默认 5
```

- **凭证到期**由 **LifecyclePolicy**（`expires_at` / `max_age_days`）表达；**更换手段**由 **RotationPolicy**；**人读通知**由内嵌 **NotifyPolicy**（见 [LIFECYCLE_NOTIFY_DESIGN.md](./LIFECYCLE_NOTIFY_DESIGN.md)）。
- 多后端实装见 [STORAGE_BACKEND_DESIGN.md](./STORAGE_BACKEND_DESIGN.md)：配置可用 Vault 后默认引擎为 `vault`；读写走 `storage.Registry` + `WriteMaterial` / `ReadMaterial`（含 AppRole、写补偿、迁仓）。
- 创建后 **禁止**直接改 `engine` / `engine_ref`（迁仓走 `POST /secret/{id}/migrate-storage`，见 [STORAGE_BACKEND_DESIGN.md](./STORAGE_BACKEND_DESIGN.md) §10）。

## RotationPolicy + Cron 标签（绑定层）

```text
mode: manual | automatic
job_id / schedule_id / last_rotated_at / note
delete_old_credential: bool   // 默认 false；仅当 Job 声明支持时允许 true
last_rotation_status          // succeeded | failed | incomplete（可观测）
```

### 配置面分离（产品约定）

| 面 | 入口 | API | 改什么 |
|----|------|-----|--------|
| **基础信息** | 新建/编辑 Secret 页 | `POST/PUT /secret` | 名称、值、等级、存储、元数据；**不改访问 / 轮转 / 生命周期** |
| **访问策略** | 详情「访问策略」→ `/secrets/:id/access` | `PUT /secret/{id}/access` | 仅 access_policy |
| **轮转绑定** | 详情「轮转」→ `/secrets/:id/rotation` | `PUT /secret/{id}/rotation` | 仅 mode / job / schedule / 删旧 / note |
| **生命周期** | 详情 → `/secrets/:id/lifecycle` | `PUT /secret/{id}/owners` + `PUT /secret/{id}/lifecycle` | 责任人、到期、NotifyPolicy；见 [LIFECYCLE_NOTIFY_DESIGN.md](./LIFECYCLE_NOTIFY_DESIGN.md) |
| **运行时** | Cron / 立即轮转 | Token + Rotate | 见下文契约 |

- 创建时：强制 `rotation=manual`；访问按等级注入默认（L1 open；L2/L3 白名单「Job 任意」）；**禁止直接新建 L4**。
- `UpdateSecret` **整段保留**库内 `access_policy` / `rotation_policy`；升等级时若现有访问不满足会报错，须先配访问。
- 数据仍挂在 Secret 行 JSON（1:1）；Token 会话态仍用独立表 `mflow_secret_rotation_tokens`。

绑定 automatic 时硬约束：

| 校验 | 说明 |
|------|------|
| Schedule `target_type=job` | 且 `target.job_id == rotation.job_id` |
| **同 namespace** | Secret / Job / Schedule 三者一致；**禁止**绑外空间 `is_public` Job |
| Job.`purpose=secret_rotation` | 且已发布 |
| 删旧能力 | `delete_old_credential=true` 时 Job 必须声明支持（见下） |

回写 Schedule.Labels：

| Label | 值 |
|-------|-----|
| `secret_id` | Secret.Id |
| `secret_name` | Secret.SecretName |
| `purpose` | `secret_rotation` |

解绑（改 manual / 换 Schedule / 删除 Secret）时清理上述标签。

> **现状**：绑定层 + labels + **运行时契约（Token / 注入 / Rotate / 空转）已落地**；见下文。

---

## 轮转运行时契约

目标：automatic 触发时，平台向轮转 Job **注入一次性 Rotation Token 与上下文**；Job 改外部系统后凭 token **回写**平台；不依赖管理员会话。

```text
Cron/手动触发
  → 校验绑定（同空间 / purpose / 删旧能力）
  → mint Rotation Token（独立表）
  → BuildTask 强制注入参数
  → Agent 跑轮转 Job
  → Job: POST /secrets/rotate（X-Rotation-Token）
  → 消费 token、version++、last_rotated_at
  → 空转检测：Task 成功但 token 未消费 → 标失败
```

### 1. Namespace

- **主边界**：轮转禁止跨空间（见绑定校验）。流水线仍可用外空间公开 Job；**仅轮转**收紧。
- Token / 注入中的 `namespace`：Secret 归属的冗余声明 + Job 路由上下文，**不是**为了跨空间。

### 2. 平台注入参数

Job `input_params` 应声明；Agent 侧通常映射为同名环境变量。平台值 **强制覆盖** 同名默认值与 Schedule `target.input_params`。

#### 必注入

| 参数 | 说明 |
|------|------|
| `rotation_token` | 一次性凭证；短 TTL；scope=`rotate_write`+`rotate_meta`（默认可写新值+读元数据，**不可读旧明文**） |
| `secret_id` / `secret_name` | 目标 Secret；勿信任用户自填 |
| `rotation_api_base` | API 前缀；**仅服务端配置注入**，禁止用户/Schedule 覆盖 |
| `task_id` | 审计关联（或 `cron_record_id`） |
| `namespace` | Secret 所属空间 |
| `ROTATION_STEP` | MVP 默认 `all`；二期：`create`/`set`/`test`/`finish` |
| `rotation_attempt_id` | 本轮尝试 ID（可与 token id 相同；二期四步共用） |

#### 建议注入（无明文）

`secret_kind`、`security_level`、`rotation_expires_at`（RFC3339）

#### 能力参数：`delete_old_credential`

| | 约定 |
|--|------|
| 默认 | `false`（保留外部旧凭证，便于回滚） |
| 语义 | 是否在外部系统删除/作废**旧凭证**；**不是**删平台版本史 |
| Job 声明 | `extension.rotation_supports_delete_old_credential=true`，且声明同名 boolean 入参；缺省=不支持 |
| 策略字段 | `rotation_policy.delete_old_credential`；要 `true` 但 Job 不支持 → **拒绝绑定/触发** |
| 执行顺序 | 外部新建 → `POST /rotate` →（若 true）删旧；删旧失败非 0 退出 |

#### 明确不注入

当前/历史明文、管理端 session、任意其他 Secret。

### 3. 轮转结果契约

双通道：Task 退出码 + 可解析原因码（写入 Task.`message`）：

```text
ROTATION_RESULT=<CODE> <human message>
```

| CODE | 含义 |
|------|------|
| `SUCCESS` | 完整成功（含平台已回写） |
| `ERR_CONFIG` | 入参/配置错误 |
| `ERR_EXTERNAL_CREATE` | 外部创建/启用新凭证失败 |
| `ERR_EXTERNAL_DELETE` | 删旧失败（平台可能已是新值） |
| `ERR_PLATFORM_ROTATE` | 调 Rotate API 失败 |
| `ERR_TIMEOUT` / `ERR_INTERNAL` | 超时 / 未分类 |

- 成功须输出 `SUCCESS`；失败须 `ERR_*`；**禁止**在 message 中打印 token 或明文。
- 平台可解析后写入事件 label `rotation_result_code`。
- **空转**：退出 0 但 token 未消费 → Task/记录标 `failed`/`incomplete`，作废 token。

### 4. Rotation Token（独立表）

表：`mflow_secret_rotation_tokens`（**不**挂在 Secret 行 / `rotation_policy` JSON）。

| 字段 | 说明 |
|------|------|
| `id`, `token_hash`（唯一） | 明文仅下发一次；库存 SHA-256 |
| `secret_id`, `namespace` | 租户锚定 |
| `task_id`, `schedule_id`, `cron_record_id` | 关联 |
| `scopes`, `expires_at`, `consumed_at`, `create_at` | 生命周期 |
| `delete_old_credential` | 可选：本次意图快照 |

| 属性 | 约定 |
|------|------|
| TTL | `min(Task.Timeout, 默认 1800s)`，下限 60s |
| 写 | 一次性；元数据 GET 在消费前可多次 |
| 并发 | 同一 Secret 最多一条未消费未过期 token |
| 失效 | 写成功 / Task 终态失败超时 / TTL / 删 Secret 或解绑 |
| 幂等 | 已消费后再 POST Rotate：按 token/task 返回 200 已轮转，避免 Job 重试误判 |

### 5. API（Token 门禁，非管理端登录）

| 方法 | 路径 | 作用 |
|------|------|------|
| GET | `/secrets/rotate/context` | `X-Rotation-Token` → 元数据（无明文） |
| POST | `/secrets/rotate` | body `{ "secret_value": "..." }` → 加密、version++、`last_rotated_at`、消费 token、事件 `secret.rotated` |

- 只信任 token 绑定的 secret；不重绑 Schedule。
- 删旧由 Job 执行，不由本 API 执行。
- `rotation_api_base` 应对 Agent 可达；生产 HTTPS。

### 5.1 MVP 必做闭环（评审补强，实施验收清单）

以下为本阶段**必须**实现与验收的项（对应计划评审 §9），不得只靠 TTL 或文档约定。

| # | 要求 | 约定 |
|---|------|------|
| 1 | **空转检测** | Task 终态为 success，但本轮 `rotation_token` **仍未消费** → 将 Task（及关联 Cron record）标为失败/`incomplete`，更新 `last_rotation_status=incomplete`，并作废该 token。禁止出现「绿勾但平台值未变」。 |
| 2 | **Rotate 幂等** | Token 已消费后再次 `POST /secrets/rotate`（同 token 或同 `task_id` 可识别）→ **HTTP 200**，body 标明已轮转（可带当前 version）；**不得** 401/409 导致 Job 误判失败后重复建钥或误删旧。 |
| 3 | **Task 终态吊销 token** | Task 进入 failed / canceled / 超时等终态时，若 token 未消费 → 立即吊销（`consumed_at` 或 `revoked_at`），**不能只靠 TTL**。成功路径由 Rotate 消费；空转路径见 #1。 |
| 4 | **`rotation_api_base` 仅平台注入** | 取值来自服务端配置（如对外 API 根地址）；注入时强制写入 InputParams。Schedule.`target.input_params`、Job 默认值、用户表单**均不可覆盖**为任意 URL（防指到伪造服务）。 |
| 5 | **立即轮转 + 可观测** | Secret 详情提供「立即轮转」（复用 Cron ManualTrigger 或等价注入路径）。`rotation_policy`（或旁路字段）维护 `last_rotation_status`=`succeeded\|failed\|incomplete`，及可选 `last_rotation_task_id` / 最近 `ROTATION_RESULT` 码，供列表与详情展示。 |

#### Token 与日志脱敏（必做）

- `rotation_token` 经 env / InputParams 下发时：**禁止**写入平台 Event detail、操作审计明文、Cron record message。
- 事件与 Task.Label 只允许 `rotation_token_id`（表主键），**永不**记 token 明文或 hash 可逆形式。
- Job / Agent / 脚本约定：日志、错误堆栈、`ROTATION_RESULT` 文案中**不得**打印 `rotation_token`、`secret_value`；平台侧对 Task.message 做关键字脱敏（含 `rotation_token=`、Bearer 形态）作为兜底。
- 二期可选：改为 Agent 仅任务可见的临时文件路径，降低 env/`ps` 泄漏面；MVP 以脱敏 + 短 TTL + 吊销为主。

#### Agent 网络与 Rotate API 可达（必做）

- 执行轮转的 Agent 必须能访问 `rotation_api_base` 指向的平台地址（含集群/专线/DNS）；文档与表单提示运维检查连通性。
- 生产环境 Rotate API **HTTPS**（或内网 mTLS）；拒绝把 `rotation_api_base` 配成明文公网且无 TLS 的默认。
- 连通失败时 Job 应返回 `ERR_PLATFORM_ROTATE`（或 `ERR_CONFIG`），Task 失败并吊销 token，避免悬挂未消费凭证过久。

### 6. Cron 注入点

[`crontab/impl/execute.go`](../crontab/impl/execute.go)：Schedule labels `purpose=secret_rotation` + `secret_id` 时走注入路径；手动触发相同。Task.Label 记 `secret_id` / `purpose` / `rotation_token_id`（**不**放 token 明文）。

交叉说明见 [crontab/DESIGN.md](../crontab/DESIGN.md)「与 Secret 轮转」。

### 7. 多阶段 create / set / test / finish

单个 Job = 一次 Runner；多阶段需编排：

| 形态 | 说明 | 阶段 |
|------|------|------|
| **A** | 单次 Job 脚本内跑完（`ROTATION_STEP=all`） | **MVP** |
| **B** | 平台编排同 Job 多调，注入 `create\|set\|test\|finish` + pending 版本 | **二期推荐**（对齐 AWS） |
| **C** | 流水线四节点作轮转目标 | **不纳入主路径**（见下） |

二期 B：一轮共用 token/`rotation_attempt_id`；`create`→pending → `set`/`test` → `finish` 提升 current 并消费 token；失败不提升。Job 可声明 `rotation_supports_staged=true`。

MVP 推荐 Job 顺序：外部双钥新建 → Rotate 回写 →（可选）删旧。

#### 是否支持「轮转绑流水线」？——评估结论：**不合适作为主设计**

| 维度 | 绑 Job（A/B） | 绑流水线（C） |
|------|---------------|---------------|
| 绑定模型 | 已有 `job_id` + Schedule `target_type=job` | 要加 `pipeline_template_id`、节点入参、哪一节点持 token |
| Token 注入 | 单 Task 强制注入，空转检测清晰 | 多节点：token 给谁？每步 mint？会话级 token 谁消费？hollow success 跨节点难判 |
| 同空间/权限 | Secret=Job=Schedule 一条线 | 还要约束模板内每个 Job 的 namespace/purpose |
| 与 AWS 对齐 | B 即「同函数多 Step」 | DAG 可视化像流水线，**不像** Secrets Manager 轮转模型 |
| 收益 | 足够覆盖轮转（外部改密 + 回写） | 多人工卡点/审批——轮转场景少见；真要审批可放在 Job 外或二期产品化 |
| 架构简洁 | 轮转子系统边界清楚 | Secret 轮转依赖流水线运行时、DAG、参数展开，**耦合面大、收益偏低** |

**结论**：

1. **轮转目标保持仅 Job**，不扩展 `rotation_policy` 绑流水线。
2. 需要分步与 pending 时走 **形态 B（平台编排）**，而不是把编排甩给通用流水线。
3. 流水线继续服务发布/部署等业务；Cron 仍可触发 `pipeline_template`，但 **不与 Secret.rotation_policy 互链**。
4. 若极端场景要「轮转前后人工确认」，优先：Schedule 手动触发、或 Job 内 webhook/审批，而不是把整条轮转做成流水线模板。

写入「本契约不做」：轮转绑定 `pipeline_template`。

### 8. 审计与可观测

| 事件/字段 | 何时 |
|-----------|------|
| `secret.rotated` | Rotate 成功（version、task_id，无明文；可带 `delete_old_credential`） |
| `secret.rotation_started` | 可选：mint 时 |
| `last_rotation_status` | succeeded / failed / incomplete |
| Secret 详情「立即轮转」 | 复用同一注入路径 |

### 9. 实施顺序（确认本文后）

| # | 项 | 状态 |
|---|----|------|
| 1 | Token 表 + Context/Rotate（**幂等 #2、吊销 #3**） | **已落地** |
| 2 | Cron 注入 + 绑定校验；**`rotation_api_base` 强制注入 #4** | **已落地** |
| 3 | **空转检测 #1** + Task 终态吊销；解析 `ROTATION_RESULT=`；**日志脱敏** | **已落地** |
| 4 | 前端：Job 能力、删旧开关、同空间 `purpose` 筛选、**立即轮转 + last_rotation_status #5** | **已落地** |
| 5 | 验收：对照 §5.1 五条 + 脱敏 + 网络失败路径 | 待联调 |

补充收口（评审后补丁）：

| 项 | 状态 |
|----|------|
| 删 Secret / 解绑 / 换绑 → 吊销进行中 token | **已落地** |
| RunTask 失败 → 立刻吊销 | **已落地** |
| mint 时写入预生成 `task_id` 并注入 | **已落地** |
| 空转 → 关联 CronRecord 标 failed | **已落地** |

环境变量：`SECRET_ROTATION_API_BASE`（注入 `rotation_api_base`；默认 `/api/devops-server/v1`，生产须配置 Agent 可达的绝对 URL）。

API：

| Method | Path | Auth |
|--------|------|------|
| PUT | `/secret/{id}/access` | Admin（访问策略） |
| PUT | `/secret/{id}/rotation` | Admin（绑定配置） |
| GET | `/secret/rotate/context` | `X-Rotation-Token`（无登录） |
| POST | `/secret/rotate` | `X-Rotation-Token`（无登录） |
| POST | `/secret/{id}/rotate/trigger` | Admin |

### 10. 本契约明确不做（可二期）

- 内置轮转 Job 容器二进制（只定契约；可附示例文档）
- Token 读明文（`read_value`）
- Vault 引擎轮转（随 `WriteMaterial`，与 application 同路径）
- MVP 不做完整 AWSPENDING 状态机（预留 `ROTATION_STEP`；二期形态 B）
- 交替用户（A/B）零停机轮转
- **轮转策略绑定流水线**（见 §7 评估）

---

## 多版本（安全结论）

**禁止用 Event 存历史密文。**

采用表 `mflow_secret_versions`：

- 创建 → v1 current
- 更新明文 → 旧 previous，新 current；裁剪超 `max_versions`
- Event：`secret.version_created` / `secret.version_rollback`，只含 version 号

## 标签与元数据（按用途推荐）

约定：**密钥本体 → `secret_value`**；**可回显标识 → `metadata`**；**筛选关联 → `secret_label`**（`kind` 由用途类型自动写入）。

| 用途 | 推荐标签 | 推荐元数据 | 密钥值放什么 |
|------|----------|------------|--------------|
| cloud_account | provider / account_type / env | account_id / ak / username / region | SK 仅此 |
| kubeconfig | cluster / auth / env | cluster_name / api_server / context | kubeconfig 或 SA Token |
| token | issuer / scope / env | username / endpoint | Token 本体 |
| password | system / env | username / host / port | 口令 |
| database | engine / env | engine / username / host / port / database | 数据库密码 |
| certificate | cert_type / env | cn / sans / not_after | PEM 私钥或整包 |
| general / other | owner·purpose / env | usage / endpoint | 按场景 |

前端表单按 `secret_kind` 展示可点击推荐键（见 `web/src/utils/secret.js` → `SECRET_KIND_RECOMMENDATIONS`）。

---

## 产品域（双入口）

> 目标：同一套 `flow/secret` 能力，开两个产品入口——**研发交付**（Job / 流水线用）与 **运维部署**（应用配置 / 设施 / 环境用）。用稳定字段 `domain` 拆列表与选择器，**不靠关联对象反推**。

### 1. 为什么不叫 purpose / 不跟 secret_kind

| 概念 | 管什么 | 说明 |
|------|--------|------|
| **`domain`**（本小节） | 出现在哪个产品目录 | `delivery` \| `ops` |
| `secret_kind` | 凭证形态 | cloud_account / kubeconfig / password…（已有「用途类型」文案） |
| `AccessPolicy` | 谁能取明文 | open / allowlist |
| Job / Schedule 的 `purpose` | 任务用途 | 如 `secret_rotation`，命名已占用 |
| `secret_label.purpose` | 可选标签 | 自定义筛选，不是目录归属 |

**禁止**用关联 Job / 配置块自动改写 `domain`：一个 Secret 可多消费者；轮转 Job 会「关联」任意域 Secret；L1 open 往往无白名单关联。

### 2. 取值与默认

| `domain` | 中文 | 产品入口 | 典型消费者 |
|----------|------|----------|------------|
| `delivery` | 研发交付 | `/develop/secrets` | Job 参数、流水线、`value_type=secret` |
| `ops` | 运维部署 | `/ops/secrets`（新建） | 应用配置 `${secret:name}` / env secret 模式、Facility、Environment 云账号等 |

| 创建场景 | `domain` 规则 |
|----------|----------------|
| 研发交付入口新建 | 强制 / 默认 `delivery`；表单不展示可改（或只读展示） |
| 运维部署入口新建 | 强制 / 默认 `ops` |
| 配置跨环境复制 `ensure` pending | **固定 `ops`**（无前端入口） |
| Facility / Env 向导系统建密 | **固定 `ops`**（显式传入） |
| 历史数据（空列） | 迁移默认 **`delivery`**（兼容现有研发入口）；运维侧新建后逐步分流 |

### 3. 生命周期规则

1. **创建时写入** `domain`；服务端校验枚举；空值按默认 `delivery`（仅兼容旧客户端，新 UI 必传）。
2. **关联变化不改域**：后来绑 Job、挂配置块、改 AccessPolicy，**均不**自动翻转 `domain`。
3. **普通更新不可改** `domain`（`UpdateSecret` 忽略客户端传入）。  
4. **显式纠错**：`POST /secret/{id}/migrate-domain`（`target_domain` + `confirm=true`，需 `flow.secret:manage`）；UI「迁移为部署密钥 / 交付密钥」。取密硬边界随域切换；名称与密文不变。  
5. **跨域复用**：不改 `domain`；走已有 **SharePolicy + `secret_kind=reference`**，或在选择器提供「引用另一域 Secret」向导（P1）。取密默认 **硬校验** `ExpectedDomain`；显式跨域须 `AllowCrossDomain` + 审计。  
6. **轮转**：轮转 Job 可绑任意 `domain` 的 Secret；轮转绑定校验**不**看 domain。

### 统一 SecretRef

标准写法（写入路径 / UI Picker 只生成这一套）：

```text
${secret:<name>}
${secret:<name>.value}
${secret:<name>.metadata.<key>}
```

兼容期：Expand 仍接受旧 Job 方言 `${name.value}`；见 `ref.go` / `ExpandSecretRefsInString`。

### 项目凭证中心（产品入口）

项目详情 Tab「凭证」收拢：

1. **身份**：Service Account + API Key（哈希存）/ Runtime Token（`kind=runtime_token`，短时，不进长期 Key 列表）
2. **交付密钥**：`domain=delivery`（深链兼容 `/develop/secrets`）
3. **运维密钥**：`domain=ops`（深链兼容 `/ops/secrets`）

**可选联动**：用户确认后可将 API Key 明文同步为 `domain=delivery`、`secret_kind=token`、`security_level=l3`、空白名单、`owner_service_account_id=SA` 的交付密钥；`metadata` / labels 含 `source=api_key_sync`、`token_id`。Runtime Token **永不**同步。详设见 [`mcenter/CREDENTIAL_SYNC_DESIGN.md`](../../mcenter/CREDENTIAL_SYNC_DESIGN.md)。

**不做**：把 API Key 迁入 `mflow_secrets` 替代 tokens；默认向 Agent 注入长期 API Key；用 Secret 明文当平台 Bearer。

### 4. API / Catalog

| 项 | 约定 |
|----|------|
| 模型字段 | `domain`：`varchar(32)`，索引；常量 `DOMAIN_DELIVERY` / `DOMAIN_OPS` |
| 列表 | `GET /secret?domain=delivery\|ops`；两入口**必须**带 domain；服务端过滤 |
| 创建 | `POST /secret` body 含 `domain`；入口页写死传入 |
| Catalog | `GET /secret/catalog` 增加 `domains[]`（value/label/description）；前端禁止再写死 OPTIONS |
| 选择器 | Job 选密默认 `domain=delivery`；配置块 / 部署选密默认 `domain=ops` |

### 5. 前端入口

| 入口 | 路由（建议） | 行为 |
|------|--------------|------|
| 研发交付 | 现有 `SecretList` 等 `/develop/secrets*` | 列表/创建固定 `domain=delivery`；文案强调「供 Job / 流水线使用」 |
| 运维部署 | 新建 `/ops/secrets*`（可复用同一套页面组件，`meta.secretDomain` 区分） | 列表/创建固定 `domain=ops`；文案强调「供应用配置 / 设施 / 环境使用」 |
| 详情 / 访问 / 轮转 / 分享 / 版本 | 两套路由或同一组件读 `meta`；返回落到对应列表 | `activeMenu` 对齐所属系统 |

组件复用优先：`SecretList` / `SecretFormPage` / `SecretDetailPage` 等抽 `domain` prop 或 `route.meta.secretDomain`，避免复制粘贴两套业务逻辑。

### 6. 实施清单（改动面）

#### 后端 `flow/secret`

- [x] `enum.go`：`DOMAIN_DELIVERY` / `DOMAIN_OPS` + `NormalizeDomain` / `IsValidDomain`
- [x] `model.go`：`CreateSecretSpec` / `Secret` 增加 `Domain` 列；`Validate` / `Normalize`
- [x] `catalog.go`：`Domains` 选项；README 摘要一行
- [x] `QuerySecretRequest` + `QueryShareableSecretsRequest`：`domain` 过滤
- [x] `CreateSecret`：缺省 `delivery`；非法值 BadRequest
- [x] `UpdateSecret`：忽略或禁止改 `domain`（本阶段忽略客户端传入，保持库内值）
- [x] `POST /{id}/migrate-domain`：显式域迁移 + 详情页「迁移为部署/交付密钥」
- [x] 迁移：已有行 `domain=''` → `delivery`（SQL / AutoMigrate 后补丁）

#### 调用方默认域

- [x] `mdeploy/deploy_config` `ensure` pending：`domain=ops`（见该模块 DESIGN §6.3 交叉引用）
- [x] Facility / Env 取密：`ExpectedDomain=ops`；Env 表单选密 `domain=ops`
- [x] Job 取密默认 `ExpectedDomain=delivery`；部署侧默认 `ops`（硬边界）
- [x] 域拒绝 / 白名单拒绝 / 成功取密：写 Event（`secret.access_denied` / `secret.resolved`，无明文）

#### 前端

- [x] `utils/secret.js`：`ensureSecretCatalog` 消费 `domains`；导出 `SECRET_DOMAIN_*` 由 catalog 填充
- [x] `SecretList` / Form / Detail：支持 `secretDomain`；列表请求带 `domain`
- [x] 研发入口：`meta.secretDomain=delivery`（现网路由补 meta）
- [x] 运维部署：菜单「密钥」+ `/ops/secrets*` 路由族（create/edit/detail/access/rotation/share/versions）
- [x] `ConfigBlockFormPage` 等选密：`SecretList({ domain: 'ops' })`
- [x] Job 参数选密：`domain: 'delivery'`
- [x] 列表 Hero 文案按域区分（交付 vs 运维）

#### 文档

- [x] 本文件本节（权威）
- [x] `README.md` 增加「产品域」表
- [x] `mdeploy/deploy_config/DESIGN.md` §6.3 注明 pending 默认 `ops`

### 7. 明确不做（本阶段）

- 根据 AccessPolicy / 引用关系自动推断或回写 `domain`
- 普通编辑页改域、跨域一键搬家
- 取密 API 因 domain 不匹配而拒绝（那是 AccessPolicy 的事）
- 第三种 domain（如「平台内部」）——有需要再扩枚举

## 本阶段挂接状态

| 调用方 | 状态 |
|--------|------|
| Facility `loadFacilityCredential` | 已改 `GetSecretForResource` |
| Application `validateRepoSecret` | 仅校验存在/空间，继续脱敏 `GetSecret` |
| Env 云账号明文读取 | 暂无服务端取密点（仅存 `cloud_account_secret_id`） |
| Job `value_type=secret` | `RunTask` 展开 `${name.value}` / `${name.metadata.xxx}`；落库保留 `input_params_template` |

## 本阶段不做

- Vault KV v2 已对接（见 [STORAGE_BACKEND_DESIGN.md](./STORAGE_BACKEND_DESIGN.md)）；KMS 本期不做
- 内置轮转 Job 模板二进制（运行时契约落地前仅定规格）
- Event 存密文
- `ref_job` 兼容（未上线，已移除）
- Token 读明文；MVP 完整 AWSPENDING 四步编排（见运行时契约 §7 / §10）
- **轮转绑定流水线 / `pipeline_template`**（复杂高、收益低；分步用平台编排 B，不绑 DAG）
