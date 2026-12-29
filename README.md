# ShipDeck

**把软件交付，做成一条看得见的线。**

ShipDeck 是一个开源、可自托管的软件交付平台。写代码、跑流水线、等门禁、过预发、切流量、盯上线——这些环节现在放在同一个地方：版本走到哪了、现在该做什么、能不能回退，打开就能看见。AI 也可以参与，但只在被允许的范围内。

[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3-42b883?logo=vuedotjs&logoColor=white)](https://vuejs.org/)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](./LICENSE)
[![Status](https://img.shields.io/badge/status-active%20development-orange)](https://github.com/infraboard/shipdeck)

<p align="center">
  <img src="./docs/images/product-scenario.png" alt="ShipDeck 产品场景：一次版本发布，从 AI 查原因、质量门禁到小流量上线" width="1200" />
</p>
<p align="center">
  <sub>一次版本发布：AI 帮你查原因，质量门禁把好关，你确认每一步，平台留下完整记录。</sub>
</p>

---

## 交付，不该是一路追问

- “这次构建为什么失败？”
- “发到哪个环境了？”
- “门禁还差哪一项？”
- “现在切了多少流量，要不要回滚？”

这些答案，常常散在流水线日志、发布单、聊天窗口和某个人的记忆里。

ShipDeck 想做的事很具体：**让你随时知道版本走到哪了，也能放心让 AI 帮上忙。**

## 一个版本，四个时刻

**写代码时**

在 Cursor 里问一句“这次为什么失败”，AI 会带着失败步骤和日志摘要回答；需要的话，授权后重跑。

**准备上线时**

选一个通过质量门禁的制品，创建应用发布。选哪些服务、按什么顺序走、要过哪些验证，一张发版单里都写清楚。

**真正发布时**

预发、小流量、正式。进度、流量比例和下一步提示都在同一个发布会话里；发现问题，可以回到上一版。

**上线以后**

服务健康、实例、配置和每次发布的记录都在。下一次升级，不用再翻聊天记录找答案。

## 让 AI 帮忙，也把决定权留给你

ShipDeck 支持两种与 AI 协作的方式：

- **在控制台里**：点顶栏的「助手」，或在失败页、发布页、制品页点「问助手」。它会读到当前的失败步骤、日志摘要、门禁结论、发布进度和团队知识，给出有来源的回答。
- **在你的 IDE 里**：在项目空间开通「项目智能体」，把专属 Key 配到 Cursor、Claude、Codex 或 GitHub Copilot 的 MCP 客户端。你的模型和对话留在自己的工具里。

AI 默认只能看，不能改。想让它修改配置、触发重跑或执行发布，需要你在项目里单独授权；高风险动作可以要求人工确认，所有写入都会留下记录。密钥和服务账号管理这类能力不会交给 AI。它也可以读懂团队自己的规范和运维知识，不用每次从通用答案开始。

> 想了解如何开通和接入，见 [项目智能体接入指南](./server/ai/AI_READER_SETUP.md) 和 [MCP 接入说明](./server/ai/mcp/MCP.md)。

## 你可能还在意

- **需要把集群暴露到公网吗？** 不需要。执行 Agent 从目标环境主动连接平台，只开出站就能运行构建、探测和集群内任务。
- **AI 会不会乱改东西？** 默认只读。权限由项目管理员按需授予，高风险操作可转人工审批，写操作可审计。
- **只能用某一家的模型吗？** 不用。页内助手可以接 OpenAI 兼容模型，外部客户端可以用自己的模型；模型密钥由平台密钥管理保存。
- **数据在哪里？** ShipDeck 是开源、可自托管的产品，数据和运行环境都在你自己的基础设施里。

## 真实界面

<p align="center">
  <a href="./docs/images/console-dashboard.png"><img src="./docs/images/console-dashboard.png" alt="ShipDeck 工作台" width="900" /></a><br/>
  <sub>工作台：把项目、交付和维护放在同一条主线上</sub>
</p>

四张关键页面使用等高预览，点击图片可以查看完整页面：

| 应用发布 | 发布会话 |
|:---:|:---:|
| <a href="./docs/images/console-application-releases.png"><img src="./docs/images/console-application-releases-preview.png" alt="应用发布" width="430" /></a><br/><sub>一张发版单，串起服务、环境和下一步</sub> | <a href="./docs/images/console-release-sessions.png"><img src="./docs/images/console-release-sessions-preview.png" alt="发布会话" width="430" /></a><br/><sub>阶段、进度和流量，都在同一个工作区</sub> |
| **页内助手** | **服务部署** |
| <a href="./docs/images/console-assistant.png"><img src="./docs/images/console-assistant-preview.png" alt="页内助手：带着发布会话上下文解释" width="430" /></a><br/><sub>问一句“现在到哪了”，它会带着上下文回答</sub> | <a href="./docs/images/console-deploy-units.png"><img src="./docs/images/console-deploy-units-preview.png" alt="服务部署" width="430" /></a><br/><sub>每个环境里跑着什么、是否健康，一眼看清</sub> |

更多页面见 [截图索引](./docs/images/README.md)。

## 第一次看控制台？先认识四个词

- **制品**：一次构建的结果，比如一个带版本号的镜像。
- **应用发布（发版单）**：这次要发什么、按什么顺序走、要过哪些验证。
- **发布会话**：一次实际发布的工作区，在这里看进度、切流量、确认验证或回滚。
- **服务部署（部署单元）**：一个服务在某个环境里的运行载体，记录它的配置、实例和发布历史。

更完整的概念、发布方式和场景说明，见 [产品说明](./docs/产品说明.md)。

## 开始使用

需要 Go 1.26+、Node 22.18+（或 24.12+）和 Docker。MySQL、Redis、NATS、Vault、MinIO 和 Registry 可以用仓库里的 Compose 配置启动，详见 [本地依赖](./docs/DEV_DEPS.md)。

```bash
git clone https://github.com/infraboard/shipdeck.git
cd shipdeck

make deps-up      # 启动本地依赖
make run-server   # 控制面
make run-agent    # 执行 Agent（另开一个终端）
make run-web      # 控制台，默认打开 http://localhost:5173
```

想先看一次完整的发布过程，可以配合 [infraboard/examples](https://github.com/infraboard/examples) 里的演示应用使用。

## 更多资料

- [产品说明](./docs/产品说明.md)：核心概念、典型场景、发布方式、AI 能力
- [截图索引](./docs/images/README.md)：全部当前版本界面截图
- [架构说明](./docs/ARCHITECTURE.md)：系统如何组成、数据如何流动
- [AI 集成设计](./docs/AI_INTEGRATION_DESIGN.md)：页内助手、项目智能体、上下文和授权模型
- [项目智能体接入指南](./server/ai/AI_READER_SETUP.md) · [MCP 接入说明](./server/ai/mcp/MCP.md)
- [贡献指南](./CONTRIBUTING.md)

## License

[Apache License 2.0](./LICENSE)

---

<p align="center">
  <b>ShipDeck</b> · 人和 AI 一起交付<br/>
  <sub>infraboard</sub>
</p>
