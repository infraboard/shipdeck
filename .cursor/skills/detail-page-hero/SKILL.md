---
name: detail-page-hero
description: >-
  DevOps 后台资源详情/编辑页的全局 UI 规约：Hero 头图区 + 卡片内容区。
  Use when creating or redesigning detail pages (详情页), create/edit form pages
  (新建/编辑页), resource detail views, Agent/Secret/Job/Pipeline detail or form,
  or when the user mentions hero 风格、卡片+标签页、detail page layout.
---

# 详情页 Hero 规约

后台资源详情页统一采用 **Hero + 卡片 + 标签页**。列表页抽屉详情、简单 `a-descriptions` 铺满整页均不符合本规约。

## 何时使用

- 新建 `/xxx/:id` 详情路由页
- 把抽屉/弹窗详情升级为独立页
- 用户要求「详情页」「hero」「卡片+标签页」

## 页面结构（自上而下）

**多 Tab 详情**（资源信息维度多、需切换视图）：

```
page-container
└─ detail-hero-page
   ├─ detail-hero
   └─ detail-body
      └─ detail-tabs-card (page-panel)   # 唯一外层卡片，承载 Tab 顶栏
         └─ a-tabs
            └─ detail-blocks / detail-block
```

**无 Tab 单页**（审计审阅、简单确认、字段块 ≤3 且无第二视图）：

```
page-container
└─ detail-hero-page
   ├─ detail-hero
   └─ detail-body
      └─ detail-blocks                  # 直接平铺，禁止再包一层 page-panel
         ├─ detail-block (page-panel 语义块)
         ├─ detail-block
         └─ detail-block
```

> **禁止卡片套卡片**：无 Tab 时不要把多个 `detail-block` 再塞进一个大 `page-panel` 里（双重边框、浪费纵向空间）。每个语义块自己就是一张卡。

## Hero 规则（全局）

1. **三栏顺序固定**：`返回` → `标题区` → `操作区`，不要把返回塞进标题行内部。
2. **返回与操作均相对 Hero 垂直居中**：`.detail-hero` 使用 `align-items: center`。
3. **资源名是第一视觉**：大标题用资源名称，不要用「XXX 详情」盖过名称。
4. **控制高度**：Hero 紧凑，`padding` 约 `16px 24px`，标题约 `22px`，禁止过高空白。
5. **标题区内容**：名称 + 1～3 个状态标签 + 一句描述；返回仅为图标按钮。
6. **氛围**：使用全局类 `.detail-hero`（`web/src/styles/page.css`）。禁止紫系渐变、大面积 glow、emoji。
7. **按钮直角**：操作区按钮遵循全局直角风格，禁止 `shape="round"`（见 `ui-square` skill）。
8. **返回用足迹**：`useFootprintBack({ name: 'XxxList' })`，有历史回上一页，否则回业务列表（见 `footprint-back` skill）。
9. **Tab 必须锚定**：有 `a-tabs` 时必须用 `useTabAnchor`，把当前 tab 同步到 `?tab=`（见 `tab-anchor` skill，全局强制）。

## 标签页 + 多区块规则

1. **有 Tab**：Hero 下方**一块** `.detail-tabs-card.page-panel` 承载 tabs；Tab 内再用 `.detail-blocks`。
2. **无 Tab**：Hero 下方 `.detail-body > .detail-blocks` 直接平铺多个 `.detail-block`，**不要再包外层** `page-panel`（见上文「无 Tab 单页」）。
3. **Tab 即卡片顶栏**（全局主题，禁止页内私改）：
   - 卡片 `padding: 0`；底线用 Arco `nav::before` 全宽，与卡片左右边相接。
   - 选中 ink **必须** `bottom: 0` 压在灰线上（与灰线共一线）；禁止 `bottom: -1px`（会被 `.arco-tabs-nav-tab` 的 `overflow:hidden` 裁成双线）。
   - 项间距改 `.arco-tabs-tab`，勿改 `.arco-tabs-nav-tab`。
   - token：`--detail-tabs-*`（`theme.css`），实现：`page.css`。
4. 标签页使用 `a-tabs type="line"`；基础信息默认合并为**一个**「基础信息」tab，不要拆成概览/运行/配置多个空 tab。
5. **Tab URL 锚定（必须）**：有 tabs 时用 `useTabAnchor`（见 `tab-anchor` skill）；**单页无 tab 则不需要**。
6. 区块内用 **线条边框**（`.detail-block`）+ `.detail-field` 网格，禁止 `a-descriptions` / table。
7. **Tab 内容顶栏**：有摘要指标或主操作的 Tab，用 `DetailTabOverviewShell` 指标格布局，见 **`detail-tab-overview` skill**（禁止 Tab 内再套 `page-panel`）。
8. 通栏字段加 `.is-full`（如 ID、描述）；空值用 `-` 并可选 `.is-muted`。
9. 密钥类字段永远脱敏；空态：loading 用 `a-spin`，无数据用 `a-empty`。

## 布局与宽度

`page-container` 全宽，左右留白由 `BackendLayout` 控制。详情页不要再设 `max-width`。

## 实现清单

- [ ] 路由 `/resource/:id`，`meta.activeMenu` 指向列表
- [ ] 使用 `.detail-hero-page` / `.detail-hero` / `.detail-hero-back` / `.detail-hero-main` / `.detail-hero-actions`
- [ ] DOM 顺序：返回 → 标题区 → 操作区；左右两侧垂直居中
- [ ] 多 tab 时单 tab「基础信息」+ `.detail-blocks`；**无 tab 时 blocks 平铺、无外层大卡片**
- [ ] 多 tab 时使用 `useTabAnchor`（见 `tab-anchor`）

## 新建 / 编辑页（同 Hero 壳）

与详情页共用 Hero 三栏，下方为表单卡片（不必强制 tabs）：

```
page-container
└─ detail-hero-page
   ├─ detail-hero
   │  ├─ detail-hero-back
   │  ├─ detail-hero-main     # 编辑：资源名；新建：「新建 Xxx」+ 标签
   │  └─ detail-hero-actions  # 取消 + 主操作（保存/创建）
   └─ detail-body
      └─ form-card (page-panel)
         └─ a-form
```

- 编辑态标题用**资源名称**，标签标「编辑」；新建态标题用「新建 Xxx」。
- 主操作放在 Hero 右侧，表单区不再重复底部按钮条。
- 返回仍走 `useFootprintBack`。
- **复杂创建/编辑禁止 Modal/Drawer**：见 `independent-form-page` skill（必须遵守）。

## 列表页

资源列表页用 **两栏 Hero（无返回）+ 工具栏 + 表格卡片**，规约见 `list-page-hero` skill。

## 参考实现

- 多 Tab 详情：`DeployUnitDetailPage.vue`（Tab 顶栏见 `detail-tab-overview`）、`AgentDetailPage.vue` / `SecretDetailPage.vue`
- 无 Tab 平铺：`BreakglassEventDetailPage.vue`（破窗审阅）
- 表单：`AgentFormPage.vue` / `SecretFormPage.vue`
- 样式：`web/src/styles/page.css`（`.detail-hero*`）

## 反例

- 返回嵌在标题文字同一行的 flex 子项里导致相对描述偏上
- Hero 过高、大段空白
- 「返回」带长文案「返回列表」或独占一行
- 右侧按钮贴顶不对齐
- 用 `a-descriptions` / table 展示详情字段
- 把同属基础信息的内容拆成多个空 tab
- **无 Tab 单页仍用大 `page-panel` 包住多个 `detail-block`（卡片套卡片）**
- 整页继续用 `a-drawer`
