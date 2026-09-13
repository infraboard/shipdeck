---
name: ui-product-first
description: >-
  DevOps UI 优先级闸门：仓库内设计 skill 永远压过外部审美包。
  Use when editing web UI, Vue pages, styles, theme, layout, polish,
  accessibility, or when the user mentions 优化界面、打磨、间距、对比度、a11y.
---

# 产品规约优先

外部 UI skill（UI Skills / frontend-design / impeccable / ui-ux-pro-max / baseline-ui）只作工艺补充。**不得改视觉身份。**

## 权威来源（必须先读再改）

| Skill | 管什么 |
|-------|--------|
| `holistic-ia` | **先 IA 后实现**；禁止补丁式塞入口/拆空壳 Tab |
| `space-delivery-ia` | 空间交付 Hub（构建/发版/质量）；不拆 delivery Tab |
| `brand-theme` | 浅色壳、`#722ED1`、禁止紫晕/渐变/glow |
| `ui-square` | 直角、中号按钮、隐藏滚动条 |
| `list-page-hero` | 列表 Hero + 工具栏 + 表内空态 |
| `detail-page-hero` | 详情/表单 Hero + 卡片 |
| `detail-tab-overview` | Tab 内顶栏 + 指标格 |
| `disabled-button-reason` | disabled 必须给原因 |
| `independent-form-page` | 复杂表单独立页 |
| `footprint-back` | 返回走足迹 |
| `tab-anchor` | `?tab=` |
| `backend-catalog` | 枚举只走后端 catalog |
| `agent-env-field` | Agent 环境表单项 |

规则：`.cursor/rules/holistic-product-design.mdc`（alwaysApply）。

Token / 组件：`web/src/styles/{theme,ui,page}.css`、Arco Vue。不要发明第二套。

## 禁止（冲突即停）

1. 换字体、换主色、加大圆角、紫/多彩渐变、主按钮 glow、深紫顶栏。
2. 引入 Tailwind / Radix / Base UI / shadcn / `motion/react`。
3. 把后台改成营销落地页、暗色优先、或每次一套新审美。
4. 英文 Title Case 套到中文按钮/标题。
5. 为了「规范」让主按钮在校验失败时仍可点——`disabled-button-reason` 优先。
6. 顺手把 JS SFC 改成 TS、或为拆组件而拆（现有 Composition API + JS 即可）。
