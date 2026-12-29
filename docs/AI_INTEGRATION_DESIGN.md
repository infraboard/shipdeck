# ShipDeck × AI 集成设计

> **状态**：**工程主线已闭合**（2026-09-09）— P0～P3 + MCP + Runbook + 告警握手 + ChatOps ingress + 空间配额/LLM CRUD + 前端「AI / 助手」Tab。  
> **设计增强（P4）**：**评审结论已冻结** — 见 [`AI_AGENT_AUTHZ_DESIGN.md`](../server/ai/AI_AGENT_AUTHZ_DESIGN.md)；P4 主线已落地。  
> **空间 AI 资源中心**：[`TEAM_AI_PROFILE_DESIGN.md`](../server/ai/TEAM_AI_PROFILE_DESIGN.md) 的 P0～P13 已落地，包含项目 AI 资源、作业规范和共享资源安装计划。
> **CD 一等用户**：[AI_CD_FIRST_CLASS.md](./AI_CD_FIRST_CLASS.md) I1–V6 已闭环（C7 环境缺口）。  
> **状态栏「明确不做」修订**：无审计写仍禁止；**有审计的高危写改由项目授权 + 醒目提醒**，平台不代决策。Bot 长连接托管；现场 A5-3；P5 用户委托。Secret / 自管 Key / chat 对 API Key 仍硬禁。
> 归属：跨域 — **`server/ai`**（assistant / provider / mcp / …）+ `mcenter` + `flow` + `mdeploy` + `web`。  
> 相关：[产品说明](./产品说明.md)、[AUTHZ_DESIGN.md](../server/mcenter/AUTHZ_DESIGN.md)、[artifact DESIGN](../server/flow/artifact/DESIGN.md)、[mdeploy DESIGN](../server/mdeploy/DESIGN.md)、[OBJECT_STORAGE_DESIGN.md](../server/cmdb/facility/OBJECT_STORAGE_DESIGN.md)、[AI_AGENT_AUTHZ_DESIGN.md](../server/ai/AI_AGENT_AUTHZ_DESIGN.md)、[TEAM_AI_PROFILE_DESIGN.md](../server/ai/TEAM_AI_PROFILE_DESIGN.md)（空间 AI 资源中心）。

## 产品定调（上位，不在本文另起叙事）

ShipDeck 是 **人和 AI 一起交付** 的平台：日常在 IDE 跟 AI 完成交付；要人点头时，再打开控制台。  
控制台给人审批、开钥匙、值班；面向 AI 的能力目录才是日常主路径。页面可以按问题来展示，权限和上线规则不能随聊天改写。

本文只回答工程问题：身份怎么分、Pack 怎么裁、MCP/OpenAPI 怎么开、写怎么审计。产品「为什么」见 [产品说明](./产品说明.md)。

## 一句话

**ShipDeck 不做第二套 AIOps 观测产品**（不自建 TSDB/自主 RCA 运行时）；做 **变更与质量语境源** + **可授权的外部 Agent 能力出口**。  
客户用 Agent 编排这些能力形成 AIOps 式闭环——**允许**；风险由项目方在授权时看到醒目提醒后自行决定。详见 [AI_AGENT_AUTHZ_DESIGN.md](../server/ai/AI_AGENT_AUTHZ_DESIGN.md) §0 / §5。  
两条一等消费路径并列：  
1. **页内助手**（运维现场：失败页 / 发布页）→ **当前用户会话**；  
2. **项目智能体 / MCP / OpenAPI**（Cursor、GitHub Copilot、Codex、Claude Desktop 等）→ 空间 **SA + API Key**；**模型在客户端**；**默认 `ai_reader` 只读**，项目方可授权扩写（见 P4）。  
大模型（仅页内路径）：**OpenAI 兼容出口 + 可选网关（如 LiteLLM）+ Secret 持钥 + 规则降级**；P0 可无上游模型。  
共享 **Context Pack**（含 **SCM 字段**、可选 **空间 Runbook**）；页内靠 Context Ref，IDE 靠 MCP / 直调 OpenAPI；P2 与外部 AIOps 做 **告警→变更握手**，可选 **ChatOps 只读入口**。

---

## 1. 为什么这样定

### 1.1 行业 AIOps 与我们的位置

| 层 | 行业常见 | ShipDeck |
|----|----------|----------|
| Observe | Metrics / Logs / Traces | Facility 登记入口；网关可拉 Prom；**不自建 TSDB/APM** |
| Detect | 异常 / 告警收敛 | 外接；本平台不抢 |
| Diagnose | RCA、变更关联 | **我方护城河**：Session / Deploy / Traffic / Evidence / Event |
| Act | 自动回滚、扩缩 | **能力可开放给已授权 Agent**；页内仍人在环建议；平台授权时高危提醒、不代决策 |
| Learn | 知识库 / 复盘 | 空间 Runbook（§9.3）+ 证据报告摘录（§9.4）+ 审计 |

行业趋势：LLM 擅长解释与建议。页内路径仍以人在环深链为主；外部 Agent 是否可做流量/发布写，**由项目方授权决定**（高危提醒 + 审计），平台不替项目一刀切禁止。与 [mdeploy DESIGN](../server/mdeploy/DESIGN.md)「发布人在环」在**页内**一致；**机器身份直调**见 P4。

### 1.2 明确不管什么

| 管 | 不管 |
|----|------|
| 变更 / 质量 / 身份语境给 AI 消费 | 全栈观测、异常检测引擎 |
| 页内助手 UX + 外部 Tool/MCP 契约 + **告警握手** | 把 CI「Agent」改造成 LLM Agent 运行时；分钟级自主翻遥测 RCA |
| 只读上下文包、失败解释、发布风险问答、**告警→变更握手** | 默认「AI **无审计**写操作」；自建 TSDB/APM |
| 空间级机器身份（**默认** `ai_reader`；**项目可授权扩权**） | 浏览器持有空间 API Key 调大模型；Secret 对 AI Key 开放 |
| Agent 经 OpenAPI 的可审计写（P4）；危险能力 **授权提醒** | 平台替项目方禁止一切高危写（家长决策） |

### 1.3 命名澄清

| 词 | 在 ShipDeck 中的含义 |
|----|----------------------|
| **Agent**（既有） | 出站 CI Runner（`flow/agent`），**不是**大模型 Agent |
| **助手 / Assistant** | 产品内对话与解释能力（本文） |
| **AI Tool / MCP** | 外部模型通过工具调用读控制面 API |

---

## 2. 双身份模型（冻结）

```text
┌──────────────────────────────┐     ┌─────────────────────────────────────┐
│ 人在 Web 页内助手              │     │ Cursor / Claude / n8n / 自建 Agent   │
│ Token = 当前用户会话           │     │ Token = 空间 SA 的 API Key            │
│ 权限 ≤ 该用户在当前空间的有效权 │     │ 默认 = ai_reader（只读）              │
│ Key 不进浏览器、不进 Prompt    │     │ 可授权 = SA 角色 ∩ Key scopes         │
│                              │     │       ∩ OpenAPI 门禁（P4）            │
└──────────────┬───────────────┘     └──────────────────┬──────────────────┘
               │                                        │
               ▼                                        ▼
        ShipDeck Control Plane（同一套 Permission + open_to_api_key 门禁 + 操作审计）
```

| # | 规则 |
|---|------|
| I1 | **页内助手禁止使用空间 API Key**；用登录用户会话，避免提权 / 降权 / Key 泄露 |
| I2 | **外部工具必须用空间 SA + API Key**；钉死 `primary_namespace`，禁止跨空间 |
| I3 | API Key **永不旁路** `RequiredPerm`（与 [AUTHZ_DESIGN](../server/mcenter/AUTHZ_DESIGN.md) 一致） |
| I4 | 助手服务端（BFF / 控制面模块）若需调上游 LLM，只转发 **已脱敏的 Context Pack**，不转发原始 Bearer |
| I5 | **默认只读、授权可写**（P4）：扩权只改 SA 角色 / Key scopes；产品用「用途档位」包装；见 [AI_AGENT_AUTHZ_DESIGN.md](../server/ai/AI_AGENT_AUTHZ_DESIGN.md) |
| I6 | **写必可审计**：API Key 触发的写类 OpenAPI 须 `RequiredAudit`；操作记录可筛服务账号 / Key |

---

## 3. 角色 `ai_reader`（空间）

### 3.1 定位

给「外部 AI 工具」用的 **空间只读子集**，比「开放大部分读权限」更窄，比裸 `ROLE_MEMBER` 更明确（文档与开通路径专用）。

> 实施可选：新建内置角色 `ai_reader`，或提供「一键开通 AI 只读 SA」预设 Policy（绑定等价权限集）。**语义上必须是独立产品概念**，避免运维随手把 biz_dev 绑给 Cursor。

### 3.2 权限矩阵（P0 建议）

| 能力码 | 给 AI？ | 说明 |
|--------|---------|------|
| `flow.pipeline:read` | ✅ | 流水线定义与运行状态 |
| `flow.task:read` | ✅ | 步骤状态、失败码、输出摘要 |
| `flow.task_log:read` | ⚠️ 受限 | 允许，但 Context Pack **截断 + 脱敏**（见 §5.3） |
| `flow.artifact:read` | ✅ | 制品与证据摘要、门禁结论 |
| `flow.application:read` | ✅ | 应用 / 服务元数据 |
| `flow.template:read` | ✅ | 模板只读（解释 DAG） |
| `flow.event:read` | ✅ | 审计事件摘要 |
| `flow.job:read` | ✅ | Job 元数据（解释跑了什么插件） |
| `mdeploy.release:read` | ✅ | 发布会话 / Program |
| `mdeploy.deploy:read` | ✅ | Deploy / DeployUnit |
| `mdeploy.discovery:read` | ✅ | 发现只读（若助手需要） |
| `cmdb.*:read`（环境 / 设施列表） | ⚠️ 可选另授 | 能力码多为 **全局 scope**，**不进**默认 `ai_reader` 空间包；MCP `resolve_facility` 可能 403 |
| `flow.secret:read` / `secret:manage` | ❌ | **禁止**；不含密钥元数据以外的任何 Secret 面给 AI Key |
| 一切 `*:run` / `*:manage` / 流量写 / 实例写 | ❌ | AI Key 默认零写权限 |
| `mcenter.service_account:manage` | ❌ | 不能让 AI 自开钥匙 |

与 `ROLE_MEMBER` 对比：member 已含 pipeline/task/log/app/artifact/template/event + release/deploy read；**`ai_reader` ≈ member 只读业务面，显式排除 secret，并在 API/Pack 层加强日志截断**。不把 `secret:read` 放进 AI 角色（member 本身也不含）。

### 3.3 开通方式（产品）

1. 空间管理员创建 Service Account（`primary_namespace` = 本空间）。  
2. 绑定 `ai_reader`（或等价 Policy）。  
3. 创建 API Key，`scopes[]` ⊆ SA 有效权限（可再缩小）。  
4. 文档提示：用于 Cursor MCP / 自动化只读，**不要**贴进前端。

### 3.4 扩权（P4，设计见专文）

`ai_reader` **永远是默认与推荐起步**，不是能力天花板。

| 档位 | 含义 | 详见 |
|------|------|------|
| L0 AI 只读 | 本节省矩阵 | 已落地 |
| L1～L3 / Lt / 自定义 | 知识写、研发写、测试核验、运维写子集… | [AI_AGENT_AUTHZ_DESIGN.md](../server/ai/AI_AGENT_AUTHZ_DESIGN.md) §4 |

硬禁不变：Secret、自管 SA/Key、`/assistant/chat`、鉴权旁路。  
「完整 API」= 对 Key 开放的 **OpenAPI 表面** ∩ scopes，不是全部人机会话路由。

---

## 4. 产品形态：一个助手 + 页面上下文

### 4.1 不做「每页一个机器人」

| 错误 | 正确 |
|------|------|
| 发布页 Bot、流水线页 Bot、制品页 Bot 各一套 Prompt/权限 | **一个 ShipDeck Assistant** |
| 用户复制 ID 给助手 | 页面打开助手时 **自动注入 Context Ref** |

### 4.2 Context Ref（前端 → 助手）

页面只传引用，不传敏感全文：

```json
{
  "namespace": "mobile_app",
  "surface": "pipeline_task_failed",
  "resource_kind": "pipeline_task",
  "resource_id": "...",
  "hints": {
    "environment_id": "...",
    "service_id": "...",
    "failed_step_id": "..."
  },
  "preset_prompt": "解释这次失败，并给出可执行的下一步"
}
```

| `surface` | 阶段 | 典型入口 | preset 意图 |
|-----------|------|----------|-------------|
| `pipeline_task_failed` | P0 | 流水线任务详情（失败） | 解释失败原因与下一步 |
| `release_session` | P1 | 发布会话详情 | 门禁 / 窗口 / 能否进下一阶段 |
| `artifact_quality` | P2 | 制品详情证据 Tab | 门禁为何挂、缺哪类证据 |
| `verify_report` | P2 | 发版验证轨报告 / 制品验证报告 | 哪条检查没过、日志里的原因、该改哪里才能通过 |
| `alert_change` | **P2 硬交付** | 外部告警 / 工单 / ChatOps | 时间窗内疑似变更与深链 |
| `generic` | P2 | 全局助手入口 | 用户自填问题 + 可选资源 |
| `chatops` | P2 | Slack/飞书/Teams Bot | 同 Pack，通道适配（§9.2） |

### 4.3 UX 要点

- 失败流水线：**默认建议打开助手**（或失败条上的「问助手」）。  
- 发布页：侧栏 / Hero 次要操作「问助手」，不挡主路径放量按钮。  
- 助手回答须带来源引用（task id、evidence kind、session 阶段），禁止无依据臆测。  
- 写操作（重跑、回滚、切流量）：P0 **只出建议文案 + 深链到现有按钮**；不代点。

---

## 5. Context Pack（控制面组装）

助手或 MCP Tool 的核心读模型：由控制面按用户/Key 权限拉取并 **裁剪** 后的只读包。

### 5.1 通用信封

```json
{
  "generated_at": "2026-09-09T01:00:00+08:00",
  "namespace": "mobile_app",
  "surface": "pipeline_task_failed",
  "subject": { "kind": "user|service_account", "id": "...", "name": "..." },
  "resources": {},
  "scm": { "repository": "…", "git_sha": "…", "git_ref": "…" },
  "knowledge": [],
  "redaction": { "task_log_truncated": true, "secrets_stripped": true, "scm_missing": false },
  "links": {
    "ui": "/develop/pipelines/tasks/..."
  }
}
```

### 5.2 按 surface 的资源

**`pipeline_task_failed`（P0）**

> P0 语境锚点是 **失败步骤 task**（`resource_id` = 步骤 task id），不是整条流水线失败步骤全表。

| 字段 | 来源 | P0 |
|------|------|----|
| 失败步骤 task 状态、`fail_code` / `status_extras`、`ref_job_name` | `flow/task` | ✅ 必填（可降级 Notes） |
| 该步骤最近 N 行日志（截断 + 脱敏） | `flow/task_log` | ✅ 可降级 |
| 关联 `build_id` / `artifact` / 门禁摘要（若有） | artifact | ✅ 可降级 |
| **SCM 块**（见 §5.2.1） | **仅 artifact** | ✅ 有则必带；无则 `scm_missing` |
| Job `image`（无凭据） | job | ❌ P1+ 可选增强 |
| 同流水线「失败步骤列表」 | pipeline_task | ❌ P1+ 可选；P0 由页面 Ref 已钉死单步 |
| 空间 Runbook 摘要 | knowledge | ❌ P1.5 |

**`release_session`（P1）**

| 字段 | 来源 |
|------|------|
| session 类型、状态、当前阶段 | release_session |
| 绑定制品 digest / 门禁结论 | artifact quality-eval |
| **SCM 块**（制品上已有则必带） | artifact |
| 最近 TrafficOp / Deploy 摘要 | traffic / service_deploy |
| 环境发布窗口 / 策略提示（只读） | space_release_policy 等 |
| 空间 Runbook 摘要（发布相关条目优先） | space knowledge |

**`artifact_quality`（P2）**

| 字段 | 来源 |
|------|------|
| 证据摘要列表、`quality-eval` reasons | artifact |
| **SCM 块** | artifact |
| 各 evidence 的 `report_uri` / `has_report`（全文不默认塞入） | evidence |
| 缺类 / 失败 kind 列表 | quality-eval |

**`alert_change`（P2 硬交付，§9.1）**

| 字段 | 来源 |
|------|------|
| 告警指纹：service / env / 时间窗 / 外部 ticket id | Context Ref hints |
| 窗内 `release_session` / Deploy / TrafficOp 候选列表（按时间近→远） | mdeploy |
| 窗内相关 artifact digest + 门禁结论 + **SCM 块** | artifact |
| `links.ui` 深链到最可疑 session（可空） | 组装逻辑 |

### 5.2.1 SCM 块（冻结：有则必带）

平台已有字段时，Pack **不得省略**（与 [artifact model](../server/flow/artifact/model.go) 对齐）：

```json
"scm": {
  "repository": "group/svc-foo",
  "git_sha": "a1b2c3d4…",
  "git_ref": "refs/heads/main",
  "build_id": "…"
}
```

> 可选扩展（有源再填，不编造；当前 artifact 模型无 URL 字段）：`commit_url` / `mr_or_pr_url`。

| 规则 | 说明 |
|------|------|
| S1 | P0：`repository` / `git_sha` / `git_ref` **仅以制品为准**；无制品或不含 SCM → `scm: null` + `scm_missing`。pipeline run / build 元数据回退标 **P1** |
| S2 | `commit_url` / `mr_or_pr_url`：有权威源则填，无则省略 |
| S3 | 助手 / MCP 解释 CI 失败时 **优先引用 SCM**，便于 IDE 侧对照代码 |
| S4 | 无任何 SCM 时 `scm: null` + `redaction.scm_missing=true`，禁止静默丢字段 |

### 5.3 脱敏与配额（冻结）

| 规则 | 值（P0 建议） |
|------|----------------|
| 单步日志最大字符 | 8～16 KiB；超出尾部优先（失败附近） |
| 日志行过滤 | 匹配 `token`/`password`/`secret`/`Bearer` 等模式则掩码 |
| Secret / API Key / kubeconfig | **永不**进入 Pack |
| 证据全文 | 默认只给 metrics + summary + `report_uri`；全文需显式 Tool `get_report_excerpt`（§8.1）且走现有 report 鉴权 |
| Runbook 挂载 | 仅已登记的空间知识条目；单条 ≤ 4 KiB，合计 ≤ 16 KiB；禁止贴 Secret |
| Pack 最大 JSON | 例如 256 KiB；**P0 强制**：超限则截断次要字段并 `redaction.partial=true` + Notes；P1+ 可改分 Tool 拉取 |

### 5.4 API 草案

> 前缀 `/api/devops-server/v1`；模块 `APP_NAME=assistant` → 完整路径如 `/api/devops-server/v1/assistant/context-pack`。语义冻结。

| 方法 | 路径 | 身份 | 说明 |
|------|------|------|------|
| POST | `/assistant/context-pack` | 用户会话 **或** AI Key | body = Context Ref；返回 Pack |
| POST | `/assistant/chat` | **仅用户会话**（P0） | 页内对话；服务端持模型密钥 |
| POST | `/assistant/correlate-changes` | 会话 / AI Key / 告警入站凭据 | body = 告警指纹；返回 `alert_change` Pack（§9.1） |
| POST | `/assistant/report-excerpt` | 会话 / AI Key | body = evidence_id + max_chars；截断脱敏报告（§9.4） |
| POST | `/assistant/chatops` | AI Key（Bot）/ 会话 | 通道适配：摘要 + deep_links（§9.2）；**不**调 `/chat` |
| POST | `/assistant/chatops/ingress` | AI Key（Bot） | 飞书/Slack/Teams 原生信封 → 同上 + `channel_reply` |
| GET | `/assistant/catalog` | 会话 / Key | 支持的 surface、限额、能力说明 |

外部 MCP 可不走 `/assistant/chat`，而把 Context Pack + 细粒度只读 API 暴露为 Tools（§8）。

`/assistant/chat`：**open_to_api_key=false**（避免外部用 Key 刷模型额度）；外部模型在客户端本地推理即可。

---

## 6. 页内助手架构

```text
Browser (用户会话 Cookie/Bearer)
  → POST /assistant/chat { messages, context_ref }
       → 鉴权：用户 Token + 空间
       → 组装 Context Pack（复用用户权限调内部 Service）
       → （可选）调用配置的 LLM Provider
       → 返回：answer + citations + suggested_actions[]
```

| 组件 | 职责 |
|------|------|
| Web `AssistantDrawer` | 全局一个；各页经 `useAssistant()` 打开并注入 Context Ref |
| `server/ai/assistant` | Pack 组装、脱敏、chat、审计（P0） |
| `server/ai/provider` | LLM 出口（P1） |
| LLM Provider | 配置项（可空）；P0 允许「无模型」时用规则引擎回答失败码 |

### 6.1 P0 可无大模型

流水线失败解释可先做 **规则 / 模板**：

- 映射 `fail_code` → 人话 + Runbook 链（重跑、看日志、检查 Agent）。  
- 有证据门禁失败 → 引用 `quality-eval` reasons。  

有 Provider 后再升级为 LLM + Pack。**产品入口与 Context Ref 契约不变。**  
大模型对接方案见 **§7**。

规则回答的 `fail_code` / 原因码须与后端 **catalog** 对齐（如 `flow/agent` error catalog），禁止前端或助手模块另维护一份文案表；助手可增加 `assistant_hint` / `runbook_tags` 扩展字段挂在 catalog 选项上（实施时定）。

### 6.2 聊天响应契约（冻结）

```json
{
  "answer_markdown": "…",
  "engine": "rules|llm",
  "citations": [
    { "kind": "pipeline_task|evidence|release_session|scm|runbook|event", "id": "…", "label": "…", "ui_path": "/…" }
  ],
  "suggested_actions": [
    {
      "id": "rerun_task",
      "label": "重跑失败步骤",
      "ui_path": "/develop/pipeline-runs/…?step=…&action=rerun",
      "requires_confirm": true,
      "confirm_message": "将跳转并请求重跑；助手不代执行"
    }
  ],
  "pack_meta": {
    "surface": "pipeline_task_failed",
    "generated_at": "…",
    "redaction": {}
  }
}
```

| 规则 | 说明 |
|------|------|
| R1 | **无 citations 的臆测结论禁止作为唯一输出**（规则引擎至少引用 fail_code / task id） |
| R2 | `suggested_actions` 只含深链；P0～P2 **不**含服务端代执行；**P3** 可标 `requires_confirm`（UI 二次确认后再导航，仍不代执行） |
| R3 | `engine=rules|llm` 必须回传，便于审计与 UI 角标 |
| R4 | 流式（SSE）可选；语义与非流式最终 JSON 一致；P1 可先非流式 |

### 6.3 多轮与 Tool 循环

| 阶段 | 页内行为 |
|------|----------|
| P0 | 单轮：Ref → Pack → 规则回答；用户追问可再带同一 Ref + 新 messages |
| P1 | LLM 仍以 **服务端预组装 Pack** 为主；不在页内开放任意 Tool 循环 |
| P2+ | 可选：服务端受控 Tool（同 §8.1 只读集）；步数/超时硬顶；**禁止**写 Tool |

IDE 侧多轮 Tool 循环由 **客户端模型**完成（方案 F），控制面只提供只读 Tool。

### 6.4 审计

| 事件 | 记什么 |
|------|--------|
| `assistant.chat` | 用户、namespace、surface、resource_id、`engine`、是否调用 LLM（不存完整 Prompt；含日志则可只存 hash / 截断） |
| `assistant.context_pack` | subject、surface、resource、pack_bytes |
| `assistant.correlate_changes` | 入站身份、service/env、window、候选条数 |
| `assistant.report_excerpt` | evidence_id、chars、subject |

### 6.5 模块归属

与 `flow` / `mcenter` 一致：**顶层域聚合 + 领域子包**，实现不落在域根目录。

```text
server/ai/                 # 域（registry.go 挂载）
  assistant/               # P0 页内助手（Pack / chat / catalog）
  provider/                # P1 LLM 出口
  mcp/                     # P1 外部 MCP
  knowledge/               # P1.5 空间 Runbook
  correlate/               # P2 告警→变更
```

| 落点 | 说明 |
|------|------|
| 控制面域 | **`server/ai`**（与 cmdb/flow/mcenter/mdeploy 并列） |
| P0 领域 | **`server/ai/assistant`**；`APP_NAME=assistant` → `/api/devops-server/v1/assistant/...` |
| 权限 | `ai.assistant:read`（Pack/catalog，可 API Key）；`ai.assistant:chat`（仅用户会话） |
| Web | `AssistantDrawer` + `useAssistant()` / `provideAssistant()`；各业务页只注入 Ref |
| MCP | 领域包 `server/ai/mcp`（P1）；配置见 §8.3 |
| 禁止 | 把业务实现直接堆在 `server/ai/*.go`；禁止与 CI `flow/agent` 混名混仓 |

---

## 7. LLM Provider（大模型对接）

> **冻结推荐**：业务只认 **OpenAI 兼容** `chat/completions`；密钥在服务端；前面可挂 LLM Gateway；P0 允许无模型（规则引擎）；外部 IDE 模型自备（MCP）。

### 7.1 行业常见方案

| 方案 | 做法 | 代表 | 本平台 |
|------|------|------|--------|
| A. 直连云厂商 API | 控制面存 Key，各写一套 SDK | OpenAI / Anthropic / 通义 … | 仅作 PoC；多厂商后弃 |
| B. 云托管企业模型台 | 专有云 / 区域合规端点 | Azure OpenAI、Bedrock、Vertex、百炼、混元企业版 | **政企数据面首选**（挂在兼容出口后） |
| C. OpenAI 兼容网关 | 统一 `base_url`；路由、限流、记账、主备 | **LiteLLM**、Portkey、自研 BFF | **自托管推荐默认** |
| D. 私有化推理 | 内网 GPU / 断网 | vLLM、Ollama、LocalAI | 网关后挂本地即可 |
| E. 不接模型 | 规则 / 模板回答 | — | **P0 必支持** |
| F. 模型在客户端 | IDE 调模型；ShipDeck 只读 API/MCP | Cursor、Claude Desktop | **与页内并列的一等路径**（§8）；不占平台模型额度 |

行业共性：**应用与模型解耦**、**密钥不进浏览器**、**网关管治理**、**可降级**。

**方案 F 为何升格**：许多用户（尤其平台 / 研发）的日常 AI 主场是 IDE，而不是 Web 对话框——多仓库上下文、改代码、查设计、排障与「当前会话」同屏。ShipDeck 在此路径的职责是 **可信控制面**（默认 `ai_reader` 只读语境；P4 起可授权写 OpenAPI），不是再卖一套 IDE 模型。页内助手服务「打开失败页 / 发布页当场问」；F 服务「人已经在 Cursor 里干活」。两者共享 Pack 契约，身份分治不变（§2）；扩权与审计见 [AI_AGENT_AUTHZ_DESIGN.md](../server/ai/AI_AGENT_AUTHZ_DESIGN.md)。

### 7.2 本平台冻结架构

```text
用户会话 ──► POST /assistant/chat
                 │
                 ├─ 组装 Context Pack（已脱敏）
                 ▼
            LLM 出口（OpenAI 兼容）
         ┌───────┼──────────┐
         ▼       ▼          ▼
      直连厂商  LiteLLM等网关  私有 vLLM/Ollama
                │
                └─ 可再路由：通义 / DeepSeek / 智谱 / OpenAI / Azure …
```

| 规则 | 说明 |
|------|------|
| L1 | `server/ai/provider` **只实现一套** OpenAI 兼容客户端（`base_url` + `api_key` + `model`）；由 assistant 调用 |
| L2 | **禁止**为每家厂商各嵌一套官方 SDK |
| L3 | 模型 API Key 走现有 **Secret**（`api_key_secret_id`），配置不落明文 |
| L4 | 模型超时 / 4xx·5xx / 未启用 → **fallback=rules**，入口与 Context Ref 不变 |
| L5 | `/assistant/chat` 不对 API Key 开放（防外部刷模型额度） |
| L6 | 发往模型的内容 = 系统 Prompt + 用户消息 + **已脱敏 Pack**；Secret / 原始全量日志不进 |

### 7.3 配置契约（平台默认，空间可覆盖）

语义冻结；落点：**启动配置**（env / toml）⊕ **平台 Provider 目录（多出口 + 默认）** ⊕ **空间三档选用**：

```yaml
assistant:
  llm:
    enabled: false                 # P0 默认 false → 纯规则
    # OpenAI 兼容 Chat Completions
    base_url: "https://litellm.internal/v1"   # 或 https://api.openai.com/v1 / DeepSeek / 百炼兼容端点
    api_key_secret_id: ""          # Secret Id；明文禁止入库配置
    model: "gpt-4o-mini"           # 或 qwen-plus / deepseek-chat 等
    timeout_sec: 60
    max_tokens: 2048
    temperature: 0.2               # 运维解释偏稳
    fallback: rules                # rules | error（error=向用户报失败）
```

| 字段 | 说明 |
|------|------|
| `enabled=false` | 不调上游；chat 走规则引擎 |
| `base_url` | **必须**含 `/v1` 或实现约定的兼容根路径；网关与直连同一字段 |
| `api_key_secret_id` | 解析为 Bearer；轮换走 Secret 生命周期 |
| `fallback` | 推荐 `rules`，保证失败页助手始终有响应 |

**合并顺序**：启动配置（灾备）→ 平台默认 Provider → 空间 `platform_default` | `provider_ref` | `custom`。平台在系统设置登记多条出口并指定默认；空间可选用目录项或自定义。见 [`PROVIDER.md`](../server/ai/provider/PROVIDER.md)。仍不做多厂商 SDK（§7.5）。

### 7.4 分期怎么接

| 阶段 | 做法 |
|------|------|
| **P0** | `enabled=false`；规则引擎；不强制部署网关 |
| **P1** | 平台级打开兼容出口：默认可指向 **LiteLLM**（或客户已有网关）；亦可直连通义 / OpenAI 兼容端点做联调 |
| **政企** | 同一配置改 `base_url` 指向专有云 / 内网 vLLM；**ShipDeck 代码不改** |
| **外部 IDE（F）** | **P1 必交付 MCP/只读 Tool**；不占用本 Provider；Cursor 等自备模型 + 空间 `ai_reader` Key（§8）。与「页内开 LLM」同级，不可只做助手不做 MCP |

### 7.5 明确不做

| 不做 | 原因 |
|------|------|
| 业务内多厂商 SDK 并联 | 维护与测试爆炸；与行业网关模式相反 |
| 自研完整「模型中台」（计费看板、内容审核全家桶） | 非交付控制面护城河；交给 LiteLLM / 云厂商网关 |
| 把用户会话 Token 当模型加密密钥 | 反模式 |
| 页内把模型 Key 下发给前端 | 违背双身份模型（§2） |

### 7.6 国内常见可挂载模型（经兼容层）

经官方 OpenAI 兼容端点或 LiteLLM 路由即可，**不写死名单**（catalog / 配置填写 model 名）：

- 通义千问、DeepSeek、智谱、月之暗面、文心、混元、豆包等  
- 国际：OpenAI、Anthropic（经网关转兼容）、Azure OpenAI  

### 7.7 用量治理与答案验收（页内路径）

不自研完整模型中台；治理分层：

| 层 | 谁做 | 契约 |
|----|------|------|
| 上游限流 / 记账 / 主备 | LiteLLM / 云网关 | 平台只配 `base_url` |
| 控制面配额 | ShipDeck | 平台默认 + **空间覆盖 CRUD**（`/ai_provider/quota`）；`quota_backend=memory|redis`；超限 → rules + `quota_hint` |
| 并发 | ShipDeck | `max_inflight_per_space` / `max_inflight_per_user`（建议 2～5；`0`=不限；redis 多副本共享） |
| 答案质量 | 产品验收 | 见下表；不设离线「模型竞技场」为 P0 |

**P1 验收（页内 LLM）**

| # | 标准 |
|---|------|
| Q1 | 失败解释含 ≥1 条 citation，且 `ui_path` 可点开对应资源 |
| Q2 | Provider 强制失败时自动 `engine=rules`，入口不 5xx 空白 |
| Q3 | Pack 含 scm 时，回答或 citations 出现 commit/sha 或仓库名（有则） |
| Q4 | 提示词/Pack 抽样审计无 Secret 明文 |

**明确不做（相对市场 agentic AIOps）**

| 不做 | 原因 |
|------|------|
| 分钟级多假设翻 metrics/logs 的自主调查 Agent | 无拓扑+TSDB；交给 Bits/Davis |
| 页内开放任意 MCP 写工具 | HITL / 审计边界 |
| 以「模型正确率排行」为交付 KPI | 交付控制面语境与深链 |

---

## 8. 外部工具与 MCP（方案 F）

> **产品判断**：对重度 AI 用户，本节与 §4 页内助手 **同等优先**。Context Pack（§5）是共同底座；MCP 是 Pack 在 IDE 侧的标准出口。

### 8.0 场景对照

| 场景 | 更合适的路径 |
|------|----------------|
| 发布大厅 / 流水线失败页当场解释 | 页内助手（用户会话） |
| 在 Cursor 里对照代码改 Job / 查证据 / 写设计 | **MCP + 默认 `ai_reader` Key**（模型自备） |
| 在 Cursor 里录入知识 / 创建应用 / 调 OpenAPI 写 | **同 F + 授权扩权（P4）**；直调 OpenAPI 为主 |
| n8n / 值班 Bot 拉变更摘要 | 同 F：API Key + Pack/Tool |
| 想「让平台代付模型费」 | 仅页内 `/assistant/chat`；**不对** API Key 开放（L5） |
| 告警/工单问「刚发了什么」 | `correlate-changes` / `alert_change` Pack（§9.1） |
| 值班群里问变更 | ChatOps Bot（§9.2），身份同 F 或专用 Bot SA |

### 8.1 工具列表（P0～P2）

| Tool | 阶段 | 对应能力 | 备注 |
|------|------|----------|------|
| `get_context_pack` | P0/P1 | §5 | 主入口 |
| `get_pipeline_task` | P1 | task describe | 失败诊断 |
| `get_quality_eval` | P1 | artifact quality-eval | 门禁 |
| `list_release_sessions` | P1 | release 列表/详情 | 变更关联 |
| `resolve_facility` | P1 | facility by env+kind | monitor/log URL |
| `search_events` | P1 | event 查询 | 审计 |
| `correlate_changes` | **P2** | §9.1 | 告警指纹 → 疑似变更 |
| `get_report_excerpt` | **P2** | evidence report | 截断全文；`POST /assistant/report-excerpt` |
| `search_openapi` | **P2** | HTTP API 文档 | 精简检索；`POST /assistant/openapi-search`；MCP 默认 `open_to_api_key_only` |
| `get_space_runbooks` | P1.5/P2 | §9.3 | 空间知识条目列表或按 tag 拉取 |

P0～P2 默认要求 AI Key + `ai_reader` 读权限。  
**写能力不进 P0～P2 Tool 表**；P4 起以 **直调 OpenAPI**（+ 可选 `call_openapi`）为主，不为每个写 API 堆 MCP Tool。详见 [AI_AGENT_AUTHZ_DESIGN.md](../server/ai/AI_AGENT_AUTHZ_DESIGN.md) §7。

### 8.2 MCP Server

- 可独立进程或控制面旁路；配置空间 API Key。  
- 资源与 Tool schema 与 catalog 枚举对齐（证据 kind、session 状态等 **来自后端 catalog**，禁止 MCP 内写死第二份）。  
- **模型在客户端**（§7.1 方案 F）；不经过 `/assistant/chat`。

### 8.3 MCP 配置示例（产品文档用）

```json
{
  "mcpServers": {
    "shipdeck": {
      "command": "shipdeck-mcp",
      "env": {
        "SHIPDECK_BASE_URL": "https://devops.example.com",
        "SHIPDECK_API_KEY": "<space-ai-reader-key>",
        "SHIPDECK_NAMESPACE": "mobile_app"
      }
    }
  }
}
```

| 规则 | 说明 |
|------|------|
| M1 | Key **只**进本机 MCP 配置 / 密钥库；禁止提交仓库、禁止贴进 Web |
| M2 | `SHIPDECK_NAMESPACE` 与 Key 的 `primary_namespace` 必须一致；不一致则拒绝 |
| M3 | 默认 Tool 集 = §8.1 已发布阶段；**P1**：进程启动时静态注册 Tool，并读 `/assistant/catalog` 做 M2/`bound_namespace`；**P1.5+** 可按 catalog 热增删 Tool |

---

## 9. 外部握手：告警 / ChatOps / Runbook / 报告

> 观测 RCA 仍外接；本节把 ShipDeck **可卖的握手面**钉成契约，避免永远停在「预留方向」。

### 9.1 告警 → 变更关联（P2 **硬交付**）

市场 AIOps（Bits / Davis / PagerDuty）默认假设「故障旁有变更」。ShipDeck 拥有 Session / Deploy / digest，是最强供给侧——必须可被外部系统稳定调用。

#### 9.1.1 入站指纹（Context Ref / API body）

```json
{
  "namespace": "mobile_app",
  "surface": "alert_change",
  "hints": {
    "service_id": "…",
    "environment_id": "…",
    "window_start": "2026-09-09T00:30:00+08:00",
    "window_end": "2026-09-09T01:00:00+08:00",
    "external_alert_id": "dd-…",
    "external_ticket_url": "https://…"
  },
  "preset_prompt": "列出时间窗内可能相关的发布与制品，并给出 UI 深链"
}
```

| 规则 | 说明 |
|------|------|
| A1 | 默认时间窗：告警时刻前 **2h**（可配置；上限例如 24h） |
| A2 | 匹配键优先 `service_id` + `environment_id`；仅有名称时走发现/应用解析（失败则返回空候选 + 原因） |
| A3 | 候选按时间近→远；每条含 session/deploy 状态、digest、门禁、**SCM**、`links.ui` |
| A4 | **不**拉取外部 metrics/logs；只返回变更侧事实 + Facility 入口 URL（若有） |
| A5 | 退出标准：工单能挂上 session 或 digest 深链；契约见 [`A5_ACCEPTANCE.md`](../server/ai/assistant/A5_ACCEPTANCE.md)（`ticket_writeback`） |

#### 9.1.2 出站

- 响应即 `alert_change` Pack；可选 webhook 回写字段「疑似变更」URL（客户工单系统适配，非 P2 必做）。  
- 页内：全局助手 / 工单深链打开同一 Pack。

#### 9.1.3 入站身份

| 方式 | 用途 |
|------|------|
| 空间 `ai_reader` API Key | n8n / 自建 Bot / MCP `correlate_changes` |
| 专用「告警入站」凭据（可选） | 仅开放 `correlate-changes`；比完整 AI Key 更窄 |

禁止用入站通道调用 `/assistant/chat`（不消耗平台模型额度）。

### 9.2 ChatOps（P2）

| 项 | 决策 |
|----|------|
| 通道 | **首通道 = HTTP webhook**；飞书/Slack/Teams **ingress 信封适配**（无官方 SDK）→ 同契约；见 [`CHATOPS.md`](../server/ai/assistant/CHATOPS.md) |
| 身份 | **Bot 专用 SA + `ai_reader`**（或等价）；与人类页内会话分离 |
| 能力 | 解析自然语言中的 service/env/时间 → 调 `correlate_changes`；回复摘要 + **`deep_links` UI 深链** |
| 不做 | Bot 代点放量 / 回滚；Bot 持有模型 Key 刷 `/assistant/chat` |
| 模型 | 通道侧自备（同方案 F）；本接口仅规则摘要 |

产品文案：ChatOps 是 **Pack 的通道适配器**，不是第三套助手人格。

### 9.3 空间 Runbook / 知识挂载（P1.5）

对应市场 `bits.md` / Duo 知识源；ShipDeck 用 **空间级登记**，注入 Pack，不建独立 Wiki 产品。

```yaml
# 空间设置语义（落点实施选定）
assistant:
  knowledge:
    - id: "pipeline-fail-agent"
      title: "Agent 离线排障"
      tags: ["pipeline", "agent"]
      # 三选一
      inline_markdown: |
        1. 检查 Agent 心跳…
      # uri: "https://wiki…/runbook"   # 仅存链接时 Pack 只带 title+uri
      # artifact_ref: "osf://…"         # 可选：对象存储上的 md（P2）
```

| 规则 | 说明 |
|------|------|
| K1 | Pack 按 `surface` / tags 选取相关条目；遵守 §5.3 体积上限 |
| K2 | `inline_markdown` 经与日志相同的脱敏过滤器 |
| K3 | P0 无知识时仅靠 `fail_code` 规则模板；有知识则规则/LLM **优先引用**登记条目 |
| K4 | 不在此做全文向量库；P2 报告 RAG（§9.4）另议 |

### 9.4 制品报告摘录（P2）

- Tool / API：`get_report_excerpt` ↔ `POST /assistant/report-excerpt`（`evidence_id`, `max_chars`）→ 经现有 `OpenEvidenceReport` 鉴权读 `raw_ref`，截断 + 脱敏返回。  
- 默认不进主 Pack，避免 256KiB 爆炸与敏感全文误投。  
- 文档：[`server/ai/assistant/REPORT_EXCERPT.md`](../server/ai/assistant/REPORT_EXCERPT.md)。  
- Facility `kind=monitor|log` 仍只作入口发现（§1.1）。

---

## 10. 分期

| 阶段 | 内容 | 退出标准 |
|------|------|----------|
| **P0** | Context Ref + Context Pack（**SCM 来自制品**）；失败流水线「问助手」（规则引擎）；脱敏与审计；**`ai_reader` 角色 + 开通文档**（MCP 进程仍属 P1） | 失败任务页有带引用的解释；Pack 有制品 SCM 则必带，否则 `scm_missing`；规则回答引用 fail_code，有门禁失败则引用 quality-eval |
| **P1** | 发布会话助手；**OpenAI 兼容 LLM（Secret 持钥）**；**MCP 最小 Tool（与页内 LLM 同级）**；SCM 非制品回退（可选） | 页内可 LLM + fallback；**Cursor 用空间 Key 拉 Pack** |
| **P1 取舍** | 资源紧时：**Pack + `ai_reader` + MCP 优先于页内接 LLM**（页内继续规则仍可卖） | F 路径可用即算 P1 主路径达成 |
| **P1.5** | 空间 Runbook 挂载 + Pack 注入（§9.3） | 至少 1 个空间配置条目并在失败解释中被引用 |
| **P2** | `artifact_quality`；**告警握手硬交付**（§9.1）；ChatOps 一通道；`get_report_excerpt`；全局助手；空间级模型覆盖 | **真实工单能挂上 session/digest 深链** |
| **P3** | 建议写操作深链 + 可选确认态 API（**页内**人在环） | 页内不代执行无确认写；外部 Agent 写能力见 **P4** |
| **P4** | **Agent 授权可写**：用途档位 UX、API Key 写审计、直调 OpenAPI；可选 `ai_operator` 小包 | 管理员可从 L0 升档；一次 Agent 写操作可完整回溯；见 [AI_AGENT_AUTHZ_DESIGN.md](../server/ai/AI_AGENT_AUTHZ_DESIGN.md) |
| **P5**（另场） | 用户委托（Agent 代真人行事） | 单独 RFC |

---

## 11. 决策表（冻结）

| # | 议题 | 决策 |
|---|------|------|
| 1 | 产品定位 | **变更 / 质量语境源**；不做全栈 AIOps |
| 2 | 页内身份 | **当前用户会话**；禁止浏览器持空间 API Key |
| 3 | 外部工具身份 | **空间 SA + API Key**；**默认** `ai_reader` 只读；**P4 可授权扩权**（角色 ∩ scopes ∩ OpenAPI） |
| 4 | 助手数量 | **一个**助手 + 页面 Context Ref |
| 5 | P0 首场景 | **流水线失败解释** |
| 6 | P1 场景 | **发布会话风险问答** |
| 7 | Secret | AI 身份 **零** Secret 读；Pack 脱敏；**扩权后仍禁** |
| 8 | 写操作 | 页内 P3 深链确认；外部可授写 + 授权提醒；**高危 API 走通用执行审批**（`required_approval`，与是否 AI 无关；后期可接飞书；**不做**授权时动态开关审批）；Secret 等仍硬禁 |
| 9 | 大模型协议 | **仅 OpenAI 兼容** chat/completions；一套客户端 |
| 10 | Catalog | 助手 / MCP 枚举走后端 catalog |
| 11 | CI Agent | 继续只做 Runner；不与 LLM Agent 混名混用 |
| 12 | 观测数据 | 外接；Facility 只解析入口 |
| 13 | P0 模型 | **允许无模型**；规则引擎兜底 |
| 14 | P1 默认出口 | **兼容网关优先**（如 LiteLLM）；亦可直连兼容端点 |
| 15 | 模型密钥 | **Secret 引用**；配置不落明文 |
| 16 | 失败策略 | 默认 **fallback=rules** |
| 17 | chat 与 API Key | `/assistant/chat` **不对** API Key 开放 |
| 18 | 多厂商 SDK | **禁止**在业务内并联官方 SDK |
| 19 | 方案 F（IDE/MCP） | **与页内助手并列的一等路径**；P1 MCP 不可砍；模型在客户端；**P4 起可授权写** |
| 19b | Agent 扩权 | 档位 + 授权提醒；执行侧消费 **通用 API 审批**（非 AI 专用） |
| 19c | 用户委托 | **P5 另场**；本期不做「Agent 权限=某真人」 |
| 19d | Agent 入口 | **仅项目（空间）机器身份**；**不做个人 Agent**（PAT 不接 Cursor 产品路径） |
| 19e | 个人 PAT | 保留脚本/API；文案导向项目服务账号；无 Agent 专用闸门字段 |
| 20 | SCM 块 | Pack **有则必带** `repository`/`git_sha`/`git_ref`（P0 源=制品）；无则显式 `scm_missing`；非制品回退为 P1 |
| 21 | 告警握手 | **P2 硬交付**；`alert_change` + `correlate-changes`；不拉外部遥测 |
| 22 | ChatOps | P2 通道适配器；**默认** Bot SA = `ai_reader` 只读 + 深链；若需写能力走 P4 升档（同项目机器身份），非第三套助手 |
| 23 | Runbook | 空间级登记注入 Pack；P1.5；不做独立 Wiki |
| 24 | 报告全文 | 默认不进 Pack；P2 `get_report_excerpt` |
| 25 | P1 取舍 | 资源紧：**MCP/Pack 优先于页内 LLM** |
| 26 | 聊天响应 | 必含 `engine` + `citations`；`suggested_actions` 仅深链 |
| 27 | 页内 Tool 循环 | P0/P1 **预组装 Pack**；P2+ 可选受控只读 Tool |
| 28 | 用量治理 | 网关为主；平台默认 + 空间配额 CRUD + memory/redis 计数；超限 fallback 规则 + `quota_hint` |
| 28b | 空间大模型选用 | 三档 mode：平台默认 / provider_ref / custom；页内按 namespace 解析 |
| 28c | 平台模型接入 | `/platform/providers` 多条接入 + 默认；系统设置「模型接入」；免重启 |
| 30 | Bot 长连接托管 | **不做**；`/chatops/ingress` + `channel_reply` 即可；验签/出站由 Bot 侧 |
| 29 | 模块归属 | 域 **`server/ai`** + 领域子包（`assistant`/`provider`/`mcp`/`knowledge`/`correlate`）；同 flow/mcenter |
| 30 | 控制面路径 | P0 HTTP `/api/devops-server/v1/assistant/...`（`APP_NAME=assistant`） |
| 31 | P0 Pack 锚点 | **失败步骤 task**；非整表失败步骤列表 / Job image（后二者 P1+ 可选） |
| 32 | P0 提前交付 | **`ai_reader` 角色 + 开通文档** 可先于 MCP；MCP Server 仍属 P1-F |

---

## 12. 实施检查清单

### P0

- [x] 设计评审确认 §11（含决策 31/32；P0 闭合对照 2026-09-09）  
- [x] 域骨架：`server/ai` + 领域 `assistant`（registry 挂载；同 flow/mcenter）  
- [x] `GET /assistant/catalog` + `POST /assistant/context-pack` + 脱敏  
- [x] Pack **SCM 块**（制品有则必带；无则 `scm_missing`；P0 不做非制品回退）  
- [x] 规则引擎 chat：`fail_code` → 回答模板（复用 agent error catalog）；有门禁失败则引用 quality-eval  
- [x] 聊天响应契约：`engine` + `citations` + `suggested_actions`（深链）  
- [x] 权限 `ai.assistant:read` / `ai.assistant:chat` 写入角色包  
- [x] 失败任务页 Context Ref +「问助手」入口（前端）  
- [x] 审计事件正式落 `assistant.chat` / `assistant.context_pack`（含 `pack_bytes`）  
- [x] 文档：空间开通「AI 只读 SA」→ [`server/ai/AI_READER_SETUP.md`](../server/ai/AI_READER_SETUP.md)  
- [x] （可选同步）OpenAPI：`catalog` / `context-pack` `OpenAPI(true)`；`chat` 仅会话（见 `assistant/api`）  
- [x] **提前**：内置角色 `ai_reader` + 权限包（MCP 进程仍属下节）  

### P1（模型）

- [x] OpenAI 兼容客户端（`base_url` / `model` / **`api_key_secret_id`**；默认 `enabled=false`）  
- [x] `enabled` + `fallback=rules|error`（默认 rules；见 provider + assistant `tryLLM`）  
- [x] 平台配置 + 文档：LiteLLM / 直连 → [`server/ai/provider/PROVIDER.md`](../server/ai/provider/PROVIDER.md)  
- [x] 超时与错误回落规则引擎的集成测试（httptest Complete + Q1/Q2 契约）  
- [x] 验收 Q1～Q2 契约覆盖（Q3/Q4 依赖真实环境抽样）  
- [x] **阶段闭合**（发布会话 surface 见下）  
- [x] （可选）空间 rpm / 日限额 → 平台默认 + `memory`/`redis` + `quota_hint`（见 [`PROVIDER.md`](../server/ai/provider/PROVIDER.md)）  
- [x] （可选）多副本配额 Redis（`quota_backend=redis`）  
- [x] （可选）空间级配额 CRUD（`GET/PUT/DELETE /ai_provider/quota`；`ai.quota:manage`）  
- [x] （可选）空间级模型覆盖（`GET/PUT/DELETE /ai_provider/llm`；§7.3；三档 mode）  
- [x] （可选）平台 Provider 目录（`/ai_provider/platform/providers` + 默认 + 系统设置列表/表单）  
- [x] （可选）前端空间设置：详情 Tab「AI / 助手」+ `/project/:id/ai/{quota,llm}/edit` + Runbook 列表/编辑  
- [x] 发布会话 surface 助手 → [`server/ai/assistant/RELEASE_SESSION.md`](../server/ai/assistant/RELEASE_SESSION.md)  
- [x] **P1-release_session 阶段闭合**（deploy_control 窗口细读可选后续）  

### P1（方案 F / MCP — 与上同级；资源紧时优先本组）

- [x] `ai_reader` 内置角色 + 权限包（已在 P0 提前；开通文档见上）  
- [x] MCP Server：`shipdeck-mcp` + `get_context_pack` 与 §8.1 P1 Tool（见 [`server/ai/mcp/MCP.md`](../server/ai/mcp/MCP.md)）  
- [x] Cursor / Claude Desktop 配置示例（§8.3 / MCP.md）  
- [x] 文档：IDE 侧「模型自备、ShipDeck 只供语境」说明  
- [x] namespace 与 Key 不一致时拒绝（启动校验 `bound_namespace` + 控制面 `EnforceAPIKeyNamespace`）  
- [x] **阶段闭合**：M3 收窄为 P1 静态 Tool + 启动读 catalog（见 §8.3）

### P1.5（Runbook）

- [x] 空间知识配置契约（inline / uri）+ CRUD `/ai_knowledge`  
- [x] Pack 按 surface/tags 注入 + 体积上限（4KiB/条、16KiB 合计）+ 脱敏  
- [x] 失败解释引用 Runbook（规则 citations `kind=runbook`）  
- [x] 文档：[`server/ai/knowledge/KNOWLEDGE.md`](../server/ai/knowledge/KNOWLEDGE.md)  
- [x] **阶段闭合**（前端 Runbook 管理：空间详情 AI Tab → `/project/:id/ai/knowledge`）

### P2（握手与报告）

- [x] `POST /assistant/correlate-changes` + `alert_change` Pack  
- [x] 文档：对接示例 → [`server/ai/correlate/CORRELATE.md`](../server/ai/correlate/CORRELATE.md)  
- [x] **P2-correlate 阶段闭合**（Facility 入口 URL / 真实工单验收可后续）  
- [x] ChatOps 一通道（HTTP webhook）→ [`server/ai/assistant/CHATOPS.md`](../server/ai/assistant/CHATOPS.md)  
- [x] **P2-ChatOps 阶段闭合**（飞书/Slack ingress 见下；A5 现场签收）  
- [x] （可选）飞书/Slack/Teams 原生信封 ingress（`/chatops/ingress` + `channel_reply`；无官方 SDK / 不做长连接托管）  
- [x] `get_report_excerpt` + 现有 report 鉴权 → [`server/ai/assistant/REPORT_EXCERPT.md`](../server/ai/assistant/REPORT_EXCERPT.md)
- [x] `search_openapi` + OpenAPI 精简检索 → [`server/ai/assistant/OPENAPI_SEARCH.md`](../server/ai/assistant/OPENAPI_SEARCH.md)
- [x] `catalog.credential` + `search_openapi.granted` + `permission_guide`（AI 自知边界与扩权指引）  
- [x] `artifact_quality` surface（Pack + 规则 + 制品页 CTA；全局助手入口仍开放）  
- [x] **P2-report + artifact_quality 阶段闭合**  
- [x] 全局助手入口 → [`server/ai/assistant/GENERIC.md`](../server/ai/assistant/GENERIC.md)  
- [x] **P2-全局助手阶段闭合**  
- [x] 验收 A5：`ticket_writeback` 契约 + [`A5_ACCEPTANCE.md`](../server/ai/assistant/A5_ACCEPTANCE.md) + `server/scripts/ai-a5-ticket-writeback.sh`  
- [x] **P2 阶段闭合**（现场 A5-3 打开链接签收走清单；不阻塞工程退出）  

### P3（建议写操作深链）

- [x] `suggested_actions.requires_confirm` + `confirm_message`；Drawer 二次确认  
- [x] 业务页消费 `?action=`（流水线重跑 / 发布会话写操作入口）  
- [x] 文档：[`server/ai/assistant/P3_ACTIONS.md`](../server/ai/assistant/P3_ACTIONS.md)  
- [x] **阶段闭合**（不做服务端确认态写 API；仍无人在环外自动切流量）  
- [x] （可选）空间 rpm / 日限额（与 P1 模型节同闭）  

### 工程闭合（前端 / 运维面）

- [x] 空间详情 Tab「AI / 助手」：配额、大模型、Runbook、**项目智能体接入引导**（Cursor / Copilot / Codex 等；身份仍在项目凭证）  
- [x] **AI 集成工程主线闭合**：边界外项见状态栏「明确不做」  

### P4（设计已冻结 — 按阶段闸落地）

> 治理：阶段内多切片 → **阶段末对齐设计 Review** → 小差异自修 / 大差异停实施并重开评审。见 [AI_AGENT_AUTHZ_DESIGN.md](../server/ai/AI_AGENT_AUTHZ_DESIGN.md) §9.1。

- [x] 设计评审结论：[AI_AGENT_AUTHZ_DESIGN.md](../server/ai/AI_AGENT_AUTHZ_DESIGN.md)（含 L2/L2r、高危 TTL、Permission.agent_risk、§9.1 阶段闸）  
- [x] **P4a**：用途档位 UX + Diff/打字确认 + 机器人列表 + 升档改角色  
- [x] **A0**：`required_approval` 字段 + 流量写样板 Metadata + Diff「需审批」  
- [x] P4a-risk-catalog：`agent_risk` + 高危 Key 强制 TTL  
- [x] P4a-audit：事件 actor/credential 标签（SA/Key）；**阶段末**：`RequiredAudit` 中间件落 `api.audit` + `via`  
- [x] P4b：L1/L2/L2r/Lt/L3 curated 内置角色（`ai_knowledge_writer` / `ai_dev_*` / `ai_tester` / `ai_ops`）；Ld `ai_debug` 仅系统管理员  
- [x] **P4c**：知识写对 API Key 开放 + 审计；MCP/L1 文档；IDE 卡档位；`call_openapi`（via=mcp）  
- [x] **P4d / A1**：pending + Web 审批页 + `X-Execution-Approval` 重放（ticket 脱敏 / 原子消费 / Query 匹配）  
- [x] A2：站内审批待办（铃铛 / 工作台 / AI Tab）  
- [x] A3：飞书通道 stub+回调闭环（LIVE 为增强）  
- [x] 阶段末强化：AI SA 硬禁服务端 Enforce；`x-required-approval` 进 search_openapi；见 [AI_AGENT_AUTHZ_DESIGN §13](../server/ai/AI_AGENT_AUTHZ_DESIGN.md)  

> **P4 主线闭合。** P5（用户委托）另场 RFC，不在本期。

---

## 13. 参考

- [AUTHZ_DESIGN.md](../server/mcenter/AUTHZ_DESIGN.md) — Permission、SA、API Key scopes  
- [API_EXECUTION_APPROVAL.md](../server/mcenter/API_EXECUTION_APPROVAL.md) — **通用**高危 API 执行审批（Web / 后期飞书）  
- [AI_AGENT_AUTHZ_DESIGN.md](../server/ai/AI_AGENT_AUTHZ_DESIGN.md) — **P4 Agent 默认只读 / 授权可写 / 消费执行审批**  
- [API_KEY_MLE_DESIGN.md](../server/mcenter/API_KEY_MLE_DESIGN.md) — Key 安全（外部工具侧）  
- [artifact DESIGN](../server/flow/artifact/DESIGN.md) — 证据与门禁、`git_sha`/`git_ref`  
- [OBJECT_STORAGE_DESIGN.md](../server/cmdb/facility/OBJECT_STORAGE_DESIGN.md) — 报告全文 `raw_ref`（§9.4 excerpt）  
- [mdeploy DESIGN](../server/mdeploy/DESIGN.md) — 发布人在环  
- 行业：GitHub Copilot（页内上下文）、GitLab Duo、Datadog Bits AI（告警+变更）、MCP 只读 Tool、ChatOps  
- 模型出口：[LiteLLM](https://github.com/BerriAI/litellm)（OpenAI 兼容网关）、Azure OpenAI / 云厂商企业模型台、vLLM/Ollama（私有推理）

---

## 14. 结论

两条一等路径：页内助手跟 **用户会话 + 当前页**；IDE/MCP（方案 F）跟 **空间 SA + API Key**（**默认 `ai_reader`**，**P4 可授权扩至 OpenAPI 写**），模型在客户端。  
Context Pack 是共用底座：**SCM 有则必带**，Runbook 可挂载，报告全文按需摘录。  
对外部 AIOps：**P2 硬交付告警→变更握手**（不抢遥测 RCA）；ChatOps 只做通道适配。  
大模型侧（仅页内）：**OpenAI 兼容出口 + 可选网关 + Secret 持钥 + 规则降级**；响应必带 citations；用量靠网关 + 可选空间限额。  
P1 资源紧时 **MCP 优先于页内 LLM**；P4 起 **授权可写 + 审计回溯** 提升 Agent 结合力。控制面域 **`server/ai`**（领域子包），与 CI Agent 分治。  
与 ShipDeck「构建 / 发布 / 身份分治」一致，且不把产品拖成观测或模型中台竞赛。
