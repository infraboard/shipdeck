# SBOM 组件 finding 人工安全评估（warn / 无影响）：概要设计

## 背景与目标

`ArtifactSBOMSecurityView` 已能对组件给出原始安全结论（vulnerable / attention / no_known_finding / unassessed）。
实际团队需要经过安全评估后明确表达：

- `warn`：问题存在，但经评估当前不按高危 block 级别处理，仍保留告警；
- `not_affected`：评估确认该 finding 对当前制品无实际影响。

目标：为**具体 artifact × 组件 × finding fingerprint**增加可审批、可过期、可撤销的人工安全评估，并在 SBOM 安全视图中
同时保留原始检测结论与人工安全评估后结论（`effective_verdict`）。

## 术语

本文记录的是**安全团队人工安全评估标签**，不是 bypass / 豁免：原始扫描 finding 和原始 verdict 永远保留，人工评估只影响 effective_verdict，并记录评估人、理由、到期和审批。

## 非目标

- 不做全局组件级“永久免疫”：同一组件在不同制品/环境的风险语境不同；不允许一次标记影响所有 artifact。
- 不隐藏/改写原始 finding：原始 `verdict`、`severity`、`findings` 永远保留。
- 本轮只做展示/评估结论生效；尚未把 component `effective_verdict` 接入部署质量门禁 block 决策。
- 不接外部漏洞平台、不自动评估可达性；人工安全评估必须由人工填写 owner、reason、expires_at，并经过另一名空间管理员审批。
- 不新增全局权限码；查看用 `flow.artifact:read`；创建申请用 `flow.artifact:manage`，审批/撤销用 `mcenter.namespace:manage`。

## 约束

- disposition 绑定到 `artifact_id + finding_fingerprint`（并冗余组件 name/version/purl、vulnerability id、severity 供检索/展示）。
  finding fingerprint 变化、artifact 不同、或组件版本变化时，旧 disposition 不会自动套用到新 finding。
- 同一 artifact + fingerprint 同时最多一个未过期且未撤销的 pending/active 人工安全评估。
- 默认最长 90 天；到期自动失效；创建人不可自审批；可随时撤销。
- `effective_verdict` 只把**已审批（active）**的 disposition 应用于对应 finding：warn → warn，not_affected → not_affected。
  pending/expired/revoked 不生效。
- 若组件有多个 finding：任意一个仍 effective vulnerable → 组件仍 vulnerable；否则 attention → warn → not_affected。
- 不把 `not_affected` 改写为“无漏洞”；UI 仍显示原始 `verdict` 及原始严重级。
