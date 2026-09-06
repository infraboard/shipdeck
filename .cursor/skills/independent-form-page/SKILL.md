---
name: independent-form-page
description: >-
  DevOps 后台复杂创建/编辑必须用独立页面，禁止用 Modal/Drawer 承载复杂表单。
  Use when creating or editing multi-section forms, facility/env/resource create-edit,
  or when the user mentions 独立页面、复杂表单、弹窗表单、Modal 编辑、Drawer 表单.
---

# 复杂表单：独立页面（必须遵守）

> 设计原则：**复杂页面都独立**。创建与编辑采用独立路由页，不要用弹窗/抽屉硬塞多分组表单。

## 必须独立成页的情形

满足任一条件即须独立页面（禁止 `a-modal` / `a-drawer` 作为主编辑壳）：

1. 表单超过约 **6～8 个字段**，或存在 **2 个及以上分组**（基本 / 接入 / 网络 / 注入等）
2. 含 Markdown 长文本、多行说明、多选负责人、嵌套列表等重交互
3. 需要 Hero 标题区、取消/保存主操作、足迹返回
4. 用户明确要求「独立页面」或「复杂页面独立」

简单确认（删除确认、单字段开关）仍可用 `Modal.confirm` / 轻量弹窗。

## 页面结构

统一走详情/表单 Hero 壳（见 `detail-page-hero` skill）：

```
page-container
└─ detail-hero-page
   ├─ detail-hero（返回 | 标题+标签 | 取消+保存）
   └─ detail-body
      └─ form-card (page-panel)
         └─ a-form（分区 section-title + form-grid）
```

- 新建：`/resources/.../create` 或 `/parent/:id/child/create`
- 编辑：`/resources/.../:id/edit`
- `meta.activeMenu` 指向业务列表；返回用 `useFootprintBack`，fallback 到父详情或列表（见 `footprint-back`）

## 列表 / 详情 Tab 内怎么做

Tab 或列表区只做：

- 展示、筛选、完整度等摘要
- 「新建」→ `router.push` 独立创建页
- 「编辑」→ `router.push` 独立编辑页
- 「删除」→ 确认框即可

**禁止**在 Tab 内用大 Modal 塞完整创建/编辑表单。

## 反例

- 环境公共设施：在「公共设施」Tab 弹窗里编辑 20+ 字段
- 密钥/Agent 等多分组配置塞进 Drawer
- 用 `a-modal width="720px"` 滚动塞满折叠面板充当编辑页

## 正例

- 环境：`/resource/environments/create`、`/resource/environments/:id/edit`
- 公共设施：`/resource/environments/:envId/facilities/create`、`.../facilities/:id/edit`
- Agent / Secret 等现有 FormPage

## 与其它规约

- 按钮直角：`ui-square`
- Hero / 表单壳：`detail-page-hero`
- 返回：`footprint-back`
