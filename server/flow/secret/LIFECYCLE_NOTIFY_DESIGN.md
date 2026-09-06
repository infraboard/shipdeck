# Secret 全生命周期通知设计

> 状态：**已落地（P0–P2 + 补齐测通道/生命周期人读/Webhook 重试/账本清理）**；下文为设计真源。  
> 对齐：AWS Secrets Manager / Azure Key Vault Expiry Events / Vault Lease 提醒实践；本地复用发版 Webhook + 站内待办通道。  
> 关联：[DESIGN.md](./DESIGN.md)（轮转运行时）、[README.md](./README.md)、发版通知 `mdeploy/apprelease` Webhook。  
> 验收：`make test-secret-lifecycle` / `make smoke-secret-lifecycle`。

## 1. 问题与目标

### 现状缺口

| 已有 | 缺失 |
|------|------|
| `RotationPolicy` manual / automatic + Job/Schedule | 凭证**过期时刻**（`expires_at` / `max_age`） |
| `last_rotation_status` / Task 结果码 | 轮转成功 / 失败 / 空转的**人读通知** |
| `owner_service_account_id`（取密 Owner） | **负责人 / 维护人**（自然人通知对象） |
| Event 名（如 `secret.rotated`） | 统一事件目录 + **去重账本** + 通道投递 |
| README 提到 L3/L4「TTL」 | 与 DESIGN「生命周期只靠轮转」矛盾，需收口 |

### 设计目标

1. **全生命周期可观测可触达**：创建 → 启用 → 临期 → 过期（逾期）→ 轮转（预告/开始/成功/失败）→ 停用 / 删除 / 回滚。  
2. **提醒必带行动指引**：有自动轮转 → 告知**下次自动执行时间**；无 → 明确要求**手动轮转或改策略**。  
3. **人责清晰**：负责人（Owner）主责；维护人（Maintainer）执行与值守；可选抄送创建人。  
4. **不刷屏**：按窗口去重；失败可升级；成功也通知但可静默配置。  
5. **与现有轮转契约正交**：通知层不改 Token / Rotate API；只消费状态与 Schedule 元数据。

### 非目标（本期）

- 飞书 / 钉钉 / 企微官方 SDK（与发版一致，先 Webhook + 站内）。  
- 邮件 SMTP 强依赖（P2）。  
- 自动根据 AccessPolicy 推断负责人。  
- 引用类型 Secret 的独立过期（跟随目标 Secret；本空间指针只收「目标临期」摘要通知，可选）。

---

## 2. 行业对照（收敛为本平台模型）

| 实践 | 行业来源 | 本平台落点 |
|------|----------|------------|
| 临期 / 过期事件 | Azure Key Vault → Event Grid | `secret.expiry.remind` / `secret.expiry.overdue` |
| 轮转成功失败可订阅 | AWS SM + EventBridge / CloudWatch | `secret.rotation.succeeded` / `.failed` / `.incomplete` |
| Lease / cryptoperiod | Vault TTL、NIST 密钥周期 | `LifecyclePolicy.expires_at` 或 `max_age_days` |
| Owner 责任制 | IAM Owner / CMDB 业务 Owner | `owner_user` + `maintainer_users` |
| 告警去重与升级 | PagerDuty / 值班 | `notify_ledger` + overdue 周期重提醒 |
| 出站机器人 | 飞书自定义机器人 JSON | 复用发版 Webhook 形态 |

**原则**：过期是**凭证有效期**问题；轮转是**更换手段**。通知文案必须把两者说清，避免「已过期但仍显示下次 Cron」却不解释关系。

---

## 3. 责任模型（人）

与 `owner_service_account_id`（**机器**取密 Owner）正交，新增**自然人**字段：

```text
Secret
  ├── owner_user          负责人（唯一；默认 CreateBy）
  ├── maintainer_users[]  维护人（0..N）
  ├── create_by           创建人（只读审计；可抄送）
  └── owner_service_account_id  （已有，不参与人读通知）
```

| 角色 | 职责 | 默认通知 |
|------|------|----------|
| **负责人** | 合规与最终责任；策略对错 | 全部生命周期事件 |
| **维护人** | 日常轮转、改值、排查失败 | 临期 / 过期 / 轮转结果 / 预告 |
| **创建人** | 溯源 | 默认仅创建与删除；可在策略中打开抄送 |

校验：

- `owner_user` 必填（创建时缺省写 `create_by`；空则 BadRequest）。  
- 维护人去重、不含负责人亦可（允许同一人兼两职时只发一次）。  
- 用户注销后：扫描告警标 `recipient_stale`，空间管理员可改派。

API：建议 `PUT /secret/{id}/owners`（与 access / rotation 配置面分离），或并入基础信息编辑（负责人 + 维护人白名单选人）。

---

## 4. 策略模型

在现有四策旁增加 **LifecyclePolicy** + **NotifyPolicy**（可 JSON 同列或拆列；推荐 `lifecycle_policy` 单 JSON，内嵌 notify，便于一次读）：

```text
Secret
  ├── AccessPolicy
  ├── StoragePolicy
  ├── RotationPolicy      // 已有：manual | automatic
  └── LifecyclePolicy
        ├── expires_at?           // 绝对过期（证书 NotAfter、云 AK 到期）
        ├── max_age_days?         // 相对：自 last_rotated_at ?? create_at 起算
        ├── grace_days            // 过期后宽限（默认 0；仅影响告警升级，不自动放行取密）
        └── notify NotifyPolicy
              ├── enabled
              ├── channels[]      // in_app | webhook （P2: email）
              ├── webhook_url?    // 空则回落空间/平台默认（同发版）
              ├── remind_before_days[]   // 如 [30,14,7,1]
              ├── overdue_enabled        // 过去（逾期）提醒
              ├── overdue_interval_days  // 逾期后每隔 N 天再提醒，默认 1
              ├── notify_on_rotation_success   // 默认 true
              ├── notify_on_rotation_failure   // 默认 true（不可被 L3+ 关闭到 false？L4 强制 true）
              ├── notify_rotation_upcoming     // 自动轮转预告，默认 true
              ├── upcoming_lead_hours          // 预告提前量，默认 24
              └── recipients
                    include_owner / include_maintainers / include_create_by
                    extra_users[]
```

### 4.1 有效到期时刻 `effective_expires_at`

```text
candidates = []
if expires_at set → candidates += expires_at
if max_age_days set → candidates += (last_rotated_at ?? create_at) + max_age_days
effective_expires_at = min(candidates)   // 皆空则「无到期」——仅靠轮转结果通知
```

Describe / 列表投影：`summary.effective_expires_at`、`summary.expiry_state`=`ok|remind|overdue|none`。

### 4.2 与等级矩阵挂钩（产品默认，可覆盖）

| Level | 到期策略 | 默认 remind | 轮转结果通知 | 自动轮转 |
|-------|----------|-------------|--------------|----------|
| L1 | 可选 | `[7]` | 失败必发；成功默认可关 | 任意 |
| L2 | 可选 | `[14,7,1]` | 同左 | 任意 |
| L3 | **建议** `expires_at` 或 `max_age_days` 或 automatic | `[30,14,7,1]` | 成功失败都发 | 推荐 |
| L4 | **必须**三者之一：到期字段 / max_age / `rotation=automatic` | `[30,14,7,1]` + overdue | **强制**成功失败都发 | **强烈推荐** automatic；前端强提醒 |

创建 / 改等级校验：L4 若既无到期又无 automatic → BadRequest（与 README「L4 必须过期」对齐，并允许「用自动轮转代替绝对过期」）。

### 4.3 配置面

| 面 | 入口 | API |
|----|------|-----|
| 负责人 / 维护人 | 详情「责任人」 | `PUT /secret/{id}/owners` |
| 生命周期 + 通知 | 详情「生命周期」 | `PUT /secret/{id}/lifecycle` |
| 轮转绑定 | 已有 | `PUT /secret/{id}/rotation` |

基础编辑页**不**改 lifecycle / notify（与 access/rotation 分离惯例一致）。

---

## 5. 事件目录（统一命名）

所有事件：

- **无明文**、无 `rotation_token` 明文。  
- 带 `secret_id` / `namespace` / `domain` / `security_level` / `rotation_mode`。  
- 写入平台 Event（审计）+ 投递 Notify（人读）。

| 事件 `type` | 触发 | 严重度 | 默认通道 |
|-------------|------|--------|----------|
| `secret.created` | 创建 | info | in_app（负责人） |
| `secret.updated` | 元数据/非密文更新 | info | 可选 |
| `secret.value_changed` | 管理端改值 / 回滚 | warning | owner+maintainers |
| `secret.pending_stale` | pending 超过 N 天未补值 | warning | owner+maintainers |
| `secret.expiry.remind` | 进入 remind 窗口 | warning | owner+maintainers |
| `secret.expiry.overdue` | 已过 `effective_expires_at` | critical | 全量 + webhook |
| `secret.rotation.upcoming` | 距 Schedule next_run ≤ lead | info | maintainers |
| `secret.rotation.started` | Trigger / Cron 已 mint token | info | 可选（默认关，防噪） |
| `secret.rotation.succeeded` | Rotate 消费成功 | info | 按策略 |
| `secret.rotation.failed` | Task 失败 / ERR_* | critical | **强制** |
| `secret.rotation.incomplete` | 空转 | critical | **强制** |
| `secret.inactive` / `secret.reactivated` | 停用 / 启用 | warning | owner |
| `secret.deleted` | 删除 | warning | owner+create_by |
| `secret.access_denied` | 已有 | info | 仅审计，不刷人读（可聚合） |

### 5.1 提醒文案分支（产品硬要求）

`secret.expiry.remind` / `secret.expiry.overdue` 正文**必须**含下列之一：

**A. 已配置自动轮转**（`rotation.mode=automatic` 且 Job+Schedule 绑定有效）：

```text
密钥「{name}」将于 {effective_expires_at} 到期（状态：临期|已逾期）。
已启用自动轮转：下次计划执行时间 {next_run_at}（Cron：{cron_expr}，Job：{job_name}）。
请确认 Agent 在线且能访问轮转 API；若下次执行晚于到期时刻，请提前「立即轮转」或调整 Schedule。
```

**B. 未配置自动轮转**（manual 或绑定失效）：

```text
密钥「{name}」将于 {effective_expires_at} 到期（状态：临期|已逾期）。
当前为手动轮转：请负责人/维护人尽快手动更新凭证或点击「立即轮转」，
亦可在「轮转」页改为自动轮转并绑定 Job + 定时。
```

`next_run_at` 来源：Schedule 服务查询；拿不到则写「下次执行时间暂不可用，请打开定时任务详情」。

### 5.2 轮转结果通知

| 结果 | 标题示意 | 正文要点 | CTA |
|------|----------|----------|-----|
| succeeded | 密钥轮转成功 | version、task_id、耗时、是否删旧 | 查看版本 / 详情 |
| failed | 密钥轮转失败 | `ROTATION_RESULT` 码、task 链接、是否已吊销 token | 查看任务 / 重试立即轮转 |
| incomplete | 密钥轮转空转 | 「任务成功但平台值未更新」 | 查日志 / 修 Job / 重试 |

失败 / 空转：**不可**被用户关到完全不通知（L3+）；L1/L2 允许关 success，不许关 failure。

---

## 6. 运行时：扫描器 + 投递 + 去重

```text
┌─────────────┐     ┌──────────────────┐     ┌─────────────────┐
│ Lifecycle   │     │ Notify Dispatcher│     │ Channels        │
│ Scanner     │────▶│ (dedupe+render)  │────▶│ in_app / webhook│
│ (cron 5~15m)│     └──────────────────┘     └─────────────────┘
└─────────────┘              ▲
       │                     │
       │              Rotation hooks
       │              (trigger/complete/hollow)
       ▼
  Secret + Schedule.next_run
```

### 6.1 Scanner 职责

周期任务（建议挂平台 cron 或 `flow` 内 ticker，**不要**误用业务 Schedule）：

1. 列出 `status=active` 且 `lifecycle.notify.enabled`（或等级默认启用）的 Secret。  
2. 算 `effective_expires_at`、`expiry_state`。  
3. 对每个 `remind_before_days` 窗口：若 `now ∈ [expires - d, expires - (d-ε))` 且 ledger 无记录 → 发 `expiry.remind`。  
4. 若 `now > expires` 且 overdue 开启：按 `overdue_interval_days` 发 `expiry.overdue`。  
5. 若 automatic：查 `next_run_at`；若 `now ∈ [next_run - lead, next_run)` → `rotation.upcoming`。  
6. pending 超过阈值（如 7 天）→ `pending_stale`。

### 6.2 去重账本 `mflow_secret_notify_ledger`

| 列 | 说明 |
|----|------|
| `id` | uuid |
| `secret_id` | |
| `event_type` | 如上 |
| `window_key` | 如 `remind:7:2026-10-01` / `overdue:2026-10-05` / `rot_ok:task_{id}` |
| `fingerprint` | 内容哈希（可选） |
| `sent_at` | |
| `channel_status` | json：各通道结果 |

唯一索引：`(secret_id, event_type, window_key)`。

轮转结果用 `task_id` / `rotation_attempt_id` 作 window_key，保证成功失败各一封。

### 6.3 Dispatcher

```text
BuildPayload(event) → ResolveRecipients → for channel in channels: send
```

Webhook body（兼容飞书 text + 结构化，对齐发版）：

```json
{
  "msg_type": "text",
  "content": { "text": "..." },
  "event_type": "secret.expiry.remind",
  "secret_id": "...",
  "secret_name": "...",
  "namespace": "...",
  "domain": "ops",
  "severity": "warning",
  "effective_expires_at": "...",
  "rotation_mode": "automatic",
  "next_run_at": "...",
  "action_hint": "auto_rotation_scheduled|manual_required",
  "detail_url": "https://.../ops/secrets/{id}"
}
```

站内：写入用户待办 / 通知中心（若已有 `mcenter` 通知表则复用；否则最小表 `mflow_secret_inbox`：user、title、body、link、read_at）。

失败策略：通道失败记 ledger.channel_status，**不**回滚业务；可对 webhook 有限重试（如 3 次指数退避）。

### 6.4 轮转挂钩点（已有代码扩展）

| 钩子 | 位置（概念） | 事件 |
|------|--------------|------|
| Trigger 成功 mint | `rotate/trigger` / crontab 注入后 | optional `started` |
| Rotate API 成功 | `POST /secrets/rotate` | `succeeded` |
| Task 失败 / 吊销 | Task 终态钩子 | `failed` |
| 空转检测 | 已有 incomplete 逻辑 | `incomplete` |

---

## 7. 产品体验

### 7.1 详情页「生命周期」条（对标发版「下一步」）

常驻摘要，非仅 `?`：

| 状态 | 文案要点 | 主 CTA |
|------|----------|--------|
| 无到期 + manual | 「未设置到期；建议配置过期或自动轮转」 | 配置生命周期 |
| 临期 + auto | 「还有 X 天到期；将于 {next_run} 自动轮转」 | 查看定时 / 立即轮转 |
| 临期 + manual | 「还有 X 天到期；需手动轮转」 | 立即轮转 / 改自动 |
| 逾期 + auto | 「已过期；下次自动轮转 {next_run}；若晚于现在请立即轮转」 | 立即轮转 |
| 逾期 + manual | 「已过期；请立即手动处理」 | 立即轮转 |
| 最近轮转失败 | 「上次轮转失败：{code}」 | 查看任务 |

### 7.2 列表

- 列或标签：`临期` / `已过期` / `轮转失败`。  
- 筛选：`expiry_state`、`last_rotation_status`。

### 7.3 Catalog

`GET /secret/catalog` 增加：

- `lifecycle_expiry_states[]`  
- `notify_channels[]`  
- `notify_event_types[]`（只读说明用）

前端禁止本地 OPTIONS。

---

## 8. API 草案

| 方法 | 路径 | 说明 |
|------|------|------|
| PUT | `/secret/{id}/owners` | `{ owner_user, maintainer_users[] }` |
| PUT | `/secret/{id}/lifecycle` | LifecyclePolicy（含 NotifyPolicy） |
| GET | `/secret/{id}` | 投影 `lifecycle_summary`（含 `effective_expires_at` / `expiry_state` / `next_rotation_at` / **`notify_preview`**） |
| POST | `/secret/{id}/notify/preview` | 草稿策略预览（配置页）；与 Describe 内嵌 preview 同构 |
| POST | `/secret/{id}/notify/test` | 管理员测通道（按已保存策略实投） |
| GET | `/secret/notify/inbox` | 当前用户站内通知 |
| POST | `/secret/notify/inbox/read` | 标记已读 |
| GET | `/secret/lifecycle/stats` | 临期/逾期/投递指标 |
| POST | `/secret/lifecycle/scan` | 手动触发扫描 |

---

## 9. 安全与合规

1. 通知**禁止**带密文、token、密封材料。  
2. Webhook URL 仅 https（本地开发可 http，与发版一致）。  
3. 详情 deep link 走登录态；勿在 webhook 放长期可匿名读密链接。  
4. 审计：每次投递写 Event；ledger 保留 ≥ 180 天。  
5. 跨域引用：目标临期时，可选通知「引用方空间维护人」摘要（`notify_ref_consumers`，**默认关**；已实现）。

---

## 10. 实施分期

### P0（闭环最小集）

- [x] 模型：`owner_user` / `maintainers` / `LifecyclePolicy`（含 notify）  
- [x] L4 校验：到期或 automatic 二选一强制  
- [x] Describe 投影 `effective_expires_at` / `expiry_state` / `next_rotation_at`  
- [x] Scanner + ledger  
- [x] `expiry.remind` / `expiry.overdue` 文案分支（auto vs manual）  
- [x] 轮转 `succeeded` / `failed` / `incomplete` 通知  
- [x] Webhook 通道 + 站内最小 inbox  
- [x] 详情生命周期条 + 列表标签（前端：详情 banner + 临期标签 + 到期筛选 + 责任人/生命周期独立配置页）  
- [x] Catalog 扩展  
- [x] 后台定时 Scanner（`SECRET_LIFECYCLE_SCAN_INTERVAL`，默认 15m；`0`/`off` 关闭）  

> **P0 已闭环**：owners/lifecycle API、scan、inbox、Describe/`lifecycle_summary`、轮转结果通知、详情/列表/配置页、进程内定时扫描。
### P1

- [x] `rotation.upcoming`（提前量 `upcoming_lead_hours`，默认 24h）  
- [x] `pending_stale`（阈值 `pending_stale_days`，默认 7）  
- [x] 空间级默认 webhook（空 URL 回落 `SECRET_NOTIFY_WEBHOOK_URL` / 发版空间 webhook）  
- [x] 站内 inbox 列表页 + 标已读 API  
- [x] 通知预览 API（`GET|POST /secret/{id}/notify/preview`，配置页按草稿刷新）  
- [x] 引用 Secret 可选联动摘要（`notify_ref_consumers`，默认关；事件 `secret.ref_target.*`）  

### P2

- [x] 邮件 / 飞书官方：**飞书自定义机器人已由 Webhook 通道覆盖**（与发版一致）；SMTP / 飞书·钉钉·企微官方 SDK **延期**（同 apprelease P3+）  
- [x] 值班升级：连续 overdue N 次 → 通知空间负责人（`escalate_after_overdue_count`，默认 3；事件 `secret.expiry.escalated`）  
- [x] 指标：`GET /secret/lifecycle/stats`（临期/逾期/待补值滞留/轮转异常 + 近 7 日投递成功率）；列表页轻量指标条  

### 已知延期 / 非本期

| 项 | 说明 |
|----|------|
| 飞书/钉钉/企微官方 SDK、SMTP | 同 apprelease；Webhook 已覆盖飞书自定义机器人 |
| `secret.rotation.started` 人读通知 | §5 目录可选；默认关，未做 |
| `recipient_stale`（收件人失效检测） | 运维向后置 |
| 责任人选人器 | 当前自由输入用户名；后续可接空间成员白名单 |

### 本轮补齐（原延期项）

| 项 | 状态 |
|----|------|
| `secret.created` / `value_changed` / `deleted` / `inactive` / `reactivated` 人读通知 | 已落地（受 `notify.enabled`；删除强制抄送创建人） |
| Webhook 有限重试 | 已落地：最多 3 次、指数退避（200ms 起） |
| ledger ≥180 天清理 | 已落地：扫描时 prune |
| `POST /secret/{id}/notify/test` | 已落地；配置页「测试通知」 |

---

## 11. 验收用例（产品）

| # | 场景 | 期望 |
|---|------|------|
| 1 | L3 + expires 7 天后 + manual | T-7 提醒文案含「请手动轮转」；CTA 立即轮转 |
| 2 | 同上改 automatic，Schedule next=3 天后 | 提醒文案含 next_run；若 next_run > expires 额外警告 |
| 3 | 过期后每天 overdue | ledger 按日去重；文案 critical |
| 4 | 自动轮转成功 | 负责人+维护人收到成功通知；含 version |
| 5 | 空转 | incomplete 通知；不得当成功 |
| 6 | L4 无到期且 manual | 拒绝保存 lifecycle/创建 |
| 7 | Webhook 失败 | 业务轮转不受影响；ledger 记失败；站内仍成功则部分成功 |
| 8 | 关闭 notify.enabled | Scanner 跳过；轮转**失败**对 L3+ 仍强制通知（策略覆盖） |

纯逻辑验收：`go test ./server/flow/secret -run TestAcceptance -count=1`（或 `make test-secret-lifecycle`）。  
HTTP 联调（含 #7 Webhook 500 不影响 scan/读 Secret）：`make smoke-secret-lifecycle`（需 devops-server）。

---

## 12. 与 DESIGN.md 的关系修正

| 原文 | 修正 |
|------|------|
| StoragePolicy：「生命周期由 RotationPolicy 负责，不在此配置过期」 | 改为：**凭证到期**由 `LifecyclePolicy`；**更换手段**由 `RotationPolicy`；通知由 `NotifyPolicy` |
| README L3/L4「过期」列 | 与本文件 §4.2 矩阵一致 |

轮转运行时契约（Token / 空转 / 注入）**不变**；本设计只在其结果与时间轴上叠加通知。
