# 全局助手入口（P2）

设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) surface=`generic`

## 产品

- **一个**助手人格；全局入口与页面 CTA 共用 `AssistantDrawer`
- 顶栏「助手」→ `surface=generic`，**不**强制资源 Id
- 用户自填问题后再请求 `/assistant/chat`；页面入口仍可自动解释

## 后端

| 项 | 说明 |
|----|------|
| Catalog | `generic` 已启用 |
| Pack | `fillGeneric`：引导 Notes + 列表深链 + 可选 hints；`scm_missing`；Runbook 按 generic tags |
| 规则 | `ExplainGeneric`：场景路由提示 + Runbook citations + 深链 |

## 前端

- `HeaderNav`：直角 `header-api-btn`「助手」
- `AssistantDrawer`：generic 不自动 chat；主按钮 disabled 时 Tooltip 说明原因
