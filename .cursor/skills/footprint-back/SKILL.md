---
name: footprint-back
description: >-
  DevOps 全局「足迹返回」导航规约：有浏览历史则返回上一页，否则落到业务列表页。
  Use when implementing back buttons, 返回, cancel navigation, detail/form page
  goBack, or when the user mentions 足迹、history back、返回逻辑.
---

# 足迹返回（全局）

所有「返回 / 取消」统一走足迹逻辑，禁止写死 `router.push(列表)` 或无脑 `router.back()`。

## 规则

1. **有足迹**（`history.state.back` 存在）：`router.back()`，回到来源页（列表、详情、其他业务页均可）。
2. **无足迹**（直达、新标签、刷新后无 back）：`router.push(fallback)`，落到**当前业务的列表页**。
3. 每个业务传入自己的 `fallback`，例如 `{ name: 'AgentList' }` / `{ name: 'SecretList' }`。

## 用法

```js
import { useFootprintBack } from '@/composables/useFootprintBack'

const { goBack } = useFootprintBack({ name: 'AgentList' })
```

实现：`web/src/composables/useFootprintBack.js`

## 适用场景

- 详情页 Hero 返回按钮
- 新建/编辑页「返回」「取消」
- 提交成功后的离开导航（优先足迹，便于从详情进编辑再回到详情）

## 反例

```js
// ❌ 永远回列表，丢失跨页来源
router.push({ name: 'AgentList' })

// ❌ 无历史时可能退出站点或空白
router.back()
```

## 与详情 Hero

详情页返回按钮必须使用本 composable；规约见 `detail-page-hero` skill。
