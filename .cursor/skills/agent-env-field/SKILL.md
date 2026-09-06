---
name: agent-env-field
description: >-
  DevOps「Agent 环境 (env_name)」表单项整体设计：下拉 + 刷新 + 下方说明。
  Use when editing Job debug run, Agent env_name select, agent_lable.env_name,
  or when the user mentions Agent 环境、刷新 Agent、env_name 选择.
---

# Agent 环境表单项

整体设计参考页：Job 调试运行 `/develop/jobs/:id/debug`（例：`/develop/jobs/78c9b426-e4e6-4b95-94d5-8a63ad605b1f/debug`）。实现见 `web/src/pages/develop/JobDebugPage.vue`。

## 布局（固定）

**默认 compact（侧栏 / 窄表单）**

```text
* Agent 环境 (env_name)
┌ 环境标签 · 当前值 / 未选择 ─────────────┐  ← 整卡可点，打开弹窗
│ 点击查看标签下 Agent 并选择              │
└─────────────────────────────────────────┘
[ 选择环境 (primary)          ] [ 刷新 ]
调度时按 agent_lable.env_name 匹配在线 Agent   ← FormItem extra
```

**宽表单** 加 `layout="inline"`：卡片与操作按钮横排。

复用组件：`web/src/components/AgentEnvField.vue`（内嵌 `AgentEnvPickerModal.vue`）。

## 全屏编排弹层

流水线编辑器全屏时工作区 `z-index: 1100`，高于 Arco 默认 Modal(1000)。必须：

1. 页面 `provide(EDITOR_OVERLAY_KEY, …)`（见 `PipelineTemplateEditorPage.vue`）
2. 弹窗/下拉使用 `useEditorPopupContainer()`、`useEditorPopupZIndex()`
3. 全屏时 body 增加 `pipeline-editor-fullscreen`，全局样式抬高弹层（`web/src/styles/ui.css`）

## 弹窗行为

- 工具栏：搜索（标签 / Agent 名）、状态筛选（全部 / 仅在线 / 仅离线）、刷新。
- 左侧环境标签卡片：展示在线数 / 总数；无在线 Agent 的标签不可确认。
- 右侧 Agent 表：名称、状态、特性、启用。
- 列表接口：`API.flow.AgentList`；工具见 `web/src/utils/agentEnv.js`。
- 未配置环境标签的 Agent 不进选项，可 `Message.warning` 提示。

## 新页面

凡出现「选 Agent 环境」的表单，优先使用 `AgentEnvField`，勿把说明挪到输入框右侧、勿省略刷新、勿恢复手填。
