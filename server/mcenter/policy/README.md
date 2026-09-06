# 策略授权

用户与角色的关联关系（Policy），用于 RBAC。

- 规范模型：**一条 Policy = 一个用户 × 一个空间 × 一个角色**
- `grant_type`：`permanent` \| `temporary`（有 `expired_at` 时为临时）
- `source`：`manual` \| `access_request` \| `system`
- 创建时可传 `role_ids` 多个，服务端拆成多行；列表按行返回
- 空间成员 API 会对同一用户多行做聚合展示

权限体系见 [AUTHZ_DESIGN.md](../AUTHZ_DESIGN.md)。

API 路径: `/api/devops-server/v1/policy`
