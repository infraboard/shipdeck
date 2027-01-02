# Artifact Core：制品主数据与生命周期

> 上级：[Artifact Security](../README.md) · 接口：[interface.go](./interface.go) · HTTP：[api/](./api/) · 实现：[impl/](./impl/)
>
> 本文件是 Artifact Core 的业务设计基线。新增业务概念、规则、表或 API 时先改这里，再改代码。

## 业务定位

制品是「某次构建产出的具体内容」在平台里的登记记录。Artifact Core 回答：这是哪个空间、服务、环境的产物，内容 digest 是什么，是否可用、是否还能部署。它以 artifact 为锚，把 Evidence / SBOM / Findings / Assessment / Policy 的结论挂到同一个制品上；不负责评测规则，也不拥有安全事实。

## 核心概念

- `AppArtifact`：制品聚合。Id 是平台内标识；`namespace` + `service_id` + `environment_id` 给它业务归属，`type` 可为 `image|package|binary|chart|other`。
- `digest`：内容摘要，跨制品可相同；安全证据可用 `artifact_id` 或 digest 关联，判断「同一个内容」时以 digest 为准。
- `slot` / `variant` / `platform`：同服务同环境的制品分组维度，例如 main 槽位、release 变体、多架构 platform。
- `build_id` / `pipeline_task_id` / `git_sha` / `git_ref`：构建来源线索，用于回溯和证据绑定。
- `status`：`pending|available|deprecated|yanked`。deprecated 表示不再建议使用，yanked 表示主动撤下；两者保留记录而不是物理删除。
- `pinned`：钉住后不参与常规保留策略清理；`storage_priority` 表示存储保留优先级。
- `ArtifactRetentionPolicy` / `RunGC`：按环境定义保留策略；GC 只在显式策略/接口调用下执行。

## 业务规则与边界

1. 登记（`Create` / `Register`）以 digest + 业务归属形成幂等登记语义；同一内容被多个制品引用是正常情况，不把 digest 当成制品主键。
2. 安全结论不写回 `AppArtifact` 本身；它们由子域各自的事实/视图表达。
3. 删除制品会清理按 artifact 归属的证据、SBOM 关联等派生数据；清理实现通过 facade 调用子域能力，不能绕过子域所有权。
4. `artifact.Service` 是历史兼容接口，保留全部旧方法和 facade wrapper；新代码应使用对应子域的 Service（如 `sbom.Service`、`policy.Service`）。
5. 运行态暴露面（`artifact_exposure`）归 mdeploy 所有；core 的 `/runtime-exposures`、`/security-impact` 是跨域只读编排，不把运行态数据落到 artifact 表。
6. 共享契约（`EvidenceMeta`、`EVIDENCE_KIND`、finding/quality/SBOM 的模型类型）虽在 core package 定义，所有权仍归对应子域；不要因为类型在这里就扩展子域规则。

## 数据所有权

Core 自有表：`mflow_app_artifacts`、`mflow_artifact_retention_policies`。

子域表由各子域 README 说明。共享类型不是共享写权限。

## API 入口

前缀 `/api/devops-server/v1/artifact`，核心路由：

- `GET /`、`POST /`、`POST /register`：查询、创建、幂等登记
- `GET|PUT|DELETE /{id}`：详情、更新、删除
- `POST /{id}/deprecate|yank|pin`：状态变更
- `GET /catalog`、`GET /analytics`：字典与空间分析
- `GET|PUT /retention`、`POST /gc`：留存策略与清理
- `POST /{id}/iac-apply-check`：部署前 IaC 检查
- 跨域只读编排：`/runtime-exposures...`、`/security-impact`

## 分层与依赖

- 根 package `artifact`：领域模型、状态枚举、请求/响应类型和 `Service` 接口；不 import 子域包。
- `impl/`：`ArtifactServiceImpl` 注册到 IoC `artifact`，实现 core 行为，并保留旧接口到子域 Service 的兼容 facade。
- `api/`：唯一注册 `/artifact` 根路径的 WebService；核心 handler 在这里，其他子域的路由通过委托调用各自 `api.Handler`。
- 子域只依赖 core 的共享类型；core 不反向依赖任何子域（impl 内 legacy facade 是受控例外）。

## 扩展约定

- 新增生命周期状态或动作：先更新本 README 中的状态机/规则，再改 enum、Service、API、迁移。
- 新增跨域安全能力：先判断是否属于已有子域；不要直接往 `artifact.Service` 增加实现，新增子域 Service 后在 core API 做协议/编排。
- 新增表必须说明所有权；能归属子域的表，不要在 core 里直接建。
