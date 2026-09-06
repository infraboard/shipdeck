---
name: tab-anchor
description: >-
  DevOps 全局「Tab 页锚定」规约：详情/多标签页必须把当前 tab 同步到 URL query，
  刷新与分享可恢复。Use when adding a-tabs, detail page tabs, tab panels,
  or when the user mentions tab 锚定、?tab=、刷新丢 tab、标签页状态.
---

# Tab 页锚定（全局，必须遵守）

> **凡页面有可切换的标签页（`a-tabs`），必须做 URL 锚定。**  
> 禁止仅用内存 `ref` 存 activeTab：刷新后状态丢失、链接无法分享到指定 tab。

## 规则

1. **query 键**：默认用 `?tab=<key>`（勿用 hash、勿用 sessionStorage）。
2. **合法 key**：白名单校验；非法 / 缺失 → 回落默认 tab（通常 `basic`）。
3. **默认 tab**：`basic`（或业务默认）时**去掉** `tab` query，URL 保持干净。
4. **双向同步**：
   - 用户切换 tab → `router.replace({ query })` 写入（不 `push`，避免污染历史）。
   - URL / 前进后退变化 → 更新 `activeTab`。
5. **程序切 tab**：只改 `activeTab.value = 'xxx'`，由 composable 写回 URL；勿只改 query 却不同步 ref。
6. **跨页回跳**：从子页返回某 tab 时带 `query: { tab: 'facilities' }` 等。

## 用法（必须）

```js
import { useTabAnchor } from '@/composables/useTabAnchor'

const { activeTab } = useTabAnchor(['basic', 'facilities', 'asset-sync', 'events'])
```

```vue
<a-tabs v-model:active-key="activeTab" type="line">
  <a-tab-pane key="basic" title="基础信息">...</a-tab-pane>
  <a-tab-pane key="events" title="操作记录">...</a-tab-pane>
</a-tabs>
```

实现：`web/src/composables/useTabAnchor.js`

### 切 tab 时还要拉数据

在页面里**额外** `watch(activeTab, ...)` 做副作用即可，不要复制一套 URL 同步逻辑：

```js
const { activeTab } = useTabAnchor(['basic', 'versions', 'events'])

watch(activeTab, (tab) => {
  if (tab === 'versions') loadVersions()
})
```

## 适用场景

- 资源详情页（Env / Secret / Job / App / Project / DeployUnit…）
- 任何带 `a-tabs` 且切换有业务意义的后台页
- 新建详情页、给旧详情补 tabs

## 实现清单

- [ ] `useTabAnchor([...合法 tabs])`，默认含 `basic`
- [ ] `a-tabs v-model:active-key="activeTab"`
- [ ] 子页返回指定 tab 时带 `query.tab`
- [ ] 无自造 `sessionStorage` / 仅 `onMounted` 读一次 query 却不写回

## 参考实现

- `EnvDetailPage.vue`
- `SecretDetailPage.vue`

## 反例

```js
// ❌ 只存内存，刷新丢 tab
const activeTab = ref('basic')

// ❌ 只在 onMounted 读 query，切换时不写回 URL
onMounted(() => {
  if (route.query.tab === 'events') activeTab.value = 'events'
})

// ❌ push 导致每次切 tab 堆一层历史
router.push({ query: { tab } })
```

## 与其它规约

- 详情 Hero + tabs 壳：`detail-page-hero`
- 返回：`footprint-back`
