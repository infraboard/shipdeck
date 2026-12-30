# ShipDeck 架构说明

> 配套总览见根目录 [README](../README.md)；产品叙事见 [产品说明](./产品说明.md)。
> 可交互图：[`archify/`](./archify/)（浏览器直接打开 HTML）。

## 1. 设计原则

1. **流水线不是发布编排器**  
   `flow` 负责「跑完一次构建/任务」；`mdeploy` 负责「发什么、放多少、如何回滚」。
2. **Agent 出站连控制面**  
   边缘节点主动建立 WebSocket，适合机房 / 专有云「只许出站」网络。
3. **Namespace 是租户边界**  
   权限在入口统一判定；业务实现假定已授权。人与机器凭证分流。
4. **环境与设施是一等公民**  
   发布「投到哪里」来自 CMDB，而不是文档里的集群名约定。
5. **人和 AI 共用同一执法面**  
   页内助手走用户会话；外部 Agent 走空间 SA + API Key。默认只读、授权可写、写必审计。交互可以生成，权限与状态机不能。产品叙事见 [产品说明](./产品说明.md)。
   **CD 一等用户与 demo 全覆盖**（I1–V6 已闭环，C7 环境缺口）：[AI_CD_FIRST_CLASS.md](./AI_CD_FIRST_CLASS.md)。

## 2. 逻辑架构

图源：[`archify/devops-runtime.html`](./archify/devops-runtime.html)（可交互）。

[![运行时架构](./images/arch-runtime.png)](./archify/devops-runtime.html)

### 域职责速查

| 域 | 包路径 | 负责 | 不负责 |
|----|--------|------|--------|
| mcenter | `server/mcenter` | 登录、Token、RBAC、API Key | 构建、放量 |
| flow | `server/flow` | Job 物化、DAG 编排、制品登记 | 发版状态机细节 |
| mdeploy | `server/mdeploy` | 部署单元、发布会话/全链路、流量动作 | 替代 CI；DNS 权威与 RR 同步 |
| cmdb | `server/cmdb` | 环境生命周期、设施登记、资源盘点、**域名/DNS 纳管**（`cmdb/domain`） | 跑任务；L7 切流 |
| agent | `agent/` | 接任务、执行、回传日志/结果；集群内探测/执行/观测 | 决策放量策略 |
| ai | `server/ai` | 页内助手、Context Pack、MCP、机器身份档位 | 自建 TSDB / 托管模型运行时 |

## 3. 关键数据流

### 3.1 构建 → 制品

图源：[`archify/pipeline-run.workflow.html`](./archify/pipeline-run.workflow.html)

[![Pipeline 执行工作流](./images/arch-pipeline.png)](./archify/pipeline-run.workflow.html)

```text
Trigger / Manual
    → Template.Expand
    → Pipeline.Run
    → Task 下发 Agent（DAGP）
    → Artifact 登记（可走质量门）
```

### 3.2 发版 → 放量

图源：[`archify/mdeploy-release.html`](./archify/mdeploy-release.html)

[![发布中心架构](./images/arch-release.png)](./archify/mdeploy-release.html)

```text
ApplicationRelease（意图）
    → 绑定环境制品
    → ReleaseSession / Program（执行）
        ├─ direct / rolling
        ├─ blue_green
        ├─ canary
        └─ gray (+ 可选染色)
    → DeployUnit / Instance 回写
    → 可选 APISIX 切流
```

流水线可 **打开** 发布会话（`release_*_open`），但会话内推进与办结在 mdeploy 工作台完成——账本分开、链路相连。

### 3.3 Agent 调度

图源：[`archify/agent-dispatch.sequence.html`](./archify/agent-dispatch.sequence.html)

[![Agent 调度时序](./images/arch-agent-dispatch.png)](./archify/agent-dispatch.sequence.html)

```text
Agent 出站注册 → Presence
    → 控制面按环境 / 空闲 / 能力标签派活
    → （Pipeline）声明 uses_workspace 的步骤钉同一 Agent，见 flow/pipeline/WORKSPACE_AFFINITY_DESIGN.md
    → 多副本时 Fabric 转发
    → 可 Drain / Rebalance（见接入看板）
```

集群内的探测、执行和观测由绑定到该集群的执行 Agent 完成；平台不直接连接集群内部。详见 [集群任务执行架构](./CLUSTER_AGENT_ARCHITECTURE.md)。

## 4. 部署拓扑（典型）

| 角色 | 副本建议 | 说明 |
|------|----------|------|
| Control Plane | ≥1（生产建议多副本） | 无状态 API + 后台调度；共享 DB/Redis |
| Console | 静态资源 / Node | 可与控制面同域反向代理 |
| Agent | 每机房 / 每环境按需 | 出站即可；无需入站端口 |
| MySQL + Redis | 高可用按组织标准 | Presence、队列、会话依赖 |

本地开发：先 `make deps-up`（MySQL / Redis / NATS / Vault / MinIO / Registry，见 [DEV_DEPS.md](./DEV_DEPS.md)），再 `make run-server` + `make run-agent` + `web` 开发服。控制面不进容器，便于 IDE 断点。

## 5. 安全边界

- 控制面 HTTP API：统一鉴权中间件（会话 / PAT / API Key）  
- Agent 通道：Origin / 凭证校验，拒绝浏览器伪冒  
- Secret：分域存储；列表不明文回显  
- API Key：**无超管旁路**，按声明的权限集合生效  
- 制品门禁：按服务关键级配置四档证据阈值；环境可设告警或阻断
- 高风险调用：执行审批独立于角色授权；批准后由发起人重放原请求并强制审计
- 发布约束：生产直发限制、变更窗口/封网、破窗留痕与关键服务职责分离（SoD）
- AI：默认只读；Secret / 自管 Key 等平台硬禁；AI 写操作进入统一审计

更完整的安全设计与页面说明见 [产品说明](./产品说明.md)；四层 DevSecOps 模型见 [DevSecOps 设计](./design/devsecops/01-overview-design.md)。

图源：[`archify/mcenter-authz.html`](./archify/mcenter-authz.html)

[![权限管理架构](./images/arch-authz.png)](./archify/mcenter-authz.html)

## 6. 源码地图

```text
server/
  mcenter/     # 身份与授权
  flow/        # 流水线、应用、制品、Agent 网关 API
  mdeploy/     # 发布与部署（含 gateway L7 视图；DNS 对账调 cmdb/domain）
  cmdb/        # 环境、设施、资源盘点、域名/DNS（domain）
  ai/          # 助手、Context Pack、MCP
  …            # secret / event / 等
agent/         # 边缘执行端
web/           # 控制台
docs/          # 产品说明与架构图
# 演示应用独立仓：https://github.com/infraboard/examples
```

## 7. 相关图册（archify）

| 图 | 预览 | 交互 HTML |
|----|------|-----------|
| 运行时架构 | [arch-runtime.png](./images/arch-runtime.png) | [devops-runtime.html](./archify/devops-runtime.html) |
| 发布中心 | [arch-release.png](./images/arch-release.png) | [mdeploy-release.html](./archify/mdeploy-release.html) |
| 权限管理 | [arch-authz.png](./images/arch-authz.png) | [mcenter-authz.html](./archify/mcenter-authz.html) |
| Pipeline 工作流 | [arch-pipeline.png](./images/arch-pipeline.png) | [pipeline-run.workflow.html](./archify/pipeline-run.workflow.html) |
| Agent 调度时序 | [arch-agent-dispatch.png](./images/arch-agent-dispatch.png) | [agent-dispatch.sequence.html](./archify/agent-dispatch.sequence.html) |

本地用浏览器打开 HTML 即可交互浏览（主题 / 导出等）。预览 PNG 供 GitHub README 展示。
