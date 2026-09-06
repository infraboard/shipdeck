---
name: list-page-hero
description: >-
  DevOps 后台资源列表页的全局 UI 规约：Hero 头图区 + 工具栏 + 表格卡片；
  名称列链接详情、操作列带 Icon、高频直出 +「更多」收纳低频/删除；
  空态统一表内 #empty +「创建第一个Xxx」。
  Use when creating or redesigning list pages (列表页), resource management tables,
  Agent/Secret/Job/Pipeline list, empty state, or when the user mentions hero 风格列表、
  list page layout、管理列表页、操作列、更多、名称跳转详情、操作按钮图标、空态.
---

# 列表页 Hero 规约

后台资源列表页统一采用 **Hero + 工具栏 + 表格卡片**。禁止再用普通 `page-header` 标题行 + 独立灰底 toolbar 拼凑。

## 何时使用

- 新建 `/xxx` 资源管理列表路由
- 改造现有列表页为全局 Hero 风格
- 用户要求「列表页」「hero」「管理页」「空态」

## 页面结构（自上而下）

```
page-container
└─ list-hero-page
   ├─ detail-hero                 # 复用全局 Hero 氛围（两栏，无返回）
   │  ├─ detail-hero-main         # 1. 模块名 + 数量标签 + 一句描述
   │  └─ detail-hero-actions      # 2. 主操作（新建）
   └─ list-body
      └─ list-panel (page-panel)
         ├─ list-toolbar          # 搜索 / 筛选 / 重置
         ├─ a-table               # 空态用 #empty，勿表外再挂 a-empty
         └─ list-pagination       # 需要时显示
```

## Hero 规则（列表）

1. **两栏顺序固定**：`标题区` → `操作区`。列表页**不要**放返回按钮。
2. **模块名是第一视觉**：标题用「Xxx 管理」或业务模块名，不要用空泛「列表」。
3. **数量标签**：标题旁用 `a-tag` 展示当前筛选后的 `total`（可选但推荐）。
4. **一句描述**：说明模块用途；密钥类提醒「加密存储 / 不明文回显」。
5. **主操作在右侧**：`新建 Xxx` 放在 `.detail-hero-actions`，垂直居中。
6. **氛围**：复用全局 `.detail-hero`（`web/src/styles/page.css`）。禁止紫系渐变、大面积 glow、emoji。
7. **按钮直角**：见 `ui-square` skill，禁止 `shape="round"`。
8. **控制高度**：与详情/表单 Hero 一致，`padding` 约 `16px 24px`，标题约 `22px`。

## 工具栏 + 表格规则

1. Hero 下方**一块主卡片**（`.list-panel.page-panel`）承载工具栏与表格，不要拆成多个散落白底块。
2. `.list-toolbar`：左侧搜索，右侧筛选/重置；底部分隔线与表格区分。
3. 表格无内置 pagination 时，用 `.list-pagination` 居中放置 `a-pagination`。
4. **空态（统一，参考定时任务 `/develop/schedules`）**：
   - **必须**写在 `a-table` 的 `#empty` 插槽内；**禁止**表格外再挂 `a-empty`（会叠出默认「暂无数据」+ 二次空态）。
   - 保留工具栏与表头；空内容只替换表体。
   - 可创建资源标准写法：

```vue
<template #empty>
  <a-empty description="暂无Xxx">
    <a-button type="primary" @click="goCreate">
      <template #icon><icon-plus /></template>
      创建第一个Xxx
    </a-button>
  </a-empty>
</template>
```

   - 文案：`description` =「暂无Xxx」；CTA =「创建第一个Xxx」+ `IconPlus` + `type="primary"`。
   - 只读列表（操作记录、事件、资源检索等）可无 CTA，或「清除筛选 / 去某某」，仍放在 `#empty` 内。
5. 密钥值列永远脱敏（如 `******`），禁止明文。
6. **名称列 → 详情（全局）**：主标题用 `.primary-link` 跳转详情页；副标题（编码/内部名）用 `.muted-text`。
   - **不要**再单独放「详情」操作按钮（名称已承担入口）。
   - 参考：`JobList` / `EnvList`；样式在 `page.css`（`.name-cell` / `.primary-link`）。
7. **操作列紧凑（全局）**：`{ title: '操作', slotName: 'actions', width: …, align: 'center' }`。
   - 表头与单元格**必须居中**（`align: 'center'`）。
   - **禁止** `fixed: 'right'`，避免多余横向滚动条。
   - **行内只放高频动作**（如编辑、调试），一般 **≤ 2～3 个**带图标文字按钮。
   - **低频 / 危险动作**（删除、导出、撤销等）收进 **「更多」** `a-dropdown`。
   - **「更多」触发器**：仅用竖向省略号 `IconMoreVertical`（无「更多」文案），`class="actions-more-trigger"` + `title="更多"`，节省宽度。
   - 删除仍需二次确认；下拉里用 `.actions-more-item` / `.actions-more-danger`。
   - **列宽建议**：编辑+更多 ≈ `112`；调试+编辑+更多 ≈ `176`；仅编辑 ≈ `88`。禁止 `250+`。
   - **名称列**：必须设合理 `width`（常见 `180`～`220`）+ `ellipsis`，并留一列不设 width 吸收剩余空间，避免名称被撑满整行。
   - **操作按钮必须带图标**（`#icon`；下拉项用 `.actions-more-item`）。
   - 统一图标映射：

| 动作 | Icon |
|------|------|
| 编辑 | `IconEdit` |
| 调试 | `IconBug` |
| 更多（触发器） | `IconMoreVertical`（仅图标） |
| 导出 | `IconExport` |
| 删除 / 撤销 | `IconDelete` |
| 详情（仅当无名称链接时） | `IconEye` |
| 空态创建 | `IconPlus` |

8. **横向滚动**：默认不出现滚动条（`page.css` 对 `.page-container` 内表格使用 `table-layout: fixed` 铺满容器）。
   - 仅当字段很多、确实需要横向浏览时，给表格加 `class="table-scroll-x"`。

## 布局与宽度

`page-container` 全宽，左右留白由 `BackendLayout` 控制。列表页不要再设 `max-width`。
列宽宜紧凑：固定列用合理 `width`，弹性列（描述/邮箱等）不设死宽度并开 `ellipsis`。

## 实现清单

- [ ] 使用 `.list-hero-page` / `.detail-hero` / `.detail-hero-main` / `.detail-hero-actions`
- [ ] 使用 `.list-body` / `.list-panel` / `.list-toolbar` / `.list-pagination`
- [ ] Hero 两栏：标题区 + 新建；无返回
- [ ] 工具栏与表格同属一块 `page-panel`
- [ ] 空态在 `#empty` 内；可创建资源 CTA「创建第一个Xxx」+ IconPlus；禁止表外再挂 empty
- [ ] 名称列 `.primary-link` → 详情；操作列无重复「详情」
- [ ] 操作列高频直出 +「更多」收纳低频/删除；列宽紧凑
- [ ] 操作按钮与「更多」菜单项均带对应 Icon

## 与详情 / 表单页

| 页面 | Skill | Hero 差异 |
|------|-------|-----------|
| 列表 | `list-page-hero` | 两栏，无返回；主操作=新建 |
| 详情 | `detail-page-hero` | 三栏，有返回；主操作=编辑 |
| 新建/编辑 | `detail-page-hero` | 三栏，有返回；主操作=保存/创建 |

返回逻辑见 `footprint-back` skill（列表页本身一般不需要）。

## 参考实现

- **空态标准**：`web/src/pages/develop/CronScheduleList.vue`
- `web/src/pages/ops/GatewayListPage.vue`
- `web/src/pages/ops/EnvList.vue`
- `web/src/pages/develop/JobList.vue`（名称链接 + 带图标的调试/编辑/更多）
- `web/src/pages/develop/SecretList.vue`
- `web/src/pages/develop/AgentList.vue`
- 样式：`web/src/styles/page.css`（`.detail-hero*`、`.list-*`、`.name-cell`、`.primary-link`、`.actions-more-*`）

## 反例

- 普通 `h1.page-title` + 右侧大按钮，不用 Hero 氛围
- 搜索条与表格各占一块独立卡片，视觉割裂
- Hero 里塞搜索框或表格
- 列表页放「返回」按钮
- 密钥值明文展示
- 名称纯文本 + 操作列再放「详情」
- 操作列平铺「详情 / 调试 / 编辑 / 导出 / 删除」导致过宽
- 删除、导出等低频项不进「更多」
- 操作列为纯文字按钮、不带 Icon
- 「更多」写成「图标+更多」文案，把操作列撑爆
- 名称列不设 width，在 `table-layout: fixed` 下占满剩余宽度
- **表外 `a-empty` + 表内默认「暂无数据」叠两层**
- 空态做成独立大空白卡片、藏掉工具栏/表头
- 空态 CTA 花式文案（「上架第一个」「编排第一个」「登记可用版本」等）；统一「创建第一个Xxx」
