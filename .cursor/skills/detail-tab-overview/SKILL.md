---
name: detail-tab-overview
description: >-
  DevOps 详情页 Tab 内「顶栏概览 + 指标格 + 卡片列表」产品化布局。
  Use when redesigning detail page tabs (详情 Tab)、tab toolbar、指标卡、
  DeployUnit/Env detail tabs, OperationLogPanel overview, or when the user
  mentions Tab 顶栏、指标格、detail-tab-overview、产品化 Tab.
---

# 详情 Tab 顶栏概览规约

多 Tab 详情页中，**每个 Tab 的内容区**优先采用：**顶栏概览（标题 + 说明 + 操作）→ 4 列指标格 → `detail-block` 列表/表格**。与 `detail-page-hero` 配合：Hero 管页级，本规约管 Tab 内。

## 何时使用

- 新建或改版详情页的某个 Tab（部署配置、实例、审计等）
- 用户说 Tab「不够产品化」、只有 toolbar + 裸表格
- 需要与部署单元详情页统一的指标卡风格

## 结构（Tab 内自上而下）

```
detail-tab-panel
├─ [可选] Alert / 进行中横幅（仅该 Tab 相关）
├─ DetailTabOverviewShell 或业务 *TabOverview 组件
│  ├─ 标题 h3（15px 粗体）+ 一句说明（12px muted）
│  ├─ 右侧操作区（刷新 / 主 CTA）
│  └─ 4 列指标格（dt-tab-metrics）
│     ├─ DetailTabMetricChip × 3（第 1 项 highlight）
│     └─ DetailTabStatusPanel（与普通卡片同边框，Tag / 摘要）
└─ detail-block（表格 / 列表 / 表单块）
   └─ detail-block-title（可选）
```

> **禁止**：Tab 内再包 `page-panel`（会与 `detail-tabs-card` 双层卡片，见 `detail-page-hero`）。

## 共享组件（`web/src/components/shared/`）

| 组件 | 用途 |
|------|------|
| `DetailTabOverviewShell` | 标题 + subtitle + `#actions` + `#metrics` 栅格 |
| `DetailTabMetricChip` | 指标卡；`#icon` slot；`highlight` / `mono` |
| `DetailTabStatusPanel` | 第 4 列状态区；紫左边线 |

指标格响应式：4 列 → 960px 下 2 列 → 560px 下 1 列（已在 Shell 内实现）。

## 实现模式

### A. 业务 Tab 概览组件（推荐）

Tab 数据在页面或 composable 中，抽 `XxxTabOverview.vue`：

```vue
<DetailTabOverviewShell title="运行实例" subtitle="…">
  <template #actions><!-- 按钮 --></template>
  <template #metrics>
    <DetailTabMetricChip label="…" :value="…" highlight>
      <template #icon><icon-desktop /></template>
    </DetailTabMetricChip>
    …
    <DetailTabStatusPanel label="…"><!-- Tag --></DetailTabStatusPanel>
  </template>
</DetailTabOverviewShell>
```

参考：`DeployUnitInstancesTabOverview.vue`、`DeployUnitDeploysTabOverview.vue`、`DeployUnitAppConfigOverview.vue`。

### B. 内嵌面板开关（审计类）

`OperationLogPanel` 设 `show-overview-header` + `kind-filterable`，自带指标与筛选，**勿**再包 `show-toolbar`。

```vue
<OperationLogPanel
  :deploy-unit-id="id"
  show-overview-header
  kind-filterable
/>
```

### C. 部署配置 View

使用 `WorkloadConfigViewShell` + `WorkloadConfigMetric`（`deploy-workload-config/shared/`），逻辑同 Shell，文案偏「期望运行规格」。

## 文案与视觉

1. **标题**：业务名（运行实例、部署记录），不用「XXX 列表」作主标题。
2. **说明**：一句交代「管什么 + 变更如何生效」。
3. **指标**：3 个数字/状态 + 1 个 StatusPanel；首项 `highlight`。
4. **图标**：可选、小号、灰色（`var(--color-text-3)`），不用紫色底块或左边线强调。
5. **按钮**：直角、中号；主操作 `type="primary"` 放 actions 最右（见 `ui-square`）。
6. **表格**：包在 `detail-block` 内，`size="small"`；标题用 `detail-block-title`。

## 与运行面概览的分工

| 区域 | 内容 |
|------|------|
| Hero 下常驻卡片（如运行面概览） | **观测态**：健康、就绪、运行域、诊断 |
| Tab 内概览 | **该 Tab 维度**：期望配置、实例数、部署记录、审计 |

同一字段不要在 Hero 概览与 Tab 顶栏重复堆砌。

## 检查清单

- [ ] Tab 内无嵌套 `page-panel`
- [ ] 有 OverviewShell 或等价顶栏，非仅 `tab-toolbar`
- [ ] 3+1 指标格或业务 View 指标格
- [ ] 主列表在 `detail-block` 内
- [ ] 操作按钮在顶栏右侧，非散落在表格上方小字
- [ ] disabled 主按钮带原因（`disabled-button-reason`）

## 参考实现

- 全貌：`DeployUnitDetailPage.vue`（5 Tab 均已对齐）
- 运行面（页级，非 Tab）：`DeployUnitWorkloadOverviewCard.vue`
- 设计文档：`server/mdeploy/deploy_unit/DEPLOY_CONFIG_UI.md` §2、§5

## 反例

- Tab 内只有右对齐刷新 + 灰字「就绪 1/1」
- 指标用 `a-descriptions` 或无边框纯文本行
- 第四列再用一个 MetricChip 塞长 Tag 列表（应用 StatusPanel）
- Overview 与 `detail-block` 之间无间距（Shell 已 `margin-bottom: 16px`）
