# DevSecOps 实施计划（P1a：质量门禁例外）

设计依据：`docs/design/devsecops/02-detailed-design.md`  
约束：默认观察 / 告警，不开启全局阻断；例外必须有 owner、原因、到期时间；不修改证据或阈值。

## 步骤

1. **领域模型与校验**
   - 新增 `server/flow/artifact/quality_waiver.go`：`ArtifactQualityWaiver`、`CreateArtifactQualityWaiverRequest`、查询 / 撤销请求、`ApplyQualityWaivers`、`MatchQualityWaiver`。
   - 新增 `quality_waiver_test.go`，覆盖必填、90 天上限、过期、stale / revoked / artifact-specific / general 匹配。
   - 验证：`gofmt -w server/flow/artifact/quality_waiver*.go`，`go test ./server/flow/artifact/...`。

2. **持久化与服务**
   - 新增 `server/flow/artifact/impl/quality_waiver.go`：创建（校验 artifact 归属）、列表（`active_only`）、撤销。
   - `impl.go` 的 AutoMigrate 加 `ArtifactQualityWaiver`；表名 `mflow_artifact_quality_waivers`。
   - Service interface 加 3 个方法。
   - 验证：同上的 `go test`；手工审查无新表 / 字段破坏旧表。

3. **评估集成**
   - `QualityEvalReason` 增加 `waived` 等字段，`ArtifactQualityEval` / `QualityEvalSummary` 增加 `waived_count`。
   - `EvaluateQuality` 失败后查询有效例外并匹配；全部失败项被豁免时 `result=warn`、`blocked=false`；仍有未豁免失败时沿用原 `on_fail`。
   - 验证：`go test ./server/flow/artifact/...`；逐条对照 02 §6。

4. **API**
   - `GET /quality-waivers`、`POST /quality-waivers`、`POST /quality-waivers/{id}/revoke`。
   - 读接口 `flow.artifact:read`；写接口 `mcenter.namespace:manage` + `RequiredAudit(true)`，不开放 API Key 旁路。
   - 路由放在 `/{id}` 动态路由之前。
   - 验证：`go test`；用现有鉴权中间件元数据审查；列出典型 400 / 404 场景。

5. **页面**
   - `web/src/api/flow.js` 加三个 API client 方法。
   - `AppArtifactDetailPage.vue`：显示已豁免项、生效例外列表；空间管理员可从失败项打开申请弹窗；支持撤销。
   - 申请时默认 `artifact_id=当前制品`，需要更宽范围时通过 API 传空 `artifact_id`（后续补 UI）。
   - 验证：`npm --prefix web run type-check`；`npm --prefix web run build-only`（如环境允许）。

6. **文档与阶段 review**
   - 补充 `review.md` 的详细设计、实施计划、实施阶段 review；记录偏差与验证。
   - 不修改 overview 的边界；本切片与 overview 的 Finding baseline 差异在此备案。

## 依赖与顺序

- 步骤 1→2→3 必须先完成，API 和页面才有稳定契约。
- 前端可以和 API 最后联调；未通过 `type-check` 不提交。
- 不引入新的第三方 Go / 前端依赖。

## 人工确认节点

- 创建 / 撤销接口的权限要求（空间管理员）是否有异议；当前按更严的 `mcenter.namespace:manage` 执行。
- 90 天有效期上限是否满足业务；如需调整，只改 `MaxQualityWaiverDuration`。
- 审批流是否必须在 P1 接入；本轮先使用 owner + 到期 + 审计，已有执行审批对象留待后续。

## 风险与回退

- 风险：例外被误用。缓解：默认制品级范围、必填原因 / 负责人 / 期限、页面显式显示 waived、撤销入口、审计。
- 风险：同范围多条例外导致歧义。缓解：确定性匹配：制品级优先，通用按最新创建优先；后续可加唯一约束。
- 回退：停用三条新 API 路由并撤销页面入口即可恢复旧行为；新表可保留用于调查。禁止把例外设置为永久。
