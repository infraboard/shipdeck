# 空间交付配置（构建策略 · 发版策略）

> **状态：已落地（2026-08-30）**  
> 权威入口：空间详情 → **交付配置** Tab。

## 一句话

空间级 CI/CD **策略**用两张独立表、两套 API；UI 合成一个「交付配置」入口。  
**不是** `deploy_config`（单元应用配置），也**不是** AppService 上的 language/Dockerfile。

## 边界

| 概念 | 归属 | 管什么 |
|------|------|--------|
| **空间构建策略** `SpaceBuildPolicy` | `flow/space_build_policy` | 默认构建模板、Agent 标签、制品约定、超时 |
| **空间发版策略** `SpaceReleasePolicy` | `mdeploy/space_release_policy` | 晋升模板、change_ref、SoD、auto_batch、准入 Provider、通知 Webhook、**默认路径档 / 类型序** |
| **DeployConfig** | `mdeploy/deploy_config` | 部署单元 / 公共配置块与发布 |
| **服务构建配置** | `flow/application` AppService 列 | language、build_command、dockerfile_* |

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

表名：`mflow_space_build_policies` · `mdeploy_space_release_policies`（`namespace` 唯一）。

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

查询参数：`GET /pipeline_events?space_code=&namespace_id=&resource_kind=`。

## UI（产品化统一）

### 入口与边界

| 位置 | 做什么 | 不做什么 |
|------|--------|----------|
| 空间详情 `?tab=delivery` | 双策略摘要 + 完整度 + 编辑入口 | 不在基础信息里塞策略字段 |
| 基础信息 Tab / 编辑页 | 名称、负责人、标签等 | 保存时 **strip** `apprelease.*` extras，避免复活 |
| `/project/:id/build-policy/edit` | 空间 CI 默认 | 不替代 AppService language/Dockerfile |
| `/project/:id/release-policy/edit` | 路径建议、晋升、准入、通知 | 不替代 `deploy_config` |
| 新建服务页 | 若空间已配构建策略，Alert 提示 | 不覆盖服务字段 |

### 交互规约（本轮落地）

1. **引导**：交付 Tab 顶栏 Alert；基础信息有「前往交付配置」；策略表单顶栏 `form-guide` + 分区 `section-lead`。  
2. **指标**：构建 / 发版 / 准入通道 + **完整度 StatusPanel**（双策略 / 单侧待配）。  
3. **分路加载**：`Promise.allSettled`；一侧失败 Alert 警告，另一侧仍可看。  
4. **摘要字段**：路径档、标准类型序、模板**名称**（非裸 ID）、Agent、制品、SoD、通知。  
5. **CTA**：未配显示「去配置」，已配「编辑」；无权限按钮 Tooltip 说明原因。  
6. **禁用主按钮**：`submitBlockReason` 可见文案 + Tooltip（与全局 disabled-button-reason 一致）。  
7. **命名**：对外称「交付配置 / 构建策略 / 发版策略」，避免「部署配置」。

### 路由

- 空间详情：`ProjectDetail` + `?tab=delivery`（旧 `deploy` query 映射到 delivery）  
- 编辑：`ProjectBuildPolicyEdit` · `ProjectReleasePolicyEdit`（足迹返回落回 delivery）

## 非目标

- 通知中台 / OA SDK  
- 把 AppService 构建字段上收空间  
- 合并进 `deploy_config`  
- 继续用 extras 扩发版字段
