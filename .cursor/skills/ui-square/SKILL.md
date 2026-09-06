---
name: ui-square
description: >-
  DevOps 前台/后台全局直角 UI 规约：按钮直角；统一中号尺寸，主次靠 type/status；
  滚动条全局隐藏。Use when adding buttons, forms, CTAs, scroll areas, or when
  the user mentions 直角、圆角、shape round、按钮风格、按钮大小、主次按钮、
  滚动条、scrollbar、全局设计风格.
---

# 全局直角风格

按钮统一 **直角**（`border-radius: 0`），不使用胶囊/圆角按钮。

## 规则

1. **禁止** `shape="round"`、`shape="circle"`（除非明确要求图标圆形按钮）。
2. 使用默认 `a-button`，不要为「好看」加圆角。
3. 全局样式在 `web/src/styles/ui.css`，已覆盖 `.arco-btn` 与 `shape-round` 覆盖。
4. 新页面/组件沿用直角；发现 `shape="round"` 应删除。

## 尺寸与主次（统一）

1. **默认用中号**：内容区 CTA、区块标题旁操作、表单主操作，**不要**用 `size="mini"` / `size="small"` 拉开层级。
2. **主次靠样式**：`type="primary"` 主操作；默认/`outline` 次要；`type="text"` 轻操作（表格行内、辅助链接）；危险/警示用 `status`。
3. **列表操作列**可继续 `type="text"`（与列表页规约一致），仍避免再缩成 `mini`。
4. 登录/营销全幅页可用 `size="large"`；其余后台页默认中号即可。

## 滚动条（全局隐藏）

1. **所有可滚动区域隐藏滚动条**，仍可用滚轮 / 触控板 / 触控滑动；实现集中在 `web/src/styles/ui.css`。
2. **禁止**各页再写 `scrollbar-width: thin`、`scrollbar-color`、显式 `::-webkit-scrollbar` 装饰（宽度/颜色/圆角）。
3. 局部只需保留 `overflow` / `overscroll-behavior` 等滚动行为；不要重复隐藏滚动条样式。
4. 新页面、嵌套面板、横向 Tab 导航一律遵循；发现可见滚动条应改回依赖全局规则。

## 示例

```vue
<!-- ✅ 同尺寸，样式分主次 -->
<a-button type="primary">配置访问策略</a-button>
<a-button>刷新</a-button>
<a-button type="text">详情</a-button>

<!-- ❌ 靠缩小尺寸做层级 -->
<a-button type="primary" size="mini">配置</a-button>
<a-button size="small">刷新</a-button>
```

```vue
<!-- ✅ -->
<a-button type="primary">新建</a-button>

<!-- ❌ -->
<a-button type="primary" shape="round">新建</a-button>
```

```css
/* ✅ 只声明滚动行为 */
.panel { overflow-y: auto; }

/* ❌ 局部再画滚动条 */
.panel {
  scrollbar-width: thin;
  scrollbar-color: rgba(...) transparent;
}
```

## 范围

列表页、表单页、详情 Hero / Tab 内容区、弹窗 footer、登录与营销页按钮、布局主滚动区与嵌套滚动面板均适用。
