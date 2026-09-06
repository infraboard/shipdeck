---
name: brand-theme
description: >-
  DevOps 浅色产品主题：白壳 + 中性画布 + 紫色强调（Arco purple-6 #722ED1）。
  Use when editing web styles, theme, brand colors, header/sidebar/content canvas,
  primary buttons, or when the user mentions 主题、浅色、紫色、品牌色、产品化、辨识度.
---

# 浅色产品主题

对齐 [Arco 设计价值观](https://arco.design/docs/spec/values-of-arcodesign) 与 [主题定制](https://arco.design/vue/docs/theme)。

**定调：浅色产品壳 + 紫色强调**，不是深紫顶栏、不是紫灰画布。

## 主色

| Token | 值 | 说明 |
|-------|-----|------|
| 主色 | `#722ED1` | Vite `modifyVars['arcoblue-6']` |
| 画布 | `#f7f8fa` | `--brand-page-bg` |
| 顶栏/侧栏 | `#ffffff` | 与画布用 1px `--color-border-2` 分割 |

功能色保持语义，不要改成紫色。

## 壳层一体

1. **顶栏**：白底 + 细分割线；色块 Logo + 词标「研发交付平台」整词主色；选中仅主色下划线。
2. **侧栏**：白底；选中仅浅紫底 + 主色字/图标；**无**左侧竖条。
3. **画布**：中性浅灰；后台**禁止**紫晕/浪纹装饰。
4. **表面**：Hero / `page-panel` / 卡片白底细边，`border-radius: 0`。
5. **主按钮**：平色主色，不加强 glow。
6. **品牌 Tag**：浅底 + 主色字（非实心胶囊）。
7. **直角**：按钮与表单控件见 `ui-square` / `ui.css`。

## 文件

1. `web/vite.config.ts` — `arcoblue-6: '#722ED1'`
2. `web/src/main.ts` — `arco.less` + `theme.css` + `page.css` + `ui.css`
3. `web/src/styles/theme.css` — token 与选中态
4. `web/src/styles/ui.css` — 直角基线
5. `web/src/styles/page.css` — Hero / panel / `.detail-tabs-card`

## 详情 Tab 顶栏（统一契约）

详情页 tabs 一律包在 `.detail-tabs-card.page-panel`：

| Token | 用途 |
|-------|------|
| `--detail-tabs-pad-x/y` | 顶栏与内容水平/垂直内边距 |
| `--detail-tabs-gap` | Tab 项间距 |
| `--detail-tabs-ink-height` | 选中条高度（压在灰线上） |
| `--detail-tabs-divider` | 全宽底线色 |

灰线与选中 ink **共一线**（ink `bottom:0`）；见 `detail-page-hero`。

## 规则

1. 禁止旧蓝 / 蓝青绿营销渐变；禁止大面积深紫顶栏。
2. 紫色只用于 Logo、选中、链接、主操作、轻 Tag。
3. 同一上下文只用一种选中指示。
4. 登录页可保留全幅品牌面（`--brand-stage-bg`）。
5. 详情 Tab 顶栏只用 `.detail-tabs-card`，禁止页面私有底线/ink 偏移。
