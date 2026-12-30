# 文档配图

## 产品场景图

[`product-scenario.png`](./product-scenario.png) 是 README 首图：用一次商城版本发布串起「写代码 → 构建与门禁 → 发布 → 上线」，同时说明 AI、人和平台各自负责什么。源文件是 [`product-scenario.html`](./product-scenario.html)，可直接在浏览器里打开，按 1800 × 1180 逻辑尺寸、2x 截图导出。

## 控制台截图

以下截图来自 2026-12 的当前版本，使用 1440 逻辑宽度、2x 分辨率采集，展示的是**完整页面**（含页面下方内容和页脚）。点击文件名可打开原图。

| 文件 | 页面 | 说明 |
|------|------|------|
| [`console-dashboard.png`](./console-dashboard.png) | 工作台 | 项目 → 交付 → 维护的核心模型、常用入口和当前状态 |
| [`console-apps.png`](./console-apps.png) | 应用管理 | 应用、代码仓库与可部署服务 |
| [`console-artifacts.png`](./console-artifacts.png) | 应用制品 | 制品列表、来源、环境与质量门禁结论 |
| [`console-application-releases.png`](./console-application-releases.png) | 应用发布 | 发版单列表、状态和当前环境 |
| [`console-application-release-detail.png`](./console-application-release-detail.png) | 发版单详情 | 环境阶段、成员服务进度与下一步 |
| [`console-release-programs.png`](./console-release-programs.png) | 全链路发布 | 多服务共享发布标记的发布编排 |
| [`console-release-sessions.png`](./console-release-sessions.png) | 发布会话 | 每次发布的阶段、进度、流量与状态 |
| [`console-release-session-detail.png`](./console-release-session-detail.png) | 发布会话工作区 | 某次发布的阶段、版本、流量账本与过程 |
| [`console-deploy-units.png`](./console-deploy-units.png) | 服务部署 | 服务在各环境的部署单元、健康状态与发布档案 |
| [`console-pipeline-templates.png`](./console-pipeline-templates.png) | 流水线模板 | 用 DAG 编排构建、测试、发布步骤 |
| [`console-pipeline-runs.png`](./console-pipeline-runs.png) | 流水线运行 | 流水线执行记录、状态与耗时 |
| [`console-plugin-market.png`](./console-plugin-market.png) | 插件市场 | 可复用的 Job 插件、分类与状态 |
| [`console-agents.png`](./console-agents.png) | Agent 管理 | 执行 Agent 的登记、在线状态与能力 |
| [`console-agent-gateway.png`](./console-agent-gateway.png) | Agent 接入看板 | 执行 Agent 的连接与负载分布 |
| [`console-environments.png`](./console-environments.png) | 环境管理 | dev / test / prod 环境与治理状态 |
| [`console-project-ai.png`](./console-project-ai.png) | 项目空间 · AI / 助手 | 页内助手、项目智能体、知识、配额与共享资源 |
| [`console-ai-resources.png`](./console-ai-resources.png) | 空间 AI 资源 | 可继承或覆盖的规范、提问手册和技能 |
| [`console-assistant.png`](./console-assistant.png) | 页内助手 | 带着发布会话上下文解释阶段、风险和下一步 |

> 截图是演示环境的界面，不包含真实密钥或生产地址。个人水印和开发调试浮层已在采集时隐藏；为便于公开展示，演示主机名做了脱敏。

README 的四宫格使用 `console-application-releases-preview.png`、`console-release-sessions-preview.png`、`console-assistant-preview.png`、`console-deploy-units-preview.png` 四张等高预览（1200 × 750，从对应完整页面顶部按 8:5 裁切）。点击预览仍会打开对应的完整页面截图。

### 安全页面示例

README 的「DevSecOps 页面示例」使用以下四张 1440 × 900 首屏截图（2x，8:5，等高展示）：

| 文件 | 页面 | 说明 |
|------|------|------|
| [`console-security-quality-gate.png`](./console-security-quality-gate.png) | 质量门禁 | 核心服务档位的证据阈值与检查项 |
| [`console-security-release-control.png`](./console-security-release-control.png) | 发布管控 | 生产直发限制、变更窗口与破窗审计 |
| [`console-security-approval.png`](./console-security-approval.png) | 执行审批 | 批准不等于执行，由发起人确认执行或放弃 |
| [`console-security-project-credentials.png`](./console-security-project-credentials.png) | 项目凭证 | 服务账号、API Key 与数据密钥的分域管理 |

这四张是安全相关页面的首屏示例，不是完整页面截图；其他完整页面见上表。

### 更新截图时

1. 使用浅色主题和当前版本控制台，建议 1440 逻辑宽度、2x 设备像素比。
2. 控制台的内容区在 `.scrollable-content` 中内部滚动，`fullPage: true` 只能截到当前视口。采集前要测量其 `scrollHeight`，把浏览器视口高度扩到至少 `当前高度 + (scrollHeight - clientHeight)`，等待页面状态稳定后再截图；不要只截上半页。
3. 隐藏个人水印（`.arco-watermark` 下带 `pointer-events` 的覆盖层）和 Vue DevTools 浮层；不要拍入密钥、Token、个人主机名或内网地址。
4. 覆盖上述同名文件，并从四张完整页面的顶部按 8:5 重新生成 1200 × 750 的 `*-preview.png`；同步检查 [`README.md`](../../README.md) 和 [`产品说明.md`](../产品说明.md) 中的引用与说明。

## 架构图（来自 archify）

预览 PNG 由 [`docs/archify`](../archify) 交互图导出（浅色主题），供 GitHub README 展示；点图可回到对应 HTML。

| 文件 | 交互源 |
|------|--------|
| `arch-runtime.png` | [devops-runtime.html](../archify/devops-runtime.html) |
| `arch-release.png` | [mdeploy-release.html](../archify/mdeploy-release.html) |
| `arch-authz.png` | [mcenter-authz.html](../archify/mcenter-authz.html) |
| `arch-pipeline.png` | [pipeline-run.workflow.html](../archify/pipeline-run.workflow.html) |
| `arch-agent-dispatch.png` | [agent-dispatch.sequence.html](../archify/agent-dispatch.sequence.html) |

更新架构图：在 archify HTML 中导出/截取浅色预览，覆盖上述文件名即可。
