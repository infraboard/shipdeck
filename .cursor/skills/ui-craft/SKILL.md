---
name: ui-craft
description: >-
  DevOps 后台工艺补强：在现有 Arco + 直角 + 浅色紫强调上修 a11y、数字对齐、
  截断、动效与空态，不换视觉身份。Use when polishing Vue UI, spacing,
  focus, aria-label, tabular-nums, empty states, or 打磨现有页面.
---

# UI Craft（兼容子集）

从 [baseline-ui](https://www.ui-skills.com/skills/ibelick/baseline-ui) 与 [Vercel Web Interface Guidelines](https://github.com/vercel-labs/web-interface-guidelines) 抽出**不打架**的条款。栈与身份以 `ui-product-first` 为准。

**栈**：Vue 3 + Arco Vue + 现有 `theme.css` / `ui.css` / `page.css`。禁止 Tailwind 类名、禁止新组件库。

## 可做

1. **图标按钮**必须 `aria-label`；装饰图标 `aria-hidden="true"`。
2. 表单控件要有 label（`a-form-item` 的 `label` / `aria-label`）。
3. 数字列、心跳时间、数量：`font-variant-numeric: tabular-nums`（或表格 `align`），不要把数字做成营销字距。
4. 标题可用 `text-wrap: balance`，长描述 `pretty`；**不要**改 letter-spacing。
5. 密列表用已有 ellipsis / tooltip；flex 子项截断时给 `min-width: 0`。
6. 空态走 `list-page-hero` 的表内 `#empty` +「创建第一个Xxx」，不要另起插画风空态。
7. 错误贴在动作旁；主按钮 disabled 原因走 `disabled-button-reason`。
8. 动效默认不加。若已有：只动 `transform`/`opacity`，禁止 `transition: all`，尊重 `prefers-reduced-motion`。
9. 焦点可见：不要 `outline: none` 却不给 `:focus-visible` 替代。
10. 加载文案用 `…`（`加载中…`），不要 `...`。

## 不要做（上游常见冲突）

- 圆角、胶囊按钮、紫渐变、glow、换 Inter/Geist。
- `h-screen` 一类 Tailwind 布局；本后台用现有 `page-container` / Hero 壳。
- 校验未过仍保持主按钮可点。
- 把中文标题改成 Title Case。
- 为 a11y 把触控区改成 44px 而打乱 `ui-square` 中号按钮。
- 引入虚拟列表库，除非用户点名且列表 >50 且已卡顿。

## 落地位置

能全局的写进 `web/src/styles/ui.css` 或 `page.css`；单页特例先问是否该提升为全局。改完按用户规则在浏览器走一遍该页。
