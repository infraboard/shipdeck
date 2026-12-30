# DevSecOps 详细设计

阶段：详细设计（P1a 首个可验证切片）  
设计依据：`docs/design/devsecops/01-overview-design.md`  
范围：质量门禁例外（Quality Gate Waiver）。Finding 指纹基线、策略即代码、K8s admission、provenance 等不在本切片。

## 1. 为什么先做质量门禁例外

现有质量门禁已经能按服务关键级、环境 `on_fail` 和规则阈值评估证据；但面对存量问题时只有两个极端：改阈值（会影响所有制品），或关闭门禁。需要第三种动作：**有负责人、有原因、有到期时间的例外**。

本切片做到：

- 空间管理员可以为一个 `服务 × 环境 × 证据类型` 申请例外；可选的 `artifact_id` 将范围缩小到一个制品；
- 例外到期自动失效，撤销立即生效；创建和撤销进入现有审计；
- 质量门禁评估命中例外时 `Blocked=false`，但仍保留失败证据与 `waived` 标记，不把原始证据改成通过；
- 页面能看到失败项、当前生效例外，以及"哪些失败项是被例外豁免的"。

不做：

- 不修改证据、不自动修复、不修改规则阈值；
- 不实现 finding 指纹、存量 baseline 和 diff 过滤（等统一 finding 模型）；
- 不替代现有 `flow.artifact:manage` 下的普通制品管理，不用例外绕过权限 / 发布审批。

## 2. 对象与概念

### 2.1 ArtifactQualityWaiver（新增）

**是什么**：对某条质量门禁失败项的有期限、可撤销的豁免。

**不是什么**：不是 finding 记录，不是 baseline 快照；不改变证据 / 阈值，也不能代替审批。

**归属 / 生命周期**：`flow/artifact` 拥有；创建后只追加修改 `revoked_at` / `revoked_by`，不做物理删除。到期后由读取时计算为 `expired`，无需后台定时任务。

| 字段 | 类型 | 规则 |
|------|------|------|
| `id` | string | UUID 主键 |
| `namespace` | string | 当前空间；创建时从会话取得，不信任请求体 |
| `service_id` | string | 必填；服务 Id |
| `environment_id` | string | 必填；环境 Id |
| `kind` | EVIDENCE_KIND | 必填；初始支持六项证据类型及 SBOM / signature / misc |
| `artifact_id` | string | 可选；非空时只作用于该制品，并要求制品属于同一服务 / 环境 / 空间 |
| `owner` | string | 必填；对该例外负责的人 |
| `reason` | string | 必填；可见，进入评估结果 |
| `ticket` | string | 可选；工单 / 审批链接 |
| `expires_at` | time | 必填；晚于当前时间，且不超过 90 天 |
| `created_by` / `create_at` | string / time | 创建人与创建时间 |
| `revoked_by` / `revoked_at` | string / time | 撤销人、撤销时间；撤销后立即不参与评估 |
| `status` | string | 读取时计算：`active` / `expired` / `revoked`；不落库 |

**为什么不复用现有对象**：`ArtifactQualityEnvSettings` 是环境级开关，`ArtifactQualityProfile` 是阈值，`PolicyException` 是通用策略对象（尚在概要设计阶段）。它有自己的归属、生命周期和读取路径，所以用一个新对象；不新建 `QualityWaiverInfo` 之类的同义 DTO。

### 2.2 扩展现有对象

- `QualityEvalReason` 增加 `waived`、`waiver_id`、`waiver_owner`、`waiver_reason`、`waiver_expires_at`：原始失败事实 `passed` 保持 `false`，`waived` 表示已命中例外。这样证据事实与放行结论不混在一起。
- `ArtifactQualityEval` 增加 `waived_count`；`QualityEvalSummary` 也增加 `waived_count`，列表徽章不新增结论类型。
- 不新增 `QualityWaiverSet` 以外的 DTO；`ArtifactQualityWaiverSet` 只作为列表响应。

## 3. 包、文件与依赖

| 位置 | 改动 | 依赖方向 |
|------|------|----------|
| `server/flow/artifact/quality_waiver.go` | 模型、请求、校验、纯匹配函数 | 领域包依赖 mcube `exception`；不依赖 API / DB |
| `server/flow/artifact/impl/quality_waiver.go` | CRUD 与评估用读取 | impl → 领域、mcube `datasource` |
| `server/flow/artifact/impl/quality_eval.go` | 失败项匹配例外，决定 `Blocked` | impl → 领域匹配函数 |
| `server/flow/artifact/quality_eval.go` | 扩展评估字段并新增 `waived_count` | 领域包内 |
| `server/flow/artifact/interface.go` | Service 增加 3 个方法 | 领域接口 |
| `server/flow/artifact/api/api.go`、`handlers.go` | 3 条路由与协议转换 | API → Service |
| `server/flow/artifact/impl/impl.go` | AutoMigrate 新表 | 启动初始化 |
| `web/src/api/flow.js`、`web/src/pages/develop/AppArtifactDetailPage.vue` | 读取例外、申请 / 撤销、显示已豁免项 | 前端 → API |
| `server/flow/artifact/quality_waiver_test.go` | 纯领域测试 | 不依赖数据库 / 真实时间 |

没有跨领域 import `impl`；handler 只做参数绑定 / token 上下文 / 响应，不写 SQL。

## 4. 接口契约

前缀沿用 `devops-server/v1/artifact`。以下路径均为**新接口**。

### 4.1 GET `/quality-waivers`

权限：`flow.artifact:read`。`namespace` 来自当前会话。

查询参数：

- `service_id`、`environment_id`、`kind`：可选筛选
- `active_only=true`：只返回未撤销且未过期的例外；默认返回历史

响应 `ArtifactQualityWaiverSet`：

```json
{
  "items": [{
    "id": "e4e5…",
    "namespace": "default",
    "service_id": "svc-1",
    "environment_id": "env-1",
    "kind": "sast",
    "artifact_id": "art-1",
    "owner": "alice",
    "reason": "存量问题，按计划修复",
    "ticket": "SEC-123",
    "expires_at": "2026-12-31T23:59:59+08:00",
    "created_by": "admin",
    "created_at": "2026-12-01T10:00:00+08:00",
    "status": "active"
  }]
}
```

空列表返回 `{"items": []}`，不是 `null`。这是读取接口，API Key / PAT 具备 `flow.artifact:read` 即可读取。

### 4.2 POST `/quality-waivers`

权限：`mcenter.namespace:manage`；不开放给普通 API Key（路由不设置 `OpenAPI(true)`）；写入带 `RequiredAudit(true)`。

请求：

```json
{
  "service_id": "svc-1",
  "environment_id": "env-1",
  "kind": "sast",
  "artifact_id": "art-1",
  "owner": "alice",
  "reason": "存量问题，按计划修复",
  "ticket": "SEC-123",
  "expires_at": "2026-12-31T23:59:59+08:00"
}
```

`namespace` / `created_by` 由 token 上下文填写。成功返回 `ArtifactQualityWaiver`。失败均用 mcube `exception`：

| 条件 | 结果 |
|------|------|
| 缺少 service / environment / owner / reason / expires_at | 400 `BadRequest`，message 指出字段 |
| kind 不在证据类型枚举内 | 400 `BadRequest` |
| `expires_at` 已过或超过 90 天 | 400 `BadRequest` |
| `artifact_id` 不属于该服务 / 环境 / 空间 | 400 `BadRequest` |
| 保存失败 | 按数据源 error 返回 |

不新增业务错误码；不修改已有错误码。没有唯一约束：同一范围可以有多条有效例外；评估优先精确到当前制品的例外，其次使用最新创建的通用例外。

### 4.3 POST `/quality-waivers/{id}/revoke`

权限：`mcenter.namespace:manage`；`RequiredAudit(true)`。设置 `revoked_at` / `revoked_by` 后返回更新后的对象。已撤销时返回 400；记录不存在或不属于当前空间返回 404。

## 5. 数据模型与迁移

新表 `mflow_artifact_quality_waivers`（由 `ArtifactQualityWaiver` 的 TableName 决定；遵守此包既有 `mflow_artifact_*` 命名），字段见 §2.1。`namespace`、`service_id`、`environment_id`、`kind`、`artifact_id`、`expires_at` 建普通索引。使用 `datasource.AutoMigrate`；没有删除列或改写旧表。旧数据不受影响；回退只需停止使用新接口并保留表。

到期状态由 `expires_at` 与当前时间比较得到，不依赖后台任务。保留策略：当前不自动清理；读取会显示 expired 历史，后续随制品保留策略一起处理。

## 6. 质量门禁评估流程

1. 现有流程得到 `profilePass` 和 `kindResults`。若 `profilePass` 已为 true，行为不变。
2. 若失败：按 `namespace + service_id + environment_id + revoked_at IS NULL + expires_at > now` 查询有效例外。
3. 对每个失败项匹配：确切 `kind` 相同，`artifact_id` 为空或是当前制品 Id；制品级优先，其次通用。
4. 命中时只写 `QualityEvalReason.waived = true` 和来源字段，**不把 `passed` 改成 true**；`waived_count` 为命中数。
5. 若所有失败项都被豁免：`result=warn`、`blocked=false`（告警但放行，提醒例外存在）。
6. 若仍有未豁免失败：沿用 `on_fail=block` 或 `warn` 的原有逻辑；`blocked` 只在仍有未豁免失败时为 true。
7. 环境和档位被关闭时仍返回 `off`，不查询例外，保持原逻辑。

## 7. 权限、并发与一致性

- 只有 `mcenter.namespace:manage` 可以创建 / 撤销，避免开发同学自行豁免自己的门禁；读取者看到 owner / reason / 到期时间。
- 所有写接口带 `RequiredAudit(true)`；不提供 API Key 免审旁路。
- 创建是单条插入，不做跨表事务；撤销是单条更新。评估读到的是某一时刻的例外快照，撤销/到期在下一次评估生效。
- 同范围不禁止多条例外；评估的匹配是确定性的（制品级优先；通用例外按最新创建优先）。
- 例外不影响证据、阈值、`flow.artifact:manage` 权限或既有发布审批。

## 8. 测试计划

领域测试（不依赖 DB / 固定时间）：

- 校验：必填字段、非法 kind、过期、超过 90 天；
- `ApplyQualityWaivers`：仅失败项被标记，未命中 kind 不被豁免，已通过项不标 waived；
- `MatchQualityWaiver`：过期 / 已撤销 / 其他制品 / 精确制品 / 通用回退；
- 后续补 API handler 的 `httptest` 覆盖参数绑定与状态码（本切片先以纯领域测试和现有集成验证为准）。

验证命令：`gofmt -w ...`、`go test ./server/flow/artifact/...`、`npm --prefix web run type-check`。

## 9. 可观测性、兼容与回退

- 复用现有 API 审计、操作日志和错误响应，不新增日志字段；评估结果中的 `waiver_*` 直接可追踪到负责人和到期时间。
- 字段都是新增、可缺省；旧客户端忽略未知 JSON 字段即可，`Blocked` 语义不变。
- 回退：停用新路由即可恢复；表可以保留，历史用于调查。**不要**通过把 `expires_at` 改成永久来"临时处理"。

## 10. 本轮明确不做

- Finding 指纹、漏洞 baseline、增量 diff；这需要统一 finding 模型和报告解析。
- 策略包、OPA / Kyverno、IaC plan 扫描、provenance、SBOM 索引、OIDC / runner。
- 例外审批流；本轮用空间管理权限 + 必填负责人 / 到期 + 审计，后续若合规要求再接入执行审批。
