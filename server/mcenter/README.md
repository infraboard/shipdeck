# mcenter 用户中心

权限体系见 [AUTHZ_DESIGN.md](./AUTHZ_DESIGN.md)（P0–P5 已落地）。

## 对接约定

- 平台授权只走 `token/middleware`（挂在 `gorestful.RootRouter`）；**不为 mcenter 另起 Filter**。
- 业务 `impl` **不做**平台 RBAC；能力判定只在中间件 + `**/api` Handler。
- 新路由：`Metadata(Auth(true))` + `RequiredPerm(...)`；对 API Key 开放再加 `OpenAPI(true)`。
- **禁止**再使用 `Required(role.*)` / `RequiredAPI`（已 Deprecated）。

## 主体与凭证

| 主体 | 凭证 | 说明 |
|------|------|------|
| 人 | 会话、PAT | PAT 在个人中心创建 |
| Service Account | API Key | 空间详情「服务账号」；scopes 必填 |

## 超管

`users.is_admin` 与内置 `admin` 角色（`*`）等价为有效超管；`GET /authz/me` 的 `is_admin` 反映有效态。API Key 不享受超管旁路。
