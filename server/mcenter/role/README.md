# 角色

用户权限载体。通过策略（Policy）把角色授予用户；菜单/API 权限再挂到角色上。

## 作用域

| Scope | 说明 |
|-------|------|
| `global` | 全局角色，授权时 Namespace 固定为 `*` |
| `namespace` | 空间角色，授权时必须绑定具体项目空间 |

## 内置角色

启动时自动 Ensure（不存在则创建；已存在则同步展示名/描述/作用域，并打 `labels.builtin=true`）。内置角色不可删除。

### 全局（`global`）

| Name | 显示名 | 说明 |
|------|--------|------|
| `admin` | 系统管理员 | 超级管理员 |
| `user` | 普通用户 | 基础用户 |
| `guest` | 访客 | 只读访客 |
| `platform_ops` | 平台运维 | Platform Ops：环境、公共设施与资源目录等平台侧运维 |

### 空间内（`namespace`）

| Name | 显示名 | 说明 |
|------|--------|------|
| `biz_dev` | 业务开发 | 应用/流水线开发与调试 |
| `biz_ops` | 业务运维 | 本空间发布、运行与日常运维 |
| `biz_test` | 业务测试 | 测试环境验证与质量相关操作 |

> `platform_ops`（Platform Ops）与空间内 `biz_ops`（业务运维）区分；历史编码 `g_ops` 启动时会自动更名为 `platform_ops`。

## API

路径前缀：`/api/devops-server/v1/role`

| Method | Path | 说明 | 权限 |
|--------|------|------|------|
| GET | `` | 列表（支持 scope） | 管理员 |
| GET | `/{id}` | 详情 | 管理员 |
| POST | `` | 创建 | 管理员 |
| PUT | `` | 更新（不含 name/scope） | 管理员 |
| DELETE | `` | 删除 | 管理员 |
