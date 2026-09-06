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

## 2. 逻辑架构

```text
                    ┌──────────────────────┐
                    │   Console (web/)     │
                    │  Vue3 + Arco Design  │
                    └──────────┬───────────┘
                               │ REST / SSE
        ┌──────────────────────▼──────────────────────┐
        │              Control Plane                   │
        │──────────────────────────────────────────────│
        │  mcenter   身份 · 角色 · 权限 · Namespace     │
        │  flow      Job · Template · Pipeline · Artifact│
        │  mdeploy   DeployUnit · Session · Program    │
        │  cmdb      Environment · Facility            │
        │  secret    交付/运维域密钥                    │
        └───────┬──────────────────────────┬───────────┘
                │ DAGP / WS                │ Provider API
        ┌───────▼────────┐         ┌───────▼──────────┐
        │ ShipDeck Agent │         │ K8s / APISIX /   │
        │ runners…       │         │ 云主机 / 网关    │
        └────────────────┘         └──────────────────┘
```

### 域职责速查

| 域 | 包路径 | 负责 | 不负责 |
|----|--------|------|--------|
| mcenter | `server/mcenter` | 登录、Token、RBAC、API Key | 构建、放量 |
| flow | `server/flow` | Job 物化、DAG 编排、制品登记 | 发版状态机细节 |
| mdeploy | `server/mdeploy` | 部署单元、发布会话/全链路、流量动作 | 替代 CI |
| cmdb | `server/cmdb` | 环境生命周期、设施登记 | 跑任务 |
| agent | `agent/` | 接任务、执行、回传日志/结果 | 决策放量策略 |

## 3. 关键数据流

### 3.1 构建 → 制品

```text
Trigger / Manual
    → Template.Expand
    → Pipeline.Run
    → Task 下发 Agent（DAGP）
    → Artifact 登记（可走质量门）
```

### 3.2 发版 → 放量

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

```text
Agent 出站注册 → Presence
    → 控制面按环境 / 空闲 / 能力标签派活
    → 多副本时 Fabric 转发
    → 可 Drain / Rebalance（见接入看板）
```

时序细节见 [archify/agent-dispatch.sequence.html](./archify/agent-dispatch.sequence.html)。

## 4. 部署拓扑（典型）

| 角色 | 副本建议 | 说明 |
|------|----------|------|
| Control Plane | ≥1（生产建议多副本） | 无状态 API + 后台调度；共享 DB/Redis |
| Console | 静态资源 / Node | 可与控制面同域反向代理 |
| Agent | 每机房 / 每环境按需 | 出站即可；无需入站端口 |
| MySQL + Redis | 高可用按组织标准 | Presence、队列、会话依赖 |

本地开发：`make run-server` + `make run-agent` + `web` 开发服即可。

## 5. 安全边界

- 控制面 HTTP API：统一鉴权中间件（会话 / PAT / API Key）  
- Agent 通道：Origin / 凭证校验，拒绝浏览器伪冒  
- Secret：分域存储；列表不明文回显  
- API Key：**无超管旁路**，按声明的权限集合生效  

详见 [archify/mcenter-authz.html](./archify/mcenter-authz.html)。

## 6. 源码地图

```text
server/
  mcenter/     # 身份与授权
  flow/        # 流水线、应用、制品、Agent 网关 API
  mdeploy/     # 发布与部署
  cmdb/        # 环境与设施
  …            # secret / event / 等
agent/         # 边缘执行端
web/           # 控制台
docs/examples/ # 无 DB 演示应用（全场景演练）
```

## 7. 相关图册

| 图 | 文件 |
|----|------|
| 运行时架构 | [archify/devops-runtime.html](./archify/devops-runtime.html) |
| 发布中心 | [archify/mdeploy-release.html](./archify/mdeploy-release.html) |
| 权限管理 | [archify/mcenter-authz.html](./archify/mcenter-authz.html) |
| Pipeline 工作流 | [archify/pipeline-run.workflow.html](./archify/pipeline-run.workflow.html) |
| Agent 调度时序 | [archify/agent-dispatch.sequence.html](./archify/agent-dispatch.sequence.html) |

本地用浏览器打开即可交互浏览（主题 / 导出等）。
