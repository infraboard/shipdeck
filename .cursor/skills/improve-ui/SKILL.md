---
name: improve-ui
description: >-
  Audit a DevOps web surface against this repo's own design skills, prove
  drift, and (when asked to 优化/修) implement using existing tokens only.
  Use when the user asks 对照规约、设计漂移、UI 审计、只审不改, or to improve
  an existing page without replacing its identity.
---

# Improve UI（本仓库适配）

改编自 [ibelick/improve-ui](https://www.ui-skills.com/skills/ibelick/improve-ui)。保留「对照现有系统举证」；去掉换身份、换栈、只写 `design-plans/` 不改代码的默认。

先读 `ui-product-first`。冲突以仓库 skill 为准。

## 何时动手、何时只审

- 用户说 **审计 / 对照 / 漂移 / 只审不改**：不改 `web/`，只出 Findings。
- 用户说 **优化 / 修 / 打磨 / 落地**：举证后直接改代码，复用现有 token/组件。
- 不要为「更好看」发明新布局家族；列表仍走 `list-page-hero`，详情仍走 `detail-page-hero`。

## 1. 选定表面

只审用户指定的一条渲染路径（例如 Agent 列表）。不要把整个 `web/` 合成一个产品。

连接必须能从路由 → 组件 import → 样式/token 证到。名字像、目录近，不算连接。

## 2. 本地系统（本仓库的 DESIGN.md）

权威来源是 `.cursor/skills/` 里的产品 skill + `web/src/styles/`，不是外部色板。

```markdown
## Design language
- Audited surface:
- Design sources:
- Documented decisions:
- Governing owners and consumers:
- Explicit exceptions:
```

`Explicit exceptions` 只有被 skill 写明的例外才填；否则 `None documented`。

## 3. 举证（三条都要）

候选不是 finding。留下必须同时有：

1. **Contract** — 某条仓库 skill / token / 同任务内可见的自相矛盾。
2. **Runtime** — 该规则确实打到这块表面。
3. **Correction** — 唯一改法，且指向已有 owner（class、组件、token）。选不准则丢弃。

层级、疏密、好不好找：没有截图或用户现场证据就不要当 finding。

不要把功能 bug、权限、接口、catalog 数据源写成设计 finding（除非用户点名，或 `backend-catalog` 等 skill 直接管）。

## 4. 报告

最多 3 条。结构：

```markdown
## Design language
- …

## Findings
| # | Problem | Evidence | Proposed change | Scope | Confidence |
| --- | --- | --- | --- | --- | --- |

## Improve first
```

无存活候选：`No supported findings were found.`

只审模式：停，问要不要改。优化模式：从 Improve first 改起，再视范围改其余存活项。

出实施说明时用 [references/plan-template.md](references/plan-template.md)；优化模式把 Changes 直接落到文件，不必另存 `design-plans/`。
