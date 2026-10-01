# Agent 授权与可写 API（方案 F 增强）

> **状态**：**P4 主线已落地**（2026-09-10）；阶段末 Review 后已补强硬禁服务端 Enforce、ticket 脱敏/原子消费、RequiredAudit 中间件、`required_approval` OpenAPI 扩展。  
> **进行中**：无。CD 一等用户走 CD + Demo 全覆盖见 [AI_CD_FIRST_CLASS.md](../../docs/AI_CD_FIRST_CLASS.md)（I1–V6 已闭环；C7 环境缺口）。Ld / Debug / CD OpenAPI **以该文为准**；A4 / AUTHZ / mdeploy 指针已回写。  
> **上位**：[AI_INTEGRATION_DESIGN.md](../../docs/AI_INTEGRATION_DESIGN.md) §2 / §3 / §8 / §11  
> **依赖**：[AUTHZ_DESIGN.md](../mcenter/AUTHZ_DESIGN.md)（SA / API Key / scopes / `open_to_api_key`）、[AI_READER_SETUP.md](./AI_READER_SETUP.md)、[MCP.md](./mcp/MCP.md)、[API_EXECUTION_APPROVAL.md](../mcenter/API_EXECUTION_APPROVAL.md)

## 一句话

**产品主推且唯一 Agent 路径：项目智能体（空间机器身份）** — SA + API Key 开放本项目能力；默认 `ai_reader`，项目方可授权扩写（危险能力授权时醒目提醒、不代决策）。  
接入面为 **MCP / OpenAPI**，不绑定单一 IDE：Cursor、GitHub Copilot、Codex、Claude Desktop 等凡支持 MCP 或直调 HTTP 的客户端均可。  
**不做个人 Agent** — 项目侧多 SA / 多 Key / 档位已覆盖「多人、主备、异权」；个人 PAT 只保留脚本/API，**不**作为产品路径（无 `allow_personal_agent`、无并列入口）。  
平台硬禁：Secret 明文、自管 Key、刷 chat、鉴权旁路。

---

## 0. 与 AIOps 的关系（允许能力外溢，不自建 AIOps 产品）

**允许滑向「AI 用 ShipDeck 干活」**——包括项目把发布、跑批、甚至流量相关写权限授给 Agent，从而在客户侧形成 AIOps 式闭环。  
**我们不做的是第二套 AIOps 产品**：不自建 TSDB/APM、不在控制面托管「翻日志自主 RCA」运行时、不替客户运维策略拍板。

| | 我们提供 | 我们不提供 |
|--|--|--|
| 能力 | 变更 / 质量 / 发布 / 流水线等 **OpenAPI** + 身份 + 审计 | Metrics/Logs 中台、异常检测引擎 |
| 智能 | 模型在 **客户端**；Agent 自己编排 | 平台内多假设调查 Agent |
| 风险 | **授权时分级提醒**；项目方勾选即生效 | 平台替项目「禁止一切危险写」的家长决策 |
| 成功 | 授得清、提醒醒、出事能审计 | MTTR 排行榜 / 告警降噪竞赛 |

命名：对内可说「机器身份 / 用途档位」；客户侧若把 Agent 用成 AIOps 执行器——**那是项目方选择**，不是我们越界去造 AIOps。

---

## 1. 功能边界：只做项目 Agent，不做个人 Agent

### 1.1 为何不必做个人 Agent

| 个人 Agent 曾想解决的问题 | 项目 AI Agent 怎么覆盖 |
|--|--|
| 某人本机接 Cursor | 该空间 SA 下给他一把 Key |
| 主备两人同权 | **1 SA + 2 Key** |
| 不同权限的多种用法 | **多 SA、各档位** |
| 跨多个空间办事 | 各空间各自开机器身份（爆破半径可控）；不应用「一人 PAT 打穿所有空间」 |
| 审计记到「张三」 | 记到 **SA + Key** 更清晰；若强需求「代真人」→ **P5 用户委托另场**，不是 PAT 接 Agent |

行业虽有 PAT 接 IDE 的习惯，但 ShipDeck 是 **多成员交付控制面**：项目能力已经够强时，再做个人 Agent = **双入口 + 溯源滑坡**，产品收益低。

| 路径 | 态度 |
|------|------|
| **A. 项目机器身份** | **唯一 Agent 产品路径**（空间 AI Tab / IDE 接入） |
| **B. 个人 PAT → Agent** | **不做**（不设计、不引导、不闸门字段） |
| 个人 PAT 本身 | **保留**：脚本 / OpenAPI 人用；文案继续「CI/Agent 请用项目服务账号」 |
| 页内助手 | 浏览器会话（既有） |

### 1.2 产品决策（冻结）

| # | 决策 |
|---|------|
| P-1 | **唯一入口**：空间「AI / 助手」→ 项目机器身份。 |
| P-2 | **同权多人 = 多 Key**；**异权 = 多 SA**（§1.3）。 |
| P-3 | **不做个人 Agent 产品路径**；不实现 `allow_personal_agent`；MCP/文档不写个人 PAT 接 Cursor。**残留风险**：持 `enabled_api` 的用户仍可能擅自把普通 PAT 塞进 MCP——靠文案与治理，P4 **不**另做 PAT 运行时识别拦截（成本高、易误伤脚本）。 |
| P-4 | 个人页 PAT：维持「与工作空间无关 / 自动化请用服务账号」，**不**加 Agent 引导。 |
| P-5 | 「必须等于某真人」→ **P5 用户委托另场**；不在本期用 PAT 冒充。 |
| P-6 | 空间多个 AI SA 列表 + 用途档位 + 风险提醒。 |

### 1.3 两种「多」：分发 vs 分权（都常见）

| 需求 | 怎么建 | 举例 |
|------|--------|------|
| **同权、多人用** | **1 个 SA + 多把 API Key** | **主备**：值班甲 / 乙同一只读（或同一档位）机器人，各持一把 Key；一人本机丢了只吊销其 Key |
| **异权、多类机器人** | **N 个 SA（各绑不同档位/角色）+ 各自的 Key** | 只读排障 Bot、知识录入 Bot、可跑流水线的研发 Bot |

#### 同权多 Key（主备）— 一等场景

```text
SA: ai-readonly（L0，权限天花板唯一）
  ├─ Key-primary  → 主用 Cursor / 主值班本机
  └─ Key-standby  → 备用本机 / 备值班
```

| 要点 | 说明 |
|------|------|
| 权限 | **两把 Key 能力相同**（都 ⊆ 该 SA；创建时可勾选相同 scopes） |
| 为何两把 | 轮换、主备切换、互不共享明文；**不是**两套权限 |
| 事故面 | 主 Key 泄漏 → 只吊销 Key-primary；SA 与备 Key 仍可用 |
| 审计 | 可区分 `credential_id`（哪把 Key），主体仍是同一 SA |

> 产品文案可写：「同一机器人下可发多把 Key，给主备或多人；权限跟机器人走，不跟人走。」

#### 异权多 SA — 一等场景

> **很常见**：一个项目里同时存在 2～3 类机器身份。  
> **错误做法**：指望「同一 SA 上三把 Key、每把 Key 不同权限」——现网 Key 的 scopes **只能缩小到 ⊆ SA 有效权**，不能让某把 Key 比 SA 更大，也不适合把三类能力塞进一个 SA 再靠 scopes 硬拆（难管、审计糊成一团）。  
> **正确做法**：**一类机器人 = 一个 SA（一种权限天花板）**；该类下再给人发多把 Key（含主备）。

```text
空间 mobile_app
  ├─ SA: ai-readonly          档位 L0（ai_reader）
  │     ├─ Key-primary → 主用只读 Cursor
  │     └─ Key-standby → 备用只读 Cursor
  ├─ SA: ai-knowledge-writer  档位 L1（只读 + 运维知识写）
  │     └─ Key → 值班复盘 Bot
  └─ SA: ai-dev-assistant     档位 L2（研发写 / 按需含 run）
        └─ Key → 平台工程 Cursor
```

- 吊销 / 降权按 **SA 或单 Key** 粒度，互不影响。  
- 审计可区分「哪类机器人」+「哪把 Key」。  
- 开通向导按 **用途创建 SA**；每个 SA 下支持「再发一把（主备）」。  
- 审计记 SA + Key；不追求「必须等于真人 Alice」（那是 P5）。

---

## 2. 为什么要增强

| 现状（P0～P3 已闭合） | 缺口 |
|----------------------|------|
| IDE Agent = `ai_reader` + MCP 只读 Tool | 只能「看懂平台」，不能「代劳录入 / 创建 / 改配置」 |
| 页内助手写操作 = 深链 + 人确认（P3） | 人已在 Cursor 时再跳回 Web 确认，打断 Agent 闭环 |
| `search_openapi` 已暴露 `granted` | 能力发现齐了，但默认角色故意裁掉写权限 |

产品判断：**ShipDeck × AI 的结合力 ∝ 外部 Agent 能安全调用多少已开放的交付 API**。  
「安全」= 用户看得见的授权 + 吊销 + 审计回溯。**不是**平台内再养一套 AIOps 调查 Agent。

### 2.1 典型场景（授权后）

| 场景 | 示例 API / 能力 | 默认 `ai_reader` | 授权后 |
|------|-----------------|------------------|--------|
| 拉失败语境 | `context-pack` / task read | ✅ | ✅ |
| 录入事故 / 复盘知识 | `ai.knowledge:manage` | ❌ | ✅（常用） |
| 创建应用 / 服务骨架 | `flow.application:manage` | ❌ | ✅（研发助手） |
| 创建 / 调整流水线 | `flow.pipeline:manage` | ❌ | ✅ |
| 触发跑批 | `flow.pipeline:run` 等 | ❌ | ✅（需更严） |
| 创建空间 / 成员治理 | `mcenter.namespace:*` | ❌ | ⚠️ 极少授；需显式 |
| 切流量 / 发布终态写 | mdeploy 写 | ❌ 默认档位不含 | ✅ **项目方可授**；授权时高危提醒 |
| 读 Secret 明文 | `flow.secret:*` | ❌ | ❌ **平台硬禁**（非项目可选项） |

---

## 3. 身份模型（不改双身份）

继续遵守 [AI_INTEGRATION_DESIGN §2](../../docs/AI_INTEGRATION_DESIGN.md)：

```text
页内助手 ── 用户会话 Token ── 权限 ≤ 该用户
IDE / n8n / 自建 Agent ── 空间 SA + API Key ── 权限 = SA 角色 ∩ Key scopes ∩ OpenAPI 门禁
```

| 规则 | 说明 |
|------|------|
| A1 | **不**把空间 API Key 放进浏览器 / 页内助手 |
| A2 | Agent **不**走 `/assistant/chat`（模型仍在客户端；平台不代付） |
| A3 | 扩权 = **改 SA 绑定角色 / Key scopes**，不发明第二套 ACL |
| A4 | 路由级门禁不变：`RequiredPerm` + `open_to_api_key`；Key **永不旁路 RequiredPerm**。**例外**：`[ai_agent] debug=true` 且绑了 **Ld `ai_debug`**（仅系统管理员）时可越过 `open_to_api_key` 并忽略 scopes 裁剪；硬禁与 `required_approval` 仍生效。CD 铺路白名单与「关」列见 [AI_CD_FIRST_CLASS.md](../../docs/AI_CD_FIRST_CLASS.md) §4.1 / §7.1（admit / 单元写 / 网关写 / 策略 PUT / Program 直连 / 单元页直发 / deploy_control **不对 Key 开**；L3 包仍保留 `deploy:write` / `gateway:manage`）。 |

> **本期不做「用户委托 / 代真人行事」**（OAuth 设备码、权限=某用户）。标记为 **P5 候选**（§9），避免与现网 SA 模型纠缠。

---

## 4. 能力阶梯（产品概念）

对外不讲「绑哪个 RBAC 名」，讲 **用途档位**；底层仍映射到角色 + scopes。

| 档位 | 产品名 | 默认角色绑定 | 能力边界 | 开通 UX |
|------|--------|--------------|----------|---------|
| L0 | **AI 只读** | `ai_reader` | 只读语境 / Pack / MCP 读 Tool | **默认推荐**；一键开通 |
| L1 | **AI 知识写手** | `ai_knowledge_writer` | L0 + 运维知识 CRUD | 勾选；中危提醒 |
| L2 | **AI 研发助手（定义）** | `ai_dev_definer` | 研发 manage 子集，**不含 `*:run`** | 中危 Diff + 确认 |
| L2r | **AI 研发助手 + 可跑** | `ai_dev_runner` | L2 + run | **单独档**；中～高危 |
| Lt | **AI 测试助手** | `ai_tester` | 测试向只读 + 可跑批核验；**无发布/流量写** | 中危 Diff + 确认 |
| L3 | **AI 运维助手** | `ai_ops` | 发布/部署/实例/网关/流量写子集 | **高危红色确认**；项目方自担 |
| Ld | **AI Debug** | `ai_debug` | L2r ∪ L3 写包 + 运行时注入 `cmdb.*:read`；非硬禁路由 Debug 表面全开 | **须** `application.toml` `[ai_agent] debug=true`（默认关）**且**系统管理员绑定。空间策略管不到。生产保持关闭。 |
| Lx | **自定义** | 任意无硬禁空间角色组合 | ⊆ 管理员勾选 | Diff + 按风险级提醒 |

> **冻结（原开放问题 2）**：禁止「一键绑完整 `biz_dev` / `biz_test` / `biz_ops`」——人类业务角色常含 chat / Secret / 自管 SA。测试用 `ai_tester`，运维用 `ai_ops`；自定义仍可精细勾选无硬禁角色。

### 4.1 内置角色策略

| 选项 | 决策 |
|------|------|
| L1 小包 | **Ensure** `ai_knowledge_writer` |
| L2 / L2r | **不**整包 `biz_dev`；用 `ai_dev_*`；run 必须 L2r |
| Lt | **不**整包 `biz_test`；用 `ai_tester`（可 run，无发布写） |
| L3 | **不**整包 `biz_ops`；用 `ai_ops`（无 Secret / SA / 成员治理 / chat） |
| Ld | **平台 Debug**：Ensure `ai_debug`；**默认关**（`[ai_agent] debug=false`）。打开后仍仅 `admin` 可绑定；ns_admin 不能开。配置关闭时残留角色不生效（不注入、不越过 OpenAPI）。 |
| `ns_admin` / Owner 级能力 | **不提供一键档位**；仅 Lx 自定义，且凡含高危走 §5.4 |

### 4.2 与「完整所有 API」的关系

「完整」= **对 API Key 已开放的 OpenAPI 表面**（`OpenAPI(true)`），不是平台每一个内部会话路由。

```text
Agent 可见面 = { endpoint | open_to_api_key } ∩ { perm ∈ Key.scopes ⊆ SA.effective }

Debug 可见面（Ld）= { endpoint | perm 非硬禁 } ∩ { perm ∈ SA.effective ∪ cmdb.env/facility/resource:read }
```

- 未 `OpenAPI` 的人机会话接口：普通 Agent **调不到**。Ld Debug 作为平台例外可调（仍须 `RequiredPerm`，硬禁除外）。  
- 要扩大 L3 结合力：优先把「合理机器可调」的写接口补 `OpenAPI(true)` + `RequiredAudit`（发版单 / 发布会话 / 流量直调已按此开放；切流等仍 `required_approval`）。  
- 发现入口：已有 `GET /assistant/catalog` + `search_openapi`（`granted` / `grant_blocker`）；Debug 时 `credential.debug_surface=true`。

---

## 5. 平台硬禁 vs 项目可控风险（冻结）

### 5.1 平台硬禁（任何档位不得授 — 身份/密钥面）

这些不是「危不危险」的业务口味，而是 **平台完整性**；项目方也不能开：

| 禁止 | 原因 |
|------|------|
| Secret 明文读 / resolve | Key 一漏拖垮密钥面 |
| `mcenter.service_account:manage` / 自签 Key | Agent 自我扩权 |
| `/assistant/chat` | 刷平台模型额度 |
| 废除 `RequiredPerm` / 伪造主体 | 与 AUTHZ 冻结一致 |
| 跨 `primary_namespace` | SA 钉死空间 |

### 5.2 项目可控：危险 / 高危 — **只提醒，不代决策**

凡已 `OpenAPI(true)` 且落在某角色包内的写能力，**项目管理员可以授给 AI SA**。  
平台职责：在授权 UI 上按风险分级 **醒目提示**；点确认即生效。  
**不**做「默禁高危、必须另开产品开关才能授」的家长模式——边界在项目方。

| 风险级 | 典型能力（示例） | 授权 UX |
|--------|------------------|---------|
| **低** | 只读 Pack / task / 制品摘要 | 默认 L0；无额外拦 | 
| **中（危险）** | 知识写、应用/流水线定义写、非生产跑批 | Diff 列表 + 橙色提示：「Agent 将可修改本空间配置」 |
| **高（高危）** | 生产相关跑批、发布会话写、流量/切换类、删资源 | Diff 高亮 + **红色确认**：「可能导致线上变更；操作将全部审计；责任在本空间」 |

风险分级进 **后端 catalog**：优先标在 **Permission**（`agent_risk`）；Endpoint 若未标则继承其 `RequiredPerm` 的风险级。前端禁止私自维护第二份名单。

| 规则 | 说明 |
|------|------|
| R1 | 升档 / 自定义勾选时，汇总将新增的 medium/high 能力，**未确认不可提交** |
| R2 | 文案只陈述后果与审计，**不**替项目写「不建议授予」的强制结论（可给建议语气，不可挡死） |
| R3 | 授出后：写操作照常走权限；审计必记；可随时降档 / 吊销 |
| R4 | 页内 P3 与直调 API 都可走确认；标了 **`required_approval`** 的接口，任何调用方（含 Agent Key）均须 §5.5 / 通用执行审批 |

### 5.3 Secret 与「录入事故」

事故 / Runbook 走 **`ai.knowledge`**，**不等于**放开 Secret。  
凭证仍只在人类 / 既有 Secret 流程——此为 §5.1 硬禁，不是风险提醒项。

### 5.4 谁可升高危 + Key 生命周期（评审冻结）

| 规则 | 决策 |
|------|------|
| H1 | 含 **high** 风险能力的升档 / 自定义保存：须持 `mcenter.service_account:manage`（通常 ns_admin / 被授权者）。**不**限制为仅 Owner——避免单点；Owner 可通过成员治理收回 ns_admin。**例外**：Ld `ai_debug` 须平台 `[ai_agent] debug=true` **且**系统管理员新绑。 |
| H2 | **P4a 不做双人审批**（成本高）；高危用 **红色确认 + 打字确认**（如输入空间 code）代替。P4+ 若合规需要再加 SoD。 |
| H3 | 该 SA **有效权限含任一 high** 时：新签 API Key **必须设过期**（建议默认 90 天，上限 180 天）；禁止「永不过期」。 |
| H4 | 仅 L0/L1（无 high）的 Key：过期策略跟现网 API Key（可永不过期或可选 TTL）。 |
| H5 | 降档去掉全部 high 后，已有 Key 不强制作废；**建议**文案提示轮换；新 Key 按新档位规则。 |

### 5.5 高危执行 = **通用 API 审批**（非 AI 专用）

> **上位通用设计**：[API_EXECUTION_APPROVAL.md](../mcenter/API_EXECUTION_APPROVAL.md)  
> 本节只说明 **项目 AI Agent 如何消费** 该机制。

**确认 = 审批**：高危接口每次调用先 **申请执行**，人批准后才落地——**不管用不用 AI** 都一样。  
Agent 只是调用方之一（与脚本、误操作、CI 同源契约）。

| 闸 | 时机 | 作用 |
|----|------|------|
| **授权闸** | 升档 / 勾选权限时 | 项目决定 Agent **能不能碰**；UI **列出「以下能力调用时需审批」** |
| **执行审批闸** | 任意主体调用标了 `required_approval` 的 API | 人决定 **这一次**是否执行 |

#### 5.5.1 接口层（真源在 Endpoint）

| Metadata | 说明 |
|----------|------|
| `required_approval=true` | 须 pending → 人批 → 执行（通用） |
| `agent_risk` | 授权提醒用（可与 Permission 对齐） |

- 哪些开/不开：各域注册 API 时定；空间 **不能关**，只能不授权限。  
- **不做**角色/档位上「逐项勾要不要审批」（已判定不值；见通用设计 E6）。  
- `agent_risk` 只做授权提醒；**≠** 凡 high 必审批（E7）。  
- 授权向导：Diff 中对需审批能力打标（「调用时需审批」），避免管理员以为授完就能无人值守连切流量。

#### 5.5.2 Agent 调用时

与通用流相同：Key 调高危 → `202` + `approval_id` + Web（及后期 **飞书**）深链 → 人批 → 执行。  
**禁止**同一把 SA Key 自批。MCP/文档写清「需审批的能力会 pending」。

#### 5.5.3 分期（对齐通用机制）

| 阶段 | 内容 |
|------|------|
| P4a / A0 | 授权闸 + 风险/「需审批」展示；Endpoint 字段预留 |
| **P4d / A1** | pending + Web 审批页；样板高危 API |
| **A2** | 站内待办（铃铛 / 工作台 / AI Tab） |
| **A3** | **飞书审批**通道（stub 默认可回调；`LIVE=1` 真建单） |

---

## 6. 授权 UX（空间 AI Tab）

与现网「IDE / Cursor 接入」卡对齐，升级为 **用途向导 + 机器人列表**：

1. **默认**：开通 L0（`ai_reader`）+ 签发 Key + 复制 MCP（已引导）。  
2. **再开一类机器人**：按用途新建另一个 SA（知识写手 / 研发助手…），不要往已有 SA 上硬堆权限。  
3. **同权多人**：在该 SA 下再签发多把 Key，发给不同成员本机。  
4. **降级 / 吊销**：禁用 SA 或吊销单 Key（立即生效）。  
5. **调整 Agent 能力**：选档位 / 勾选 → Diff + 风险级 + **「调用时需审批」** 列表 → 确认。  
6. **列表**：用途档位、风险/审批摘要、Key 数、最近操作。

> 不把「绑 biz_dev」藏在项目凭证高级菜单里当唯一路径——否则用户看不到风险提醒。

---

## 7. 审计与回溯（一等交付）

设计目标：**任何一个 Agent 写操作，都能在操作记录里定位「谁（哪把 Key / 哪个 SA）、何时、对什么资源、结果」**。

### 7.1 主体字段（请求侧已有则补齐落库）

| 字段 | 说明 |
|------|------|
| `actor_kind` | `user` / `service_account` |
| `actor_id` / `user_name` | SA 机器用户名（如 `sa.<ns>.cursor-ai-reader`） |
| `credential_kind` | `session` / `pat` / `api_key` |
| `credential_id` | Key id（**不存明文**） |
| `namespace` | 钉死空间 |
| `via` | 可选：`mcp` / `openapi` / `n8n`（客户端声明或 User-Agent 约定） |

### 7.2 强制审计策略

| 规则 | 说明 |
|------|------|
| W1 | 凡 **写类** OpenAPI（`*:manage` / `*:run` / 创建删除）对 API Key 调用：**必须** `RequiredAudit=true` |
| W2 | AI 档位 ≥ L1 的 SA：可选「读也记审计」开关（默认关；排障时开）→ SA `extras.audit_reads` + Key extras；中间件 `RecordOptInReadAudit`（`audit_mode=read_opt_in`） |
| W3 | 操作记录支持筛选：`主体=服务账号` / `凭证=API Key` / 关键字 `Agent` |
| W4 | 空间 AI Tab 增加「最近 Agent 操作」摘要（链到操作记录，不另造审计库） |

### 7.3 与助手事件的关系

既有 `assistant.context_pack` / `assistant.chat` 等继续记。  
**业务写**走统一操作日志，不另起 `assistant.write_*` 平行账——避免两套真相。

### 7.4 回溯体验（退出标准）

- 给定一次「Agent 创建了某应用」：能从操作记录点进资源，并反查 Key id / SA。  
- 误操作：吊销 Key → 新请求立即 401/403；历史记录仍在。  
- 合规导出：可按空间 + 时间窗导出 API Key 主体的操作列表（可后置）。

---

## 8. MCP / 调用形态

| 形态 | 阶段 | 说明 |
|------|------|------|
| 只读 Tool 集（现网） | 已闭合 | `get_context_pack` 等 |
| **直调 OpenAPI** | P4 主推 | Agent 用 Key + `search_openapi` 发现 → HTTP 调业务 API；**无需**为每个写操作做 MCP Tool |
| MCP `call_openapi` 代理 | P4 可选 | 统一入口、统一打 `via=mcp`；仍过同一鉴权 |
| 为每个写 API 包装 MCP Tool | **不优先** | 组合爆炸；与 catalog 双份维护 |

原则：**平台能力以 HTTP OpenAPI 为真源**；MCP 是 IDE 友好外壳，不是第二套权限面。

---

## 9. 分期

| 阶段 | 内容 | 退出标准 |
|------|------|----------|
| **P4-D**（本篇） | 设计评审结论写入；主设计 §11 同步 | **已完成（本文）** |
| **P4a** | 用途档位 UX（L0/L1/L2/L2r/L3/Lx）；权限 Diff + 风险提醒；高危打字确认；AI Tab 机器人列表 | 可升档并完成高危确认；L2 不含 run |
| **P4a-audit** | API Key 写审计字段 + 操作记录筛服务账号 | 一次 Agent 写可回溯 |
| **P4a-risk-catalog** | Permission 标注 `agent_risk`；高危 Key 强制 TTL | catalog 可查；含 high 的 Key 无法永不过期 |
| **P4b** | L1/L2/L2r/Lt/L3 curated 权限小包 Ensure；高频写 `OpenAPI`+`RequiredAudit` | 少绑整包 biz_* |
| **P4c** | ✅ MCP/L1 文档；知识写对 Key 开放；IDE 卡档位；**`call_openapi`** | Cursor 走通「授权写知识」 |
| **P4d / A1** | 消费通用 **API 执行审批**（[API_EXECUTION_APPROVAL.md](../mcenter/API_EXECUTION_APPROVAL.md)）：pending + Web；样板高危 API | Key/人调高危均走审批 |
| **A3** | ✅ 飞书审批通道（stub/LIVE + 回调 → Approve/Reject） | 体验增强；状态机不变 |
| **P5**（另场） | 用户委托 | 单独 RFC |

**明确仍硬禁（平台完整性）**

- Secret 明文、自管 SA/Key、`/assistant/chat`、鉴权旁路、跨空间 SA  

**明确交给项目方（平台只提醒是否授予）**

- 危险 / 高危能力的 **授权**；平台对部分 API 另加 **执行审批闸**（§5.5） 

**另场**

- 用户委托（P5）；自建观测/RCA 运行时（不做 AIOps 产品） 

---

## 9.1 实施治理（阶段闸）

> **流程冻结（2026-09-10）**：先分阶段 → 阶段内可拆多切片落地 → **阶段末必须对齐设计 Review** → 再进下一阶段。

```text
设计冻结 (P4-D / A 决策)
        │
        ▼
   ┌─ 阶段 N ─────────────────────────────────────┐
   │  切片 N.1 → N.2 → …（可多 PR / 多次合入）      │
   │  阶段内允许小步迭代；不跨阶段偷做下一闸能力   │
   └──────────────────┬────────────────────────────┘
                      ▼
            阶段末 Review（对照本文决策表）
           /                              \
     差异小 / 可解释                      差异大 / 改产品边界
     → 改代码或补一句设计                 → **终止实施**
     → 勾退出标准 → 开下一阶段            → **重新开启方案评审**
                                          → 评审通过后再恢复实施
```

| 规则 | 说明 |
|------|------|
| **阶段** | 有退出标准与决策边界（下表）；未过闸不得宣称该阶段完成 |
| **切片** | 一阶段可拆 **若干实施切片**（建议 2～5）；单切片可独立可测、可回滚 |
| **对齐** | Review 问：是否仍满足 G*/E*？UX 是否与 §6 一致？有无偷做下一阶段？ |
| **小差异** | 命名、文案、缺字段补齐、实现路径微调 → **实施方自行改代码或补设计一句**，不重开评审 |
| **大差异** | 改身份模型 / 硬禁 / 两闸关系 / 「空间可关审批」等冻结项 → **停实施 + 方案评审** |
| **并行** | 仅标注可并行的阶段可同时开（如 P4a ∥ A0）；有依赖的（P4d 依赖 A1 状态机）不得抢跑 |

### 阶段总表（实施顺序）

| 顺序 | 阶段 | 可拆切片（建议） | 退出标准（Review 勾选） | 可并行 |
|------|------|------------------|-------------------------|--------|
| 0 | **P4-D** | — | 设计已冻结 | — |
| 1 | **P4a** | ①～④ ✅（enrichment / 列表 / 档位向导+Diff / 升档改角色） | 可升档；L2 无 run；高危打字确认；列表可见档位 | ∥ **A0** |
| 1b | **A0** | ✅ Endpoint `required_approval` + 样板流量写 API + Diff「需审批」标 | 字段可查；授权展示有标；**仍无** pending 执行 | ∥ P4a |
| 2 | **P4a-risk-catalog** | ✅ Permission.`agent_risk` Ensure + 高危 Key 强制 TTL | catalog 可查；含 high 的 Key 不可永不过期 | 紧随 P4a |
| 3 | **P4a-audit** | ✅ 事件 `actor_kind`/`credential_*` 标签（SA/Key 路径） | 可按 token_id / 服务账号筛 | 可与 2 交错 |
| 4 | **P4b** | ✅ L1/L2/L2r/Lt/L3 curated 角色 Ensure（含 `ai_tester` / `ai_ops`）；Ld `ai_debug` 仅超管可绑 + Debug 表面 | 少绑整包 biz_*；CD 写面 OpenAPI；Debug 不破硬禁 | 依赖档位 UX |
| 5 | **P4c** | ✅ 知识写 OpenAPI+Audit；MCP/L1 文档；IDE 卡；`call_openapi` | Cursor 可写知识；via=mcp | 依赖 L1+ |
| 6 | **P4d / A1** | ✅ pending_executions + 中间件 202 + approve/reject + `X-Execution-Approval` 重放 | Key/人调样板均走审批；禁止 Key 自批 | 依赖 A0 |
| 7 | **A2** | ✅ 站内待办：铃铛 / 账户菜单 / 工作台；主入口 **运维部署 → 执行审批** | 审批人可见待办并可深链进执行审批 | 依赖 A1 |
| 8 | **A3** | ✅ feishu stub/LIVE + `callbacks/feishu` → DecideByChannelCallback | 移动端批同一状态机 | 依赖 A1 |
| — | **P5** | 另场 RFC | — | 不插队 |

**当前实施入口**：**P4 主线已闭合**（含 A0～A3、`call_openapi`）。**P5（用户委托）另场 RFC，不插队。**

---

| # | 议题 | 决策 |
|---|------|------|
| G1 | 默认档位 | **L0 `ai_reader`**；一键开通不变 |
| G2 | 扩权方式 | SA 角色 + Key scopes；产品用「用途档位」包装 |
| G3 | 能力上限 | 默认 `OpenAPI ∩ scopes`；Ld Debug 仅当 `[ai_agent] debug=true`（非硬禁 ∩ SA.effective ∪ cmdb 只读；忽略 Key scopes） |
| G4 | 平台硬禁 | Secret、自管 SA/Key、平台 chat、旁路鉴权、跨空间；**服务端 Enforce**（绑 `ai_*` 角色时拒绝硬禁 perm）；UI/catalog 仅为镜像 |
| G5 | 审计 | 写必审（`RequiredAudit` 中间件落 `api.audit`）；主体区分 SA/API Key（`actor_kind`/`credential_*`）；`via=mcp` 可读 Header `X-ShipDeck-Via`；**W2** SA「读也记」→ Key extras `audit_reads` |
| G6 | MCP | 直调 OpenAPI 为主；不为每个写 API 堆 Tool |
| G7 | 用户委托 | **P5 另场**；本期不做 |
| G8 | 危险 / 高危写 | **项目方可授**；授权时风险分级 + 醒目确认；**平台不代决策** |
| G8b | 风险分级 | **Permission.agent_risk**；Endpoint 继承 RequiredPerm |
| G8c | 谁可升高危 | 持 `service_account:manage` 即可；高危 **打字确认**；P4a 不做双人 SoD |
| G8d | 高危 Key TTL | SA 含 high 时新 Key **强制过期**（默认 90d / 上限 180d） |
| G8e | L2 / L2r | L2 默认无 run；run 须 L2r 显式开关 |
| G8f | 执行审批 | **通用** `required_approval`（非 AI 专用）；Agent 同契约；见 [API_EXECUTION_APPROVAL.md](../mcenter/API_EXECUTION_APPROVAL.md)；飞书为后期通道；**不做**授权时动态开关审批（E6） |
| G9 | Agent 入口 | **仅项目机器身份**；不做个人 Agent 产品路径；PAT→MCP 为残留风险（不另拦） |
| G10 | 同权多人 / 主备 | **1 SA + 多 Key**（能力相同）；泄漏只吊单 Key |
| G11 | 异权多机器人 | **多 SA（各档位）**；一类一个权限天花板；AI Tab 呈列表 |
| G12 | 与 AIOps | **允许**客户用 Agent 编排能力；**不自建**观测/RCA 产品；风险边界在项目方 |

---

## 11. 与主设计文档的衔接

主设计已同步：状态栏、§1～§2、§3.4、§8、§10 P4、§11 决策 3/8/19b–19e。  
落地时保持双向链接；本文决策表变更须回写主设计 §11。

---

## 12. 开放问题（已关闭）

| # | 原问题 | 结论 |
|---|--------|------|
| 1 | L1 是否单独内置角色 | **P4b Ensure 小包**；P4a 勾选 manage 过渡 |
| 2 | L2 是否整包 biz_dev | **否**；拆 L2（定义）/ L2r（+run） |
| 3 | Agent 自带确认头即可执行 | **不做**（不能自己批自己）；与「人工二次确认」不同 |
| 4 | 操作记录 Agent 筛 | **P4a-audit** 做服务账号 / API Key 筛 |
| 5 | 个人 Agent | **不做产品路径** |
| 6 | 风险/审批标在哪 | **Endpoint `required_approval` + Permission `agent_risk`**；授权 UI 只读 catalog |
| 7 | 谁可升高危（授权闸） | **`service_account:manage`** + 打字确认；不做双人 |
| 8 | 高危 Key TTL | **强制**；默认 90d / 上限 180d |
| 9 | 高危执行闸 | **通用 API 执行审批**（`required_approval`）；P4d/A1 Web；A3 飞书；**不做**授权时动态开关（E6） |

若要改上述冻结项，须改本文决策表并回写主设计 §11。

---

## 13. 阶段末 Review 强化（2026-09-10）

对照落地发现并已修补 / 设计澄清：

| # | 问题 | 强化 |
|---|------|------|
| R1 | 硬禁仅 UI | **服务端** `assertAgentHardBanRoles`（绑 `ai_*` 时拦截）；真源 `permission.AgentHardBanPermCodes` |
| R2 | ticket 列表可泄露 | `PublicView` **永不**回显 ticket；仅 `Approve` 用 `PublicViewWithTicket` |
| R3 | Consume 非原子 / approved 无限期 | CAS `UPDATE … WHERE status=approved AND ticket=`；批准后 `ExpireAt` 缩为 15m |
| R4 | Query 未校验 | `ConsumeTicket` 校验 RawQuery 一致 |
| R5 | RequiredAudit 无落库 | 中间件 `RecordRequiredAudit` → `api.audit` + actor/via 标签 |
| R6 | 发现不知需审批 | OpenAPI `x-required-approval` + search 字段 `required_approval` / `needs_approval_hint` |
| R7 | 样板流量写未对 Key 开放 | **澄清**：样板验证以**会话**为主；Key/Agent 路径以「已 OpenAPI 且标审批」的接口为准（如后续知识破坏性 API），不强制 traffic OpenAPI |
| R8 | 审批人 = SA manage | **产品确认**：执行审批人 = 持 `service_account:manage`（或空间负责人/admin）；**不**逐条校验 `ins.Perm`（代批合法）；飞书回调仍须共享 token，不冒充 Key 自批 |
| R9 | A3 LIVE | stub + 回调闭环为退出标准；`LIVE=1` 真建单为增强，模板/验签可继续打磨 |
| R10 | W2 读也记 | SA `audit_reads` + Key extras；OpenAPI 成功响应 `RecordOptInReadAudit`（`audit_mode=read_opt_in`）；工作台开关 |

**P5 仍另场**（用户委托）。

**I1（2026-09-13）**：CD 铺路 OpenAPI 与 Ld Debug 例外以 [AI_CD_FIRST_CLASS.md](../../docs/AI_CD_FIRST_CLASS.md) §4.1 / §7.1 为关单；`call_openapi.headers` 仅放行 `X-Execution-Approval`。

