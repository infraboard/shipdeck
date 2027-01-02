# Review

## 设计 review

- 只允许 artifact × component × finding 维度的人工安全评估，不使用全局组件级 bypass；原始 finding/verdict 始终保留。
- 人工安全评估需 owner/reason/expiry + 另一名 namespace manager 审批；到期或撤销立即不生效；同一指纹只允许一条 pending/active。
- 与现有 SBOM 安全视图互操作：新增 effective_verdict，不改变现有 verdict/summary 原始口径。
- 本轮不做部署门禁接线；等接入时再定义 block 行为。通过。

## 实施 Review

- 新增表 `mflow_artifact_sbom_finding_dispositions`（AutoMigrate），绑定 artifact + finding fingerprint，并冗余
  component/name/version/purl、vulnerability id、severity；不挂全局组件。
- 服务：`CreateSBOMDisposition`（校验当前 finding 存在、最多一条 pending/active）、`QuerySBOMDispositions`
  （active_only）、`ApproveSBOMDisposition`（不能自审批/过期/已撤销拒绝）、`RevokeSBOMDisposition`。
- `QueryArtifactSBOMSecurity` 增加 finding 级 `disposition` 与 `effective_verdict`；组件级 `effective_verdict`：
  active warn/not_affected 生效，pending/expired/revoked 不生效；原始 `verdict`、summary 保留。
- API：
  - GET `/artifact/{id}/sbom-dispositions`
  - POST `/artifact/{id}/sbom-dispositions`（`flow.artifact:manage`）
  - POST `.../{disposition_id}/approve`、`.../revoke`（`mcenter.namespace:manage`）
  - 读 `flow.artifact:read`
- 测试：`TestSBOMDispositionLifecycleAndEffectiveVerdict` 覆盖 pending→自审批 400→bob 审批→effective warn→active list=1→
  revoke→恢复 vulnerable→not_affected 生效；重复 pending 400；未找到 finding 400。`go test ./server/flow/artifact/...` PASS。
- 真实 API（MySQL，c4d6... artifact）：
  - admin 创建 pending `warn`；admin self-approve → 400；无 `flow.artifact:manage` 的 dev01 创建 → 403。
  - 临时给 dev01 授予 namespace biz_dev 角色（1h，事后已删除）后，dev01 创建 pending 200；admin（另一用户）审批 → active 200；
    `GET .../sbom-security` 显示 `effective_verdict=warn`、finding effective=warn、disposition approved_by=admin；
    admin revoke 后恢复 `vulnerable`。
  - 临时 namespace member privilege 已移除（dev01_still_member=false）；旧的 pending/UI pending 均 revoke 清理。
- 前端 Chrome：SBOM 安全 tab 有「申请人工安全评估」按钮；打开 modal 填写 owner/reason 提交 → `待审批` 显示并展示 owner/到期/
  reason；提交后 modal 关闭；无 runtime exception（该 pending 已在验证后 revoke 清理）。
- 偏差：创建申请的权限从草图 `mcenter.namespace:manage` 调整为 `flow.artifact:manage`（审批/撤销仍 namespace manage），
  否则普通 biz_dev 无法发起评估申请；同时保留不能自审批。设计文档已同步。
- 整体 review：通过；当前未把 effective_verdict 接入部署质量门禁，仅作为安全结论展示与人工人工安全评估记录，已在非目标中写明。


## 术语修正

用户澄清：这不是 bypass，而是**组件人工标识 / 安全团队人工安全评估**。本实现按此语义记录人为安全结论标签；界面文案、 API doc、注释已改为「人工安全评估」；底层类型名保留 disposition 但不再称 bypass；原始 finding 始终可见，仍由 approval 生效。
