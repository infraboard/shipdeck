---
name: space-delivery-ia
description: >-
  空间「交付配置」Tab 的完整 IA：Hub 多卡（构建/发版/质量），复杂编辑独立页；
  不拆薄 Tab、不把阈值表单塞进 Tab。Use when editing ProjectDetail delivery tab,
  build/release/quality policy forms, SPACE_DELIVERY_SETTINGS, or 交付配置.
---

# 空间交付配置 IA

权威文档：`server/mdeploy/SPACE_DELIVERY_SETTINGS.md`。

## 一句话

`?tab=delivery` = **策略 Hub**（摘要 + 完整度 + 跳转），不是表单页。  
构建 / 发版 / 质量门禁（空间覆盖）是 **同 Tab 多卡**，不是多个顶层 Tab。

## 项目详情 Tab 地图（勿随意增删）

| key | 职责 |
|-----|------|
| `basic` | 空间身份与元数据；可放交付完整度芯片跳转 |
| `members` | 成员与准入申请 |
| `credentials` | 身份 + 密钥 Hub |
| `delivery` | CI/CD **策略** Hub |
| `deploy-stats` | 部署**观察**（次数/成功率/应用排行）；权威 [DEPLOY_STATS.md](../../../docs/DEPLOY_STATS.md)。不是策略 |
| `ai` | 助手 / 智能体 / 知识 |
| `events` | 操作记录 |

## 交付 Hub 结构

```
DetailTabOverviewShell（指标：构建 / 发版 / 质量或准入 / 完整度）
└─ 策略入口卡片网格
   ├─ 构建策略 → /project/:id/build-policy/edit
   ├─ 发版策略 → /project/:id/release-policy/edit
   └─ 质量门禁（空间）→ /project/:id/quality-policy/edit  （可选能力）
```

## 质量门禁分层（与 artifact DESIGN 一致）

| 层 | 入口 | 内容 |
|----|------|------|
| 平台 | 系统设置 · 质量门禁 | 四档 × 六项基线 |
| 空间 | 交付 Hub 第三卡 → 独立页 | 默认沿用系统；可加严 overlay（禁止默认改松） |
| 环境 | 环境 · 质量门禁 | 仅 `gate_enabled` / `on_fail` |
| 服务 | 服务表单 | 仅 `criticality` |
| 制品 | 详情 / 选版 | 仅 Eval 结果 |

## 禁止

- 在 `delivery` Tab 内联编辑四档阈值
- 拆 `?tab=build` / `?tab=release` / `?tab=quality` 导致空壳 Tab
- 把质量阈值塞进发版策略大表单（发版管路径/SoD/审批；质量管证据阈值）
- 与 `deploy_config`、AppService language/Dockerfile 混写

## 何时才考虑拆 Tab

仅当交付域出现 **第二套完全不同的用户任务**（例如「策略」vs「运行中的流水线实例列表」），且后者内容密度足够独立成 Overview+列表。策略类配置继续留在 `delivery` Hub。

**部署统计**（`docs/DEPLOY_STATS.md`）：运行评估，不是策略；走 `?tab=deploy-stats`，禁止塞进 `delivery` Hub。Hub 顶栏只留一颗跳转芯片「最近 7 天部署 N · 去统计」（`window=7d`）。
