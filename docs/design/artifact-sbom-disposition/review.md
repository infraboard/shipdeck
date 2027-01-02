# Review

## 设计 review

- 只允许 artifact × component × finding 维度的处置，不使用全局组件级 bypass；原始 finding/verdict 始终保留。
- 处置需 owner/reason/expiry + 另一名 namespace manager 审批；到期或撤销立即不生效；同一指纹只允许一条 pending/active。
- 与现有 SBOM 安全视图互操作：新增 effective_verdict，不改变现有 verdict/summary 原始口径。
- 本轮不做部署门禁接线；等接入时再定义 block 行为。通过。
