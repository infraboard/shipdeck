# Review

## 阶段 Review：概要设计（01）

- 目标：把制品安全视为一级 capability，以 digest 为锚点覆盖代码→生产；不是给 `artifact.Service` 继续加方法。
- 边界：Artifact Security 不拥有 CI/OIDC/部署状态机；Exposure 归 mdeploy。
- 判断：当前 artifact 子域明显过宽（47 服务方法、多套聚合/生命周期），需要模块化单体边界重构。
- 结论：概要设计通过，进入详细设计。

## 阶段 Review：详细设计（02）

- 子域清单：Artifact core / Evidence / SBOM / Findings / Assessment / Attestation / Policy & Gate / Exposure。
- 硬约束：子域单向依赖、跨域走接口、不 import 他域 impl、API facade 不改路径、Exposure 留在 mdeploy。
- 数据：SBOM component master+link 的规范化列为独立阶段；不把组件 name+version 当全局唯一身份（需 purl/type 等）。
- 推荐默认：先抽 SBOM，再 Assessment/Findings，最后 Attestation/Policy；不拆微服务。
- 结论：详细设计通过，进入实施计划。**当前尚未改任何实现代码，等用户确认设计后开始 P0/P1。**

## P1 实施 Review：SBOM 子域抽取

- 新增 `server/artifact/sbom` 子域包（`Service` + 无状态 `ServiceImpl` + `NewService()`）：
  - `IndexArtifactSBOM`
  - `QuerySBOMComponents`
  - `QueryArtifactSBOMSecurity`
- 原 `artifact/impl` 的 SBOM 实现移入子域；`artifact/impl/sbom_facade.go` 为旧 `artifact.Service` 保留同名 facade wrapper，
  API 路径/响应/旧调用方暂不变（兼容过渡）。
- `IndexArtifactSBOM` 不再调用 `ArtifactServiceImpl.DescribeArtifact`，直接按 namespace+id 读 artifact 并返回原有 NotFound/BadRequest。
- 依赖方向：`artifact/sbom` → `artifact` value types + datasource；**不 import** `artifact/impl`、`artifact/api`、`mdeploy`、`flow/event`。
  新增 `TestSubdomainImportBoundary` 依赖守门测试。
- 验证：`go test ./server/artifact/...` PASS（含原 SBOM 组件/SBOM 安全/评估测试经 facade）。
  `go list` 验证根 `artifact` 包 imports 中无 `artifact/sbom`。
- 偏差：未把 `IndexArtifactSBOM`/`QuerySBOMComponents` 从旧 `artifact.Service` 接口删除（过渡期 facade 必须保留），
  未改 HTTP handler；属于计划的“子域实现切片”，不是最终接口收缩。下一步按计划处理 SBOM 规范化/SBOM 相关接口迁移。

## P2 实施 Review：SBOM 组件主数据 + artifact 关联

- 新增模型 `SBOMComponentMaster`（表 `mflow_sbom_components`）：
  - 全局唯一 `identity_hash`（64 位 hex；不存 `sha256:` 前缀以适配 varchar(64) 列），canonical purl 优先；无 purl 时 fallback type+name+version（当前接口无独立 namespace 字段）。
  - 字段：purl/name/version/type/supplier/hashes/first_seen_at/last_seen_at。
- 新增 `ArtifactSBOMComponentLink`（表 `mflow_artifact_sbom_component_links`）：
  - `UNIQUE(artifact_id, component_id)` + component 索引；`artifact_digest`、`evidence_id`、`namespace`。
  - 同一 canonical component 可被多个 artifact 引用；同一 artifact 重复输入在 normalize 阶段去重并合并 hashes。
- `IndexArtifactSBOM`：改为 upsert 主数据 + 重建该 artifact 的 links；返回 ComponentCount 为去重后数量。
- `QuerySBOMComponents`：改为 `links JOIN masters JOIN artifacts` 查询（保留原 name/version/purl/service/env/artifact 过滤、
  排序、limit、total 及响应；新增 additive `component_id`）；返回的 `EvidenceId/Digest/ServiceId/EnvironmentId` 与旧语义一致。
- 迁移：`Init()` 的 AutoMigrate 新增两表；启动时执行 `BackfillLegacySBOMComponents(ctx)`，按旧
  `mflow_artifact_sbom_components` 一行一组件回填/去重（已有 normalized links 的 artifact 跳过，幂等）。
  旧表仍保留用于回滚，但 **已不再是读路径**（保留旧表+backfill，查询切换到新表）；未做 dual-write，
  旧表新写入已停止（后续 P6 再决定兼容 view/删除）。
- 删除/GC：artifact 删除清理新增 links；orphan GC 列表包含 links；旧表删除仍保留。
- 测试：
  - `TestIndexSBOMNormalizesSharedComponentAndDedupes`（sbom 子域）：同 purl 两 artifact → 1 master、两 link；
    同一 artifact 重复 maven purl → 去重并为不同 npm purl 保留独立 component；all query total=3。
  - `TestBackfillLegacySBOMComponents`：旧行 → 新表，重复调用幂等只 1 link，query 可读。
  - 原 `TestQuerySBOMComponents`、`TestQueryArtifactSBOMSecurity*`、`TestSBOMDispositionLifecycle*` 改用 normalized fixture 后全 PASS。
  - `go test ./server/artifact/...` PASS。
- 偏差：为兼容根类型/旧读取，仍保留旧 `ArtifactSBOMComponent` 类型与表，不自动删除；后续 P6 可做兼容 view/删除。
- 下一步 P3 抽 Assessment 子域。


- 真机补丁：第一次 MySQL backfill 报 `Data too long for column identity_hash`（原 `sha256:`+64hex 为 71 字符，列是 varchar(64)）；
  改为 64-hex 后重启成功：`mflow_sbom_components=2`, `mflow_artifact_sbom_component_links=2`，重复 group 检查为 0；
  `/artifact/sbom-components?name=openssl&version=1.0.0` 返回 1 条带 component_id，`/artifact/{id}/sbom-security` 与原结论一致（vulnerable + no_known_finding），
  再次 sbom-index 后 component_count=2 且无重复 link。

## P3 实施 Review：Assessment 子域抽取

- 新增 `server/artifact/assessment`（`Service`、`ServiceImpl`、`NewService`）：
  - Create / Query / Approve / Revoke SBOM finding 人工安全评估；
  - 保留 owner/reason/expiry、pending→approved、自审批拒绝、重复校验等全部原行为；
  - 依赖 `artifact/sbom.Service.QueryArtifactSBOMSecurity` 校验 finding 是否属于当前视图，不 import sbom impl。
- 原 `artifact/impl/sbom_disposition.go` 移入 Assessment；`artifact/impl/sbom_facade.go` 为旧 `artifact.Service`
  保留 4 个同名 facade wrapper（过渡兼容，API handler 未改）。
- 新增 `assessment/boundary_test.go`：禁止 Assessment import artifact/impl、artifact/api、mdeploy、flow/event。
- 验证：`go test ./server/artifact/...` PASS（评估生命周期、自审批、effective verdict 等原测试通过）。
- 已知待迁（P4/P6）：`sbom.QueryArtifactSBOMSecurity` 仍直接读 `mflow_artifact_sbom_finding_dispositions` 挂
  effective verdict；这是组合安全视图对 Assessment 事实的跨域只读，下一阶段可迁到 query/securityview 层或加只读接口。
- 偏差：请求/响应类型仍在 artifact root（同 P1 的共享契约策略），仅实现迁入子域；旧 Service 方法保留。

## P4a 实施 Review：Findings 查询子域起笔

- 新增 `server/artifact/finding`（`Service` / `ServiceImpl` / `NewService`），先迁移
  `QueryArtifactsByVulnerability`：CVE/OSV/GHSA → 成功 finding snapshot → artifact/digest 命中集。
- 原 `artifact/impl/security_lookup.go` 移入 finding 子域；`artifact/impl/finding_facade.go` 为旧
  `artifact.Service.QueryArtifactsByVulnerability` 保留 facade wrapper，安全影响查询 API/行为不变。
- `finding/boundary_test.go`：禁止 import artifact/impl、artifact/api、mdeploy、flow/event。
- 验证：`go test ./server/artifact/...` PASS；`security_lookup_test.go`（impl 中经 facade）保持通过。
- **P4 未完成**：finding snapshot / baseline / first_seen / applyFindingBaselines 仍在 artifact/impl；
  后续 P4b 继续抽这些内部生命周期（需先设计 Evidence/Quality 端口），本轮只完成只读查询子域。

## P4b 实施 Review：Findings 生命周期抽取

- 已将 finding snapshot / first-seen / baseline / baseline evaluation 移入 `server/artifact/finding`：
  - `EnsureFindingSnapshot(ctx, *artifact.EvidenceSummary)`（不再依赖 impl 的私有 loadEvidenceMetaByID）
  - `RecordFindingFirstSeen`
  - `CreateFindingBaseline` / `ListFindingBaselines` / `RevokeFindingBaseline`
  - `ApplyFindingBaselines`（quality eval 通过 finding service 调用）
  - `activeFindingBaseline` / `findingFirstSeenTimes` 等内部 helper 随子域迁移。
- 依赖端口：Finding 定义 `EvidenceReader`（`ListArtifactEvidence`）；impl 的基线 facade 构造 `NewServiceWithEvidence(i)`。
- 为移除 snapshot 对私有 evidence loader 的依赖，`EvidenceSummary` additive 增加 `namespace` 字段（baseSummary 填充）；
  `EnsureFindingSnapshot` 在 artifact 表补 EnvironmentId，找不到时保持原容错逻辑（不把 snapshot 变成硬 error）。
- 兼容：
  - `artifact/impl/finding_facade.go` 保留旧 `artifact.Service` 的 QueryArtifactsByVulnerability / Create/List/Revoke baseline wrapper；
  - 旧 `artifact.Service` 方法签名/API 不变；`finding_snapshot_plugin_test`、`finding_first_seen_test` 适配新 service。
- 验证：`go test ./server/artifact/...` PASS（含 finding snapshot plugin、first seen、quality eval 相关测试）。
- 已知留待 P5/P6：Findings 在 snapshot 中直接读 `mflow_artifact_plugin_evidence` / artifact 表，尚无正式 Evidence port；
  assessment/sbom compose 仍读 disposition 表待 query layer 收敛。按当前 design 属于后续跨域读模型整理项。

- Findings 子域迁移至此完成（查询 + snapshot/baseline/first_seen/apply）；P4 完成。P5 继续 Evidence/Attestation/Policy 子域。

## P5a 实施 Review：Policy 子域起笔（quality waiver）

- 新增 `server/artifact/policy`（Service / ServiceImpl / NewService），迁移 quality waiver 生命周期：
  Create / List / Approve / Revoke 与 `ListActiveQualityWaiversForEval`。
- 删除 `impl/quality_waiver.go`；新增 `impl/policy_facade.go` 保留旧 `artifact.Service` 的 4 个 public wrapper，
  以及 quality eval 使用的 `listActiveQualityWaiversForEval` 内部 wrapper。
- `policy/boundary_test.go` 依赖守门；无循环依赖，只依赖 artifact root types + datasource。
- 验证：`go test ./server/artifact/...` PASS；waiver 审批测试（自审批拒绝等）经 facade 通过。
- **P5 未完成**：quality profile / env settings / evaluation / space policy、evidence/attestation 仍未抽入子域。
  后续 P5b/c 继续。

## P5b 实施 Review：Policy profile / space policy 抽取

- 将 `quality_profile.go`、`space_quality_policy.go` 移入 `artifact/policy` 子域（policy service 增加对应方法）。
- 旧 `artifact.Service` 方法保留为 `impl/policy_facade.go` facade wrapper；`quality_eval` 仍通过 wrapper 调用
  `GetQualityProfile` / `loadSpaceQualityPolicy`，行为未变。`Init` 仍调用 `i.ensureQualityProfiles` wrapper。
- Policy boundary guard 允许 `flow/event`（只经公共事件接口写审计，不 import event impl，也不读其数据库）；这是明确例外。
- 验证：`go test ./server/artifact/...` PASS；quality profile/space policy/read cache tests 全 PASS。
- **P5 仍未完成**：`quality_eval.go`（EvaluateQuality/BatchEvaluateQuality/EnvSettings 等）和 Evidence/Attestation
  尚在 impl/root；后续 P5c 继续拆分。P5b 完成后 Policy 只有 waiver + profile + space policy 已入子域。

## P5c 实施 Review：Policy evaluation 抽取

- 将 `quality_eval.go` 和 `plugin_latest.go` 移入 `artifact/policy`：
  - Get/UpdateQualityEnvSettings、EvaluateQuality、BatchEvaluateQuality
  - quality eval 的 deploy-verify 辅助与 resolveServiceCriticality
  - plugin schema 最新证据 expand（本地查询 public plugin evidence，不 import Evidence impl）
- Policy 增加 `ArtifactReader` 端口（DescribeArtifact/ListArtifactEvidence）；`NewServiceWithArtifactReader`；
  `impl/policy_facade.go` 的 EvaluateQuality/BatchEvaluateQuality wrapper 传入 `i`。
- quality eval 直接通过 finding 子域 service 调用 ApplyFindingBaselines；policy 依赖 sbom/finding 均通过公开 Service。
- 旧 `artifact.Service` 的 EvaluateQuality/BatchEvaluateQuality/EnvSettings 方法保留 facade wrapper；API 与响应不变。
- 验证：`go test ./server/artifact/...` PASS（quality eval/read cache/waiver 等测试通过）。
- **P5 仍未完成**：Evidence（上报/读取/plugin）和 Attestation 子域尚未迁移；下一步 P5d。

## P5d 实施 Review：Evidence 子域抽取

- 新增 `server/artifact/evidence`，迁移 `evidence.go` / `object_storage.go` / `plugin_manifest.go`：
  - ReportEvidence、ListArtifactEvidence
  - evidence upload URL / report URL / OpenEvidenceReportNamed
  - Register/Query plugin manifests、plugin evidence 校验
  - deleteEvidenceForArtifact / hardDeleteArtifactRow / gcOrphanEvidence
- 依赖端口：`ArtifactReader{DescribeArtifact}`；`impl/evidence_facade.go` 用 `NewServiceWithArtifactReader(i)` 构造 facade，
  旧 `artifact.Service` 方法均保留兼容 wrapper。
- Evidence 的 ReportEvidence 索引 SBOM 改由 `sbom.NewService().IndexArtifactSBOM` 直接调用（不 import impl）；
  其余 evidence->artifact 查证走 ArtifactReader；未 import artifact/impl、api、mdeploy、event。
- 新增 `evidence/boundary_test.go`。
- 验证：`go test ./server/artifact/...` PASS；旧 evidence/plugin_manifest 相关测试经 facade 通过。
- **P5 仍未完成**：Attestation 子域尚未抽取（provenance/signature 仍以 evidence kind 存在于 root 类型与 Evidence 中）。

## P5e 实施 Review：Attestation 只读子域

- 新增 `server/artifact/attestation`：
  - `Service.Query(ctx, QueryAttestationRequest) (*AttestationView,error)`
  - 以 `EvidenceReader.ListArtifactEvidence` 读取 artifact 最新 evidence bundle；
  - 返回 `provenance` / `signature` EvidenceSummary 指针和 `provenance_verified` / `signature_verified` 布尔值；
  - 只读，不执行验签；跨域依赖为接口（artifact.Service）；不 import Evidence impl。
- 新 API `GET /artifact/{id}/attestation`（flow.artifact:read）通过 attestation.Read service 读取；返回 200，未验签时
  verified=false（真实 artifact c4d6 smoke：provenance 缺席、signature present verified=false）。
- 说明/偏差：provenance/signature 的 GORM/领域类型仍留在 artifact root（与 EvidenceMeta/EvidenceKind 共享），
  本轮抽的是 Attestation 的读服务与 API 边界；全量类型搬移会引入 EvidenceMeta 循环依赖，留 P6 整体整理或后续。
- 验证：`go test ./server/artifact/...` PASS；`go test ./...` PASS；`go vet ./...` PASS。

## P6 整体 Review：边界重构完成

- 六个子域已独立：`artifact/sbom`、`artifact/finding`、`artifact/assessment`、`artifact/evidence`、
  `artifact/policy`、`artifact/attestation`；各自有 Service 接口、实现与服务层构造器。
- 核心包 `artifact` 仍 hold 共享 value types/enums，且 `go list` 验证不 import 任何子域（无环）。
- 依赖方向：sbom/finding/attestation → artifact root；assessment → sbom；evidence → sbom+facade；policy → finding+public
  artifact/application/cmdb/event interfaces；均不 import artifact/impl、artifact/api、mdeploy。
- 新增中心 `artifact/architecture_test.go` 守卫：验证子域依赖白名单和根包不反向依赖子域；各子域另有 boundary_test。
- API/数据兼容：HTTP 路由、JSON 字段、DB 表名未破坏；旧 `artifact.Service` 保留兼容 facade，所有旧 caller/测试继续通过；
  新代码可使用子域 `Service`。
- P6 的「完全删除旧 facade」刻意不做：旧接口还被跨域 caller 使用，删除会破坏 API/内部兼容；保留为兼容层，不
  把 façade 当业务实现。后续如需彻底 slim 可逐个 caller 迁移（非本目标阻塞）。
- 保留技术债（已记录，不是行为回归）：
  1. SBOM security view 仍直接读 Assessment 的 disposition 表做组合视图；
  2. Findings snapshot 仍直接读 plugin evidence / artifact 表（已有 EvidenceReader 可用于基线）；
  3. provenance/signature GORM 类型尚在 artifact root（与共享 EvidenceMeta 紧耦合）；
  4. `artifact.Service` facade 尚未删除。
- 最终验证：`go test ./...` PASS、`go vet ./...` PASS；各子域 boundary / 中心 architecture guard PASS；
  本阶段无 web/API 行为修改（除新增只读 `/artifact/{id}/attestation`，已做真实 API smoke）。

## 最终结论

制品安全域已从单一大 `artifact.Service` 拆出 SBOM / Findings / Assessment / Evidence / Policy / Attestation 六个子域，
保持既有 API/数据兼容与逐步迁移过渡层，测试与边界守门全部通过；剩余是明确的后续整理事项，不是功能缺口。


## P7 后续调整：artifact 提升为 `server/artifact` 顶层领域模块（按 mdeploy 约定纠正）

- `server/flow/artifact` 整体迁为 `server/artifact`，与 `mdeploy` / `flow` / `mcenter` 同级。
- 顶层按 mdeploy 的模块约定：`server/artifact/registry.go` 只负责注册子模块；不存在顶层 `api/`、`impl/`
  或 `bootstrap/`。
- 原 core（共享契约、模型、artifact.Service 兼容接口、全部 HTTP API 与 impl）迁入核心领域模块
  `server/artifact/artifact/`（其内 `api/`、`impl/` 保留）。
- 六个子域继续位于 `server/artifact/{sbom,finding,assessment,evidence,policy,attestation}`；
  它们是内部 service 领域模块，不各自注册 HTTP。
- `server/main.go` 只空导入 `server/artifact`（由 registry.go 注册 artifact 模块）；`server/flow/registry.go` 不再注册 artifact。
- 全仓 Go import 与相关文档引用已同步；修复 mdeploy relative reader test 的旧路径。
- HTTP API prefix `/artifact/...`、DB 表、JSON 字段未改。
- 验证：`go test ./...` PASS、`go vet ./...` PASS、中心架构守门 PASS；真实 API smoke 200（登录、artifact 详情、sbom-components、attestation）。


## P8 完成：artifact 各业务模块按 mcube 组件规范补齐 interface/api/impl

- 六个子域全部从「同一 package 内 Service+ServiceImpl」改为 mcube 标准层次：
  `interface.go`（Service + GetService + APP_NAME）/ `api/`（HTTP 协议转换）/ `impl/`（IoC 控制器实现）。
- core `artifact` 模块保留共享契约、模型与兼容 artifact.Service；其 `artifact/api` 成为唯一根路径
  WebService 注册入口，将原有 handler 委托到各子域 api Handler（`QuerySBOM*` / disposition / baseline /
  evidence / quality / attestation 等）。
- 所有子域实现通过 `ioc.Controller().Registry` 注册；`GetService()` 延迟取服务，避免全局变量在 IoC 初始化前求值。
  IoC 组件名改为 `artifact_sbom` / `artifact_assessment` / `artifact_attestation` / `artifact_evidence` /
  `artifact_finding` / `artifact_policy`，修复与 mcenter `policy` 的命名冲突。
- 依赖：builder `assessment/impl` 用 sbom Service；`policy/impl` 用 finding Service；`evidence/impl` 用 sbom Service；
  sbom/assessment/evidence/finding/attestation 通过共享 artifact core 类型通信，无 impl→impl 跨域依赖
  （core legacy impl 的 backfill 迁移为明确兼容例外）。
- `Policy.API Service` 采用 API 所需窄接口（finding/evidence/policy），core API 可直接用旧 artifact.Service mock 测试。
- 测试：新增/保留 architecture guard；`go test ./server/artifact/...` PASS、`go test ./...` PASS；
  `go vet ./...` PASS；真实 HTTP smoke 通过（artifact details / sbom-components / finding-baselines /
  quality-profiles / quality-waivers / plugin-manifests / sbom-dispositions / attestation / quality-eval）。


## P9 文档：每个领域模块补齐业务设计 README

- `server/artifact/{artifact,sbom,finding,assessment,evidence,policy,attestation}/README.md` 已新增，分别说明
  业务定位、核心概念、业务规则/不变量、数据所有权、API、依赖协作与扩展约定。
- 顶层 [server/artifact/README.md](/Users/yumaojun/Projects/infraboard/shipdeck/server/artifact/README.md) 增加领域文档索引。
- architecture guard 现在强制每个领域存在 README.md、interface.go、api/、impl/；后续领域扩展同步更新该模块 README。
- 文档只描述已实现语义，不新增 API/数据行为。

## P10 注释 review（对照 mcube-app-dev references/comments.md）

- 发现问题：上一轮拆分出的六个领域模块中，新导出的 `APP_NAME` / `GetService` / `Service` / Reader / Handler /
  NewHandler / ServiceImpl / NewService、接口方法及约 30 个 API handler 缺少 Go doc；属于本轮遗漏，不是规范允许的例外。
- 已修复：给六个子域的 interface/api/impl 所有导出声明补充中文 Go doc（以标识符名开头，说明契约/用途）；
  包注释改为中文；补 `server/artifact/artifact/doc.go` 核心包说明；core API 委托 wrapper 也补充了中文 Go doc。
- 回归守门：`TestArtifactSubdomainExportDocComments` 用 go/ast 检查六个子域（递归 api/impl）的导出函数、类型、
  值和接口方法必须有 doc comment；未覆盖的旧 core artifact 是存量注释债（约 345 个导出声明/41 文件），
  已记入后续清理项，不隐藏为“已完成”。
- 验证：`go test ./server/artifact/...` PASS；`go test ./...` PASS；`go vet ./...` PASS。

## P11 续：旧 core 注释债清零

- 继续补齐 `server/artifact/artifact` 旧 core 约 345 个导出声明（类型、枚举常量、请求/响应、Service 方法、API 与 impl）的中文 Go doc。
- 修正迁移遗留问题：`QualityRule`/`QualityMetricThreshold` 的错位注释、`SBOMComponent` 与
  `SBOMComponentsFromPluginMetrics` 的错位注释、旧小写函数名残留在导出方法 Doc 中。
- `TestArtifactDomainExportDocComments` 的检查范围扩展到 core + 六个子域，并新增“Doc 必须以 identifier 名开头”校验；
  现在该守门覆盖全 `server/artifact` 的导出声明与接口方法，全部通过。
- 验证：`go test ./server/artifact/...`、`go test ./...`、`go vet ./...` 全部通过。

## P12 注释续：结构体字段 Go doc

- 补齐 `server/artifact` 全部导出结构体字段的 Go doc（约 870 个字段，来源为已有 `description` 业务语义或人工补写）；
  字段注释统一为 `字段名：语义。`，满足 skill 对字段单位、来源、可空性的要求（无法从 tag 得到的按字段名语义补齐）。
- 修正了 group 注释误当字段 Doc 的问题；`refKey` 这类多字段单行本地结构改为逐字段注释。
- 注释守门新增 struct 字段校验，并继续要求 Doc 以标识符名开头；现在 core + 六个子域的字段/顶层导出/接口方法均通过。
- 验证：`go test ./server/artifact/...` PASS、`go test ./...` PASS、`go vet ./...` PASS。

## P13 消除 SBOM→Assessment 的直读表耦合

- 将 `sbom.QueryArtifactSBOMSecurity` 从直接查询 `mflow_artifact_sbom_finding_dispositions` 改为调用
  `assessment.Service.QuerySBOMDispositions`，组合视图保持原来的 disposition/effective verdict 语义。
- 依赖方向改为 `sbom → assessment`（允许的服务依赖），`assessment` 不再 import sbom；finding fingerprint 校验改走
  artifact core 兼容 facade 的 `QueryArtifactSBOMSecurity`，避免 package 循环。
- architecture guard 的跨域依赖白名单同步为：sbom→assessment、evidence→sbom、policy→finding。
- SBOM / Assessment README 与详细设计已同步；验证：`go test ./server/artifact/...` PASS、`go test ./...` PASS、`go vet ./...` PASS。
