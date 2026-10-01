# API 执行审批（通用机制）

> **状态**：**A0～A3 已落地**（2026-09-10）。P4 主线闭合；真飞书 LIVE 需配 env。  
> **定位**：控制面 **通用能力**，与是否 AI / Agent **无关**。  
> **消费方**：人类 Web、脚本/API Key、项目 AI Agent、未来 ChatOps 等。  
> **关联**：[AUTHZ_DESIGN.md](./AUTHZ_DESIGN.md)（Endpoint Metadata）、[AI_AGENT_AUTHZ_DESIGN.md](../ai/AI_AGENT_AUTHZ_DESIGN.md) §5.5（Agent 侧消费说明）。

## 一句话

部分高危 API 在 **接口层声明「须执行审批」**：调用方（无论人还是机器）提交后进入 **pending**，具备权限的人 **批准/拒绝** 后才真正执行。  
授权（能不能调）与执行审批（这一次做不做）分离；后期审批通道可接 **Web / 飞书 / 其他移动端**。

---

## 1. 为什么做成通用机制

| 错误 | 正确 |
|------|------|
| 只给 AI Agent 做二次确认 | 同一条高危 API，脚本/CI/人误点/Agent 都应受同一契约 |
| 业务里各自弹 Modal | **Endpoint Metadata** 统一声明，中间件/网关统一拦截 |
| 审批 = 角色申请（access_request） | **执行审批** = 对一次 API 调用的准许；与「申请角色」不同域 |

与现网：

| 机制 | 管什么 |
|------|--------|
| Policy / 角色 / scopes | **授权**：有没有能力 |
| `RequiredAudit` | **事后**记一笔 |
| **本机制 `required_approval`** | **事中**：这次调用先申请再执行 |
| access_request | 申请 **角色/权限**（长期授权） |

---

## 2. 接口层定义（真源）

在路由 Metadata / Endpoint 注册（与 `OpenAPI` / `RequiredAudit` 并列）：

```go
Metadata(middleware.RequiredApproval(true))  // 或 ApprovalChannel("human")
Metadata(middleware.ApprovalActions("switch_traffic", "promote_weight", "apply_whitelist")) // 可选：同一路由按 JSON action 子集拦截
Metadata(middleware.RequiredAudit(true))
Metadata(middleware.OpenAPI(true))           // 若允许 Key 调用
```

| 字段（建议） | 说明 |
|--------------|------|
| `required_approval` | bool；true = 须执行审批后才落地 |
| `approval_actions` | 可选；逗号分隔 JSON `action`。有则 **仅这些动作** 202，同路由其它 action（如 `deploy.roll`）直接执行 |
| `approval_ttl_sec` | 可选；pending 超时（默认 3600） |
| `agent_risk` | 可选；授权 UI 用 low/medium/high（可与 Permission 对齐） |

**哪些开、哪些不开**：由各域在注册 API 时定死（流量切换、发布终态、破坏性删改等默认开；普通 CRUD 默认关）。  
空间 **不能**关闭某条 API 的 `required_approval`（防绕过）；只能选择 **不授予** 对应 Permission。

**不做「授权时动态控审批」**（角色 / Policy / 档位上逐项勾「A 免批、B 要批」）——收益低、与 Endpoint 真源双份配置、心智糊成「权限里还有子开关」。  
授权 UI **只展示**「以下能力调用时需审批」，**不可**把平台已标审批的能力改成免批。  
（后期若合规要「空间加严」，另开空间执行策略，且 **只能加不能减**；不塞进角色勾选。P4/A1 不做。）

Catalog / OpenAPI 文档 / 授权引导页均从 Endpoint 表读取，**前端不维护第二份名单**。

**与 `agent_risk` 分轴**：`agent_risk`（Permission）只服务授权提醒颜色；**不等于**「凡 high 必审批」。只有 Endpoint 显式 `required_approval` 的才事中批。

---

## 3. 调用与审批流

```text
任意调用方 (会话 / PAT / API Key)
        │
        ▼
  Auth + Perm + Scopes + OpenAPI 门禁
        │
        ▼
  required_approval ?
     │否 → 执行 +（若有）审计
     │是
     ▼
  写入 pending_execution（方法、路径、query、body 摘要、发起主体、TTL）
  返回 202 + approval_id + deep_links（web / 飞书）
        │
        ▼
  审批人（人类会话；持 service_account:manage；或飞书回调映射）
  禁止同一 SA API Key 自批
        │
        ▼
  批准 → 短票（仅响应回显）+ 审计
  调用方带 X-Execution-Approval 重放（method/path/query/body 一致，原子消费）
  拒绝 / 过期 → 不执行 + 审计
```

**Web 人机路径**：所有会返回 202 的按钮走同一条交互，不靠 Toast 当主反馈，也不让用户手拷 Header。详见 §3.1。脚本 / Agent / 跨浏览器仍用批准响应里的 ticket 重放。

**主入口（IA）**：站内处理页在 **运维部署 → 执行审批**（`/ops/execution-approvals`）。与是否 AI 无关，不挂项目管理 / AI Tab。顶栏铃铛与工作台待办跳同一路由；深链 `DefaultWebPath` 对齐该路径。

| 要点 | 约定 |
|------|------|
| 产品文案 | 对用户说 **「审批」**；对内可称 pending_execution |
| 授权时引导 | 勾选/绑定含此类 API 的能力时，页面列出「以下能力调用时需审批」 |
| 通知 | P0：站内 + Web 深链；**后期**：飞书审批实例、移动端通过/驳回 |
| 通道扩展 | `approval_channel` 适配器：`web` → `feishu` → …；核心状态机不变；实现见 `executionapproval/channel` |
| 飞书配置（可选） | env：`FEISHU_APPROVAL_APP_ID` / `APP_SECRET` / `APPROVAL_CODE`；回调：`FEISHU_APPROVAL_CALLBACK_TOKEN`；真建单：`FEISHU_APPROVAL_LIVE=1`（否则 stub `feishu-stub-{id}`） |

### 3.1 Web 按钮：审批中、结果、再点一次执行

高危按钮（调整副本、重启/停止/释放、回滚、发布场次切流/调权/白名单等）共用这一条，不按页面各写一套。

```text
用户在发起页点操作（例如「应用」调整副本）
        │
        ▼
  请求带 X-Execution-Origin（当前页路径，含 ?tab=）
        │
        ▼
  202 ── 收起表单。页面暂存原请求（方法 / URL / body / 动作名）
        顶栏审批条：「调整副本到 1」正在等待审批
        同一动作按钮禁用，原因写明「正在等待审批」
        主按钮「去执行审批」
        │
        ├─ 审批列表：动作名下「查看来源」，打开 OriginPath（部署单元运行实例等）
        │
        ▼
  发起页轮询自己的审批单（不要求审批权限）
        │
        ├─ 已拒绝 / 已过期：审批条说明结果，按钮恢复，可重新发起
        ├─ 已在别处执行：收起审批条并刷新页面
        ├─ 发起人点「放弃」：作废票据，不调用原接口
        └─ 已批准：审批条改为「执行或放弃」
              发起人领取自己的票（列表仍看不到票）
              点「执行」→ 用暂存的原请求重放，不重新填表
              执行失败留在发起页，由发起人处理
```

| 谁 | 做什么 |
|----|--------|
| 发起人 | 留在原页面。看到审批中就不会再点同一个按钮。通过后自己点「执行」或「放弃」 |
| 审批人 | 只批准或拒绝。可以打开来源页核对现场。**不执行**，也不处理执行失败 |
| 脚本 / Agent | 作为发起身份，在批准后自己 `claim` 并重放，或放弃。审批人的批准响应不代替执行 |

**批准不是执行。** 审批人看不到现场后续，也处理不了失败。执行时刻留在发起页：通过后由发起人重放刚才那份请求，或放弃。

发起页暂存按审批单 Id 分条放在 `sessionStorage`，刷新后审批条还在。票据仍只在批准响应和发起人 `claim` 里出现。

---

## 4. 与 AI Agent 的关系

Agent **只是调用方之一**。  
项目 AI SA 若被授予含 `required_approval` 的能力：Agent 调到即 pending，等人（或飞书）批——与「是否用 AI」无关。  
详见 [AI_AGENT_AUTHZ_DESIGN.md](../ai/AI_AGENT_AUTHZ_DESIGN.md) §5.5。

---

## 5. 分期

| 阶段 | 内容 |
|------|------|
| **A0** | Endpoint 字段 + 注册约定 + Diff「需审批」 | ✅ |
| **A1** | pending_execution + Web 审批页 + 样板流量写 API + ticket 重放 | ✅（样板以会话验证为主；见 E 澄清） |
| **A2** | 站内通知 / 待办列表 | ✅ |
| **A3** | **飞书审批**（建单、回调、移动端确认）；可再扩 Slack 等 | ✅ stub+回调闭环；LIVE 增强另磨 |

AI 档位落地（P4a）可与 A0 并行；Agent 执行闸依赖 **A1**（专文称 P4d）。

### 5.1 实施闸（与 Agent 专文一致）

- 阶段内可多切片；**阶段末 Review** 对照 E1–E7。  
- 小差异自行修；大差异（如做成授权可关审批）→ **停实施 + 重开方案评审**。  
- 详见 [AI_AGENT_AUTHZ_DESIGN.md](../ai/AI_AGENT_AUTHZ_DESIGN.md) §9.1。

---

## 6. 决策

| # | 决策 |
|---|------|
| E1 | **通用机制**，非 AI 专用 |
| E2 | **API 层 Metadata 真源**；空间不可关 |
| E3 | 授权与执行审批分离；授权 UI 须提示「哪些能力需审批」 |
| E4 | 审批通道可插拔；飞书 stub+回调为退出标准；`LIVE=1` 真建单为增强 |
| E5 | 与 access_request（角色申请）分表分域 |
| E6 | **不做**授权/角色上动态开关审批（不值）；空间只能不授能力，不能改免批 |
| E7 | `agent_risk` ≠ `required_approval`；high 可直调，仅标了审批的才 pending |
| E8 | **ticket 不进列表/详情**；批准响应回显；发起人可 claim 直至消费（E11）；原子消费；批准后短 TTL |
| E9 | **审批人** = `service_account:manage`（或空间负责人/admin），允许代批；禁止同一 API Key 自批 |
| E10 | Query 参与 ticket 匹配（与 method/path/body 同级） |
| E11 | **发起人可领自己的票**：`for_actor` / `claim` 仅 actor；列表与审批人详情仍不带票。批准后不静默执行，发起页再点一次「执行」才重放 |
| E12 | **审批人不执行**：批准只表示允许。执行或放弃都在发起页，由发起人承担执行失败。审批页不提供「立即执行」 |
