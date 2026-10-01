# 空间交付配置（构建策略 · 发版策略 · 质量门禁）

> **状态：已落地（含质量门禁空间层，2026-09-13）**  
> 权威入口：空间详情 → **交付配置** Tab（`?tab=delivery`）。  
> IA 规约：`.cursor/skills/space-delivery-ia`、`.cursor/rules/holistic-product-design.mdc`。

## 一句话

空间级 CI/CD **策略**分域建模、分 API；UI **合成一个**「交付配置」Hub（多卡摘要 → 各自独立编辑页）。  
**不是** `deploy_config`，也**不是** AppService 上的 language/Dockerfile。  
**不要**为策略子项再拆顶层 Tab（禁止 `build` / `release` / `quality` 空壳 Tab）。

## 边界

| 概念 | 归属 | 管什么 |
|------|------|--------|
| **空间构建策略** `SpaceBuildPolicy` | `flow/space_build_policy` | 默认构建模板、Agent 标签、制品约定、超时 |
| **空间发版策略** `SpaceReleasePolicy` | `mdeploy/space_release_policy` | 晋升模板、change_ref、SoD、回上一版（默认一次做完，可关）、审批 Provider、通知 Webhook、**默认路径档 / 类型序**、**发布阶段**（每个环境环节里的预发 / 灰度 / 正式；开发与测试默认只有正式，生产默认三段都开）。默认晋升模板是「制品晋升」：同一 digest 推仓库再登记到目标环境，一次最多 8 个已绑定服务 |
| **空间质量门禁**（可选） | `flow/artifact` 空间 overlay | 默认**沿用**系统四档；空间可 **加严**覆盖；不在此改环境 warn/block |
| **DeployConfig** | `mdeploy/deploy_config` | 部署单元 / 公共配置块与发布 |
| **服务构建配置** | `flow/application` AppService 列 | language、build_command、dockerfile_* |
| **平台质量基线** | 系统设置 · 质量门禁 | 四档 × 六项数字；全站默认。另有可选的发布验证，只在生产认测试或集成环境正式阶段、公网入口的成功证据 |
| **环境门禁模式** | 环境 · 质量门禁 | 仅 `gate_enabled` / `on_fail` |

## 会话阶段（策略勾选）

预发、灰度、正式是**发布会话里的阶段**，不是发版单环境卡上的第二轴。只在发版策略页按环境类型勾选。正式固定勾选，排在最后。勾选表示：该环境类型的会话必须包含这一阶段，并且新建发版单时为该环境预填对应用途的验证轨。开单时把列表抄进环境的 `required_phases`，之后改策略不影响在途单。交付 Hub 摘要例如「生产会话：预发 → 灰度 → 正式；开发 / 测试会话：仅正式」。不新开 Tab，不在发版单上改开哪几步，也不再抄进环境的 `phases[]`。

| 环境类型 | 默认 |
|----------|------|
| 开发、测试、集成、灾备 | 只有正式 |
| 生产 | 预发、灰度、正式 |

表上的行是环境类型。勾选的是该类型会话里要走的阶段，不把「预发」再列成一种环境。集成是环境，不是会话阶段。路径上若还留着旧的 `type=pre` 环境，它自己的会话只有正式，不在这张表里再配一遍。

空间可以给测试勾上预发或灰度做演练，也可以从生产去掉预发或灰度。热修不读这张表，只有正式。小流量不是会话阶段，是正式方式为金丝雀时的权重。

验证账号也在发版策略页绑定：环境类型（测试 / 预发 / 生产）+ 契约里的名字 → 一条已有凭证。页上不写密码。正式发布后的回归用生产这条绑定。权威说明见 [apprelease/DESIGN.md](./apprelease/DESIGN.md) §4.6.11、§4.6.13。

## 为什么两套而不是一张大表

- 包边界已是 flow（构建）vs mdeploy（发版）；一张表会跨域抢归属。  
- 权限、演进节奏、密钥脱敏（发版 webhook secret）各自独立。  
- 行业也是 Settings 下 CI / Deploy 并列，后端仍分域。

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/devops-server/v1/space_build_policy?namespace=` | 无记录返回空默认（200） |
| PUT | `/api/devops-server/v1/space_build_policy` | upsert；需 `mcenter.namespace:manage` |
| GET | `/api/devops-server/v1/space_release_policy?namespace=` | 同上；secret 脱敏 |
| PUT | `/api/devops-server/v1/space_release_policy` | upsert；`approval_webhook_secret` 省略则保留旧值 |
| GET | `/api/devops-server/v1/artifact/space-quality-policy?namespace=` | 无记录 `mode=inherit`；含 `system_baseline` / `effective` |
| PUT | `/api/devops-server/v1/artifact/space-quality-policy` | `inherit`\|`custom`；custom 默认禁止比系统更松 |

表名：`mflow_space_build_policies` · `mdeploy_space_release_policies` · `mflow_space_quality_policies`（`namespace` 唯一）。

## 迁移（发版）

原 `namespaces.extras` 的 `apprelease.*` 键：

1. **读**：策略表优先；空则回落 extras 并 **自动落库迁移**。  
2. **写**：只写策略表，并 strip 对应 extras。  
3. 基础信息页 **不再** 编辑这些字段。

## 操作记录

空间详情 `?tab=events` 使用 `space_code` + `namespace_id` 聚合：

| 来源 | 落库 | 可见 |
|------|------|------|
| 空间基础信息 / 成员 | `system` + `resource_kind=namespace` | ✅ |
| Secret / API Key / 服务账号 | 业务空间 code | ✅（历史 Secret 事件亦可） |
| 构建 / 发版策略 Upsert | 业务空间 code | ✅（新写入起） |
| 质量门禁策略 Upsert | 业务空间 code | ✅ |

查询参数：`GET /pipeline_events?space_code=&namespace_id=&resource_kind=`。

## UI（产品化统一）

### 入口与边界

| 位置 | 做什么 | 不做什么 |
|------|--------|----------|
| 空间详情 `?tab=delivery` | **Hub**：策略摘要卡 + 完整度 + 跳转独立编辑页 | 不在 Tab 内联大表单；不拆多个策略 Tab；**不**放部署次数图表 |
| 空间详情 `?tab=deploy-stats` | 本空间部署观察（应用排行 / 趋势） | 不改策略；权威 [DEPLOY_STATS.md](../../docs/DEPLOY_STATS.md) |
| 基础信息 Tab / 编辑页 | 名称、负责人、标签等；可放交付芯片跳转 | 保存时 **strip** `apprelease.*` extras，避免复活 |
| `/project/:id/build-policy/edit` | 空间 CI 默认 | 不替代 AppService language/Dockerfile |
| `/project/:id/release-policy/edit` | 路径建议、晋升、审批、通知 | 不替代 `deploy_config`；不塞质量阈值 |
| `/project/:id/quality-policy/edit` | 空间质量：沿用系统 / 加严 overlay | 不配环境 on_fail；不替代系统基线主入口 |
| `/develop/artifacts/analytics` | 空间质量观测（从应用制品 Hero 或 Hub 质量卡「质量分析」进入） | 不改阈值；不进项目顶层 Tab |
| 系统设置 · 质量门禁 | 平台四档基线 | 不为单个空间改全站 |
| 环境 · 质量门禁 | `gate_enabled` / `on_fail` | 不配六项数字 |
| 新建服务页 | 若空间已配构建策略，Alert 提示 | 不覆盖服务字段 |

### 是否拆成两个交付 Tab？— **否（拍板）**

| 方案 | 结论 | 原因 |
|------|------|------|
| A. 保持一个 `delivery`，Hub 多卡 | **采纳** | 用户任务是「配本空间交付策略」；构建/发版/质量同属策略，拆 Tab 变空壳 |
| B. 拆 `ci` + `cd` 两个顶层 Tab | **否决** | 每 Tab 往往只剩一张卡 + 跳转，密度不够；项目顶层 Tab 已够多 |
| C. 再加 `?tab=quality` | **否决** | 补丁式入口；质量是交付准入的一环，应进 Hub 第三卡 |
| D. 把四档阈值塞进交付 Tab 内联编辑 | **否决** | 违反 `independent-form-page` / `detail-tab-overview`；内容过重 |

### 交互规约

1. **引导**：基础信息有「前往交付配置」；策略表单分区 `section-lead`。  
2. **指标**：构建 / 发版 /（质量模式或准入）+ **完整度 StatusPanel**。  
3. **分路加载**：`Promise.allSettled`；一侧失败 Alert，另一侧仍可看。  
4. **摘要字段**：路径档、模板**名称**（非裸 ID）、Agent、制品、SoD、通知；质量卡展示「沿用系统 / 已加严 N 项」。  
5. **CTA**：未配「去配置」，已配「编辑」；无权限 Tooltip（`disabled-button-reason`）。  
6. **命名**：对外「交付配置 / 构建策略 / 发版策略 / 质量门禁」；避免「部署配置」。  
7. **复杂编辑**：一律独立页 + Hero + `useFootprintBack` 回 `?tab=delivery`。

### 路由

- 空间详情：`ProjectDetail` + `?tab=delivery`（旧 `deploy` query 映射到 delivery）  
- 空间详情：`ProjectDetail` + `?tab=deploy-stats`（部署观察，非策略）  
- 交付 Hub 顶栏芯片跳到 `deploy-stats`（「最近 7 天部署 N · 去统计」，URL `window=7d`；不在 Hub 里嵌图表）  
- 编辑：`ProjectBuildPolicyEdit` · `ProjectReleasePolicyEdit` · `ProjectQualityPolicyEdit`  
- 足迹返回一律落回 `delivery`

## 非目标

- 通知中台 / OA SDK  
- 把 AppService 构建字段上收空间  
- 合并进 `deploy_config`  
- 继续用 extras 扩发版字段  
- 为策略子项增加项目顶层 Tab  
- 空间质量默认允许比系统基线更松（须平台授权豁免才可，默认禁止）
- 在交付 Hub / 项目详情做质量趋势图或「每项目一套分析页」（观测走 `/develop/artifacts` + `/develop/artifacts/analytics`；Hub 质量卡仅摘要跳转，见 `flow/artifact/DESIGN.md` §12.11）
