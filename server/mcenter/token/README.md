# 令牌服务

用户提供身份信息后颁发访问令牌（Access / Refresh）。另支持：**PAT**（人）与 **API Key**（仅 Service Account）。

## 会话令牌（登录）

| 配置 | 默认 | 含义 |
|------|------|------|
| `expired_ttl_second` | 3600（1h） | 登录时 Access Token TTL |
| `refresh_ttl`（`RereshTTLSecond`） | 3600（1h） | 自动续期时 Access Token TTL |
| Refresh 倍数 | `×4` | Refresh Token TTL = Access TTL × 4（默认 4h） |

设计约定（滑动窗口）：

1. **Access 未过期**：请求直接通过。
2. **Access 已过期，Refresh 未过期**：`AutoRefresh=true` 时自动把 Access / Refresh 从「当前时间」重新计时（默认再给 1h / 4h），**请求成功**，不踢出登录。
3. **Refresh 也过期**：会话真正失效，需重新登录。

因此：只要 **4 小时内有任意已鉴权请求**，会话会持续滑动续期；只有连续超过 Refresh 窗口无操作，才会失效。

## 凭证矩阵

| | PAT | API Key |
|--|-----|---------|
| 主体 | 人用户 | **仅 Service Account** |
| 过期 | 有 TTL | **可选 TTL**（0=永不过期，最长 365 天） |
| 权限 | 默认=用户有效 perms；可选 scopes ⊆ 用户 perms | scopes **必填** ⊆ SA 有效 perms |
| 开放路由 | 任意已鉴权接口 | 仅 `OpenAPI(true)` / `open_to_api_key` |

请求头：`Authorization: Bearer <token>`。

个人中心 `/token/credentials` **只允许创建 PAT**；API Key 在空间「服务账号」中创建。

## 路由标注（P5）

```go
// 会话 / PAT（按能力码）
Metadata(middleware.Auth(true)).
Metadata(middleware.RequiredPerm("mcenter.role:manage"))

// 会话 / PAT / API Key（须 OpenAPI + scope 覆盖）
Metadata(middleware.Auth(true)).
Metadata(middleware.RequiredPerm("cmdb.env:read")).
Metadata(middleware.OpenAPI(true))
```

`Required` / `RequiredAPI`（角色名）已 Deprecated，勿在新路由使用。

## 超管模型

- **有效超管** = `users.is_admin=true` **或** 持有内置 `admin` 角色（能力 `*`）。
- 会话旁路：有效超管可跳过单接口 `RequiredPerm` 检查。
- **API Key 永不走超管旁路**，必须显式 scopes。

## 已知实现要点

- `ValiateToken`：Access 过期且 Refresh 有效时必须续期后 **返回成功**。进程内 **5s TTL + singleflight** 合并并发校验；登出 / 吊销 / 切空间 / 轮换立即失效。
- PAT / API Key 不走滑动续期；API Key 的 `access_token_expired_at` 为空表示永不过期，创建时可传 `expire_ttl_second`（最长 365 天）。
- 主体禁用（SA Locked）时 API 凭证立即失效（缓存窗口最多 5s）。
