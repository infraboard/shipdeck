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

---

# P1b：Finding baseline 详细设计

状态：详细设计，待阶段 review。依据：`01-overview-design.md` 的「先看得见，再收紧」「Finding baseline」；P1a 的质量门禁例外已落地。

## 1. 目标与本切片边界

**目标**：让「本轮新引入的 Critical / High」重新决定质量门禁，而不是让服务的全部存量问题永久挡住所有发布。

本切片只覆盖：

- `sast`、`sca` 两类有结构化明细的 finding；`image_scan` 等没有服务端解析器，放到后续；
- 质量门禁里的 `MaxCritical` / `MaxHigh`：有生效 baseline 时，改为比较**未接受的新增 finding 数**；其它指标和阈值不变；
- 手动「接受当前 finding 为 baseline」的动作，带 owner、原因、到期和撤销；不做自动分类、自动修复、自动接受。

不在本切片：finding 的漏洞生命周期管理、误报标记、趋势统计、跨服务 / 跨环境合并、历史 first_seen 展示、image_scan / SBOM 指纹。

## 2. 对象与概念

### 2.1 Finding（领域值对象，不单独建表）

从结构化报告中提取的一条归一化发现。它不是「新门禁数字」：原始计数仍来自证据专有列；Finding 只提供 fingerprint、严重级和定位，用于 baseline 比对。

| 字段 | 说明 |
|------|------|
| `kind` | `sast` / `sca` |
| `fingerprint` | sha256，见 §2.2；同类同版本 |
| `fingerprint_version` | 指纹规则版本，P1b 固定 `v1`；规则变化必须升版本，避免旧 baseline 误匹配 |
| `severity` | CRITICAL / HIGH / MEDIUM / LOW |
| `rule_id` | SAST 规则；SCA 用 `osv_id`（为空时用排序后的 CVE 列表回退）|
| `title`, `file`, `line`, `column` | 定位与展示；`line/column` 不进入指纹；代码片段只用于算指纹，不写入快照 |
| `package`, `installed_version`, `fixed_version`, `cve_ids` | SCA 字段 |

**指纹规则（version = v1）**：

- SAST：`sha256("sast/v1\u0000" + tool + "\u0000" + rule_id + "\u0000" + normalize(file) + "\u0000" + normalize(code))`；不含 line / column，文件移到别的行后仍是同一指纹。
- SCA：`sha256("sca/v1\u0000" + tool + "\u0000" + osv_id + "\u0000" + module + "\u0000" + package + "\u0000" + installed_version)`；不包含报告里的 file / line。
- 归一化：路径统一 `/`、去掉 `./` 和行尾空白；代码只按块内去掉首尾空白并统一换行；不包含可变的行号。
- 同一指纹在一个 evidence 内可能有多条（重复代码片段），所以 baseline 记录的是 `fingerprint + severity` 的**接受数量**，而不是只记录一个集合。当前数量减去已接受数量，才是新增数。
- 严重级变化按新问题处理（fail-safe）：baseline 的 `severity` 必须与当前一致才按 accepted_count 抵扣；升级 / 降级都需重新接受。

### 2.2 ArtifactFindingSnapshot（新增）

同一个 evidence 的归一化 finding 快照，报告正文仍在对象存储；快照只缓存解析结果，不当门禁数字的来源。

表：`mflow_artifact_finding_snapshots`

| 字段 | 说明 |
|------|------|
| `id` / `evidence_id` | 一个 evidence 对应一行快照 |
| `namespace`, `service_id`, `environment_id`, `artifact_id` | 范围和隔离 |
| `kind` | `sast` / `sca` |
| `status` | `succeeded` / `unsupported` / `error` |
| `error` | 解析失败时一句话原因；不包含报告原文 |
| `findings` | JSON：归一化 `Finding[]`；只有这份 evidence 的当前解析结果 |
| `indexed_at` | 本次索引时间 |

生命周期：同一个 evidence 重新索引时替换旧快照；报告不存在 / 不可解析时写 `unsupported/error`，不丢证据。旧 evidence 没有快照时**不默认按 0 个处理**，必须先索引成功才能使用 baseline。索引逻辑会复用现有 SAST / SCA 报告解析器（从 `server/ai/assistant` 抽成可复用的纯解析函数，助手和 baseline 共用一份，避免两套解析规则）。报告只在内存中按 JSON 解析，不执行脚本，保持现有 12 MiB 上限。

**对旧设计边界的显式修订**：`server/flow/artifact/DESIGN.md` §12.4 之前规定报告正文只用于查看、不从正文得到门禁数字。P1b 仍不改变原始证据计数，但会从正文抽取 finding 索引，再把其中「未被 baseline 接受的数量」用于门禁。这是有意扩展报告正文的用途；实施时必须同步修订该设计文档并说明原因，不能让两套规则并存。

### 2.3 ArtifactFindingBaseline（新增）

**是什么**：一个服务在当前环境下，对某一类证据的存量 finding 的有期限接受快照。

**不是什么**：不是 QualityWaiver（后者按证据类型豁免整个失败项，不知道指纹）；不是自动漏洞生命周期状态；不能改变证据阈值。

表：`mflow_artifact_finding_baselines`

| 字段 | 说明 |
|------|------|
| `id`, `namespace`, `service_id`, `environment_id`, `kind` | scope；同一个 scope 只允许一个 active baseline |
| `source_artifact_id`, `source_evidence_id` | 从哪个 success evidence 接受，便于追溯 |
| `entries` | JSON：`{fingerprint, fingerprint_version, severity, accepted_count, rule_id, title, file, package, installed_version}` |
| `owner`, `reason`, `ticket` | 同 QualityWaiver，必填 owner / reason |
| `expires_at` | 必填，最长 90 天；到期后不再减少新问题计数 |
| `created_by`, `create_at` | 创建人 / 时间 |
| `revoked_by`, `revoked_at` | 撤销；撤销后立即不参与评估 |
| `status` | 读取时计算 `active / expired / revoked`，不落库 |
| `active_key` | 内部唯一键：`sha256(namespace+service+environment+kind)`，varchar(64)；active 时唯一，撤销后置空；防止并发创建两个 active baseline |

同一 scope 只能有一个 active baseline；创建时若已有 active 的，返回 400，要求先撤销。旧的 expired / revoked 记录保留作历史。baseline 的 entries 只存指纹、严重级、接受数量和展示定位的**快照**；不复制原始报告，也不覆盖历史 finding。

### 2.4 扩展现有评估类型

- `QualityEvalReason` 增加 `baseline_id`、`baseline_accepted`（本 kind 接受的存量数量）、`baseline_new`（未接受、参与门禁的新增数量）。`passed` 仍表示评估结果；`waived` 仍由 P1a 的例外最后覆盖。
- `ArtifactQualityEval` 增加 `finding_baselines` 摘要（kind、baseline id、owner、expires_at、accepted / new 数、warning），页面不重新计算。

## 3. 数据流与质量门禁算法

1. 现有流程取得各证据最新的 success 摘要 `latest`，先照常评估 profile，知道哪些 kind 不过（原因保持实际证据事实）。
2. 对 `sast` / `sca`，读取当前服务 × 环境的 active baseline。若没有，完全沿用当前行为。
3. 若有 baseline：确保 latest evidence 有成功快照（没有则尝试按现有报告解析并写快照）。读快照中的 findings，按 `fingerprint + severity` 聚合数量；对比 baseline 的 accepted_count，把未被接受的差额加总为 `new`。严重级与 baseline 不同也属于未接受。
   - 若快照少了关键计数（快照的 Critical / High 数小于证据原列），说明解析可能不完整：**不应用 baseline**，保留全量计数并记录 warning；不把缺失当成“没有新问题”。
   - 对 `MaxCritical`：比较 `new` 中的 CRITICAL 数量；`MaxHigh` 同理比较 HIGH。
   - 其它规则（`require`、覆盖率、unit test 等）不变。
   - baseline 到期 / 撤销、或无有效快照时，`new` 回退为当前全量计数（fail-safe：不会因基线失效而误放行）。
4. 用「有效计数」重算后，如果仍失败，再应用 P1a 的 `QualityWaiver`：waiver 是更窄的、按 kind 的最终例外，评估顺序必须是 **baseline → waiver**。
5. 若快照解析不支持 / 失败 / evidence 没报告：baseline 不生效，`warning` 写清原因；门禁仍按原始计数。不得把无法解析当成 0 个 finding。

**执行性能**：评估是读路径，快照一旦成功就按 `evidence_id` 复用；没有快照时最多一次解析并写回。批量评估打开 request 级缓存，避免同一 evidence 在同一请求中被重复解析。不能每次读页面都读对象存储。

## 4. 接口

沿用 `devops-server/v1/artifact`。写接口权限与 P1a 一致：`mcenter.namespace:manage` + `RequiredAudit(true)`。

- `POST /finding-baselines`：body `{service_id, environment_id, kind, source_artifact_id, owner, reason, ticket, expires_at}`。服务端从 source artifact 的 latest success evidence（必须属于该服务和环境）读取 / 索引 findings，创建 baseline；`entries` 由服务端生成，客户端不能伪造。
  - 400：字段缺失、kind 非 sast/sca、无可用证据 / 无报告、当前 scope 已有 active baseline、到期超 90 天；
  - 404：artifact 不在当前空间或不匹配服务 / 环境。
- `GET /finding-baselines`：query `service_id` / `environment_id` / `kind` / `active_only`；返回 baseline 与 entry 数量。
- `POST /finding-baselines/{id}/revoke`：立即撤销；已撤销 400，找不到 404。
- 读接口 `flow.artifact:read`；创建 / 撤销默认不对 API Key 开放。列表不返回 report 正文。

## 5. 迁移、并发与可观测性

- 新表 AutoMigrate；旧证据无 snapshot 时保持旧门禁结果，不新增阻断，迁移可回退。
- 同一 scope 的创建检查 + 插入由服务层保护；并发重复由后续唯一约束兜底（实现时加 DB unique 或事务复查，不能只靠前端）。baseline 的评估读取是快照；撤销 / 到期后下一次评估生效。
- 快照解析的耗时、成功 / 失败和 finding 数可在现有日志中记录；报告正文不写日志。
- baseline 不可解析 / 报告缺失的 warning 必须显示给用户；解析失败导致仍阻断是预期行为，需要重新扫描或修报告。

## 6. 测试计划

- 指纹：行号移动不变、rule / file / code 变化会变；SCA 版本变化会变；同一 evidence 重复片段按数量计。
- baseline 计数：存量 + 新增、严重级升级、到期 / 撤销、重复数量、无 baseline / 无快照回退。
- 解析：复用现有 SAST / SCA 报告 fixture，覆盖报告缺锚点、空 findings、异常 JSON、大小上限。
- API / handler：权限、参数、用 fake service 验证 namespace / token、400 / 404。
- 回归：`go test ./server/flow/artifact/... ./server/ai/assistant/...`、全量 `go test ./...`、`npm --prefix web run type-check` / `build-only`。

## 7. 页面

- 制品详情的「质量证据」页：在 SAST / SCA 门禁结果旁显示 `finding_baselines` 摘要（已接受存量 / 新增数量 / 到期时间）；快照 warning 直接用红色提示，不隐藏。
- 空间管理员在 SAST / SCA 失败项旁看到「接受当前问题为基线」；弹窗填 owner、原因、工单和到期时间，source 默认当前制品。创建成功重新评估；已有 active baseline 时提示先撤销。
- 本页显示当前服务 × 环境的 active baseline，可撤销；沿用 P1a 的列表样式和权限判断，不新建独立管理页。
- 没有 baseline 时页面不显示「已接受」，保持原有门禁提示；不把原始 finding 数包装成通过。

## 8. 风险与待决定事项

- 指纹碰撞 / 过宽：用 canonical fields + v1 版本；先由测试固定；后续调整必须升 fingerprint version。
- 旧报告缺结构化明细：baseline 无法生效，门禁回退为全量计数；不偷偷放行。
- 解析成本和对象存储：snapshot 缓存 + request 缓存；不允许每次评估重读报告。
- P1b 不含 `image_scan` / SBOM 的 finding baseline；如果业务要求，单独评估解析器和指纹定义。
- 是否要给 baseline 接入执行审批流：本轮保持 owner / 到期 / 审计，不引入审批对象。

---

# P1c：image_scan Finding baseline 扩展

状态：详细设计（P1b 复查后的追加）；依据：P1b 实施后复查发现 `server/ai/assistant/findings.go` 已有服务端 `FetchImageFindings` / `parseImageScanPayload`，P1b 中「image_scan 没有服务端解析器」的判断不成立。

## 范围

- 把 finding baseline 的 kind 范围从 `sast` / `sca` 扩展为 `sast` / `sca` / `image_scan`。
- 复用同一解析器抽取 `image-scan-data` 锚点 JSON、同一快照、同一 baseline 对象和评估顺序；不新增第二套 baseline。
- `SBOM` 仍不做 finding baseline：它没有 severity / MaxCritical / MaxHigh 的质量门禁语义；不能放在本次扩展里。

## 指纹

在 `Finding` 增加 `target`（镜像内路径）；`image_scan` 指纹：

`sha256("image_scan/v1\u0000" + tool + "\u0000" + vulnerability_id + "\u0000" + pkg_name + "\u0000" + installed_version + "\u0000" + target)`

- `vulnerability_id` 为空时用 title 作为 identity 并同时作为 rule_id 回退；
- 不包含 `fixed_version`（修复版本出现不应产生新 finding），不包含行号；
- 同一 `pkg_name + installed_version` 在不同 target 下仍分开，避免跨镜像目录误接受。

## 改动点

- `ParseFindingsReport`、快照支持 `image_scan`；`FindingsFromImageScanPayload` 归一化字段。
- `CreateFindingBaselineRequest` / `QueryFindingBaselinesRequest` 的 kind 允许 `image_scan`。
- `applyFindingBaselines` 循环增加 `image_scan`；仍只比较 `new_critical` / `new_high`，仍受快照计数保护与 P1a waiver 之后覆盖。
- 制品详情页的「接受 finding 基线」候选包含 image_scan；摘要与撤销沿用 P1b。
- 单元测试：镜像报告锚点、fingerprint stability（installed 变化会变、fixed_version 不变）、错误 kind 拒绝。

不新增 API、不新增表、不改变 `QualityWaiver` 语义。

---

# P1d：质量门禁决策留痕

状态：详细设计（P1c 后对验收标准的补齐）；依据：`01-overview-design.md` §10「每个放行 / 阻断都能看到用了哪个策略版本和哪条规则」「引用当时的证据快照」。

## 问题

`ApplicationRelease.GateSnapshotItem` 目前只保存 `passed/blocked/on_fail/summary`。`summary` 只有第一条失败原因，没有 profile Id / criticality / 完整 reasons / baseline / waiver / evidence 引用；策略变了之后无法还原当时如何判断。

## 设计

- `ArtifactQualityEval` 增加两个可选字段：
  - `profile_updated_at`：`ArtifactQualityProfile.UpdateAt`；作为当时策略的版本标识（没有新增策略版本表）。
  - `evidence`：`QualityEvalEvidenceRef[]`，每项 `kind / evidence_id / digest / status / recorded_at`；只引用当前 latest evidence，不复制报告正文。
- `GateSnapshotItem` 增加可缺省的 `quality_eval`（指向当时的 `ArtifactQualityEval` 快照）。这是现有读模型的快照副本，旧字段 / 旧消费者不变；不另建决策表。
- 评估函数填充 `profile_updated_at` 与 `evidence`；`evaluateStageGates` 在把 `eval` 转成 `GateSnapshotItem` 时保存完整 eval（含 reasons、baseline、waiver 字段）。
- **不**在 `CreateServiceDeploy` 的检查路径写新表；阶段门槛本来已有 `GateSnapshot` 的持久化承载。其他调用点仍可即时读取 eval。
- UI：阶段服务行的门禁标签下显示策略名 / 临界级 / 原因数，tooltip 显示完整原因、baseline 摘要、waiver 状态和 evidence Id。复用现有表格，不加页面。

## 边界 / 兼容

- 只追加 JSON 字段。old release 没有 `quality_eval` 时页面显示原标签，不报错。
- 策略更新（`profile_updated_at` 变化）后旧阶段仍有当时的 `quality_eval`，不会被当前 profile 覆盖；`GateSnapshot.CapturedAt` 仍为捕获时间。
- 本轮不做策略 Git 版本、决策日志分表、签名；它们属于 P2。

---

# P1e：Finding 首次发现时间

状态：详细设计 + 实施（P1d 后补齐）；依据：`01-overview-design.md` P1「finding 指纹、首次发现时间、baseline 和例外对象」。

## 设计

- 新增 `ArtifactFindingFirstSeen`（表 `mflow_artifact_finding_first_seen`），按 `namespace + service_id + environment_id + kind + fingerprint_version + fingerprint` 唯一。
  - `first_seen_at`：最早出现；`last_seen_at`：最近出现；`create_at`。
- snapshot 增加 `recorded_at`（取 `EvidenceMeta.RecordedAt` 的证据时间，不是索引时间）。
- snapshot 成功索引后记录 / 更新 first-seen：
  - 同一个 fingerprint 先看已有行：证据时间更早则更新 first_seen，更晚则更新 last_seen；
  - 先用 evidence 的 recorded_at，避免懒索引顺序晚于扫描时间导致时间错。
  - 这是辅助追溯，记录失败只写日志，不影响门禁结论。
- `FindingBaselineEntry` 增加 `first_seen_at`；创建 baseline 时从 first-seen 表填入（miss 则为空，不伪造时间）。
- `FindingBaselineSummary` 增加 `oldest_first_seen_at`，页面 baseline 摘要显示「最早发现」。
- **是否新增仍由 baseline 的 accepted_count 决定，first_seen 不参与门禁**；同一个 fingerprint 跨 severity 的首次发现是同一行。

## 验证

- 单元测试：first-seen 记录使用 evidence 时间；后到的 snapshot 只更新 last_seen；更早证据可把 first_seen 前移；已有 baseline 的 first_seen 读取 / 空值不伪造。
- 回归：`go test ./server/flow/artifact/...`、`go test ./...`、`npm type-check`、`build-only`。

---

# P2a：DAST 默认验证轨与阶段门禁

状态：详细设计 + 实施（进度项）。目标：把已有 `security/dast` 验证轨从「可选接入点」变成对高关键服务的默认检查。

## 规则

- 只在部署位置已经配置了 `security`（DAST）套件位置时新增 / 要求对应轨，不让没有 DAST 目标的核心/高服务凭空出现一个做不到的必选轨（现有核心测试环境例外保持原规则）。
- 测试环境的 `security` 轨：核心（critical）必选；高（high）且配了 DAST 位置 → 改为必选（原来可选）。中 / 低仍不因配置位置自动必选。
- 预发阶段（phase=pre）：高 / 核心且配了 DAST 位置时，新增 `security` 轨，`step=pre`、`required=true`；未配位置不加轨，灰度 / 正式原有轨不变。热修路径不加。
- 通过复用现有验证轨门禁：`required` 轨 pending / failed 时不能进入下一阶段；不改 `verify_plan` 的判定规则。
- 保持渐进：没有 DAST 位置的高 / 中 / 低服务不受影响；核心的事实门槛仍由现有 `DefaultTracksForEnv` 承担。

## 改动

- `server/mdeploy/apprelease/tracks.go`：`DefaultTracksForEnv` 的 security 轨 required 对 high + located 也成立；注释更新。
- `server/mdeploy/apprelease/phases.go`：`TracksForPhase` 的 `pre` 分支按上述规则生成 `security` 轨。
- 新增 tests：high located → required；pre located + high/critical → required security；pre 无 location / medium → 没有 security；热修不生成。
- 不做：不改验证轨执行器，不改 DAST 扫描器 / 报告格式；不把未配置位置的服务变成必选。

---

# P3a：SBOM 组件索引

状态：详细设计 + 实施。目标：把 SBOM 从报告附件变成可检索的「制品 × 组件」索引。

## 设计

- `SBOMComponent` 归一化字段：`name / version / type / purl / supplier / hashes`。
- 输入顺序：平台 `sbom-data` 锚点 JSON；否则按 CycloneDX / SPDX JSON 解析（raw JSON 可由 report_file 提供）。不执行脚本，限制 12 MiB。
- 新表 `mflow_artifact_sbom_components`：一行一个「制品 × 组件」；字段 `namespace / service_id / environment_id / artifact_id / digest / evidence_id / component_name / version / type / purl / supplier / hashes / indexed_at`。
- 索引只在制品的最新成功 `sbom` 证据上重建：删除旧组件行 → 写新行，**在一个事务里**；解析失败保留旧索引，返回 error。
- `ReportEvidence` 成功写 SBOM 证据后自动尝试索引；失败只记日志，不影响证据写入。旧证据可通过 `POST /artifact/{id}/sbom-index` 手动重建。
- `GET /artifact/sbom-components` 支持 `name / version / purl / service_id / environment_id / artifact_id / limit` 精确筛选；namespace 由上下文决定；返回所在制品（name / repository / tag / digest）上下文。
- 权限：查询 `flow.artifact:read`；重建索引 `flow.artifact:manage`。查询 API 是只读，不返回报告正文。本轮不做「当前运行实例」关联（需要部署侧查询，后续单独设计）。
- 组件索引不改变门禁、Finding、baseline；它只解决「某个组件/版本被哪些制品、哪个环境用过」的检索。

## 已知边界

- 插件生成的 SBOM 产品报告 `components` 最多 500 条（插件既有上限）；首版索引最多覆盖这些组件。拥有完整 CycloneDX/SPDX 原报告的团队可以通过 `report_file` 提供完整 JSON。
- 未新增 UI 查询页；本轮提供 API / 查询索引，后续在制品质量页或依赖响应页接入口。

## 测试

- 解析：平台 sbom-data HTML、CycloneDX（supplier/hash）、SPDX；非 SBOM HTML 拒绝。
- 查询：SQLite 中两个制品使用同组件，按 name+version 返回 2 条；按 artifact 过滤正确；namespace 隔离。
- API handler：query 参数 / token namespace / 路径 id 透传。

---

# P3b：Provenance 证据类型

状态：详细设计 + 实施（首批供应链结构）。目标：让 SLSA / in-toto 风格的构建来源有独立的证据入口，而不是混在普通 signature 里。

## 设计

- 新增 `EVIDENCE_KIND = "provenance"`、`ProvenanceEvidence` 表 `mflow_artifact_provenances`，挂现有 `EvidenceMeta` 信封。
- 专有字段：
  - `subject_digest`：被证明的制品 digest；空则回填 artifact digest，非空时必须等于 artifact digest；
  - `predicate_type`、`builder_id`、`build_type`；
  - `materials[]`：`uri / digest / name`，标识源码、基础镜像、依赖锁等输入；
  - `verified`：是否已通过外部验签（沿用 signature 的 `verified` 语义）。
- 证据上报沿用 `POST /artifact/evidence/provenance`（body 是现有信封 + 上述字段）；`ReportEvidence` 写入并生成 EvidenceSummary metrics；不新增独立表 / API 之外的概念。
- 门禁：基础规则 `require` 控制是否存在；`require_gate_passed` 时检查 `verified == true`（沿用现有 QualityRule 字段），不修改默认四档阈值；团队显式加规则才生效。
- 查询 / 门禁缺检使用现有证据目录与 EvidenceTable 映射；UI 可从 catalog 得到新 kind，列表无需新页面。
- 边界：本轮只做结构化 provenance 证据、digest 绑定与 verified 可被门禁检查；**不在平台内实现密码学签名 / 验签 / 密钥管理**，也不自动设置默认阻断。后续可将外部 in-toto/cosign 的验证结果接入此接口。

## 与现有 signature 的关系

- `signature` 继续表示制品签名校验结果（scheme / identity / verified）。
- `provenance` 表示构建来源证明的内容索引（subject / builder / materials / predicate）。两者可同时存在、各自被规则要求；不合并、不互相替代。

---

# P2b：IaC Plan 证据与门禁接线

状态：详细设计 + 实施（首批 IaC 支持）。目标：让 Terraform / OpenTofu plan 扫描结果进入现有质量门禁，不改变默认四档阈值的渐进策略。

## 设计

- 新增 `EVIDENCE_KIND = "iac_plan"` 与 `IacPlanEvidence` 表 `mflow_artifact_iac_plans`；继续使用现有 EvidenceMeta 信封。
- 专有字段：`critical / high / medium / low / findings_count`、`plan_digest`（plan 内容摘要）、`target`（工作区 / 变更目标）；plan 原文仍走 RawRef / Reports。
- 上报沿用 `POST /artifact/evidence/iac_plan`；把现有 critical / high 数喂给 `QualityRule.MaxCritical / MaxHigh`，和 SAST / SCA 的计数语义一致；不加入默认四档规则，团队显式开启后才生效。
- 接入现有 evidence kind 校验、catalog、EvidenceSummary、列表 / 缺失筛选、对象存储查找、删除 / GC、AutoMigrate。
- 已知范围：本切片只做证据类型和门禁接线。**不包含** vendor 扫描器插件、plan→apply 的流水线约束、Terraform plan JSON 解析器；外部扫描器可按现有报告 API 先上报，完整 plan/apply 门禁继续作为后续切片。

## 为什么不是一步塞进「apply」

apply 的阻断点在流水线执行器 / 部署编排；当前仓库没有 plan→apply 的强绑定。先把结构化证据接进现有门禁可独立验证，再在下一步把「apply 前必需 success iac_plan」接到流水线，不把两个高风险改动混在一起。

---

# P3c：发版合规证据包导出

状态：详细设计 + 实施。目标：对一次发版聚合「当时策略、门禁结果、审批、制品证据、执行面」，提供只读 JSON 导出；不增加新事实源。

## 设计

- 新类型 `ComplianceEvidencePackage`：
  - `schema_version="v1"`、`generated_at`、`namespace`、`release_id`；
  - `release`：`ApplicationReleaseDetail`，**不应用焦点验证轨裁剪**，包含所有阶段、阶段 gate_snapshot（其中已有 quality_eval / policy 更新时间 / evidence 引用 / waiver + baseline）、全部验证轨、执行面和绑定；
  - `approvals`：该发版单的全部 ApprovalTicket；
  - `artifacts`：所有阶段绑定制品去重后的当前最新 EvidenceSummary（不返回报告正文）；
  - `warnings`：审批或某制品证据读取失败的提示，不使整个导出失败。
- 接口：`GET /api/devops-server/v1/application_release/{id}/evidence-package`；权限 `mdeploy.release:read`；只读、无副作用。
- 不新增表、不另存决策：证据包是 `Release` + 现有审批 + 已绑定制品证据的时点聚合。发版后后续证据变化不影响已导出的调用结果（JSON 调用后即快照；入库不再另做不可变副本）。
- 当前为 JSON；HTML / 归档签名 / 时间窗批量导出属于后续。

## 边界

- 不是合规认证；不替代审计师判断。
- `warnings` 暴露数据缺口而不是把缺失当通过；不复制报告正文、不隐藏审批失败。
- 时间窗批量聚合尚未做；目前按单次发版导出。

---

# P2c：统一策略包与评估入口（表达引擎首批）

状态：详细设计 + 实施（P2 策略入口的第一批基建；**尚未**接 OPA/Kyverno 或替换现有质量门禁）。

## 为什么先做

先把「版本化策略包 → 启用版本 → 评估输入 → 不可变决策记录」跑通，策略评估才有一个可复用的入口；在引入 OPA/Kyverno 前，不直接侵入现有质量/发布门禁。

## 对象

- `PolicyBundle`：namespace 内策略包版本；`name / version / digest / source / source_commit / rules / status(draft|active|retired)`。同一 namespace 同时只有一个 active，启用新版本自动把旧 active 标记 retired。
- `PolicyRule`：`id / when / effect / message`；`when` 用仓库已有 `expr-lang/expr` 表达式（可访问 `action` 与 `input`），空等于 true；`effect` 是 `allow|warn|deny|needs_approval`。
- `PolicyDecision`：追加记录 `bundle_id / bundle_digest / action / input_digest / result / rule_id / message / evaluated_at`；不保存完整输入，避免敏感上下文入库。
- 评估取当前 active bundle 按规则求值；多个 rule 命中时取最强 effect（deny > needs_approval > warn > allow），无匹配默认 allow（绝不默认 deny）；没有 active bundle 也返回 allow 并在 message 说明。
- **边界**：这是统一评估接口与决策日志基础；现有质量门禁 / 发布管控仍按原生逻辑，不依赖本引擎，尚无 OPA / Kyverno / Rego 兼容层。规则是 expr DSL，不是 Rego。

## API / 权限

基路径：`/api/devops-server/v1/devsecops_policy`。

- `GET /policy-bundles`（read）：列出当前空间策略包
- `POST /policy-bundles`（namespace manage + audit）：创建 draft；返回 digest
- `POST /policy-bundles/{id}/activate`（namespace manage + audit）：启用并把旧 active 退休
- `POST /evaluate`（artifact read）：按 active bundle 计算并写 PolicyDecision
- 没有 active bundle / 无规则命中都默认 allow；bundle 的 digest 覆盖规则内容，决策记录带 digest + 输入摘要

## 测试

- expr 规则：deny > warn、无命中 allow；
- 校验：非法表达式、重复 rule id、缺字段；
- handler：token namespace 透传、action/input 解析；
- 后续（未做）：OPA/Rego 接入、与现有门禁共享决策调用、决策查询 UI / 导出、策略 Git 导入。

## P1f 质量门禁例外审批流（2026-12-31 加固）

- `ArtifactQualityWaiver` 增加 `approval_status`（pending|approved|rejected；空值按旧数据兼容为已通过）、`approved_by`、`approved_at`。
- 新申请：创建后为 pending，不参与质量门禁（`IsActive` 要求 approved / legacy）；`FillStatus` 计算 pending 状态。
- `POST /artifact/quality-waivers/{id}/approve`：需空间管理权限 + audit；**创建人不能自批**，必须另一名空间管理员；已撤销 / 已过期不可批准。
- `active_only` 列表与评估只认已批准（或 legacy 空值）且未撤销未过期。
- UI：artifact 详情展示待审批列表 + 批准按钮；同创建人看不到批准按钮，提示等待另一管理员。
- 不使用新的通用流程引擎；获批后沿用原到期 / 撤销 / 审计语义，不改变（保留）免证据/阈值。
