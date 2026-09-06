---
name: backend-catalog
description: >-
  DevOps 全局约束：业务枚举/下拉选项由后端统一维护 catalog，经 GET /{module}/catalog
  下发；前端禁止再维护一份 OPTIONS 常量。
  Use when adding enums, select options, status labels, filter dropdowns, catalog
  APIs, or when the user mentions catalog、字典、OPTIONS、枚举双份维护、筛选项数据源.
---

# 后端统一维护 Catalog（全局约束）

**catalog 接口，统一后端维护 catalog，这个是全局设计。**

业务枚举的 **取值常量** 与 **中文标签/说明** 只在后端维护一份，通过 catalog HTTP 接口下发；前端只做缓存与展示，**禁止**再写死 `*_OPTIONS` / `TYPE_LABELS` 与后端并行维护。

## 规则

1. **权威源在后端**：枚举值写在模块 `enum.go` / `status.go` / `labels.go`；展示字典写在同模块 `catalog.go`（或 `enum_catalog.go`），与常量同源。
2. **统一选项契约**：使用 `devops/server/pkg/catalog.Option`（`value` / `label` / 可选 `description` / `hint` / `detail` / `color` / `disabled` / `group`）。
3. **统一路由**：`GET /api/devops-server/v1/{module}/catalog`，固定路径必须注册在 `/{id}` **之前**。
4. **前端接入**：`web/src/utils/{module}.js` 用 `ensure*Catalog()` + `createCatalogLoader`（见 `catalogLoader.js`）拉取并填充导出数组；页面 `onMounted` **先** `await ensure*Catalog()` 再渲染筛选项。
5. **禁止双份**：不要在前端新增与后端同义的 OPTIONS 常量；改标签/增减枚举只改后端 catalog（及 enum 校验）。
6. **纯 UI 可留前端**：徽章色、layout tip、与业务枚举无关的文案可留在前端。

## 例外：Job Runner

| 路径 | 用途 |
|------|------|
| `GET /job/catalog` | Runner 参数目录（历史占用） |
| `GET /job/enum-catalog` | Job 状态 / 用途等字典 |

新模块不要再拆两条；优先单一 `/catalog`。

已有模板技术栈：`GET /template/catalog-options`（历史命名，新模块统一用 `/catalog`）。

## 已覆盖模块

| 模块 | 路径 |
|------|------|
| resource | `GET /resource/catalog` |
| environment | `GET /environment/catalog` |
| facility | `GET /facility/catalog` |
| secret | `GET /secret/catalog` |
| crontab | `GET /crontab/catalog` |
| pipeline_events | `GET /pipeline_events/catalog` |
| job（枚举） | `GET /job/enum-catalog`（含 statuses / purposes / **categories 树**） |
| job（Runner） | `GET /job/catalog` |
| job（二级动态） | `GET /job/subcategories?category=` |
| template | `GET /template/catalog-options` |
| permission | `GET /permission/catalog`（domains / actions / apply_hints / builtin_roles / permissions） |
| access_request | `GET /access_request/catalog`（statuses / grant_types / view_modes） |

## 新增模块清单

后端：

1. `{module}/catalog.go`：`DefaultXxxCatalog()`，选项用 `catalog.Opt(...)`。
2. `api/api.go`：注册 `GET /catalog`（Auth + 与列表同级角色）。
3. Handler：`response.Success(w, xxx.DefaultXxxCatalog())`。

前端：

1. `api/*.js`：`XxxCatalog: () => client.get('.../catalog')`。
2. `utils/*.js`：`ensureXxxCatalog` + `reactive([])` 导出数组（`replaceArray` splice，保证模板刷新）。
3. 使用筛选项的页面：`onMounted` 首行 `await ensureXxxCatalog()`。

## 反例

```js
// ❌ 前端再维护一份
export const ENV_TYPE_OPTIONS = [
  { value: 'dev', label: '开发' },
]
```

```js
// ✅ 从 catalog 填充
export const ENV_TYPE_OPTIONS = []
export async function ensureEnvironmentCatalog() { ... }
```

```go
// ✅ 后端权威
func DefaultEnvironmentCatalog() *EnvironmentCatalog {
  return &EnvironmentCatalog{
    Types: []*catalog.Option{
      catalog.Opt(string(TYPE_DEV), "开发"),
    },
  }
}
```
