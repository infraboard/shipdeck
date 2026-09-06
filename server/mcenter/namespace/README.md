# 项目空间

用于做资源隔离。

## API

路径前缀：`/api/devops-server/v1/namespace`

| Method | Path | 说明 | 权限 |
|--------|------|------|------|
| GET | `` | 列表（支持 keywords/enabled） | 登录用户 |
| GET | `/{id}` | 详情 | 登录用户 |
| POST | `` | 创建 | 管理员 |
| PUT | `` | 更新 | 管理员 |
| DELETE | `` | 删除（body: `{id}`） | 管理员 |

启动时自动确保存在：

- `default`：默认项目空间
- `system`（系统空间）：平台级特殊空间，不允许删除
