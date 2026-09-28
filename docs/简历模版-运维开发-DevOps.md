# 运维开发 / DevOps 工程师 · 面试简历模版

> 基于本仓库 **ShipDeck**（`mcenter` / `flow` / `mdeploy` / `cmdb` / `agent` / `ai` + Vue Console）整理。  
> 使用方式：把 `[方括号]` 换成你的真实信息；项目描述只写你**亲自做过**的部分，删掉未参与模块。  
> 配套材料：[产品说明](./产品说明.md) · [运行时架构图](./archify/devops-runtime.html)

---

## 使用说明（写简历前先读）

| 原则 | 说明 |
|------|------|
| **对标岗位** | 运维开发、DevOps、平台工程、研发效能、SRE（偏平台） |
| **技术关键词** | Go、Vue3、REST/SSE/WebSocket、DAG 编排、Agent 调度、RBAC、MCP、K8s、APISIX、MySQL、Redis、NATS、Docker、Vault |
| **量化优先** | 用「流水线耗时 / Agent 规模 / 发布频次 / 故障恢复」等数字，没有就写设计收益 |
| **诚实边界** | 未做 K8s Operator、未上生产多活，不要写；可写「参与设计 / 联调 / 文档」 |
| **面试钩子** | 准备 4 个故事：① 构建与发布分治 ② Agent 出站 + 多副本调度 ③ 人机凭证与权限入口 ④ AI 作为被授权的操作者 |

建议长度：**一页半以内**（社招）；校招可压到一页。

---

## 简历正文模版

### 基本信息

**[姓名]**｜运维开发 / DevOps 工程师｜[城市]｜[手机]｜[邮箱]｜[GitHub/博客可选]

- 求职意向：运维开发 / DevOps / 平台工程｜期望：[薪资区间可选]
- 工作年限：[N] 年｜学历：[学校 · 专业 · 学历]

---

### 个人优势（4～6 条，可删减）

1. 具备 **交付控制面** 端到端经验：身份授权 → 流水线编排 → 出站执行 → 发布放量 → **AI 按授权调用**。  
2. 熟悉 **Go 后端** 与 **Vue 控制台** 协作，能独立完成 API、领域建模与联调。  
3. 理解 **CI 与 CD 分治**：Pipeline DAG 负责「跑」，发版状态机负责「发」，避免万能流水线。  
4. 有 **出站 Agent / WebSocket 长连接** 调度经验，理解内网节点与多副本路由问题。  
5. 熟悉 **Namespace 租户隔离、RBAC、人机凭证分流**（会话/PAT vs Service Account API Key）。  
6. 理解 **AI 一等操作者**：MCP / OpenAPI、默认只读、授权可写、写必审计；不把聊天框当控制面。

> 面试官 10 秒扫描区：把与 JD 重合最高的 3 条放最前。

---

### 专业技能

**语言与框架**  
Go（Gin / go-restful、GORM、Cobra）、JavaScript/TypeScript、Vue 3、[Python/Shell 按需]

**DevOps / 云原生**  
Docker、Kubernetes（client-go / 部署与探测）、CI/CD 流水线、Git Webhook、Cron 调度、[Helm/Terraform 按需]

**中间件与存储**  
MySQL、Redis（缓存 / 分布式锁 / Presence）、NATS（跨副本消息）、[RabbitMQ]、[Vault]、APISIX / 网关流量

**平台工程能力**  
DAG 任务编排、Agent 注册与任务下发（WebSocket）、SSE 实时日志、RBAC / OpenAPI、MCP 工具契约、Secret 治理、CMDB（环境/设施）、灰度/金丝雀/蓝绿发布（概念与对接）

**工程实践**  
RESTful API 设计、领域拆分（交付 / 发布 / 权限 / 资源）、单元测试与 HTTP Smoke、Makefile / 容器化交付、技术文档与架构图

---

### 工作 / 项目经历

#### 项目一：ShipDeck 交付控制面（主项目 · 强烈建议保留并按真实贡献裁剪）

**[公司/团队名]｜[职位：运维开发 / 平台开发]｜[起止时间]**  
**项目简介**：AI 时代的自托管交付控制面。覆盖身份、流水线、出站执行、发布与 CMDB；人和 AI 共用同一套权限、门禁、审计。一句话：人提意图，AI 执行，平台执法。

**技术栈**：Go · Vue3/Arco · MySQL · Redis · NATS · WebSocket/SSE · Docker · Kubernetes · APISIX · [Vault]

**职责与成果**（按你实际参与勾选改写，删除未做项）：

**A. 流水线与编排（flow）**
- 参与 / 负责 Pipeline **DAG 编排**：Template Expand → `RunPipeline` → Orchestrator Advance → Task 调度。  
- 打通触发入口：手动 API、Webhook、Cron，保证 **统一走同一执行引擎**，避免多套运行时。  
- 实现或联调任务终态回写、超时/Watchdog、并发门禁（如同模板忙等策略）。  
- 控制台侧对接 **SSE** 任务/流水线事件，缩短排障路径（无需 SSH 翻节点日志）。

**B. Agent 边缘执行**
- 参与 devops-agent **出站 WebSocket** 注册、心跳与任务帧协议（Run / Confirm / Log / Result）。  
- 理解并落地选机占用（Presence）、本机 Gateway 下发与 **多副本 Fabric** 场景。  
- 基于 `docker_runner` / Job Plugin 容器执行构建与运维任务，沉淀节点标签与环境选择（如 `env_name`）。

**C. 发布与部署（mdeploy）**
- 参与 DeployUnit、发版单（ApplicationRelease）、ReleaseSession/Program 等发布域建模。  
- 对接环境设施（cmdb）与网关流量（APISIX），支持灰度 / 金丝雀 / 蓝绿等放量路径。  
- 明确边界：**流水线不做发布状态机**；构建晋升走 flow，放量账本走 mdeploy。

**D. 权限与安全（mcenter）**
- 参与 Token / PAT / Service Account API Key 体系；路由级 `RequiredPerm` 与 OpenAPI 开放策略。  
- 落实 Namespace 隔离；强调 **API Key 无超管旁路**、列表 Secret 脱敏等安全默认值。

**E. AI 出口（server/ai）**
- 参与页内助手（当前用户会话）与项目智能体（空间 SA + API Key）双身份，禁止 Key 进浏览器。  
- 落地 MCP / OpenAPI：Context Pack 脱敏截断；默认 `ai_reader`；扩写走档位；写必审计、高危人批。

**F. 工程与协作**
- 参与前后端契约（catalog 枚举下发、权限驱动按钮显隐）。  
- 编写/维护领域 README、Smoke 脚本、架构说明；推动可观测与可回归。

**可量化示例（请换成真实数据）**
- 支撑约 **[N]** 个业务空间 / **[N]** 条流水线模板；日均构建 **[N]** 次。  
- Agent 节点 **[N]** 台；任务平均排队/执行耗时从 **[X]** 降至 **[Y]**。  
- 发布从「工单 + 脚本」改为发版单驱动后，回滚路径耗时缩短 **[X%]**。  
- 通过统一鉴权与审计，减少越权/误操作类事故 **[N]** 起。

---

#### 项目二：[上一段经历 · 可写运维平台 / 监控 / 发布系统 / 云原生落地]

**[公司]｜[职位]｜[时间]**  
- [用 STAR：背景 → 任务 → 行动 → 结果，3～5 条]  
- 技术：[K8s / Prometheus / Ansible / Jenkins / …]

---

#### 项目三：[可选 · 开源贡献 / 课程大项目 / 个人平台]

- 例如：基于本仓库扩展某模块、输出架构图与产品说明、完成端到端 Demo。

---

### 教育经历

**[学校]**｜[专业]｜[学历]｜[时间]  
- 相关课程 / 竞赛：[操作系统、网络、数据库、云原生…]

---

### 证书 / 其他（可选）

- [CKA / CKS / 阿里云 / AWS]  
- [博客、技术分享、专利]

---

## 面试故事卡（建议背 4 个）

把简历项目「翻译」成面试口述，每卡 1.5～2 分钟。

### 故事 1：为什么要把构建和发布拆开？

- **背景**：团队用一套 Jenkins/流水线脚本同时做构建和上线，状态混乱、难回滚。  
- **决策**：Pipeline 只负责任务 DAG；发版单 + Session 管环境与放量。  
- **收益**：构建失败不影响发版账本；放量策略可独立演进（灰/金丝雀/蓝绿）。  
- **追问准备**：若只有三人小团队是否过度设计？→ 可先共用入口，但账本字段仍建议分开。

### 故事 2：Agent 为什么做出站长连接？

- **背景**：执行节点在内网/专有云，不能对控制面暴露端口。  
- **方案**：Agent 出站连 WS；任务用二进制帧确认与上报；多副本用 Presence + 消息总线路由。  
- **收益**：防火墙友好；控制面水平扩展时仍能打到「握着连接」的实例。  
- **追问准备**：断线重连、任务幂等、占用泄漏、跨副本 ACK 失败怎么办？

### 故事 3：人机凭证如何避免「机器变超管」？

- **背景**：自动化脚本常用高权限账号，审计与爆炸半径失控。  
- **方案**：人用会话/PAT；机器用 SA + 限定 scopes 的 API Key；权限在中间件统一校验。  
- **收益**：最小权限、可吊销、可审计；前端用 `/authz/me` 对齐可见操作。  
- **追问准备**：权限模型（RBAC vs ABAC）、Namespace 隔离、密钥注入与日志脱敏。

### 故事 4：为什么 AI 不能只是「控制台里的聊天框」？

- **背景**：给 Jenkins / 云效挂 Copilot，能解释日志，但不能作为被授权的操作者进入发布账本。  
- **决策**：页内助手走用户会话；外部 Agent 走空间 SA + Key；默认只读，写必审计；模型留在客户端。  
- **收益**：IDE 里能问门禁、能按授权干活；出事能追到 Key，而不是一段聊天记录。  
- **追问准备**：为何不做个人 PAT 接 Agent？高危写谁拍板？Context Pack 为什么要脱敏截断？

---

## 技能 ↔ 本仓库模块对照（写简历时用）

| 简历上可写的能力 | 仓库中的对应位置 |
|------------------|------------------|
| Go 微服务/模块化单体 | `server/main.go`，IOC 注册 mcenter/flow/mdeploy/cmdb |
| DAG 流水线编排 | `server/flow/pipeline`、`template`、`task` |
| Agent 调度与协议 | `server/flow/agent`、`agent/connect`、`agent/tasks` |
| RBAC / Token / API Key | `server/mcenter` |
| AI 助手 / MCP / Context Pack | `server/ai`、`docs/AI_INTEGRATION_DESIGN.md` |
| 应用发布 / 灰度流量 | `server/mdeploy`、`pkg/apisix` |
| 环境设施 CMDB | `server/cmdb` |
| 密钥治理 | `server/flow/secret` |
| 前端控制台 | `web/`（Vue3 + Arco） |
| 实时日志 | pipeline/task SSE、`task_log` |
| 架构表达 | `docs/archify/*.html`、`docs/产品说明.md` |

---

## 不同年限的侧重点

| 年限 | 简历重心 | 面试官更想听 |
|------|----------|--------------|
| **0～2 年** | 某个模块做深（如 Agent 或 Pipeline）+ 排障案例 | 你是否真写过代码、能否讲清调用链 |
| **2～5 年** | 分治设计 + 稳定性（超时、并发、多副本）+ 协作 | 你是否能做方案取舍、推动上线 |
| **5 年+** | 平台产品化、领域边界、成本与组织协同 | 你是否能定标准、带人、对业务结果负责 |

---

## 投递前自检清单

- [ ] 标题岗位词与 JD 一致（运维开发 / DevOps / 平台工程）  
- [ ] 项目描述有「做了什么 + 怎么做的 + 结果」，不是堆技术名词  
- [ ] 删除所有「熟悉某某但从未用过」的词  
- [ ] 至少 2 个可深挖细节（接口名、状态机、故障场景）  
- [ ] 手机邮箱可联；GitHub 若放链接则保证有可读 README  
- [ ] 英文版如需：把模块名保留英文（Pipeline / Agent / Namespace），叙述用简洁英文重写一版  

---

## 一页精简版骨架（可直接粘到 Word）

```text
[姓名]  运维开发/DevOps  [电话]  [邮箱]  [城市]

【优势】控制面端到端｜Go+Vue｜流水线DAG｜出站Agent｜发布分治｜RBAC｜MCP/AI只读起步

【技能】Go/Vue3 · Docker/K8s · MySQL/Redis/NATS · WS/SSE · APISIX/Vault · MCP

【项目】ShipDeck 交付控制面（[时间]）
- 流水线：Template/Pipeline/Task，Webhook/Cron 统一 RunPipeline
- Agent：出站 WS 调度，docker_runner 执行，SSE 回流日志
- 发布：DeployUnit/发版单与灰度放量，与构建账本分治
- 权限：Namespace + RequiredPerm，人机凭证分流
- AI：空间 SA + MCP，默认只读、授权可写、写必审计
（量化：[ ]）

【经历】[上家公司一句话 + 2 条战绩]

【教育】[学校 专业 学历 时间]
```

---

*模版随仓库能力演进；请以你真实贡献为准裁剪。面试讲解可对照 `docs/archify` 三张图。*
