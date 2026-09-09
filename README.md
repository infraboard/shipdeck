# ShipDeck

**自托管研发交付控制面** — 身份授权 · 流水线构建 · 渐进式发布 · 出站 Agent  
*Self-hosted delivery control plane: identity, CI pipelines, progressive release, and outbound agents.*

> **Build runs here. Release ships here.**  
> 流水线只负责「跑」，发布状态机只负责「发」。

[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3-42b883?logo=vuedotjs&logoColor=white)](https://vuejs.org/)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](./LICENSE)
[![Status](https://img.shields.io/badge/status-active%20development-orange)](https://github.com/infraboard/shipdeck)

---

## 为什么需要 ShipDeck？

很多团队的 DevOps「看起来齐了」，实际却是：

| 你看到的 | 真实代价 |
|----------|----------|
| Jenkins 跑构建，脚本散落在节点 | 权限靠人，审计靠猜，节点一扩就崩 |
| GitLab CI 管流水线，发布另开工单 | **构建成功 ≠ 能上线**；放量靠口头对齐 |
| Argo / 手工 kubectl 管部署 | CMDB、密钥、灰度、审批各自为政 |
| 人用一套权限，机器 Key 另开旁路 | 空间隔离靠约定，越权难发现 |

**核心断裂只有一句话：构建引擎、发布状态机、资源真相、身份授权，长期不是同一个系统。**

ShipDeck 把这四块焊回一条可控的产品面——不是又一个 CI 插件集，也不是只能盯 Git 仓库的流水线 SaaS。

---

## 产品亮点

### 1. 刻意分治：CI ≠ CD

| 域 | 回答的问题 | 典型对象 |
|----|------------|----------|
| **flow** | 这次构建/任务怎么跑完？ | Job、Template、Pipeline、Artifact |
| **mdeploy** | 这次发什么、如何放量/回滚？ | ApplicationRelease、Session、Program |
| **cmdb** | 投到哪里？环境与设施真相 | Environment、Facility |
| **mcenter** | 谁（人或机器）被允许做这件事？ | Token、Role、Namespace、API Key |

研发改流水线不会「顺手改掉发布策略」；运维调流量不会「重写构建脚本」。

### 2. 渐进式发布是一等公民

发布会话一次办结服务升级，原生支持：

- **直发 / 滚动**
- **蓝绿分批**
- **金丝雀**
- **灰度（含 Header 染色）**
- **逐台**
- **全链路 Program**（多服务协同放量）

流量切面可对接 **APISIX**；不是脚本堆出来的 PPT 灰度。

### 3. Agent 出站：为内网而生

- Agent **主动**连控制面（出站 WebSocket），机房防火墙友好  
- 任务帧走 **DAGP**（Run / Confirm / Log / Result）  
- 多副本：Presence + Fabric，可再均衡、可排空  

像 Jenkins Node，但协议、占用、多副本调度是一等公民。

### 4. 人机凭证分流，默认偏生产

- 人：会话 / PAT  
- 机器：Service Account + **作用域 API Key**  
- **API Key 无超管旁路**；鉴权挂在统一入口  

### 5. 产品化控制台，不是脚手架页面

浅色紫强调、Hero 列表/详情、导入导出、列设置所见即所得——面向日常操作，而不是「能用就行」。

---

## 控制台一览

<p align="center">
  <img src="docs/images/console-release-sessions.png" alt="发布会话" width="860" />
  <br/>
  <sub>发布会话：直发 / 蓝绿 / 金丝雀 / 灰度 / 全链路</sub>
</p>

| 插件市场 | Agent 接入看板 |
|:---:|:---:|
| <img src="docs/images/console-plugin-market.png" alt="插件市场" width="420" /> | <img src="docs/images/console-agent-gateway.png" alt="Agent 接入看板" width="420" /> |

| 环境管理 | 应用管理 |
|:---:|:---:|
| <img src="docs/images/console-environments.png" alt="环境管理" width="420" /> | <img src="docs/images/console-apps.png" alt="应用管理" width="420" /> |

更多截图见 [`docs/images`](./docs/images)。

---

## 架构总览

架构图来自 [`docs/archify`](./docs/archify)（可交互 HTML，浏览器本地打开）。

<p align="center">
  <a href="./docs/archify/devops-runtime.html">
    <img src="docs/images/arch-runtime.png" alt="ShipDeck 运行时架构" width="900" />
  </a>
  <br/>
  <sub>运行时架构 · <a href="./docs/archify/devops-runtime.html">打开交互图</a></sub>
</p>

| 发布中心 | 权限管理 |
|:---:|:---:|
| <a href="./docs/archify/mdeploy-release.html"><img src="docs/images/arch-release.png" alt="发布中心架构" width="420" /></a> | <a href="./docs/archify/mcenter-authz.html"><img src="docs/images/arch-authz.png" alt="权限管理架构" width="420" /></a> |
| [mdeploy 发布 · 交互图](./docs/archify/mdeploy-release.html) | [mcenter 授权 · 交互图](./docs/archify/mcenter-authz.html) |

| Pipeline 执行 | Agent 调度 |
|:---:|:---:|
| <a href="./docs/archify/pipeline-run.workflow.html"><img src="docs/images/arch-pipeline.png" alt="Pipeline 工作流" width="420" /></a> | <a href="./docs/archify/agent-dispatch.sequence.html"><img src="docs/images/arch-agent-dispatch.png" alt="Agent 调度时序" width="420" /></a> |
| [Pipeline 工作流 · 交互图](./docs/archify/pipeline-run.workflow.html) | [Agent 调度 · 交互图](./docs/archify/agent-dispatch.sequence.html) |

| 组件 | 路径 | 职责 |
|------|------|------|
| 身份与授权 | `server/mcenter` | 会话 / PAT / SA·API Key · 权限声明 |
| 交付流水线 | `server/flow` | Job · Template · Pipeline DAG · Artifact · Application |
| 发布与流量 | `server/mdeploy` | DeployUnit · Session/Program · 网关放量 |
| 环境与设施 | `server/cmdb` | Env · Facility（K8s / 网关等） |
| 边缘 Agent | `agent` | 出站接入 · Docker/K8s 等 Runner |
| 控制台 | `web` | Vue 3 + Arco Design |

详细说明：[架构说明](./docs/ARCHITECTURE.md) · [产品说明](./docs/产品说明.md)

---

## 和常见方案比什么

| 维度 | ShipDeck | Jenkins | GitLab CI | Argo CD | Spinnaker |
|------|----------|---------|-----------|---------|-----------|
| CI / CD 边界 | **硬分治** | 常混在 Job | 偏构建 | 几乎无 CI | CD 强 |
| 渐进式发布 | Session/Program + 网关 | 脚本自建 | 弱 | 插件化 | 强但重 |
| 内网执行 | **出站 Agent** | SSH/Agent | Runner | 集群内 | Provider 重 |
| 身份 | 人机分流 + 作用域 Key | 粗 | 跟 Git | K8s RBAC | 强但重 |
| 自托管成本 | 中：领域清晰 | 低入门高债 | 低 | 中 | 高 |

差异化不是「功能更多」，而是：**边界更硬、自托管更顺、交付与发布不再互相污染。**

---

## 快速开始

> **日常开发请在本仓库目录进行**：`/Users/yumaojun/Projects/infraboard/shipdeck`（或你 clone 的路径）。  
> 旧目录 `go-course/.../devops` 仅作归档，勿再双开改代码。

> 需要 Go 1.26+、Node 22+、以及本地 MySQL/Redis（见 `server/etc/application.toml`）。

```bash
git clone https://github.com/infraboard/shipdeck.git
cd shipdeck

# 控制面
make run-server

# 边缘 Agent（另开终端）
make run-agent

# 控制台
make run-web
# 默认 http://localhost:5173
```

Makefile 已设置 `GOWORK=off`，避免被上层目录的 `go.work` 干扰。若你刻意要用 workspace 联调 `mcube` 等，可临时：

```bash
GOWORK=auto make run-server
# 或在上级 go.work 中保留 use ./shipdeck
```

Go module：`github.com/infraboard/shipdeck`

### 演示应用

样例服务已独立仓库：[infraboard/examples](https://github.com/infraboard/examples)（本地 `../examples`），含 7 个**无数据库**服务（商城 / 订单 / 支付 / 库存 / 网关 / Worker），镜像：

`registry.cn-hangzhou.aliyuncs.com/godev/demo-*`

用于走通：应用创建 → 制品 → 部署单元 → 发布会话 / 全链路 / Webhook 触发。

```bash
git clone git@github.com:infraboard/examples.git
cd examples
make build-all TAG=v1.0.0
make push-all  TAG=v1.0.0
```
---

## 仓库结构

```text
shipdeck/
├── server/          # 控制面（mcenter / flow / mdeploy / cmdb …）
├── agent/           # 边缘执行 Agent
├── plugins/         # Job 插件（Docker 镜像，与 server/agent 平级）
├── web/             # 管理控制台
├── docs/            # 产品说明、架构图、截图（演示样例见 infraboard/examples）
├── proxy/           # 辅助代理
└── Makefile
```

---

## 文档索引

| 文档 | 说明 |
|------|------|
| [产品说明](./docs/产品说明.md) | 定位、场景、竞品对比、卖点 |
| [架构说明](./docs/ARCHITECTURE.md) | 域边界、数据流、部署拓扑 |
| [AI 集成设计](./docs/AI_INTEGRATION_DESIGN.md) | 域 `server/ai`（assistant/provider/mcp…）：页内助手、IDE/MCP、告警握手 |
| [示例应用](https://github.com/infraboard/examples) | 全场景发布演练样例（独立仓） |
| [贡献指南](./CONTRIBUTING.md) | 如何提 Issue / PR |

---

## 状态

项目处于 **积极开发** 阶段，API 与控制台仍可能演进。欢迎试用、提 Issue、贡献插件 Job 与文档。

---

## 贡献

见 [CONTRIBUTING.md](./CONTRIBUTING.md)。欢迎：

- Bug 报告与复现路径  
- 文档与架构图改进  
- 可复用 Job / Runner 插件  
- 发布场景与演示样例  

---

## License

[Apache License 2.0](./LICENSE)

---

<p align="center">
  <b>ShipDeck</b> · 让软件交付更可控<br/>
  <sub>infraboard</sub>
</p>
