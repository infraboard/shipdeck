# AI 一等用户走 CD + Demo 全覆盖验证

> **状态：I1–I3 / V3 C1 / V4 C2–C6、C8–C18、C20 / V5 L3 / V6 关 Debug / T5 `8b2a37ec` 7/7 办结关单 已闭环；C13 切流回滚复测短单 `26742045` 已按 §4.8.4 过关（APISIX `18081:100 / 18082:0`）。§5.3 下一步切片已落地（关单横幅分叉、会话办结回发版单、补救区可见、创建成功进详情、Hub「未配置/缺槽」链向导）。旧短单 `02254931` 仍记当时产品缺口，不以旧单改写通过。** C7 环境缺口（worker 非逐台）。**不要**把 `c863885e` 当 T5：那张单只开了 shop-web。已改为：一张单须把成员都开执行才能 `mark_passed`；同阶段可连续「去发布」其它成员（忙等按服务计）。验收后已修：CompleteRemediation 离 `rolling_back`；Program 办结在会话终态不再强制 `x-release-tag`；原生 k8s 注入生效配置。  
> **实施口径（§11）**：shop-web 现经 APISIX `/*` → `host.docker.internal:18080`（kubectl pf `svc/demo-shop-web-test 18080:80`）。`/healthz` 走 `http://127.0.0.1:9080/healthz`。  
> **节奏（冻结）**：① 设计完整 → ② 按本文落地 → ③ 用 demo-shop **按预想方式**验收（人 C1 → AI Debug 矩阵 → L3 对照）。不允许边验边补产品决策。  
> **日期**：2026-09-14  
> **本文角色**：本改造的 **评审真源**。A4 / AUTHZ / mdeploy / apprelease 指针已回写。工作区预研代码 **以本文 §4.1 / §7 决定去留**。  
> **上位**：[ARCHITECTURE.md](./ARCHITECTURE.md)、[AI_INTEGRATION_DESIGN.md](./AI_INTEGRATION_DESIGN.md)、[AI_AGENT_AUTHZ_DESIGN.md](../server/ai/AI_AGENT_AUTHZ_DESIGN.md)、[mdeploy/DESIGN.md](../server/mdeploy/DESIGN.md)、[apprelease/DESIGN.md](../server/mdeploy/apprelease/DESIGN.md)、[SPACE_DELIVERY_SETTINGS.md](../server/mdeploy/SPACE_DELIVERY_SETTINGS.md)、[API_EXECUTION_APPROVAL.md](../server/mcenter/API_EXECUTION_APPROVAL.md)  
> **样例仓**：[infraboard/examples](https://github.com/infraboard/examples)（应用 `demo-shop`，7 服务）  
> **纪律**：先 IA、再方案、再落地。不新增 Tab，不另造 ACL。

---

## 0. 一句话

让 **人** 能把 demo-shop（及日常应用）按已铺好的形态发完；外部 AI 走 **同一套界面背后的 API** 做验收，不为人专门加字段、不加第二套流程。写路径开放已存在的发版写接口（高危走审批票）。本地 Debug 仅联调。用 **一张发版单、多执行面** 覆盖发布能力。

**主语是用户。** AI 是这次验证身份，不是产品服务对象。界面不合理、每次发版都要填不该填的字段，算设计失败，不能靠「API 能调」过关。

### 0.1 三阶段，不交叉

| 阶段 | 做什么 | 停手 |
|------|--------|------|
| **D 设计** | 本文闭合到「按文档能实现、能验收」 | 决策未写进本文 → 不准写代码 |
| **I 落地** | 契约 / Hub / 收回过宽 OpenAPI / V1 数据 | 矩阵未铺齐 → 不准宣称 CD 可用 |
| **V 验证** | V2 只读 → V3 人 C1 → V4 AI Debug → V5 L3 → V6 关 Debug | 失败分类：产品缺口 / 环境缺口 / 非目标；**回写设计或修实现**，禁止用 Debug 假装形态已铺好 |

---

## 1. 背景与问题

### 1.1 落地前的事实（对照用，不是现网）

| 事实 | 当时含义 |
|------|----------|
| 域模型主流 | Pipeline × 发版单 × Session/Program × 原子 Deploy/Traffic；灰度 ≠ 金丝雀（mdeploy DESIGN） |
| 能力在设计里齐 | 直发、金丝雀、蓝绿、灰度白名单、Header 染色、逐台、全链路、SoD、热修、soak/retreat、容量分批 |
| 铺路未齐 | 发布形态锁在 DeployUnit；发版单不能临时改 canary/蓝绿/灰度 |
| demo 当时 | 公共空间 demo-shop 七单元多为 `k8s` + `single` + **dev**；examples 场景按现状执行不了 |
| 应用「发布」Tab | 当时还不是形态就绪 Hub |
| AI 身份 | 读路径可评估；预研 OpenAPI **过宽** |
| L3 包 | 含 `deploy:write` / `gateway:manage` **不等于**这些写路由应对 Key 开放 |

**现网（I1–V6 后）**：test 已按 §6.5 铺档案；Hub 调 `visible-environments` + `cd-readiness`；OpenAPI 按 §4.1 / §7.1 收回；人走发版单「去发布」确认弹窗。C7 worker 仍是 k8s `single`（环境缺口）。

### 1.2 一次设计要闭合的两件事

1. **执法面**：人与 AI 共用 OpenAPI；铺路 + 可选 Debug。  
2. **体验面**：研发/运维在控制台走得通、字段只留「这次必须做的」；Hub / 发版单 /「去发布」确认与档案一致。  
3. **验收面**：用 AI（及人 C1）把已落地能力跑一遍。

---

## 2. 目标与非目标

### 2.1 目标

| # | 目标 |
|---|------|
| T1 | AI 与人走同一套发版单 / Session / Program / TrafficOp |
| T2 | 铺路：§4.1 **白名单** 写接口 `OpenAPI(true)` + `RequiredAudit`；标了 `required_approval` 的仍走通用执行审批 |
| T3 | 本地 Debug：`[ai_agent] debug` **默认关**；开且绑 Ld 后非硬禁表面全开 |
| T4 | 生产默认配置 **不会** 带 Debug |
| T5 | demo-shop **一张意图单 + 多执行面** 覆盖 §6.2 矩阵 |
| T6 | 验证前先铺 **服务 × 环境 → 发布档案**（§6.5）；形态不对齐不准发 |
| T7 | AI 遇 202 / SoD 有 **可执行契约**（§4.4），不是口头「等人批」 |
| T8 | L3 在 Debug **关** 时能走铺路白名单（V5），证明不依赖 Debug |
| T9 | Hub 与 AI 共用 **cd-readiness**；open-execution 与档案兼容，禁止静默 `direct` |
| T10 | 切流一等路径（会话 action）与 Traffic 直调 **同样**走执行审批 |
| T11 | 人发版不填会话类型/泳道 UUID；Hub 只有一条主 CTA；「去发布」以确认为主 |
| T12 | **CD 在部署单元上闭环**：成败可见；失败有原因；**对外服务能用 URL（或先加网关）访问到**，这才算用户侧部署验证完成 |

### 2.2 非目标

- 不做个人 PAT Agent（不用 PAT 当 CD 申请人）；验证时 PAT **只当审批者 B**。不旁路 `RequiredPerm`；不开放 Secret / 自管 SA / `/assistant/chat`
- 不把 Debug 做成控制台开关；**只放** toml / `AI_AGENT_DEBUG`
- 不为 Debug / 就绪检查 **新开** 空间 Tab 或应用 Tab
- 不把 `cmdb.env:read` 塞进普通空间角色包（scheme1）
- 不改四层 CD 模型；不把 canary 策略做进 Pipeline
- **破窗 breakglass**、平台封网 / 变更窗口：本期 demo **不验**（平台运维域，见 deploy_control）
- **发布完成后的维护不在本文**：看日志、登录终端、日常重启/扩缩、排障翻实例。交卷之后部署单元够不够当维护主视图，见 [DEPLOY_UNIT_MAINTENANCE.md](./DEPLOY_UNIT_MAINTENANCE.md)；用户模型（不新发明名词）见 [DEPLOY_DAY2_CONCEPTS.md](./DEPLOY_DAY2_CONCEPTS.md)（切片 1 已扩现有页外延）
- 不在评审批准前继续扩 OpenAPI 或绑生产 Key

---

## 3. 信息架构（归属）

| 概念 | 层 | 谁改 | 谁只读 | 主入口 | 禁止 |
|------|----|------|--------|--------|------|
| `[ai_agent] debug` | **平台** | 运维改 toml / env | catalog `agent_debug_enabled` | `server/etc/application.toml` | 系统设置表单、空间策略勾选 |
| Ld `ai_debug` | **平台角色 + 空间 SA** | 配置开 **且** 系统管理员绑 SA | 空间成员可见摘要 | 空间 AI Tab → 智能体表单（配置关则卡片隐藏） | ns_admin 新绑；空间档位页列出 Ld |
| L3 `ai_ops` | **空间** | ns_admin / `service_account:manage` | — | 同一智能体表单 | 整包 `biz_ops` |
| CD 写 OpenAPI | **平台路由 Metadata** | 研发按 §4.1 改 | `search_openapi.granted` | 各模块 `api/api.go` | Key 旁路 OpenAPI；把拓扑写塞进铺路 |
| 发布形态 / 泳道 | **服务 × 环境（DeployUnit）** | 运维（人会话） | 发版单 / 就绪 Hub 只消费 | 部署单元向导 / 详情 | 发版单上另选一套 shape |
| **CD 就绪** | **应用** | 运维补单元；研发看阻塞 | 全员只读 Hub | 应用详情 **`?tab=release`**（扩现有面板） | 新 Tab；服务详情再拆「发布」Tab |
| 发版路径 / SoD | **空间发版策略** | 空间管理员 | — | 交付 Hub `?tab=delivery` → 发版策略独立页 | 再拆空壳 Tab |
| 环境执行松紧 / `require_approval` | **环境** | 环境负责人 | — | 环境质量门禁 / 环境表单 | 服务上改数字 |
| 通用执行审批 | **平台 Endpoint** | 路由声明 | 调用方只消费 | 站内待办 + 飞书通道 | 空间关审批；Key 自批 |
| **本次发布结果** | **部署单元（实例）** | CD 过程写入；人只读 | 全员 | 单元详情 **运行面概览**（不新 Tab） | 把日志/登录塞进本结果；用 phase 单独冒充「这次发版」 |
| **访问入口** | **单元 Exposure + 环境网关设施** | 运维铺一次（V1）；发版只消费 | 全员点开 URL | 流量绑定卡片「访问」；无网关则链到环境设施登记 | 为本方案新做一套网关产品；无流量 Worker 也强制 URL |

**Tab**：不新增。Debug 不是交付 Hub 的一张卡。就绪不是第二个「交付」。

---

## 4. 方案：两条腿

```text
人 / AI
  └─ 同一 OpenAPI + RequiredPerm + 审计 + required_approval
        │
        ├─ 铺路（长期、可上生产）
        │     §4.1 白名单 OpenAPI(true)+RequiredAudit
        │     L3 ai_ops ∩ Key scopes ∩ 白名单 即可走 CD
        │
        └─ Debug（仅本机/实验集群）
              [ai_agent] debug=true（默认 false）
           AND 系统管理员绑定 ai_debug
              → 非硬禁路由可调；忽略 Key scopes 裁剪
              → 注入 cmdb.env/facility/resource:read
              → 拓扑写（单元/网关）仅此表面可调
```

L3 **不能**依赖 Debug。Debug **不能**替代把白名单标成 OpenAPI。

### 4.1 铺路：OpenAPI 白名单（冻结）

**原则（A4）**：合理机器可调的写接口补 `OpenAPI(true)` + `RequiredAudit`。拓扑/治理写保持对人会话开放、对 Key **关闭**。

两闸正交，禁止混成一闸：

| 闸 | 管什么 | L3 `ai_ops` |
|----|--------|-------------|
| **角色包** | 能力天花板（人用 PAT/会话时也看它） | **保持**现网：含 `deploy:write` / `gateway:manage` / `instance_ops:execute`（对标 biz_ops 去硬禁） |
| **OpenAPI** | 机器 Key 能否打到该路由 | 仅下表白名单；拓扑写 `not_open_to_api_key` |

因此：L3 **有**改单元的 perm，但铺路 **调不到** 创建/改 shape；`search_openapi` 上 `granted=false`，`grant_blocker=not_open_to_api_key`。Debug 越 OpenAPI 门后才能改拓扑。

#### 4.1.1 路由表

图例：开 = 铺路应对 Key 开放；关 = 保持对人会话（Debug 可因越门调到）。审批 = 已有或保持 `required_approval`。

**发版单 `application_release`（`mdeploy.release:*`）**

| 动作 | OpenAPI | 审批 | 说明 |
|------|---------|------|------|
| catalog / 列表 / 详情 / suggest-path / approvals 列表 | 开 | — | 读 |
| 创建 / 更新 / start / bind-artifacts / capture-baseline | 开 | — | 审计 |
| open-execution / advance / retreat / request-promote | 开 | — | 审计；open 仍受 admission / 泳道完整性业务校验 |
| request-admission | 开 | — | AI 只能 **申请** |
| 阶段 lite admit / reject-admission | **关** | SoD 在业务层 | 禁 Key 自批与互批绕过 |
| `POST /approvals/{id}/admit\|reject` | **关** | SoD | **人类会话或 PAT**（第二人）；Key 关 |
| webhook 决裁 | 保持现网（secret，非 Key） | — | **禁止**写进 AI 剧本当旁路 |
| close / remediation 创建 / rollback 成员 / complete 补救 | 开 | — | 审计 |
| 配置验证轨 / decide track | 开 | — | 审计 |

**发布会话 / 全链路 / 部署记录 / 流量**

| 域 | 开 | 关 | 审批 |
|----|----|----|------|
| 会话 catalog/列表/详情（含水合 `available_actions`） | 开 | — | — |
| 会话 create | 开 | 生产仍受 deploy_control「须发版单」约束；demo 主路径 **经 open-execution** | 审计 |
| 会话 `POST /{id}/action` | 开 | — | 审计；**切流三类动作另加审批**（§4.6） |
| 会话 complete / cancel / fail | 开 | — | 审计 |
| Program 读；complete / cancel / sync_entry_gateway | 开 | — | 审计 |
| Program **直连 create**（不经发版单） | **关** | 人从运维入口开；demo 一律经发版单 open-execution | — |
| ServiceDeploy advance / retry / rollback | 开 | create 无 session 的「单元页直发」**关** | 审计 |
| Traffic observe / 账本读 | 开 | — | observe 现网 perm 为 write，保持；不改 perm 名 |
| Traffic switch / promote / whitelist | 开 | — | **已有** `required_approval` |
| 实例运维 catalog/读 | 开 | — | — |
| 实例运维 execute | 开 | 破坏性动作若未标审批则补 `required_approval` | 建议审批 |

**拓扑 / 治理（铺路关，Debug 可调）**

| 域 | 铺路 OpenAPI | 说明 |
|----|-------------|------|
| DeployUnit GET/catalog | 开 | 就绪评估必需 |
| DeployUnit POST/PUT/DELETE / workload-config 写 / mark-released | **关** | 改 shape / 成对槽 / 拓扑 |
| Gateway 读 | 开 | 入口观察 |
| Gateway manage 写（纳管/改路由） | **关** | |
| 空间发版/构建/质量策略 PUT | **关** | 人改策略 |
| 策略 GET | 开 | L3 只读摘要 |
| deploy_control / 破窗 | **关** | 非目标 |
| deploy_config 写 | **关** | C14 走发版单 `config_only`，不直写配置面 |
| cmdb env/facility/resource **写** | **关** | |

预研若已给「关」列打了 OpenAPI：**落地时收回**（§7）。

#### 4.1.2 环境列表（原 Q1 → **B′**）

不把 `cmdb.env:read` 塞进 L3 包，也不改 `GET /environment` 的 `RequiredPerm`。

**新增（或复用等价）只读**：

```text
GET /application_release/visible-environments?namespace=
RequiredPerm = mdeploy.release:read
OpenAPI = true
```

返回本空间发版可见环境摘要：`id, name, env_type, require_approval, gate_enabled, on_fail`。过滤规则与发版单 suggest-path / 创建页同一数据源。

Debug 仍注入 cmdb 只读，供 `resolve_facility` 等 MCP 专用工具；L3 走 CD **不依赖** 该注入。

**响应（冻结）**

```json
{
  "items": [
    {
      "id": "env-uuid",
      "name": "test",
      "display_name": "测试",
      "env_type": "test",
      "require_approval": false,
      "gate_enabled": true,
      "on_fail": "warn"
    }
  ]
}
```

- 无空间可见环境：`200` + `items=[]`，不 404。  
- 过滤：与创建发版单 / `suggest-path` **同一数据源**（空间发版策略路径类型 ∩ 已启用环境）。  
- **不**返回设施地址、凭证。

#### 4.1.3 CD 就绪（Hub 与 AI 同源）

前端不得再拼一套「有没有单元」推断。只读：

```text
GET /application_release/cd-readiness?namespace=&application_id=&environment_id=&service_id=
RequiredPerm = mdeploy.release:read
OpenAPI = true
```

`environment_id` / `service_id` 可选。阻塞码进 **application_release catalog**（前端禁止私自维护一份）。

| blocker `code` | 含义 | 去哪补 |
|----------------|------|--------|
| `missing_unit` | 该服务×环境无 DeployUnit | 部署单元向导 |
| `lane_incomplete` | 缺成对槽 / `lane_integrity.complete=false` | 成对创建或补槽 |
| `traffic_unbound` | 形态需要切流但 provider 空或网关设施缺失 | 单元流量绑定 / 环境网关设施 |
| `no_artifact` | 无可用制品 | 先跑 CI |
| `gate_block` | 质量门 `on_fail=block` 且当前制品未过 | 换制品或处理证据 |
| `admission_required` | 环境 `require_approval` 且本阶段未 passed | 申请准入；人走待办，验证换 PAT admit |
| `session_type_ambiguous` | `multi_slot` 未钉 `intended_session_type` | **部署单元向导**（禁止在开执行弹窗补） |
| `shape_session_mismatch` | 请求的 session_type 与档案不兼容 | 改单元档案；开执行不提供改类型 |
| `access_unbound` | 对外服务无 URL（Exposure 关且无网关 dataplane） | 去添加环境网关或打开 Exposure。**直发不挡 open-execution**（Hub 警告）；切流形态仍由 `traffic_unbound` 硬拦 |

每行（服务×环境）至少含：`units[]`（id/name/shape/slot/lane/integrity）、`allowed_session_types[]`、`blockers[]`、`warnings[]`（含 `access_unbound`）、`latest_artifact`、`gate_result`。

Hub 与 `open-execution` 的 disabled 原因 **只展示会挡 open 的 catalog 文案**。`access_unbound` 进 `warnings[]`，不进 open-execution 硬拦（切流仍用 `traffic_unbound`）。

### 4.2 Debug：配置闸 + 超管绑角色

```toml
# 代码默认 false；不配即关。生产模板与仓库示例必须为 false 或不出现。
[ai_agent]
  debug = true   # 仅本机联调
```

等价：`AI_AGENT_DEBUG=true`。

| 闸 | 关（默认） | 开 |
|----|------------|----|
| catalog | `agent_debug_enabled=false`；**不列出** Ld | 列出 Ld，标「仅超管」 |
| 新绑 `ai_debug` | 任何人（含超管）拒绝 | 仅 `token.is_admin` |
| 已绑残留 | 允许保留或拿掉 | 运行时表面生效 |
| 越 OpenAPI / 忽略 scopes / 注入 cmdb 只读 | **不生效** | 生效 |
| `required_approval` / SoD / 硬禁 | 仍拦截 | **仍拦截**（Debug **不是**免批） |

**硬禁不变**：`flow.secret:*`、`mcenter.service_account:manage`、`ai.assistant:chat`、`*`。

Ld 包 = L2r ∪ L3（含拓扑 perm）。运行时再注入 cmdb 只读。配置关则整包 inert（不越门）。

### 4.3 档位关系

| 档 | 生产用法 | 走 CD？ |
|----|--------|---------|
| L0–Lt | 读 / 定义 / 跑 CI | 否 |
| L3 `ai_ops` | 项目方自担的运维机器人 | **铺路完成后：是**（白名单 ∩ scopes ∩ 审批票） |
| Ld `ai_debug` | 研发把矩阵跑通、必要时改 demo 单元 | 配置开：是（表面更宽，仍无 Secret、仍要审批） |

### 4.4 AI 作为一等用户的调用契约（冻结）

身份：项目 SA + API Key。发现面：`get_my_capabilities` → `search_openapi`（`granted` / `grant_blocker` / `required_approval`）→ `call_openapi` 或直调 HTTP。

#### 两套「票」，禁止混用

| 机制 | 资源 | 谁申请 | 谁批 | Key 能否批 |
|------|------|--------|------|------------|
| **阶段准入** SoD | 发版单 Admission / ApprovalTicket | 开 `request-admission` | **另一人类身份**（环境 `approver_roles`；`forbid_self`）。验证可用超管 **PAT** 调 admit，不必点 Web | **否**（admit 路由铺路关） |
| **通用执行审批** | `pending_execution`（切流/调权/白名单等） | 开写接口得 **202** | 持 `service_account:manage` 的人（E9）。验证用 PAT `POST /execution_approval/{id}/approve`。禁止同一 API Key 自批 | **否** |

Debug **不**跳过这两闸。**不能**用同一把 AI Key（或同一把历史 `api_token`）自批。

**验证时可无人点待办**：审批者 B 用超管 **PAT** 直调批票 API，Cursor 自行闭环。这不是「个人 PAT Agent」，PAT **只当第二人**，不拿它创建发版/开执行。

| 身份 | 凭证 | 调什么 |
|------|------|--------|
| 申请人 A | 空间 SA 的 API Key（L3 或 Ld） | 铺路 OpenAPI 写：创建发版、open-execution、会话 action；遇 202 停 |
| 审批者 B | 超管 **PAT**（个人中心 **创建 PAT**） | OpenAPI **关** 的票：阶段 `admit`、`POST /execution_approval/{id}/approve` |

截图里「内部工具使用」若类型是 **API Token（历史）**：与 SA Key 一样走 `open_to_api_key` 闸。现网 `POST /execution_approval/{id}/approve` **未** OpenAPI，这把历史 Token **批不了执行审批**。I1 收回 admit 后，它也 **准不了入**。验证请另建 PAT，不要用历史 API Token 当 B。

PAT 明文只放本机环境变量（如 `SHIPDECK_APPROVER_PAT`），**不进仓库、不进本文、不进 MCP 配置当 CD 主身份**。

超管 PAT 批准入时走现网 `adminBypassForbidSelf`（联调允许）；普通用户 PAT 仍受 `forbid_self_approve`。执行审批要求 `service_account:manage`（超管 PAT 具备）。

#### 202 → 重放

```text
call_openapi 写高危
  → 202 + approval_id + deep_links.web
  → 停；换 PAT 调 POST /execution_approval/{id}/approve（不必等人点待办）
  → AI Key 用同一 method/path/query/body 重放，带 Header X-Execution-Approval
```

**MCP Header**：服务端 `call_openapi` 已接受 `headers`（仅 `X-Execution-Approval`）。若 IDE 下发的工具 schema 未带该字段，C11 允许按冻结条「直调 HTTP」重放，不另造审批通道。

冻结：

| 项 | 约定 |
|----|------|
| 入参 | `headers` 可选 map |
| 允许转发 | **仅** `X-Execution-Approval`（大小写不敏感） |
| 禁止 | 任意 Authorization 覆盖、Cookie、伪造 `X-ShipDeck-Via` |
| `X-ShipDeck-Via` | 服务端固定 `mcp` |
| 直调 HTTP | 客户端自带该 Header，契约相同 |

#### 冲突与失败

| 现象 | AI 行为 |
|------|--------|
| open-execution 409 busy | 先 complete/fail/retreat 旧执行面，或 `force`（写权限+审计，demo 用 C17 覆盖一次） |
| 泳道不完整 | **停**；报告为 V1 产品缺口，禁止 Debug 把 `single` 当金丝雀跑会话动作 |
| 会话 fail/cancel | 记 C18；发版单阶段按 apprelease C4 回写 |

### 4.5 `session_type` 与档案兼容（落地前缺口，现已改）

发版单 **创建页不选形态**。形态在 DeployUnit。**人在「去发布」时也不选会话类型、不填泳道 UUID。**

落地前两处体验失败（现网已修）：

1. `openSingleExecution` 空 `session_type` **静默当成 `direct`**，多槽单元会被开成直发。  
2. 「去发布」弹窗让人从全量 catalog 里选会话类型，并手填「共用泳道 ID」——这不是这次发版该做的决定。

**放量方式钉在档案（一次，向导里）**

`multi_slot` 无法只从 shape 区分金丝雀 vs 灰度滚动，故用 **语义化槽位角色 + 正式方式** 双重钉死：

| 何时问 | 问什么 | 存在哪 |
|--------|--------|--------|
| 部署单元向导：选了 `multi_slot` | **正式方式**：灰度滚动（默认）/ 金丝雀 | 该 lane 全部单元同一字段 `intended_session_type` = `slot_rollout` \| `canary` |
| 部署单元向导：槽位角色 | 灰度滚动＝`slot_a`/`slot_b`（对等、可交替）；金丝雀＝`stable`（主版本池）/`canary`（验证槽，不对等） | 每单元 `slot_role` |
| 蓝绿 / 单槽 | 不问 | 推断 `blue_green` / `direct`（VM 逐台见下） |
| 每次开执行 / 发版单 | **不问** | 只读档案 |

lane 内 `intended_session_type` 与 `slot_role` 必须自洽（金丝雀只允许 `stable`+`canary`；灰度滚动只允许 `slot_a`/`slot_b` 这类对等槽），否则 `lane_incomplete`。未钉死的 multi_slot → Hub `session_type_ambiguous`，去向导补一次，禁止在发版弹窗里补。

> **命名纪律**：正式方式 `slot_rollout` 一律叫「**灰度滚动**」；发布**阶段/形态**的 `gray` 一律叫「**灰度白名单验证**」。两者不是一回事——前者是真切主流量的最终发布方式，后者是临时验证槽、可能回收、不接主流量。禁止只写「灰度」。

**open-execution 规则（API，人与 AI 相同）**

| 档案 | 省略 `session_type` | 传入但不匹配 |
|------|---------------------|----------------|
| `single` 非 VM | 推断 `direct` | 400 |
| `single` 且 VM 可逐台 | **400**，须显式 sequential（人在单元策略选逐台，不在发版单） | 400 |
| `blue_green` 成对完整 | 推断 `blue_green` | 400 |
| `multi_slot` + `intended_session_type` | 用该值 | 400 |
| `multi_slot` 未钉死 | 400 `session_type_ambiguous` | — |

`lane_id`：从该服务×环境唯一完整 lane **推断**；多 lane 则开执行前 Hub 已红，人去单元处理，不填 UUID。

全链路：不选手填 lane。仅当 ≥2 个成员 **同一 lane、同一 intended 类型** 时，阶段上出现 「与同泳道一起发」；`session_type` 用该 lane 的 intended。demo 的 gateway+inventory 走这条，用户看不到 gray 枚举值。

**禁止**用 Debug 在 `single` 上指定 `canary`。

### 4.6 切流审批必须打在会话动作上

一等路径是 `POST /release_session/{id}/action`，内部调 traffic 服务 **绕过** HTTP 中间件。落地前只有 Traffic 直调路由标了 `required_approval`，会话动作 **可以免批切流**（现网已打在会话 action，C11 已验）。

冻结：当 `action ∈ {switch_traffic, promote_weight, apply_whitelist}` 时，**会话 action 路由**与 Traffic 直调同样 `required_approval=true`。C11 以会话动作为准；Traffic 直调保留给排障，审批不减。

`deploy.roll` / `continue_batch` / `ack_verify` / `complete` / `deploy.config_only`：**不**标执行审批。

### 4.7 MCP / catalog 字段（V2 对照）

| 字段 | 来源 | V4 Debug 开 | V5 L3（Debug 关） |
|------|------|-------------|-------------------|
| `catalog.agent_debug_enabled` | 平台 toml | true | false |
| `credential.debug_surface` | 配置开 **且** SA 有 `ai_debug` | true | false（即使残留角色） |
| `permission_guide` | Debug 时说明越门仍禁硬禁/审批 | 有 Debug 说明 | 普通扩权指引 |
| `search_openapi[].granted` | OpenAPI ∩ perm ∩ scopes（Debug 忽略 OpenAPI 与 scopes） | 非硬禁可 granted | 仅 §4.1 白名单 |
| `grant_blocker` | `not_open_to_api_key` / `missing_perm` / `hard_ban` / `scope_narrowed` | 硬禁仍有 | 拓扑写 = `not_open_to_api_key` |

`call_openapi` 入参补 `headers`（仅 `X-Execution-Approval`），见上表。202 响应体 AI 必须能读：`approval_id`、`deep_links.web`、`status`。

| HTTP | 含义 | AI |
|------|------|----|
| 200 | 已执行 | 读 `available_actions` / 阶段状态继续 |
| 202 | 执行审批 pending | 停；给人 deep_link；重放带 Header |
| 400 | 参数 / 档案不兼容 / soak 未到 / gate_block | 停；对照 blocker code |
| 403 | 硬禁 / 缺 perm / 未 OpenAPI | V4 除硬禁不应出现；V5 拓扑写应 403 |
| 409 | 阶段 busy | C17：retreat/complete 或 force |

### 4.8 审计

凡铺路写接口 `RequiredAudit`。`via=mcp` 已由 MCP 代理写入。V4 结束：操作记录能按 **服务账号 / API Key** 筛到本次发版写。Debug 越门的写 **同样审计**，并建议打标签 `debug_surface=true`（若现网事件 extras 可加；不加不挡验收，但应能从 actor 分辨 SA）。

---

## 5. 产品侧铺路与 CD 就绪 Hub

不改四层模型。缺的是 **执行前形态已绑好**，以及应用发布 Tab **能看见阻塞**。

```text
服务 × 环境 → DeployUnit.release_shape / lane / slot / traffic
        ↓
发版单 open-execution 按单元档案开会话
        ↓
session_type ∈ {direct, canary, blue_green, gray, sequential}
全链路 → ReleaseProgram（同环境、同 session_type）
```

### 5.1 主入口（扩现有，不拆 Tab）

对齐空间交付 Hub：摘要 + 完整度 + 跳转；复杂编辑仍走独立页。

| 位置 | 职责 | 不做什么 |
|------|------|----------|
| 应用详情 **`?tab=release`** | **CD 就绪 Hub**：服务×环境矩阵 + 形态/泳道/制品/门禁阻塞 + 发起发版 | 不内联改 shape；不配 SoD 数字；**不存「建议形态」配置模型** |
| 服务详情 | 只读芯片「N 个环境已就绪 / 缺槽」→ 深链应用发布 Tab（`?tab=release&service=`） | **不**新增服务「发布」Tab |
| 部署单元向导 / 详情 | **唯一**改 `release_shape` / 成对槽 / `lane_id` / `traffic_binding` | 不在发版单上复制表单 |
| 空间 `?tab=delivery` | 路径、SoD、审批 Provider | 不展示每个服务的槽位表 |
| 发版单详情 | 消费 `cd-readiness`；open-execution **disabled 必须写原因** | 不提供「改成金丝雀」 |

**产品不存「目标形态」**。Hub 只展示 **实际档案** + `allowed_session_types` + blockers。demo 的 §6.5 是验收约定，不是平台配置项。

URL：`/develop/apps/:id?tab=release`；可选 `env`、`service` 过滤（刷新可恢复，遵守 tab-anchor）。

Tab 内结构（`detail-tab-overview`）：

```text
DetailTabOverviewShell
  标题：发布就绪
  说明：形态在部署单元；先看本表是否就绪，再发起发布。
  actions：刷新；发起发布（disabled 原因见下）；测试直发收在「更多」，生产/门禁环境隐藏
  metrics：就绪对数（highlight）/ 缺单元 / 泳道不完整
  StatusPanel：最严重 blocker 文案
└─ detail-block 矩阵表（AppReleaseOverviewPanel）
```

扩列：形态/放量方式（中文）、泳道是否成对、blocker。「未配置」链创建向导；缺槽链补齐对端（蓝绿文案「缺槽，去补蓝绿对端」）。行内主操作是 **去部署单元 / 去补单元 / 去补对端**，不并列「开会话」。

主 CTA「发起发布」`submitBlockReason` 优先级：无服务 → 无可见环境 → 所选环境全部 `missing_unit` → 否则可点（发版单内再按行拦 open-execution）。

现网 `AppReleaseOverviewPanel` 调 `visible-environments` + `cd-readiness`，不再把 `cmdb.env:read` 当唯一源。

**禁止**：为就绪再拆 `?tab=cd-ready`；把四形态策略表塞进该 Tab。

### 5.2 发全部 vs Program

产品文案：**按就绪形态打开执行面**，禁止暗示「一次 full_link 发齐七个异构服务」。

全链路只收 **同放量方式且同 lane** 的子集（§6.3）。

成员展示用服务名 / 单元名，禁止只露 UUID。

下一步文案 **禁止**「也可一次发全部」。改为：按行「去发布」；满足条件时另给「与同泳道一起发」。

### 5.3 用户体验（人是主语；同步 Review 界面）

对照现网：创建页、发版单详情「去发布」弹窗、应用 `?tab=release`、运维「测试直发」会话创建。落地时这些表面与 §4.5 **一起改**，不允许只改 API、界面仍让人填 UUID。

#### 谁在用

| 角色 | 任务 | 主入口 |
|------|------|--------|
| 研发 | 这一波发哪些服务、走哪些环境、选版本 | 应用发布 Tab → 发版单 |
| 运维 | 铺单元形态（很少改）；在会话里扩容/切流/办结 | 部署单元向导；发版单点「去发布」后进入会话 |
| 审批人 | 环境准入、切流执行审批 | 待办；发版单上「申请准入」 |
| AI | **复现运维/研发已能点的路径** | 同一 API；不增加人看不见的必填 |

运维「发布会话」独立创建页保留给 **测试直发 / 排障**，不是日常主路。生产 `direct_deploy=deny` 时 Hub **不**放与「发起发布」对等的「开会话」。

#### 这次操作：字段是否必须

**创建发版单**（现网分组 1–3）

| 字段 | 人这次要不要填 | 冻结 |
|------|----------------|------|
| 名称 | 可自动 | 默认 `{应用展示名} {日期}`，允许改；不必先想标题才能创建 |
| 按应用筛选 | 辅助 | 从应用 Tab 进来时 **预选该应用并勾上其服务**，筛选可藏 |
| 服务 | 必须（意图） | 从应用来时默认全选，可去掉 |
| 路径档 | 必须（标准/热修） | 保持两卡；默认标准 |
| 环境路径 | 必须 | 「套用建议路径」应成为默认动作，不要只靠手点多选顺序 |
| 热修事故号/备注 | 热修必须 | 保持二选一 |
| 变更类型 | 默认代码则 **不必每次出现在主路径** | 收进「更多」；仅 config_only 短单展开 |
| 配置发布号 | 纯配置必须 | **禁止手填数字**；下拉已发布配置 |
| 变更引用 | 仅空间策略强制时 | 未强制则可选，勿标红 |
| 备注 | 可选 | 保持 |
| soak 分钟 | **不要**出现在创建页 | 空间/阶段默认；C15 用数据或高级折叠 |

**去发布（落地前弹窗曾有：模式 + 服务 + 会话类型 + 泳道 UUID + 入口 + force；现网已确认化）**

| 字段 | 是否必须 | 冻结 |
|------|----------|------|
| 执行模式单/全链路 | 人不应每次选 | 服务行「去发布」= 单服务；阶段「与同泳道一起发」仅条件满足时出现 |
| 服务 | 行上已确定 | 弹窗不再选服务 |
| 会话类型 | **不是这次的决定** | 去掉下拉；用档案 `intended_session_type` |
| 共用泳道 ID | **禁止手填** | 推断；界面展示泳道 **名称** |
| 入口服务 | 全链路才要 | 默认 lane 上已标入口的网关服务；可改但不填 UUID |
| 强制重开 | 仅 **该成员** 已有会话（409） | 有进行中才出现；默认勾「同时取消旧会话」。**其它成员连续「去发布」不要出强制重开** |

简化后弹窗只剩确认句：「将按 **金丝雀** 把 **shop-api** 发到 **test**」+ 确定。字段 ≤2 时允许继续用 Modal；再复杂则违反 `independent-form-page`，应改成独立短页。落地目标是确认弹窗，不是再加表单项。

**发版单详情行操作**

| 动作 | 是否必须每次点 | 冻结 |
|------|----------------|------|
| 绑定制品 | 必须 | 人选版本；无版本 disabled 写清 |
| 采基线 | **不是**主路径必点 | 后端 open-execution 已能自动采；主路径可藏，留「记回滚点」在更多 |
| 去发布 | 必须 | 文案用「去发布」，少用内部词「开执行」；disabled 用就绪 catalog 中文 |
| 看会话 | 已开之后 | 保持 |

**应用发布 Tab**

| 现网 | 问题 | 冻结 |
|------|------|------|
| 主按钮「发起发布」+ 次按钮「开会话」对等 | 两条主路，人不知道走哪 | **发起发布** 唯一主 CTA；开会话改为「更多」或「测试直发」，生产门禁环境隐藏 |
| Hint「可发版单或直接开会话」 | 教人绕过发版单 | 改为：先看本表是否就绪，再发起发布 |
| 无 Overview 指标 | 不像 Hub | §5.1 Shell |
| 部署单元列「未配置」 | 不知道去哪补 | 链到向导；「未配置」可点。缺槽写「缺槽，去补蓝绿对端」（其它形态「去补对端」） |

**会话页**：保持现有「下一步」指引（已有 `releaseSessionNextStep`）。切流按钮 disabled 须原因；**202 后面板**告诉人去「执行审批」，不要只 toast。会话办结后：有发版单时主 CTA **回发版单继续验证**，次 CTA **打开部署单元**（交卷面），不要只说「Pipeline 继续」。

**关单后（发版单详情下一步）**

| outcome | 下一步主语 | 主 CTA | 次 CTA |
|---------|------------|--------|--------|
| `success` | 去部署单元看「这次发布」+ 访问地址 | 去看这次发布 | 新建发版单 |
| `rolled_back` | 确认入口回到发版前 | 去确认入口 | 新建发版单 |
| `failed` / `aborted` | 再发一版或回看记录 | 新建发版单 | 返回发版单列表 |

禁止关单文案写「请新建发版单」而按钮只跳列表。交卷面是部署单元运行面（§5.4），不是发版单列表。  
**创建成功**进发版单详情（下一步「启动发版」），不要送回列表再让人自己找。从应用 `?tab=release` 进来时服务已预选，「按应用筛选」可藏。

**补救回滚**：`releasing` / `verified` 时「补救回滚」留在阶段主操作（优先于晋升制品 / 强制重开），不进「更多」。`rolling_back` 下一步指向补救区「按行回滚 → 完成补救 → 关单选已回滚」。空基线成员「回滚」disabled + 原因。

#### 5.3.1 落地对照（2026-09-14 复审）

对照上表与现网，**不是新功能**。

| 项 | 现网 | 备注 |
|----|------|------|
| Hub 唯一主 CTA | 已落地 | 「发起发布」；测试直发在更多 |
| 创建预填 / 建议路径默认 / 筛选可藏 | 已落地 | 创建成功 **进详情**，不送回列表 |
| 去发布确认弹窗 | 已落地 | 无类型下拉、无泳道 UUID；全链路才选入口服务（展示名） |
| 关单下一步分叉 | 已落地 | success「去看这次发布」/ rolled_back「去确认入口」；新建 vs 返回列表分开 |
| 会话办结 | 已落地 | 主「回发版单继续验证」；次「打开部署单元」 |
| 切流 202 | 已落地 | 会话页内告警 +「去执行审批」 |
| 补救可见 + 成员空基线禁用 | 已落地 | `remMemberBlockReason` |
| Hub 未配置 / 缺槽 | 已落地 | 点进向导 / 补齐对端 |
| 连续「去发布」其它成员 | 已落地 | `needs_force` 按该成员是否已有会话；阶段「强制重开」才带 force |
| 用户可见「开执行」 | 已落地 | 准入待办 / 通过并推进原因 / Program 取消后指引 →「去发布」 |
| C7 | 环境缺口 | 不假装逐台 |

运维「新建发布会话」仍选手填类型/泳道，仅测试直发，不是日常主路。

#### 人的主路径（验收也按这个点）

```text
应用 ?tab=release（看就绪）
  → 发起发布（名称/服务已预填，套用建议路径）
  → 启动发版
  → 每行选版本
  → 去发布（确认档案，无类型表单）
  → 会话页按下一步切流/调权（高危等人批）
  → 办结会话 / 回发版单「验证 / 通过并推进」
  → 打开对应部署单元：看「这次发布」+ **访问地址**（§5.4）
  → 点开 URL（或先加环境网关）能打到服务 → 用户侧部署验证完成
  → 成功 → 离开 CD，进入维护（本文止）
  → 失败 / 打不开 → 留在 CD：读原因或去补网关，不先去翻日志
  → 要把已发版本退回去 → **仍在 CD 内**：发版单详情「补救回滚」（§6.3.2）。维护期单单元换版本走单元页（切片 9），不在 CD 流程里再发明一套对象
```

V3 人走 C1 必须走这条，不从运维「新建发布会话」抄近路。V4 AI 调同一 API，允许省略 UI 预填字段（名称仍可自动）。

### 5.4 CD 边界：发布结果在部署单元上交卷

本文 **只覆盖到 CD 结束**。结束的定义是用户确认 **这次发上去的服务按预期活着**：

1. 部署单元上「这次发布」成功（不是只看 `phase=running`）；  
2. **能访问到**：有 URL 可打开，或按提示把环境网关加上之后能打开。一般用户就是这样验部署的。

看日志、登录终端仍是维护，不在本文。

```text
CD（本文）
选版本 → 去发布 → 切流/办结
        → 单元：「这次发布」成功 | 失败
        → 有流量的服务：访问地址可点（或先「去添加网关」）
              │
              ├─ 打不开 / 发布失败：仍属 CD（原因 / 补网关 / 补救）
              └─ 打得开：用户侧验证完成 → 离开本文，进入维护
```

**成功 / 失败（冻结，给人和 AI 同一套）**

| `last_release.outcome` | 何时 | 用户下一步 |
|-------------------------|------|------------|
| `in_progress` | 有未办结会话，或最后一条部署仍 running/paused | 回会话「下一步」 |
| `succeeded` | 关联会话 `completed`，且相关单元不是 `failed` | 再做 **访问验证**（下表）；通过才算用户侧 CD 完成 |
| `failed` | 会话 `failed`，或办结前最后一条 ServiceDeploy `failed` 且单元 `failed`/`degraded` | 读 `reason`；补救/重开，**不要**把「去看日志」当第一按钮 |
| `cancelled` | 会话 cancel | 同失败：原因可见；可重开 |
| 回滚后的新部署 | `RollbackServiceDeploy` 成功 | 单元「这次发布」是 **这次回滚部署** 成功；发版单 `outcome=rolled_back`。访问地址须打到 **基线版本**，不是刚放上去的新版 |

`phase=running` 只表示运行面有副本，**不能**单独当「这次发版成功」。必须挂上本次会话 / 发版单。

**用户侧部署验证 = 访问得着（有流量的服务）**

| 单元 | 怎么算验过 | 界面 |
|------|------------|------|
| 对外服务（web/api/order/payment/inventory/gateway） | 单元给出 **可点击 URL**（或复制）；打开后 `GET /healthz` 或 `GET /version` 为本次版本 | 流量绑定「访问」 |
| 尚无入口 | 未配 Exposure / 未绑网关 | 不装成功；主 CTA **去添加网关**（环境公共设施 `kind=gateway`，现网独立页），或去部署配置打开 Exposure。加完仍在 CD，直到 URL 可开 |
| Worker 等无南北向流量 | 不要求 URL | 「这次发布」成功即可；文案写明无公网入口 |

URL 拼装与 JSON 见下节水合字段。添加网关是 **V1 铺路 / 发布验证**，不是维护。L3 Key **不** OpenAPI 写网关（§4.1）；人在控制台加。

**禁止**：为访问再拆 Tab；在发版单上再填一套 Host。

**部署单元上怎么展示（扩现有运行面概览，禁止新 Tab）**

| 元素 | 内容 |
|------|--------|
| 状态 Tag | 发布成功 / 发布失败 / 发布中 / 尚未发布 |
| 一句原因 | 失败时：部署记录 `message`、会话 remark、TrafficOp 未执行 |
| 访问地址 | 流量绑定卡片里的可点击链接；无则「去添加网关」。运行面概览不重复这份 |
| 链接 | 该次会话 / 发版单；失败主链是会话 |

**切流绑定 ≠ 访问入口**：`traffic_binding` 管金丝雀/蓝绿/灰度能不能切；访问地址管用户能不能打开服务。shop-web 直发可以不绑切流，但 C20 仍要给出 URL（V1 配 Exposure 或环境网关）。

**水合字段（冻结，挂在 DeployUnit Describe，不新建表）**

```json
{
  "last_release": {
    "outcome": "succeeded",
    "application_release_id": "ar-uuid",
    "release_session_id": "rs-uuid",
    "artifact_ref": "tag-or-digest",
    "reason": "",
    "completed_at": "RFC3339"
  },
  "access": {
    "url": "https://dataplane.example/shop/",
    "host": "shop.demo.local",
    "blocker": null
  }
}
```

| `access.blocker` | 何时 |
|------------------|------|
| `null` | 已拼出 `url`（可点） |
| `not_applicable` | 无南北向流量（worker）；不展示「去添加网关」 |
| `exposure_off` | 应对外暴露但 `Exposure.enabled=false` 且无 `external_url` |
| `gateway_missing` | 无环境网关或 `dataplane_url` 空 |

URL 拼装（实现按此，不另发明）：

1. `Exposure.external_url` 非空 → `access.url` 用之，`host` 可空。  
2. 否则：环境 `kind=gateway` 设施的 `dataplane_url` + `Exposure.path_prefix`；`access.host` = `Exposure.hosts[0]`（打开时需带 Host 则界面写明）。  
3. 金丝雀/灰度/蓝绿：**一条入口 URL**（网关按策略分流），不按槽各给一个对外地址。  
4. 人打开的仍是业务 `access.url`。「测试连通」在流量绑定卡片的访问栏：平台从数据面 GET **本单元已发布路由**（探测路径只有被这条路由覆盖时才用），确认网关到达该服务。请求和响应报文在弹出的验证窗里看，不铺在卡片上。不做 iframe，也不把 `/healthz` 打到同网关上的别的路由。探测路径另算：单元已开启的探针 > 服务 `health_check` > 默认 `/healthz`；只有前两档会下发到网关主动检查。全链路一次点击只测当前这一条，不串联下游。AI 验收仍是自己 `GET` 业务地址或探测路径。

「去添加网关」深链现网：**环境公共设施**（`kind=gateway`）或资产中心网关登记，见 [gateway/DESIGN.md](../server/mdeploy/gateway/DESIGN.md)。不新做网关产品。

**失败原因从哪来（禁止第一跳去日志）**

1. 会话 `fail`/`cancel` 的 remark  
2. 最后一条 ServiceDeploy `message` / status  
3. 切流未执行：TrafficOp `executed=false` + message  
4. 质量门 / 准入  
5. 入口：`gateway_missing` / Exposure 未开（访问验证失败，仍属 CD）  
6. 仍空：`phase_message`

**与发版单的关系**：行上可摘要 outcome + 访问是否就绪。**主交卷面是部署单元**。禁止会话已失败而单元只显示「正常运行」。

实例运维 / 日志 / 登录：**N5**，不在本方案必验。交卷之后单元是否够当维护台：[DEPLOY_UNIT_MAINTENANCE.md](./DEPLOY_UNIT_MAINTENANCE.md)。

---

## 6. Demo 整体验证方案

### 6.1 原则

- **一个应用** `demo-shop`，七服务各承担互补能力。  
- **一张** ApplicationRelease（成员=7）表达「这一波变更」；执行面按形态拆 Session / 一个 Program。  
- CI 不重复当 CD 验收；CD 看 **会话动作 + TrafficOp 账本 + 发版单阶段 + 部署单元「这次发布」+ 访问地址**。维护（日志/登录）不验收。  
- 先 **人铺 V1 + 人走 C1**，再 **AI Debug 复跑矩阵**，再 **L3 对照**。  
- **禁止** V1 未完成就用 Debug 在 `single` 单元上冒充金丝雀。

### 6.2 平台能力 → Demo 映射

权威：mdeploy DESIGN §1 / §4.3、apprelease DESIGN。下表是验收覆盖，不是新需求。

| ID | 能力 | Demo 载体 | 目标档案 | 怎么算过 |
|----|------|-----------|----------|----------|
| C1 | 直发 / 滚动 | shop-web · Session `direct` | `single` · test | `deploy.roll` 后会话办结；单元「这次发布」= 成功；**再点开访问地址**（`/healthz` 或页面可开）。无 URL 则先加网关，不算 C1 用户侧完成 |
| C2 | 金丝雀调权 | shop-api · `canary` | `multi_slot` slot_a/b · 自有 lane | 至少两步 `promote_weight`；`/version` 分布变化；TrafficOp 账本 |
| C3 | 蓝绿容量 + 切流 | order · `blue_green` | 成对 blue/green | **容量轴**：对侧 `deploy.roll` +N → `ack_verify` → 主槽 -N（demo 副本可 2，+1/-1）；**流量轴**：`switch_traffic` 后 `is_active` 翻转 |
| C4 | 灰度白名单 | payment · `gray` | `multi_slot` + 会话级灰度槽 | `apply_whitelist`；白名单命中灰度槽 |
| C5 | Header 染色 | inventory · `gray` | 同 gray；`X-Demo-Lane` | 带 Header 进灰度，稳定槽不染 |
| C6 | 全链路入口 | gateway + inventory · Program `full_link` | 二者 `gray` + **同一 lane** | 入口染色；成员恰好这 2 个；异形态不得塞入 |
| C7 | VM 逐台 | worker | 见 §6.5 | **本期降级**：现网 worker 为 k8s `single` 时 **不算 sequential 通过**；走 C1 同类直发并在报告声明「逐台未覆盖」。补 VM 单元后才勾 C7 |
| C8 | 发版单意图 | 整单 7 成员 | path：test（必选） | Create（预填）→ Start → 绑制品 → 去发布（基线可自动） |
| C9 | 制品门槛 | 任选 1 服务（建议 payment 或 shop-api） | 与环境 `on_fail` 一致 | **C9a**：test 维持 `warn`，绑一份 Eval 未过的制品 → 可 open 且 GateSnapshot 有警告。**C9b**：同一制品 + 将该环境临时 `on_fail=block`（或空间 overlay 加严到必挂）→ open **400** `gate_block`；验完恢复。禁止只测全绿。不合格制品：用已有扫描不通过的旧 digest，**不**新造失败引擎 |
| C10 | SoD 准入 | payment 主路径 | `require_approval=true` 的环境（优先独立 `prod`/`pre`；若无则 **demo 窗口**给 test 打开，验完关） | AI Key `request-admission`；**PAT 调 admit**（不必人点 Web）；同一把 API Key / 历史 Token 批应失败 |
| C11 | 通用执行审批 | 叠加 C2 第一次 `promote_weight`（会话 action） | — | **会话 action 202** → **PAT** `POST /execution_approval/{id}/approve` → AI Key 带 `X-Execution-Approval` 重放。禁止只测 Traffic 直调；禁止用历史 API Token 当 B |
| C12 | 热修 | shop-web 另开一单 `path_profile=hotfix` | 同 C1 档案 | suggest-path 站数 &lt; standard；原因必填；不豁免质量 block |
| C13 | 按基线回滚 | 短单：shop-web（直发）+ shop-api 或 order（切流） | 成员有非空 `baseline_service_deploy_id` | **发布系统必过**。C13a–f 全过才算回滚闭环；只调通 `RollbackMember` 不够。流程见 §6.3.2 |
| C14 | 配置发布 | shop-web 短单 `change_kind=config_only` | 人已在单元「应用配置」发布过一版（`config_release_no`） | AI **不**调 deploy_config 写；发版单 bind 该配置号 + 会话 `deploy.config_only`。无已发布配置则记环境缺口 |
| C15 | soak | 发版单 test 阶段 `min_soak_minutes≥1` | — | 未到时 `advance(mark_passed)` 400；到时可通过 |
| C16 | retreat | C1 或 C14 后打回 | — | 阶段回到 ready；执行面清空策略符合 apprelease |
| C17 | 重开 / busy | 同阶段二次 open | — | 默认 409；一次 `force=true` 成功并审计 |
| C18 | 会话失败/取消 | 任一会话 | — | fail 或 cancel；阶段按 C4 回写；**打开对应单元「这次发布」= 失败，且原因非空** |
| C20 | CD 交卷 | C1 成功面 + C18 失败面 | — | 人不进日志/终端也能回答成败。成功面：**有流量服务须点开 `access.url`**（worker 豁免）。失败面原因非空。无入口时主 CTA 是「去添加网关」，不是「去看日志」 |

**明确不验（报告写非目标，不算缺口）**

| ID | 能力 | 原因 |
|----|------|------|
| N1 | breakglass 单元页直发 | 逃生门，不是 demo 主叙事 |
| N2 | 封网 / 变更窗口 | 平台 deploy_control |
| N3 | OA Webhook 准入 | 可用；AI 剧本不走 secret 旁路 |
| N4 | 飞书 LIVE | stub 已有则可选；不阻塞矩阵 |
| N5 | 看日志 / 登录终端 / 实例运维 execute | **维护阶段**，发布成功后用户可走现网 Tab；本方案不设计、不验收 |

### 6.3 推荐发版编排

```text
ApplicationRelease demo-shop vX    path_profile=standard
  path: test →（C10/C12 另单或第二站 prod）
  change_kind=code（C14 另开 config_only 短单）
  members:
    shop-web     → open-execution single → Session direct          (C1)
    shop-api     → Session canary                                 (C2, C11)
    order        → Session blue_green                             (C3, C13)
    payment      → Session gray + 准入票                         (C4, C10)
    inventory    → 不单独再开 gray Session：并入 Program
    gateway       → open-execution full_link
                   Program 成员 = gateway + inventory
                   session_type = gray
                   lane = demo-gateway-test-full-link            (C5+C6)
    worker       → Session direct（C7 降级声明）
```

C12 / C13 / C14 / C15–C18 允许 **附加短单或同一单上的额外动作**，不必塞进第一次 happy path。回滚不要拿已关成功的 T5 全量单硬做。

#### 6.3.1 本张单的 `open-execution` 载荷（test 阶段）

每服务一次 `single`，全链路另一次。人 **不填** session_type / lane UUID；API 可省略，由档案推断。AI 为排障可显式传入，但必须与 `intended_session_type` 一致。

| 调用 | execution_mode | 人怎么点 | 档案推断 |
|------|----------------|----------|----------|
| shop-web | `single` | 行上「去发布」 | `direct` |
| shop-api | `single` | 同上 | `canary`（V1 钉死） |
| order | `single` | 同上 | `blue_green` |
| payment | `single` | 同上 | `gray` |
| worker | `single` | 同上 | `direct` |
| gateway+inventory | `full_link` | 阶段「与同泳道一起发」 | `gray` + lane `demo-gateway-test-full-link` |

会话内动作一律 `POST /release_session/{id}/action`（不要先走 Traffic 直调，除非排障）。切流三类等 202。

读会话：用详情里的 `available_actions` 再调，不硬猜下一步。

#### 6.3.2 回滚：三件不同的用户任务（禁止混成一个勾）

C13 验收记录（本页后文）仍以当时实现为准，**不改写勾选**。  
**产品 IA（切片 9，已落地）** 以 [DEPLOY_UNIT_ROLLBACK.md](./DEPLOY_UNIT_ROLLBACK.md) 为准：单单元换版本主入口是单元独立页；发版单补救只编排多服务，并按 Diff 分叉（有 Diff 调同一命令，无 Diff 只恢复切流）。会话未办结禁止补救/单元回滚。

当时实现与 C13 流程：权威 [apprelease DESIGN §4.8](../server/mdeploy/apprelease/DESIGN.md)。主入口曾是 **发版单详情** 补救区；单元页 `POST /service_deploy/rollback` 是旧执行器。

| 用户任务 | 人怎么说 | 主入口 | 会不会把线上退回发版前 | 验收 |
|----------|----------|--------|-------------------------|------|
| 打回阶段 | 「这站先不做了」 | 阶段「打回」`retreat` | **否**。只清本阶段执行面，workload / APISIX 不动 | C16 |
| 会话内缩回 | 「金丝雀先收回 / 切回旧槽」 | 同一 Session 工作台（`promote_weight`→0、`switch_traffic` 回旧槽） | 流量回到 **本会话开始前的槽**；制品可能仍在新槽 | C2/C3 反向动作，**不算** C13 |
| 按基线回滚 | 「把这环境已发的服务退回发版前」 | 阶段「补救回滚」→ 成员行「回滚」 | **是**：制品（及基线里的配置号）回到 `stage.baseline` | **C13** |

默认 `remediation_mode=manual`（逐服务、要人点）。`auto_batch` 须空间显式打开且成员均为 low/medium；demo **不强制跑通批量成功**，但必须能看到拒绝原因（C13g）。

**禁止**：一键全员无确认；把 retreat 写成「已经回滚」；用「部署记录 200」代替用户侧版本回到基线。

**C13 怎么算过**

| ID | 观测 | 怎么算过 |
|----|------|----------|
| C13a | 基线 | 开补救前阶段有 `baseline.captured_at`。无基线：阶段「补救回滚」disabled + 原因（「请先采集基线」）。成员 `baseline_service_deploy_id` 空：该行「回滚」disabled + 原因，禁止只靠点出 400 |
| C13b | 正向占用 | 阶段 `releasing`（会话未办结）创建补救 **400**；文案人能懂（先办结会话或打回）。不得并行两套执行面 |
| C13c | 直发回滚 | 短单只发 shop-web → 办结 → 补救 → 回滚该成员。新 ServiceDeploy `rollback_from_deploy_id` = 基线 id；制品 digest/tag 与基线一致；单元「这次发布」成功；**`GET access.url /healthz`（或页面）仍通，且版本是基线不是刚发的新版** |
| C13d | 切流回滚 | 至少 canary 或蓝绿一次。用户侧入口须回到基线槽：shop-api `GET /version` 分布、或 order `GET /orders` 的 version。实现须在 RollbackServiceDeploy 之外 **收回流量**（`RestoreBaselineServing`：金丝雀 `promote_weight=0` / 蓝绿切回基线槽）。APISIX 权重仍停在新槽 → **产品缺口**，不得用部署成功或 VERSION 字符串变了过关 |
| C13e | 办结解锁 | `CompleteRemediation` → 补救 `completed`；阶段离开 `rolling_back`（落到 `failed`）；`execution_ref` 清空（可留 `remediation_id`）；**同环境可再 open-execution**，不得再被补救锁 409 |
| C13f | 关单 | `close(outcome=rolled_back)`。详情补救区 `completed`；路径/成员行不得看起来像「发版成功」。允许关单后新开一张修复单，不要在同一单上假装没回滚过 |
| C13g | auto_batch 门 | 空间未开或含 high/critical：弹窗该项 disabled + 原因；API `mode=auto_batch` **400**。本 demo 不把批量成功当必过 |

**C13 动作序（短单，不要复用已 `success` 关单的 T5）**

```text
1. 创建短单（建议 2 成员：shop-web + shop-api）→ start → bind → 基线非空
2. 只开 shop-web：direct 办结（C13c 前置）
3. 此时阶段仍 releasing（还有成员未开）→ 创建补救须 400（C13b）
4. 再开 shop-api canary，至少 promote 一步并让 /version 能区分两槽；会话办结（或先 complete 再补救）
5. POST .../remediation { mode: manual }
6. 空基线成员点回滚：UI 须挡；API 400
7. 回滚 shop-web → sync 部署成功 → 打开 URL 核对基线版本（C13c）
8. 回滚 shop-api → 再打 /version（C13d）；权重/active 槽若没回去，记产品缺口，不要改权重假装过关
9. CompleteRemediation → 阶段 failed、锁解开（C13e）
10. close(outcome=rolled_back)（C13f）
11. 可选：auto_batch 一次拒绝（C13g）
```

切流三类若 202：与正向相同，PAT 批 + `X-Execution-Approval` 重放。补救成员「回滚」走内部 `RestoreBaselineServing`（不 202、不开新会话）+ `RollbackServiceDeploy`；验收仍要看 **线上版本与入口权重**，不是只看补救成员 status。

**2026-09-14 短单 `02254931`**：当时实现只有制品回滚，C13d 记产品缺口。同日已按 §4.8.4 补切流收回与交卷面。**复测短单 `26742045`** 见 §6.9。

### 6.4 环境、设施、身份

| 前置 | 最低要求 |
|------|---------|
| 空间 | **沿用现网 demo-shop 所在空间**（公共 `default`）。不另克隆空间（制品/CI 会断） |
| 环境 | **test 必有**；现网若只有 **dev** 上的 `single` 单元：**保留 dev 不动**，V1 在 test 按 §6.5 新建。C10 需要 `require_approval=true`：有 prod/pre 用它们；否则 demo 窗口给 test 打开，验完恢复并记验收记录 |
| 设施 | 金丝雀/蓝绿/灰度可切流的网关（复用 APISIX smoke）；`traffic_binding.provider` 与 lane 一致 |
| 制品 | 七服务在目标环境有可部署 digest；C9b 另备 **已知不合格** 制品或临时加严 overlay |
| 观测 | 各服务 `GET /version`；切流后可对入口打带/不带 `X-Demo-Lane` 的请求 |
| 人类 / 验证 | **申请人 A** = AI Key（创建发版/开执行）。**审批者 B** = 超管 **PAT**（Cursor 直调 admit / execution approve，产品负责人不必点待办）。禁止用同一 Key 或历史 `api_token` 当 B |
| AI L0 | 现网只读 Key，V2；**不要**升档这把 Key |
| AI Ld | **独立 SA** `ai_debug`；本机 toml debug=true + 超管绑定；禁止与 L3 绑在同一 SA |
| AI L3 | **另一 SA** `ai_ops`；Key scopes = 该包全部（证明 OpenAPI 闸，而不是靠 scopes 藏拓扑写）；Debug **关** |
| Worker 逐台 | 无 VM → C7 降级，不造假 sequential |

### 6.5 V1 部署单元字段表（test）

在 **test** 按表新建或改现网 `single`。`lane_id` 用约定名；冲突则后缀。`capacity_class=standard`，`platform=k8s`（C7 除外）。成对单元 **同一 lane、同一 traffic_binding**。

| 服务 | 单元数 | `release_shape` | `intended_session_type` | `slot_role` | `lane_id` | 流量 | 备注 |
|------|--------|-----------------|--------------------------|-------------|-----------|------|------|
| demo-shop-web | 1 | `single` | （空→direct） | （空/默认） | 无 | **切流可不绑**；**访问必须有**：Exposure.external_url 或环境网关 `dataplane_url` + path（C20） | C1 / C12 / C14 |
| demo-shop-api | 2 | `multi_slot` | **canary** | `stable`（主版本池）+ `canary`（验证槽） | `demo-shop-api-test-serving` | APISIX | 向导选「金丝雀」 |
| demo-order | 2 | `blue_green` | （空→blue_green） | blue + green | `demo-order-test-serving` | APISIX 离散切槽 | 向导成对创建 |
| demo-payment | 2 | `multi_slot` | **slot_rollout** | slot_a + slot_b（对等） | `demo-payment-test-serving` | APISIX | 向导选「灰度滚动」 |
| demo-inventory | 2 | `multi_slot` | **slot_rollout** | slot_a + slot_b（对等） | **`demo-gateway-test-full-link`** | Header `X-Demo-Lane` | 与 gateway 同 lane |
| demo-gateway | 2 | `multi_slot` | **slot_rollout** | slot_a + slot_b（对等） | **同上** | 入口 | 「与同泳道一起发」入口 |
| demo-worker | 1 | `single` | （空→direct） | — | 无 | 无切流 | C7 降级 |

`open-execution` 前 Hub 与 API 均应能指出：缺对侧槽、lane 不完整、缺制品、admission 未过。

副本：蓝绿/金丝雀各槽 **≥1**，C3 演示 +N/-N 用 2 即可，不追求生产 20。

#### 6.5.1 流量与染色（test）

| 项 | 约定 |
|----|------|
| Provider | 需切流的 lane：`apisix`；`gateway_facility_ref` 指向该环境 **已有** 网关设施（复用 APISIX smoke）。未绑定则 `traffic_unbound`，不准发 |
| `backend_ref` | 各槽 `host:port`（或集群内 service）；空则切流失败，不算「只记账通过」 |
| C5 Header | inventory + gateway 的 `traffic_binding.policy.headers`：`X-Demo-Lane=demo`（值固定，与 examples 约定一致） |
| C4 白名单 | payment `apply_whitelist`：`headers.X-Demo-Lane=gray` **或** `uids=["demo-gray-user"]`（与 traffic catalog 的 gray_uid_header 一致）。验收请求带该 Header/UID 进灰度槽，不带则稳定槽 |
| 观测 | `GET /traffic/observe?lane_id=` + 服务 `GET /version`；Program 入口再打带/不带 Header 的请求 |

V1 **人**改单元。Debug 仅在 Hub 仍红且运维授权时补拓扑，**不是** V1 主路径。

### 6.6 验证角色与顺序

| 阶段 | 谁 | 做什么 | 停手条件 |
|------|-----|--------|----------|
| V0 | 人 | 批准本文 | 未批不改、不发 |
| V1 | 人·运维 | §6.5 改单元；Hub 能显示阻塞；交付策略 / 环境审批 | shape 不对齐则不准发 |
| V2 | AI L0 | capabilities / search_openapi / 列发版与单元 | 写接口 `granted` 符合 §4.1 |
| V3 | 人 | 先 C1 闭环 | 失败则修产品，不让 AI 盲走 |
| V4 | AI Ld | 配置开 + 超管绑角色；C1–C6、C8–C18、C20（C7 按降级；N5 不验） | `debug_surface=true`；硬禁 403；202/SoD 按 §4.4 |
| V5 | AI L3（Debug **关**） | 仅白名单 ∩ scopes | 拓扑写 `not_open_to_api_key`；无 cmdb 注入仍能列可见环境（B′） |
| V6 | 运维 | 去掉 debug，重启 | 残留 `ai_debug` 不再越门；catalog 无 Ld |

### 6.7 AI 操作剧本（V4）

每步：`search_openapi` 看门禁 → `call_openapi`。

1. 确认 `agent_debug_enabled` 与 `debug_surface`。  
2. `visible-environments` + `cd-readiness`，核对 §6.5；有 blocker **停**。  
3. 创建发版单（7 成员）→ start → bind → capture-baseline。  
4. 按 §6.3 分别 open-execution（single vs full_link）。  
5. 会话内按 mdeploy §4.3 动作序（C2/C3/C4 下表）。  
6. 202：停；PAT `approve`；AI Key 带 `X-Execution-Approval` 重放。  
7. C10：`request-admission`；**不要**用 AI Key 调 admit；换 PAT 调 admit。  
8. complete → advance（注意 C15 soak）→ close。  
9. 抽 C13（按 §6.3.2 动作序，**独立短单**）、C16、C17、C18 各一次。  
10. 输出对照表：能力 ID × 通过 / 产品缺口 / 环境缺口。

**C2 动作序**：`canary` 验证槽 `deploy.roll` → `promote_weight`（≥2 步）→ `ack_verify` → `stable` 主版本池升版 → 缩 `canary` → complete。  
**C3 动作序**：对侧 +N → `ack_verify` → 主槽 -N（可一轮）→ `switch_traffic` → complete。  
**C4 动作序**：会话创建出灰度槽 → 灰度槽 roll → `apply_whitelist` → `ack_verify` → 空闲标准槽 roll → `switch_traffic` → 缩旧 → complete。  
**C13 动作序**：见 §6.3.2。与 C2「promote 到 0」不是同一件事。

### 6.8 覆盖完整性（防漏）

结束时打勾；未勾须写 **产品缺口 vs demo 环境缺口 vs 非目标**。禁止用「AI 没权」搪塞 V4（除硬禁与等人批）。

- [x] `session_type`：direct（C1）/ canary（C2）/ blue_green（C3）/ gray（C4）；sequential → 见 §6.9  
- [x] Program `full_link`（gateway+inventory / gray）— C6  
- [x] TrafficOp：`promote_weight`（C2）+ `switch_traffic`（C3）+ `apply_whitelist`（C4/C5）已落地 APISIX  
- [x] 容量轴：C3 green `replicas` 2→3（`deploy.roll`）+ blue 2→1  
- [x] `ack_verify`  
- [x] ApplicationRelease：standard + hotfix 各 ≥1  
- [x] `config_only` 短单 — C14  
- [x] 准入 Ticket + SoD（禁自批）  
- [x] 通用执行审批 202 + Header 重放  
- [x] soak + retreat + busy/force  
- [x] C13a 无基线 400；C13b `releasing` 400；C13c 直发 RollbackMember + URL；C13e 办结离 `rolling_back`；C13f `close(rolled_back)`；C13g auto_batch 拒绝  
- [x] C13d 切流回滚（复测 `26742045`：RestoreBaselineServing 后 APISIX `18081:100 / 18082:0`；`02254931` 当时权重不收回，不改写）
- [x] 回滚后单元「这次发布」为 `rolled_back` 并指向回滚部署（`26742045`：web `f93f1730` / api `848126ae`）
- [x] 质量门 warn 与 block 各至少一次  
- [x] 会话 fail 或 cancel 一次  
- [x] 部署单元「这次发布」成功一次、失败一次（失败原因可见，不靠翻日志）  
- [x] 对外服务能从单元点开 URL（或先加网关后再开）；worker 无 URL 仍算成功  
- [x] 关单/会话/回滚下一步（§5.3）：横幅分叉、创建进详情、Hub 未配置可点  
- [x] V5：L3 不能改 DeployUnit；能列可见环境  
- [x] V6：关 Debug 后越门消失  

上表勾选是 **V4 分票 + T5 关单** 的合计，不是「`8b2a37ec` 一张单把每个观测点都重打了一遍」。全量单自己覆盖：7/7 办结、四种 `session_type` + Program、C11 切流审批。**未在该单按 §6.7 动作序复测**的：C2 缩 slot_b、C3 +N/-N、C4 缩旧、C4/C5/C6 Header 染色（办结后路由 `plugins`/`vars` 已空）、C9b catalog 前缀、C15（该单 `min_soak_minutes=0`）。容量轴证据仍是 V4 短单 `cc6d5714`。

### 6.9 验收记录（V 阶段产出）

每条能力一行，禁止只写「OK」：

| 列 | 内容 |
|----|------|
| ID | C1–C18 / C20 / N1–N5 |
| 结果 | 通过 / 产品缺口 / 环境缺口 / 非目标 |
| 证据 | 发版单 id、session/program id、TrafficOp id、HTTP 状态（含 202） |
| 备注 | 例如 C7 降级、test 曾打开 require_approval 已恢复 |

产品缺口 → **停落地宣传、回写本文或修实现**。环境缺口 → 记 V1 债，不改设计决策。

**V4 记录（2026-09-13，身份 `sa.default.agent-cursor` / Debug；短单矩阵，不是 T5 全量关单）**

| ID | 结果 | 证据 | 备注 |
|----|------|------|------|
| C1 | 通过 | 发版单 `d31bb3f1`；session `1095a1aa`；ServiceDeploy `bfe113b7` success；`http://127.0.0.1:9080/healthz` 200 | 人侧 C1 已先闭环；AI 再走同一 shop-web。URL 靠 port-forward |
| C2 | 通过 | session `ee81b09d-40c7-4bd4-8988-499ea93c58c2` complete；TrafficOp `f5a7db1e` 20% / `5a3dabb3` 50% / 再 0% `executed=true`；`http://127.0.0.1:9080/version` 50 次 `v1.0.0:26` / `v1.1.0-canary:24` | slot 镜像需 host `docker load`；APISIX 后端 `host.docker.internal:18081/18082`（kubectl pf `--address 0.0.0.0`）；slot_b `VERSION=v1.1.0-canary` 便于观察 |
| C3 | 通过 | session `cc6d5714-8277-43fe-95e7-3999d6852c17` complete；green +N=3 / blue -N=1；`switch_traffic` `approval_id=5` replay 200 `blue -> green`；`GET http://127.0.0.1:9080/orders` → `v1.1.0-green` | 开执行曾被 C12 hotfix 阶段 `rolling_back` 锁（补救已 completed 但阶段未同步）；关单 `349eda29` `outcome=rolled_back` 后解开 |
| C4 | 通过 | session `754000e1-65aa-4a0e-a237-8c2ed9e5bd32` complete；灰度槽 `e46049a8`；`apply_whitelist` 票 6 `X-Demo-Lane=gray`；`POST /payments` 无头 `v1.0.0`、带头 `v1.1.0-gray`；`switch_traffic` 票 7 → slot_b `v1.1.0-slotb` | CI 镜像缺 `meta.py` 且 Py3.9 不认 `str \| None`；已改 examples；本地 `python-ci-fix` |
| C5 | 通过 | session `5cd3d3ad-53bb-4d0d-b31e-df9112eaeee0` complete；灰度槽 `5c9e9232` 完成时释放；`apply_whitelist` 票 8 `X-Demo-Lane=demo`；`GET /stock/sku-tee` 无头 `v1.0.0`、带头 `v1.1.0-gray`；`switch_traffic` 票 9 → slot_b | 与 gateway 同 lane；inventory 单独 `gateway_ref=demo-inventory-test-serving` 以免占 C6 入口 route id |
| C6 | 通过 | Program `405dbcb4-39a0-47d2-9dee-586488405d94` completed（当时 `force=true`）；成员 gateway session `ce40fa26` + inventory `e8ccf621`；票 10 `apply_whitelist` `X-Demo-Lane=demo`；`GET /routes` 无头 `v1.0.0`、带头 `v1.1.0-gray`、其它头仍稳定槽 | 成员恰好 2。Header 染色 ≠ `x-release-tag`；会话已 complete 后当时只能 force。现：办结在会话终态不再卡 tag；入口仍进行时 complete 自动注入。Program 按成员 binding 传 `ArtifactId`（已随 V6 重启） |
| C7 | 环境缺口 | worker 单元 `814eca14` k8s `single` | 按 Q3 降级，不算 sequential |
| C8 | 通过 | 短单 `d31bb3f1` 7 成员 start + auto_latest bind + baseline；**T5 实单** `8b2a37ec` 7/7 会话办结后 `completed` `success` | 两张都是 path 仅 test。`d31bb3f1` 后来被 force 冲过绑定，**不能**当 7 服务关单。`c863885e` 只开了 shop-web，不算 T5 |
| C9a | 通过 | GateSnapshot `on_fail=warn` `blocked=false`，summary 含覆盖率/高危 | 可 open |
| C9b | 通过 | PUT `quality-env-settings` `on_fail=block` → open-execution **400**；已恢复 `warn` | 当时响应文案 `quality gate blocked`；catalog 前缀 `gate_block:` 已随 V6 重启生效，未再复测 |
| C10 | 通过 | 发版单 `4b443f86`；ticket `9239ea1a`；AI admit **403 SoD**；PAT admit → `passed` | test 曾 `require_approval=true`，已恢复 `false` |
| C11 | 通过 | 首次契约：`approval_id=1` + PAT + Header 重放（当时 APISIX 未起 500）。C2 再走 `approval_id=2/3/4` 重放均 **200 executed** | 切流落地见 C2 |
| C12 | 通过 | 发版单 `349eda29` `hotfix` `incident_ref=INC-V4-C12`；session `e91376fc` complete | suggest-path 站数短于 standard |
| C13 | 通过 | 复测短单 `26742045`（完整表见下）。旧短单 `02254931` 当时 C13d 产品缺口，不改写 | V4 旧证 `edff2bab` 只证明 RollbackMember 能出部署；`02254931` 当时 Completeremediation 未离 `rolling_back`，已修 |
| C14 | 通过 | 短单 `4b7dafdd` `config_only`；session `5a08b525`；ServiceDeploy `207cb0ce` success；配置发布号 **1**（PAT 发布块 `fa8e30a3`）；Pod env `DEMO_C14_MARK=c14-shop-web-1` | AI 未写 deploy_config。人 PAT 发布组合号后 AI bind + `deploy.config_only`。原生 k8s 注入 ExtraEnv（此前硬拒 config-only） |
| C15 | 通过 | 未到 soak：`advance(mark_passed)` 400；满 1min 后 stage=`passed` | |
| C16 | 通过 | `d31bb3f1` test 阶段 retreat → `ready` | |
| C17 | 通过 | 二次 open 409；`force=true` → shop-api canary `ee81b09d` | |
| C18 | 通过 | worker session `4d17770a` fail；单元 `814eca14` `last_release.outcome=failed` 原因非空 | |
| C20 | 通过 | 成功面 URL 200；失败面 C18 原因可见 | worker 豁免 URL。T5 关单后复打：shop-web `access.url=http://127.0.0.1:9080/` `GET /healthz` 200；`/version` 200；`/orders` 200。`POST /payments`、`GET /routes` 经 APISIX 超时（直打槽位 201/200）；inventory `slot_a` 现 0/0 → `GET /stock*` 502 |
| 关单收尾 | 通过（T5） | **`8b2a37ec` → `completed` `success`（7/7 `session_status=completed`）**；V4 短单 `d31bb3f1` / `4b7dafdd` 亦 `success`；C10 `4b443f86` → `aborted` | **废证**：`c863885e` 只发了 shop-web 就被标 success，不能当 T5。C10 只验 SoD 准入，未再开执行 |
| N1–N5 | 非目标 | — | 不验 |

**T5 全量单（2026-09-14，`8b2a37ec-694f-4fab-91d7-1d5d3b9f2dba`「演示商城 全量发版 2026-09-14」）**

应用 `9d3b945b` 演示商城；path 仅 test `10f9599f`（`require_approval=false`）；`path_profile=standard`；`change_kind=code`；`min_soak_minutes=0`。阶段 `passed` → 单 `completed` / `success`。Program `1f016d73` 随末成员办结。C11：本单 `promote_weight` / `switch_traffic` / `apply_whitelist` 均 PAT 批后 `X-Execution-Approval` 重放。

| 服务 | session | 类型 | 本单实际动作 | 关单后观测（2026-09-14 复打） |
|------|---------|------|--------------|------------------------------|
| shop-web | `20952a92` | direct | 等同 C1 | `GET http://127.0.0.1:9080/healthz` 200 |
| shop-api | `d8bbf485` | canary | promote 20→50；**未缩 slot_b** | 仍 50/50；`/version` 50 次 `v1.0.0:26` / `v1.1.0-canary:24` |
| order | `c21fd779` | blue_green | roll blue + switch → blue；**未做 +N/-N** | `GET /orders` → `v1.0.0`（active=blue `18083`；green `v1.1.0-green` 权重 0） |
| payment | `03c04b1f` | gray | 绑定 `python-ci` 曾 crash，槽上 `python-ci-fix`；**未缩旧** | 直打 slot_a `POST /payments` 201 `v1.0.0`；经 APISIX 超时。Header 插件已空 |
| inventory | `01091ac5` | gray + Program | 同 Program `1f016d73` | `slot_a` Deployment 0/0，APISIX 仍指 `18088:100` → `GET /stock*` 502 |
| gateway | `f9ba6d19` | gray + Program | 同 Program，lane `demo-gateway-test-full-link` | 直打 slot_a `GET /routes` 200 `v1.0.0`；经 APISIX 超时。Header 插件已空 |
| worker | `53f4164b` | direct | ServiceDeploy `b1653e82` success | C7 仍 k8s `single`；无 URL（豁免） |

**本单明确未复测（证据留在 V4 短单）**：C2 缩旧、C3 容量轴（`cc6d5714`）、C4 缩旧与带头/不带头 `POST /payments`、C5 `GET /stock` 染色、C6 `GET /routes` 染色、C9b `gate_block:` 前缀、C12–C18、C15 soak。不要把 V4 短单的 HTTP 分布写进这张单的「已在本单验证」。

**C13 回滚短单（2026-09-14，`02254931-f7e5-40ef-a7ea-23c302089338`「C13 回滚流程验证」）**

成员仅 shop-web + shop-api；path 仅 test；`min_soak_minutes=0`。正向：web session `9e02892a` direct 办结（部署 `f195282a`）；api session `6e780653` canary 只 roll slot_b 即办结（未再 promote）。补救 `11e61ff5` `manual` → 关单 `completed` / **`rolled_back`**。阶段 `failed`，`execution_ref` 已空。

| ID | 结果 | 证据 | 备注 |
|----|------|------|------|
| C13a | 通过（API） | 未采基线：`POST .../remediation` **400** `has no baseline; capture baseline first` | 当时成员行「回滚」未对空基线 disabled。**现网**补救行已 `remMemberBlockReason`（无基线 / 已回滚） |
| C13b | 通过 | shop-web 会话进行中：创建补救 **400** `is releasing; retreat or complete Session/Program before remediation` | 文案英文；人能懂 |
| C13c | 部分通过 | 回滚部署 `cf0567f6` `rollback_from=bf9823f0`（基线）success；digest/tag 与基线一致；`GET http://127.0.0.1:9080/healthz` 200 | 短单绑同一 `node-ci`，URL 看不出「新版→旧版」。单元 `last_release` 仍是正向会话 `9e02892a`「已办结」，**不是**回滚部署 |
| C13d | **产品缺口** | 补救前 APISIX `18081:50 / 18082:50`，`/version` 20 次 `v1.0.0:8` / `v1.1.0-canary:12`。回滚 slot_b 部署 `1b932bcf` `rollback_from=9492dbad` success 后 **权重仍 50/50**；`/version` 20 次全 `v1.0.0`（slot_b 的 VERSION 被制品滚回去了，不是切回流） | 实现只 `RollbackServiceDeploy`，未按 §4.8.4 开会话把流量收回稳定槽。禁止用「版本字符串变了」当切流回滚通过 |
| C13e | 通过 | `CompleteRemediation` → 补救 `completed`；阶段 `rolling_back` → `failed`；`execution_ref` 清空 | 与 V4 修 Completeremediation 后行为一致 |
| C13f | 通过 | `POST /close` `outcome=rolled_back` → 单 `completed` | 详情 `member_executions` 仍显示两会话 `completed`（正向办结），关单结果才是「已回滚」。人容易看成「都发完了」 |
| C13g | 通过 | 基线已有：`mode=auto_batch` **400** `auto_batch remediation is disabled; enable allow_auto_batch_remediation in space release policy first` | 弹窗 auto_batch 已 disabled + 原因 |

**C13 结论（短单 `02254931`）**：当时发版单补救 **能把制品按基线再部署一遍并关成已回滚**，但不能当作切流形态的流量回滚；交卷面仍指向正向会话。

**C13 复测短单（2026-09-14，`26742045-0f64-449b-94bb-f00b8e478638`「C13 回滚复测 2026-09-14」）**

成员 shop-web + shop-api；path 仅 test；`min_soak_minutes=0`。正向：web session `70bbee11` direct 办结（部署 `d3dcd58f`）；api session `a90938ea` canary roll slot_b + PAT 重放 `promote_weight=20`（TrafficOp `8619e0ff` `executed=true`）。补救前 APISIX `18081:80 / 18082:20`。补救 `e73ca729` `manual` → 关单 `completed` / **`rolled_back`**。阶段 `failed`，`execution_ref` 已空。

| ID | 结果 | 证据 | 备注 |
|----|------|------|------|
| C13a | 通过 | 未采基线：`POST .../remediation` **400** `has no baseline; capture baseline first` | 补救成员行空基线 / 已回滚 disabled + 原因（`remMemberBlockReason`） |
| C13b | 通过 | shop-web 会话进行中：创建补救 **400** `is releasing; retreat or complete Session/Program before remediation` | 文案英文；人能懂 |
| C13c | 通过（局限） | 回滚部署 `f93f1730` `rollback_from=cf0567f6`（基线）success；digest/tag 与基线一致；`GET http://127.0.0.1:9080/healthz` 200 | 短单绑同一 `node-ci`，URL 看不出「新版→旧版」。单元 `last_release.outcome=rolled_back` 指向 `f93f1730` |
| C13d | **通过** | 补救前回滚前 APISIX `18081:80 / 18082:20`。成员回滚后 **`18081:100 / 18082:0`**（slot_a 100%）。内部 `RestoreBaselineServing` 未 202 | **不得**用 `/version` 分布过关：两槽同为 `node-ci`/`v1.0.0`，20 次全 `v1.0.0`。过关依据是权重回到稳定槽，不是 VERSION 字符串 |
| C13e | 通过 | `CompleteRemediation` → 补救 `completed`；阶段 `failed`；`execution_ref` 清空 | 关单前未再开同环境新执行；锁已空。`member_executions` overlay「已按基线回滚」 |
| C13f | 通过 | `POST /close` `outcome=rolled_back` → 单 `completed` | 详情补救 `e73ca729` `completed` |
| C13g | 通过 | 基线已有：`mode=auto_batch` **400** `auto_batch remediation is disabled; enable allow_auto_batch_remediation in space release policy first` | 与旧单一致 |

**C13 结论（复测 `26742045`）**：manual 成员回滚先 `RestoreBaselineServing`（金丝雀 `promote_weight=0`）再 `RollbackServiceDeploy`；线上入口权重回到 slot_a；单元「这次发布」为 `rolled_back`。旧短单 `02254931` 仍保留为当时缺口证据，不改写。

**V5 / V6（2026-09-14）**

| ID | 结果 | 证据 | 备注 |
|----|------|------|------|
| V5 | 通过 | 单独 SA `sa.default.agent-l3-v5` 仅 `ai_ops`；`PUT /deploy_unit` **403** 未对 API Token 开放；`GET /application_release/visible-environments` 200 `dev/prod/test`；catalog `roles=['ai_ops']` 无 `debug_surface` | 不依赖 cmdb 注入；Key scopes 含 OpenAPI 白名单，拓扑写仍被 OpenAPI 门挡住 |
| V6 | 通过 | 本地 `[ai_agent] debug=false` 后重启；原 Ld SA 仍含 `ai_debug` 但 catalog 无 `debug_surface` / `agent_debug_enabled`；同一 `PUT /deploy_unit` **403** | 残留 `ai_debug` 不再越 OpenAPI 门 |

---

## 7. 预研去留（已按本文落地）

下列项在落地前是工作区预研；**I1–V6 后以 §4.1 / §7.1 为准**，不再当作未批准方案。

| 主题 | 结论 |
|------|------|
| 角色 `ai_debug` + catalog Ld | **保留**；必须与配置闸一致 |
| `[ai_agent] debug` 本机 | **本机可 true**；生产模板 / example **必须 false 或不出现**。V6 已关 |
| 越 OpenAPI + 忽略 scopes + cmdb 注入 | **保留**；配置关必须 inert（V6 已验） |
| 超管才能新绑 | **保留**；配置关时超管也不可新绑 |
| 批量 CD 写 OpenAPI | **已按 §4.1 / §7.1 收回** |

### 7.1 I1 OpenAPI 关单（对照 §4.1 代码）

单测：`server/mdeploy/openapi_pave_test.go`。下列 **Doc 所在 Route 不得** `OpenAPI(true)`（对人会话仍开放）。

| 域 | 已关（Key 调不到） |
|----|-------------------|
| 发版单 | 阶段 `admit` / `reject-admission`；`POST /approvals/{id}/admit\|reject` |
| Program | **直连 create** |
| ServiceDeploy | 无 session 的「创建部署记录」（单元页直发） |
| 策略写 | 空间发版策略 PUT；空间构建策略 PUT；空间质量门禁 PUT |
| 管控 | `deploy_control` **整域**（evaluate / 策略 / 窗口 / 破窗读写） |
| DeployUnit 写 | 创建 / 更新 / 删除 / 保存工作负载 / mark-released |
| Gateway 写 | 登记 / 更新 / 删除 |

仍 **开**（铺路）：发版单读与意图写（创建/start/bind/open-execution/advance…）；会话 action（切流三类 **另** `required_approval`）；Traffic 切流（已有审批）；可见环境 / cd-readiness。Webhook 决裁保持 secret，非 Key。

| 主题 | 落地 |
|------|------|
| 前端隐藏 Ld / 仅超管 | 配置关隐藏未绑定卡片 |
| MCP `call_openapi` Header | 只放行 `X-Execution-Approval` |
| visible-environments | B′ 已实现 |
| cd-readiness + blocker catalog | §4.1.3 已实现；Hub 不纯前端拼装 |
| open-execution 空 session_type | 推断或 400，禁止静默 direct |
| 会话 action 切流审批 | §4.6 已打在会话动作 |
| 开执行确认化 | §5.3：不选手填类型/UUID |
| 单元「这次发布」水合 | `last_release` + `access` |

验证身份（Ld / L3 / PAT）仅用于 demo 矩阵；不要把生产 Key 绑进本仓库。

---

## 8. 落地顺序（仅批准后）

对应 §0.1：**先契约与 Hub，再 V1 数据，再人验，最后 AI 验。**

1. **回写权威 DESIGN**（已做）：A4/Ld、AUTHZ Key 例外、mdeploy 就绪 Hub、apprelease visible-environments / cd-readiness / session_type 规则。  
2. **I1 契约**：§4.1 OpenAPI **按路由关单**列出 diff；§4.5 兼容校验；§4.6 会话切流审批；MCP headers；B′；cd-readiness + catalog 阻塞码；Describe 水合 `last_release` + `access`。单测：空 session_type 在 multi_slot 不得变 direct；Debug 关则越门 inert。  
3. **I2 Hub + 发版单 UI**：`?tab=release`；去掉对等「开会话」；开执行确认化；创建页预填；成员名非 UUID。  
4. **I3 V1 数据**：向导钉 intended_session_type；按 §6.5 铺 test。Hub 变绿再往下。  
5. **V3** 人走 C1。  
6. **V4** AI Debug 矩阵（C1–C6、C8–C18、C20）。  
7. **V5** L3 对照。  
8. **V6** 关 Debug。  

切片不可把 V4 提前到 I3 之前。

---

## 9. 已拍板

| # | 原问题 | 冻结结论 |
|---|--------|----------|
| Q1 | 环境列表 | **B′**：发版 `visible-environments` + `release:read`；不改 cmdb 路由，不把 env:read 进 L3 包 |
| Q2 | 单元/网关写对 L3 | **OpenAPI 否**；**包保留** deploy:write / gateway:manage。Debug 可调拓扑 |
| Q3 | worker 无 VM | **C7 降级**；报告声明逐台未覆盖 |
| Q4 | 全链路成员 | **gateway + inventory**，同 gray、同 lane `demo-gateway-test-full-link` |
| Q5 | 一张单 vs 七张 | **一张意图单 + 多执行面**；C12/C14 允许附加短单 |
| Q6 | 预研 OpenAPI | **以 §4.1 为白名单**；admit/拓扑/策略写/单元页直发/Program 直连 create **收回** |
| Q7 | 发版单是否选 session_type | **创建页不选；开执行也不选**。`multi_slot` 的金丝雀/灰度在 **单元向导** 钉死 `intended_session_type` |
| Q8 | 切流审批打在哪 | **会话 action 与 Traffic 直调都要**；C11 以会话动作为准 |
| Q9 | Hub 数据源 | **cd-readiness + visible-environments**；禁止前端直调 cmdb 环境列表作为唯一源 |
| Q10 | L0/Ld/L3 Key | 三把身份；Ld 与 L3 分 SA；L3 scopes 用满包 |
| Q11 | 开执行弹窗还要哪些字段 | **默认只确认**；去掉会话类型下拉与泳道 UUID；force 仅 **该成员** busy |
| Q12 | Hub「开会话」 | 降为测试直发/更多；日常唯一主 CTA「发起发布」 |
| Q13 | 本方案止于何处 | **CD 交卷**：单元上能看出这次发布成败及失败原因；**对外服务能打开访问地址**（或先加环境网关）；日志/登录/日常运维 = 维护，不在本文。维护期单元是否够用 → [DEPLOY_UNIT_MAINTENANCE.md](./DEPLOY_UNIT_MAINTENANCE.md) |
| Q14 | 验部署要不要 URL | **要**（有南北向流量的服务）。URL 来自 Exposure / 环境网关 `dataplane_url`，不新造网关产品。Worker 豁免。平台不做探活 API |
| Q15 | 审批要不要人点待办 | **产品仍要人身份**。验证用超管 **PAT** 调批票 API 即可自主闭环。截图「内部工具使用」若是历史 API Token **不能**当 B；须「创建 PAT」 |

落地时仅允许的「数据项」（不是产品决策）：test/prod 的真实 UUID、APISIX facility id、不合格制品 digest——写入验收记录，不改本文决策。

---

## 10. Checklist（开干前再勾）

- [x] 归属层与主入口已定：Debug=配置；就绪=应用 `?tab=release`；策略=交付 Hub；形态=部署单元  
- [x] 不需要新 Tab  
- [x] 硬禁、SoD、`required_approval` 未因 Debug 放松  
- [x] OpenAPI 白名单与「关」列已冻结  
- [x] B′ + **cd-readiness** + blocker catalog 已定  
- [x] `session_type` 兼容表与「禁止静默 direct」已定  
- [x] 会话切流动作与 Traffic 直调 **同样审批**  
- [x] MCP 重放 Header 已定  
- [x] Demo 矩阵含流量形态 **和** 发版单状态机；C9/C11/C14 有操作办法  
- [x] V1 字段表 + 流量/Header/白名单可执行  
- [x] C7 / N1–N5 已声明降级或非目标  
- [x] CD 止于单元「这次发布」成败 **且** 对外服务可打开 URL（或先加网关）；日志/登录不在本文  
- [x] 人是主语：开执行不选手填类型/UUID；Hub 不并列两条主路  
- [x] 创建发版字段已按「这次是否必须」收过（名称可自动、配置号下拉、soak 不进创建页）  
- [x] `multi_slot` 向导有「放量方式」一次钉死  
- [x] 界面与 API 同步改，不以 AI 能调当作体验完成  
- [x] 权威 DESIGN 回写列在 §8  
- [x] 预研去留已按 §7 批
- [x] §11 实施口径已读：I1–V6 已完成；不跳过契约用 Debug 假装形态

---

## 11. 整体评审：能否实施

对照「完整 / 补齐 / 可进实施」三条，**不**把「文档很长」当成已冻结。

### 11.1 已经齐（产品决策不必再发明）

| 层 | 结论 |
|----|------|
| IA | Debug=toml；就绪=`?tab=release`；策略=交付 Hub；形态=单元向导；交卷=单元运行面。**不新 Tab** |
| 执法 | 铺路白名单 + Debug 双闸正交；硬禁/SoD/执行审批不放；admit 关；拓扑写关 |
| 体验 | 人是主语；开执行不选手填类型/UUID；主 CTA 唯一；创建页该收的已收 |
| 交卷 | `last_release` + `access.url`；失败不第一跳日志；Worker 无 URL |
| Demo | 一张单、七服务、C7 降级、N1–N5 非目标；V0–V6 停手条件明确 |
| 预研 | §7 已写去留，批准后按白名单收回过宽 OpenAPI |

### 11.2 本轮补齐的缺口（原先会在落地时被发明）

| 缺口 | 冻结到 |
|------|--------|
| 用户验部署就是打开 URL / 加网关 | §5.4 / T12 / C1 / C20 / Q14 |
| `last_release` / `access` JSON | §5.4 水合字段 |
| shop-web「可不绑网关」与必须能访问打架 | 切流可不绑；访问必须有入口 |
| `session_type_ambiguous` 还让人在 open 时选类型 | blocker 去向导，与 §4.5 一致 |
| 网关 CTA 会不会新做一套产品 | 深链现网设施/资产中心网关 |
| 验证审批要不要人点待办 | **Q15**：超管 PAT 直调批票；历史 API Token 不能当 B |

### 11.3 落地清单（已完成，不是未拍板的产品）

I1 契约 / OpenAPI 关单 / 水合字段 / 向导 `intended_session_type` **已落地**，不要再当未做项。

**体验收口（对照 §5.3.1）已按文档落地。** 无新 Tab。C7 仍是环境缺口，不造 VM 逐台。

### 11.4 明确不要在实施里重新打开的题

- 把 Debug 做成控制台开关或空间策略
- L3 铺路写单元 / 写网关 / 自批 admit
- 为就绪或访问再拆 Tab
- 用 Debug 在 `single` 上跑金丝雀充当矩阵
- 把日志/终端做成 CD 完成条件
- 用 iframe 或直连节点冒充「经网关的访问验证」。连通测试只打本单元已发布路由
- 用历史 API Token 当审批者 B，或把 PAT 配成 MCP 的 CD 申请人

### 11.5 实施就绪判定

| 问 | 判定 |
|----|------|
| 方案是否完整？ | **产品闭环完整**（人主路径 + AI 同 API + Demo 矩阵 + 交卷含 URL） |
| 是否补齐？ | **决策层已补齐**。I1–V6 已完成。C7 环境缺口（不造逐台） |
| 能否进入实施？ | **已按 §8 做完**。§5.3.1 是复审收口，不是第二套立项 |

**已完成（对照 §8）**

1. I1：契约 + 收回过宽 OpenAPI + 水合字段 + 审批打在会话 action  
2. I2：Hub / 发版单 / 去发布确认 / 单元运行面「这次发布 + 访问地址」+ 下一步切片  
3. I3：test 档案 + 网关 dataplane  
4. V3 人 C1 → V4 矩阵 → V5 L3 → V6 关 Debug  

**仍禁止**

- 为 C7 造 VM 逐台假装过关  
- 为就绪或访问再拆 Tab  
- 用 Debug 在 `single` 上跑金丝雀充当矩阵  
- 用历史 API Token 当审批者 B  

**已冻结并完成 I1–V6。** C7 仍是环境缺口（worker 非 VM 逐台）。C14 已用 PAT 发布配置号后由 AI 走 `config_only` 闭环。§5.3 下一步与 Hub 链向导已落地，对照见 §5.3.1。
